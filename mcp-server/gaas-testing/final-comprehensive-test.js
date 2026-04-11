#!/usr/bin/env node
/**
 * GAAS Platform Final Comprehensive Browser Test
 * Tests login flow and authenticated console pages
 */

const puppeteer = require('puppeteer');
const fs = require('fs');

const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
  credentials: {
    email: 'huhuimike1985@gmail.com',
    password: process.env.TEST_USER_PASSWORD || 'your-test-password'
  },
  headless: process.env.HEADLESS !== 'false'
};

const PAGES_TO_TEST = [
  { path: '/login', name: 'Login Page', requiresAuth: false },
  { path: '/console/dashboard', name: 'Dashboard', requiresAuth: true },
  { path: '/console/workflows', name: 'Workflows', requiresAuth: true },
  { path: '/console/knowledge', name: 'Knowledge Base', requiresAuth: true },
  { path: '/console/ai-model-market', name: 'AI Model Market', requiresAuth: true },
  { path: '/console/projects', name: 'Projects', requiresAuth: true },
  { path: '/console/billing', name: 'Billing', requiresAuth: true },
  { path: '/console/wallet', name: 'Wallet', requiresAuth: true },
  { path: '/console/personal-settings', name: 'Personal Settings', requiresAuth: true }
];

class FinalComprehensiveTester {
  constructor() {
    this.browser = null;
    this.page = null;
    this.results = [];
    this.screenshotsDir = '/tmp/gaas-test-screenshots';
    this.isAuthenticated = false;
  }

  async init() {
    if (!fs.existsSync(this.screenshotsDir)) {
      fs.mkdirSync(this.screenshotsDir, { recursive: true });
    }

    this.browser = await puppeteer.launch({
      headless: CONFIG.headless,
      args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage']
    });
    this.page = await this.browser.newPage();
    await this.page.setViewport({ width: 1920, height: 1080 });
  }

  async performLogin() {
    console.log('\n🔐 Step 1: Testing Login Page and Authenticating...');
    const result = this.createResult('Login Page', '/login');
    const startTime = Date.now();

    try {
      // Navigate to login
      await this.page.goto(`${CONFIG.baseUrl}/login`, { 
        waitUntil: 'networkidle0',
        timeout: 30000 
      });

      // Wait for page to load
      await this.page.waitForTimeout(2000);

      // Get page info
      const pageInfo = await this.page.evaluate(() => {
        const inputs = document.querySelectorAll('input');
        const buttons = document.querySelectorAll('button');
        
        return {
          title: document.title,
          url: window.location.href,
          bodyLength: document.body.innerText.length,
          inputCount: inputs.length,
          buttonCount: buttons.length,
          inputs: Array.from(inputs).map(i => ({ 
            type: i.type, 
            name: i.name, 
            placeholder: i.placeholder 
          })),
          buttons: Array.from(buttons).map(b => ({
            text: b.innerText,
            type: b.type
          }))
        };
      });

      result.pageInfo = pageInfo;
      result.contentLength = pageInfo.bodyLength;

      console.log(`  Page loaded: ${pageInfo.title}`);
      console.log(`  URL: ${pageInfo.url}`);
      console.log(`  Inputs found: ${pageInfo.inputCount}`);
      console.log(`  Buttons found: ${pageInfo.buttonCount}`);

      // Take screenshot of login page
      await this.page.screenshot({ 
        path: `${this.screenshotsDir}/01-login-initial.png`, 
        fullPage: true 
      });

      // Try to find and fill email input
      const emailSelectors = [
        'input[type="email"]',
        'input[name="email"]',
        'input[placeholder*="邮箱"]',
        'input[placeholder*="email"]',
        'input[inputmode="email"]'
      ];
      
      let emailInput = null;
      for (const selector of emailSelectors) {
        emailInput = await this.page.$(selector);
        if (emailInput) {
          console.log(`  Found email input with: ${selector}`);
          break;
        }
      }

      // Try to find and fill password input
      const passwordSelectors = [
        'input[type="password"]',
        'input[name="password"]',
        'input[placeholder*="密码"]'
      ];
      
      let passwordInput = null;
      for (const selector of passwordSelectors) {
        passwordInput = await this.page.$(selector);
        if (passwordInput) {
          console.log(`  Found password input with: ${selector}`);
          break;
        }
      }

      if (emailInput && passwordInput) {
        // Clear and fill email
        await emailInput.click();
        await emailInput.type(CONFIG.credentials.email);
        
        // Clear and fill password
        await passwordInput.click();
        await passwordInput.type(CONFIG.credentials.password);

        console.log('  Credentials filled');

        // Take screenshot after filling
        await this.page.screenshot({ 
          path: `${this.screenshotsDir}/01-login-filled.png`, 
          fullPage: true 
        });

        // Find and click submit button
        const submitSelectors = [
          'button[type="submit"]',
          'button:has-text("登录")',
          'button:has-text("Login")',
          'button'
        ];

        let submitButton = null;
        for (const selector of submitSelectors) {
          try {
            submitButton = await this.page.$(selector);
            if (submitButton) {
              const text = await this.page.evaluate(el => el.innerText, submitButton);
              if (text.includes('登录') || text.includes('Login') || text.includes('Submit')) {
                console.log(`  Found submit button: ${text}`);
                break;
              }
            }
          } catch (e) {}
        }

        if (!submitButton && pageInfo.buttonCount > 0) {
          submitButton = await this.page.$('button');
        }

        if (submitButton) {
          console.log('  Clicking submit button...');
          
          // Click and wait for navigation
          await Promise.all([
            this.page.waitForNavigation({ waitUntil: 'networkidle0', timeout: 15000 }).catch(() => null),
            submitButton.click()
          ]);

          // Wait for auth to complete
          await this.page.waitForTimeout(3000);

          // Check if logged in
          const currentUrl = this.page.url();
          console.log(`  Current URL: ${currentUrl}`);

          this.isAuthenticated = currentUrl.includes('/console') || 
                                 currentUrl.includes('/dashboard') ||
                                 !currentUrl.includes('/login');

          result.redirectUrl = currentUrl;
          result.loginSuccess = this.isAuthenticated;
        }
      } else {
        result.errors.push('Could not find login form inputs');
      }

      result.loadTime = Date.now() - startTime;
      result.status = pageInfo.bodyLength > 100 ? 'passed' : 'failed';
      
      if (result.status === 'passed') {
        console.log(`  ✅ Login page loaded (${result.loadTime}ms)`);
      } else {
        console.log('  ❌ Login page failed to load properly');
      }

      if (this.isAuthenticated) {
        console.log('  ✅ Authentication successful');
      } else {
        console.log('  ⚠️ Authentication may have failed - will test pages as unauthenticated');
      }

    } catch (error) {
      result.status = 'error';
      result.errors.push(error.message);
      console.log(`  ❌ Error: ${error.message}`);
    }

    this.results.push(result);
    return result;
  }

  async testPage(path, name, requiresAuth, index) {
    console.log(`\n📄 Testing ${name} (${path})...`);
    const result = this.createResult(name, path);
    result.requiresAuth = requiresAuth;
    const startTime = Date.now();

    // Setup console and error tracking
    const consoleLogs = [];
    const apiCalls = [];
    const apiErrors = [];

    this.page.on('console', msg => {
      const log = { type: msg.type(), text: msg.text(), page: name };
      consoleLogs.push(log);
    });

    this.page.on('pageerror', error => {
      consoleLogs.push({ type: 'pageerror', text: error.message, page: name });
    });

    this.page.on('response', response => {
      const url = response.url();
      const status = response.status();
      apiCalls.push({ url, status, page: name });
      if (status >= 400) {
        apiErrors.push({ url, status });
      }
    });

    try {
      // Navigate to page
      await this.page.goto(`${CONFIG.baseUrl}${path}`, { 
        waitUntil: 'networkidle0',
        timeout: 30000 
      });

      // Wait for React app to potentially load
      await this.page.waitForTimeout(4000);

      // Analyze page
      const analysis = await this.page.evaluate(() => {
        const text = document.body.innerText.toLowerCase();
        const html = document.body.innerHTML;
        
        return {
          title: document.title,
          url: window.location.href,
          bodyLength: document.body.innerText.length,
          htmlLength: html.length,
          has404: text.includes('404') || text.includes('not found') || text.includes('找不到'),
          hasError: text.includes('error') || text.includes('错误'),
          hasCrash: text.includes('crashed') || text.includes('something went wrong'),
          isLoginPage: text.includes('登录') || text.includes('login') || text.includes('欢迎回来'),
          isLoading: text.includes('loading') || text.includes('加载'),
          hasReactRoot: !!document.getElementById('root'),
          hasScriptTags: document.querySelectorAll('script').length,
          firstHeading: document.querySelector('h1, h2')?.innerText?.substring(0, 100) || 'No heading found'
        };
      });

      result.loadTime = Date.now() - startTime;
      result.contentLength = analysis.bodyLength;
      result.htmlLength = analysis.htmlLength;
      result.analysis = analysis;
      result.consoleErrors = consoleLogs.filter(l => l.type === 'error' || l.type === 'pageerror');
      result.apiCalls = apiCalls;
      result.apiErrors = apiErrors;

      console.log(`  Title: ${analysis.title}`);
      console.log(`  URL: ${analysis.url}`);
      console.log(`  Content: ${analysis.bodyLength} chars`);
      console.log(`  HTML: ${analysis.htmlLength} chars`);
      console.log(`  Is login page: ${analysis.isLoginPage}`);
      console.log(`  Has React root: ${analysis.hasReactRoot}`);

      // Take screenshot
      const screenshotPath = `${this.screenshotsDir}/${String(index).padStart(2, '0')}-${name.toLowerCase().replace(/\s+/g, '-')}.png`;
      await this.page.screenshot({ path: screenshotPath, fullPage: true });
      result.screenshot = screenshotPath;

      // Determine status
      if (analysis.has404) {
        result.status = 'failed';
        result.errors.push('404 - Page not found');
        console.log('  ❌ 404 Error');
      } else if (analysis.hasCrash) {
        result.status = 'failed';
        result.errors.push('Page crashed');
        console.log('  ❌ Page crashed');
      } else if (analysis.bodyLength < 50) {
        result.status = 'failed';
        result.errors.push('Insufficient content');
        console.log('  ❌ Insufficient content');
      } else if (requiresAuth && analysis.isLoginPage) {
        result.status = 'warning';
        result.errors.push('Redirected to login (authentication required)');
        console.log('  ⚠️ Redirected to login page');
      } else if (result.consoleErrors.length > 0 || apiErrors.length > 0) {
        result.status = result.consoleErrors.length > 10 ? 'failed' : 'warning';
        if (result.consoleErrors.length > 0) {
          result.errors.push(`${result.consoleErrors.length} console errors`);
        }
        if (apiErrors.length > 0) {
          result.errors.push(`${apiErrors.length} API errors`);
        }
        console.log(`  ⚠️ ${result.errors.join(', ')}`);
      } else {
        result.status = 'passed';
        console.log('  ✅ Page loaded successfully');
      }

    } catch (error) {
      result.status = 'error';
      result.errors.push(error.message);
      console.log(`  ❌ Error: ${error.message}`);
    }

    // Remove listeners
    this.page.removeAllListeners('console');
    this.page.removeAllListeners('pageerror');
    this.page.removeAllListeners('response');

    this.results.push(result);
    return result;
  }

  createResult(name, path) {
    return {
      name,
      path,
      status: 'pending',
      loadTime: 0,
      errors: [],
      consoleErrors: [],
      apiErrors: [],
      apiCalls: [],
      contentLength: 0,
      screenshot: null
    };
  }

  generateReport() {
    const passed = this.results.filter(r => r.status === 'passed').length;
    const failed = this.results.filter(r => r.status === 'failed').length;
    const warning = this.results.filter(r => r.status === 'warning').length;
    const error = this.results.filter(r => r.status === 'error').length;

    let report = '\n' + '='.repeat(80) + '\n';
    report += '    GAAS PLATFORM - FINAL COMPREHENSIVE BROWSER TEST REPORT\n';
    report += '='.repeat(80) + '\n\n';
    
    report += `Test Date: ${new Date().toLocaleString()}\n`;
    report += `Base URL: ${CONFIG.baseUrl}\n`;
    report += `Test User: ${CONFIG.credentials.email}\n`;
    report += `Authentication Status: ${this.isAuthenticated ? '✅ Authenticated' : '❌ Not Authenticated'}\n\n`;

    report += '📊 SUMMARY\n';
    report += '-'.repeat(80) + '\n';
    report += `Total Pages Tested: ${this.results.length}\n`;
    report += `✅ PASSED:   ${passed}\n`;
    report += `⚠️  WARNING:  ${warning}\n`;
    report += `❌ FAILED:   ${failed}\n`;
    report += `🚨 ERROR:    ${error}\n\n`;

    // Authentication section
    const loginResult = this.results.find(r => r.name === 'Login Page');
    if (loginResult) {
      report += '🔐 AUTHENTICATION RESULT\n';
      report += '-'.repeat(80) + '\n';
      report += `Login Page Status: ${loginResult.status.toUpperCase()}\n`;
      report += `Login Success: ${loginResult.loginSuccess ? '✅ Yes' : '❌ No'}\n`;
      if (loginResult.redirectUrl) {
        report += `Redirect URL: ${loginResult.redirectUrl}\n`;
      }
      report += '\n';
    }

    report += '📋 DETAILED RESULTS\n';
    report += '-'.repeat(80) + '\n';
    
    for (const result of this.results) {
      const icon = result.status === 'passed' ? '✅' : 
                   result.status === 'warning' ? '⚠️' : 
                   result.status === 'failed' ? '❌' : '🚨';
      
      report += `\n${icon} ${result.name}\n`;
      report += `   Path: ${result.path}\n`;
      report += `   Status: ${result.status.toUpperCase()}\n`;
      report += `   Load Time: ${result.loadTime}ms\n`;
      report += `   Content Length: ${result.contentLength} characters\n`;
      
      if (result.analysis) {
        report += `   HTML Length: ${result.htmlLength} characters\n`;
        report += `   Page Title: ${result.analysis.title}\n`;
        report += `   Final URL: ${result.analysis.url}\n`;
        report += `   Has React Root: ${result.analysis.hasReactRoot}\n`;
        report += `   Is Login Page: ${result.analysis.isLoginPage}\n`;
      }
      
      if (result.consoleErrors.length > 0) {
        report += `   Console Errors: ${result.consoleErrors.length}\n`;
      }
      
      if (result.apiErrors.length > 0) {
        report += `   API Errors: ${result.apiErrors.length}\n`;
      }
      
      if (result.errors.length > 0) {
        report += `   Issues: ${result.errors.join('; ')}\n`;
      }
      
      if (result.screenshot) {
        report += `   Screenshot: ${result.screenshot}\n`;
      }
    }

    // API Errors
    const allApiErrors = this.results.flatMap(r => r.apiErrors || []);
    if (allApiErrors.length > 0) {
      report += '\n\n🔴 API ERRORS\n';
      report += '-'.repeat(80) + '\n';
      
      const grouped = {};
      allApiErrors.forEach(err => {
        const key = `[${err.status}] ${err.url}`;
        grouped[key] = (grouped[key] || 0) + 1;
      });
      
      Object.entries(grouped).forEach(([key, count]) => {
        report += `  ${key}${count > 1 ? ` (${count}x)` : ''}\n`;
      });
    }

    // Console Errors
    const allConsoleErrors = this.results.flatMap(r => r.consoleErrors || []);
    if (allConsoleErrors.length > 0) {
      report += '\n\n🟡 CONSOLE ERRORS\n';
      report += '-'.repeat(80) + '\n';
      
      const uniqueErrors = [...new Map(allConsoleErrors.map(e => [e.text, e])).values()];
      uniqueErrors.slice(0, 15).forEach(err => {
        report += `  [${err.page}] ${err.text.substring(0, 80)}${err.text.length > 80 ? '...' : ''}\n`;
      });
      
      if (uniqueErrors.length > 15) {
        report += `  ... and ${uniqueErrors.length - 15} more\n`;
      }
    }

    report += '\n\n📸 SCREENSHOTS\n';
    report += '-'.repeat(80) + '\n';
    this.results.forEach(r => {
      if (r.screenshot) {
        report += `  ${r.name}: ${r.screenshot}\n`;
      }
    });

    report += '\n' + '='.repeat(80) + '\n';
    report += '              END OF FINAL COMPREHENSIVE TEST REPORT\n';
    report += '='.repeat(80) + '\n';

    return report;
  }

  async cleanup() {
    if (this.browser) {
      await this.browser.close();
    }
  }
}

async function main() {
  const tester = new FinalComprehensiveTester();
  
  try {
    console.log('🚀 GAAS Platform Final Comprehensive Browser Test');
    console.log('=' .repeat(60));
    
    await tester.init();
    
    // First test login
    await tester.performLogin();
    
    // Test all pages
    let index = 2;
    for (const page of PAGES_TO_TEST.slice(1)) {
      await tester.testPage(page.path, page.name, page.requiresAuth, index++);
    }
    
    // Generate and display report
    const report = tester.generateReport();
    console.log(report);
    
    // Save report
    const reportPath = '/tmp/gaas-final-test-report.txt';
    fs.writeFileSync(reportPath, report);
    console.log(`\n📄 Report saved to: ${reportPath}`);
    
  } catch (error) {
    console.error('Test failed:', error);
    process.exit(1);
  } finally {
    await tester.cleanup();
  }
}

main();
