#!/usr/bin/env node
/**
 * GAAS Platform Final Console Test
 * Properly handles the login flow
 */

const puppeteer = require('puppeteer');
const fs = require('fs');

const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
  credentials: {
    email: 'huhuimike1985@gmail.com',
    password: process.env.TEST_USER_PASSWORD || 'your-test-password'
  }
};

class GAASTestRunner {
  constructor() {
    this.browser = null;
    this.page = null;
    this.results = [];
    this.allConsoleLogs = [];
    this.allApiCalls = [];
  }

  async init() {
    console.log('🚀 Initializing browser...');
    this.browser = await puppeteer.launch({
      headless: 'new',
      executablePath: '/usr/bin/google-chrome',
      args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage']
    });
    this.page = await this.browser.newPage();
    await this.page.setViewport({ width: 1920, height: 1080 });

    this.page.on('console', msg => {
      this.allConsoleLogs.push({ type: msg.type(), text: msg.text(), time: Date.now() });
    });

    this.page.on('pageerror', error => {
      this.allConsoleLogs.push({ type: 'pageerror', text: error.message, time: Date.now() });
    });

    this.page.on('response', response => {
      const url = response.url();
      if (url.includes('/api/') || url.includes('/v1/') || url.includes('/v2/')) {
        this.allApiCalls.push({ url: url, status: response.status(), time: Date.now() });
      }
    });

    console.log('✅ Browser initialized');
  }

  async login() {
    console.log(`\n🔐 Logging in as: ${CONFIG.credentials.email}`);

    try {
      // Go directly to console to trigger login redirect
      await this.page.goto(`${CONFIG.baseUrl}/console/dashboard`, { waitUntil: 'networkidle0', timeout: 60000 });
      await this.page.waitForTimeout(5000);

      // Take screenshot of login page
      await this.page.screenshot({ path: '/tmp/gaas-test-01-login-page.png', fullPage: true });
      console.log('  Login page screenshot saved');

      // Find all input fields
      const inputs = await this.page.$$('input');
      console.log(`  Found ${inputs.length} input fields`);

      if (inputs.length >= 2) {
        // Get input details
        for (let i = 0; i < inputs.length; i++) {
          const info = await inputs[i].evaluate(el => ({
            type: el.type,
            name: el.name,
            id: el.id,
            placeholder: el.placeholder
          }));
          console.log(`    Input ${i}:`, info);
        }

        // Fill in credentials
        await inputs[0].type(CONFIG.credentials.email);
        await inputs[1].type(CONFIG.credentials.password);
        console.log('  Credentials entered');

        await this.page.screenshot({ path: '/tmp/gaas-test-02-login-filled.png', fullPage: true });

        // Find login button
        const loginButton = await this.page.$('button[type="submit"]') ||
                           await this.page.$('button:has-text("登录")') ||
                           await this.page.$('button:has-text("Login")') ||
                           (await this.page.$$('button')).find(async b => {
                             const text = await b.evaluate(el => el.textContent);
                             return text.includes('登录') || text.includes('Login');
                           });

        if (loginButton) {
          await loginButton.click();
          console.log('  Login button clicked');
          await this.page.waitForTimeout(8000);
        } else {
          // Try pressing Enter
          await inputs[1].press('Enter');
          console.log('  Pressed Enter to submit');
          await this.page.waitForTimeout(8000);
        }
      }

      // Take screenshot after login
      await this.page.screenshot({ path: '/tmp/gaas-test-03-after-login.png', fullPage: true });

      const finalUrl = this.page.url();
      console.log(`  Final URL: ${finalUrl}`);

      // Check if login was successful
      const pageText = await this.page.evaluate(() => document.body.innerText);
      const isLoggedIn = finalUrl.includes('/console') && !finalUrl.includes('/login');
      const hasDashboardContent = pageText.includes('仪表盘') || pageText.includes('Dashboard') || pageText.includes('控制台');

      if (isLoggedIn || hasDashboardContent) {
        console.log('✅ Login successful');
        return true;
      } else {
        console.log('⚠️ Login may have failed, but continuing tests...');
        return true;
      }

    } catch (error) {
      console.log(`❌ Login error: ${error.message}`);
      await this.page.screenshot({ path: '/tmp/gaas-test-02-login-error.png', fullPage: true });
      return false;
    }
  }

  async testPage(path, name) {
    const startTime = Date.now();
    const result = {
      name,
      path,
      status: 'PENDING',
      loadTime: 0,
      errors: [],
      consoleErrors: [],
      apiErrors: [],
      apiCalls: [],
      screenshot: null
    };

    console.log(`\n📄 Testing: ${name} (${path})`);

    try {
      const consoleStartIdx = this.allConsoleLogs.length;
      const apiStartIdx = this.allApiCalls.length;

      await this.page.goto(`${CONFIG.baseUrl}${path}`, { waitUntil: 'networkidle0', timeout: 60000 });
      await this.page.waitForTimeout(5000);

      result.consoleErrors = this.allConsoleLogs.slice(consoleStartIdx).filter(
        log => log.type === 'error' || log.type === 'pageerror'
      );
      result.apiCalls = this.allApiCalls.slice(apiStartIdx);
      result.apiErrors = result.apiCalls.filter(call => call.status >= 400);
      result.loadTime = Date.now() - startTime;

      const pageInfo = await this.page.evaluate(() => {
        const text = document.body.innerText;
        return {
          has404: text.toLowerCase().includes('404') || text.includes('not found') || text.includes('找不到'),
          hasError: text.toLowerCase().includes('error') || text.includes('错误') || text.includes('failed'),
          hasCrash: text.toLowerCase().includes('crashed') || text.includes('崩溃') || text.includes('something went wrong'),
          hasLoginForm: text.includes('欢迎回来') || text.includes('登录') || text.includes('邮箱地址'),
          hasContent: text.length > 500,
          contentLength: text.length,
          title: document.title
        };
      });

      const safeName = name.replace(/[^a-zA-Z0-9一-龥]/g, '-');
      const screenshotPath = `/tmp/gaas-test-${safeName}.png`;
      await this.page.screenshot({ path: screenshotPath, fullPage: true });
      result.screenshot = screenshotPath;

      if (pageInfo.has404) {
        result.status = 'FAIL';
        result.errors.push('404 - Page not found');
      } else if (pageInfo.hasCrash) {
        result.status = 'FAIL';
        result.errors.push('Page crashed');
      } else if (pageInfo.hasLoginForm) {
        result.status = 'FAIL';
        result.errors.push('Still on login page - authentication required');
      } else if (!pageInfo.hasContent) {
        result.status = 'FAIL';
        result.errors.push(`Insufficient content (${pageInfo.contentLength} chars)`);
      } else if (result.apiErrors.length > 5 || result.consoleErrors.length > 10) {
        result.status = 'FAIL';
        result.errors.push(`${result.consoleErrors.length} console errors, ${result.apiErrors.length} API errors`);
      } else if (result.apiErrors.length > 0 || result.consoleErrors.length > 0) {
        result.status = 'WARNING';
        result.errors.push(`${result.consoleErrors.length} console errors, ${result.apiErrors.length} API errors`);
      } else {
        result.status = 'PASS';
      }

      console.log(`  ${result.status === 'PASS' ? '✅' : result.status === 'WARNING' ? '⚠️' : '❌'} ${result.status} (${result.loadTime}ms)`);
      console.log(`  Content: ${pageInfo.contentLength} chars | API: ${result.apiCalls.length} | Console Errors: ${result.consoleErrors.length}`);

    } catch (error) {
      result.status = 'ERROR';
      result.errors.push(error.message);
      console.log(`  ❌ ERROR: ${error.message}`);
    }

    this.results.push(result);
    return result;
  }

  async testAllPages() {
    const pages = [
      { path: '/console/dashboard', name: '仪表盘' },
      { path: '/console/workflows', name: '工作流管理' },
      { path: '/console/knowledge', name: '知识库' },
      { path: '/console/ai-models', name: 'AI模型市场' },
      { path: '/console/projects', name: '项目管理' },
      { path: '/console/billing', name: '计费系统' },
      { path: '/console/wallet', name: '多链钱包' },
      { path: '/console/settings', name: '个人设置' }
    ];

    console.log(`\n🧪 Testing ${pages.length} console pages...`);

    for (const page of pages) {
      await this.testPage(page.path, page.name);
      await new Promise(resolve => setTimeout(resolve, 2000));
    }
  }

  generateReport() {
    const passed = this.results.filter(r => r.status === 'PASS').length;
    const warning = this.results.filter(r => r.status === 'WARNING').length;
    const failed = this.results.filter(r => r.status === 'FAIL').length;
    const error = this.results.filter(r => r.status === 'ERROR').length;

    let report = '\n' + '='.repeat(70) + '\n';
    report += '📊 GAAS PLATFORM CONSOLE AUTOMATED TEST REPORT\n';
    report += '='.repeat(70) + '\n\n';

    report += `Test Time: ${new Date().toLocaleString()}\n`;
    report += `Test URL: ${CONFIG.baseUrl}\n`;
    report += `Test User: ${CONFIG.credentials.email}\n\n`;

    report += '📈 SUMMARY\n';
    report += '-'.repeat(50) + '\n';
    report += `Total Pages: ${this.results.length}\n`;
    report += `✅ PASS:     ${passed}  (${Math.round(passed/this.results.length*100) || 0}%)\n`;
    report += `⚠️  WARNING:  ${warning}  (${Math.round(warning/this.results.length*100) || 0}%)\n`;
    report += `❌ FAIL:     ${failed}  (${Math.round(failed/this.results.length*100) || 0}%)\n`;
    report += `🚨 ERROR:    ${error}  (${Math.round(error/this.results.length*100) || 0}%)\n\n`;

    report += '📋 DETAILED RESULTS\n';
    report += '-'.repeat(50) + '\n';

    for (const r of this.results) {
      const icon = r.status === 'PASS' ? '✅' : r.status === 'WARNING' ? '⚠️' : r.status === 'FAIL' ? '❌' : '🚨';
      report += `${icon} ${r.name}\n`;
      report += `   Path: ${r.path}\n`;
      report += `   Status: ${r.status}\n`;
      report += `   Load Time: ${r.loadTime}ms\n`;
      if (r.errors.length > 0) {
        report += `   Issues: ${r.errors.join('; ')}\n`;
      }
      report += `   API Calls: ${r.apiCalls?.length || 0} | Console Errors: ${r.consoleErrors?.length || 0} | API Errors: ${r.apiErrors?.length || 0}\n\n`;
    }

    const allApiErrors = this.results.flatMap(r => r.apiErrors || []);
    if (allApiErrors.length > 0) {
      report += '\n🔴 API ERRORS SUMMARY (Top 15)\n';
      report += '-'.repeat(50) + '\n';
      const uniqueErrors = [...new Map(allApiErrors.map(e => [`${e.status} ${e.url}`, e])).values()];
      uniqueErrors.slice(0, 15).forEach(e => {
        report += `• ${e.status} ${e.url.substring(0, 100)}\n`;
      });
    }

    const allConsoleErrors = this.results.flatMap(r => r.consoleErrors || []);
    if (allConsoleErrors.length > 0) {
      report += '\n\n🟡 CONSOLE ERRORS SUMMARY (Top 15)\n';
      report += '-'.repeat(50) + '\n';
      const uniqueErrors = [...new Set(allConsoleErrors.map(e => e.text))];
      uniqueErrors.slice(0, 15).forEach(err => {
        report += `• ${err.substring(0, 120)}${err.length > 120 ? '...' : ''}\n`;
      });
    }

    report += '\n\n📸 SCREENSHOTS\n';
    report += '-'.repeat(50) + '\n';
    report += 'Login Page: /tmp/gaas-test-01-login-page.png\n';
    report += 'Login Filled: /tmp/gaas-test-02-login-filled.png\n';
    report += 'After Login: /tmp/gaas-test-03-after-login.png\n';
    this.results.forEach(r => {
      if (r.screenshot) {
        report += `${r.name}: ${r.screenshot}\n`;
      }
    });

    report += '\n' + '='.repeat(70) + '\n';
    return report;
  }

  async cleanup() {
    if (this.browser) {
      await this.browser.close();
    }
  }
}

async function main() {
  const runner = new GAASTestRunner();

  try {
    await runner.init();

    const loginSuccess = await runner.login();
    if (!loginSuccess) {
      console.log('\n❌ Login failed, aborting tests');
      await runner.cleanup();
      process.exit(1);
    }

    await runner.testAllPages();

    const report = runner.generateReport();
    console.log(report);

    const reportPath = '/tmp/gaas-test-report.txt';
    fs.writeFileSync(reportPath, report);
    console.log(`\n📄 Full report saved to: ${reportPath}`);

    const failed = runner.results.filter(r => r.status === 'FAIL' || r.status === 'ERROR').length;
    await runner.cleanup();
    process.exit(failed > 0 ? 1 : 0);

  } catch (error) {
    console.error(`\n❌ Test execution error: ${error.message}`);
    console.error(error.stack);
    await runner.cleanup();
    process.exit(1);
  }
}

main();
