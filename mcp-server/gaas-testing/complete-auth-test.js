#!/usr/bin/env node
/**
 * GAAS Platform Complete Authenticated Console Test
 * Works with the correct /auth/login URL
 */

const puppeteer = require('puppeteer');

const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
  loginUrl: 'https://www.aizcspace.com/auth/login',
  credentials: {
    email: 'huhuimike1985@gmail.com',
    password: process.env.TEST_USER_PASSWORD || 'your-test-password'
  }
};

const PAGES = [
  { path: '/console/dashboard', name: 'Dashboard' },
  { path: '/console/workflows', name: 'Workflows' },
  { path: '/console/knowledge', name: 'Knowledge Base' },
  { path: '/console/ai-model-market', name: 'AI Model Market' },
  { path: '/console/projects', name: 'Projects' },
  { path: '/console/billing', name: 'Billing' },
  { path: '/console/wallet', name: 'Wallet' },
  { path: '/console/personal-settings', name: 'Personal Settings' }
];

class TestRunner {
  constructor() {
    this.browser = null;
    this.page = null;
    this.results = [];
    this.consoleLogs = [];
    this.apiCalls = [];
    this.currentPage = '';
  }

  async init() {
    this.browser = await puppeteer.launch({
      headless: true,
      executablePath: '/usr/bin/google-chrome',
      args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage', '--disable-gpu']
    });
    this.page = await this.browser.newPage();
    await this.page.setViewport({ width: 1920, height: 1080 });

    // Capture console logs
    this.page.on('console', msg => {
      this.consoleLogs.push({
        type: msg.type(),
        text: msg.text(),
        timestamp: new Date().toISOString(),
        page: this.currentPage
      });
    });

    // Capture page errors
    this.page.on('pageerror', error => {
      this.consoleLogs.push({
        type: 'pageerror',
        text: error.message,
        timestamp: new Date().toISOString(),
        page: this.currentPage
      });
    });

    // Capture API calls
    this.page.on('response', response => {
      this.apiCalls.push({
        url: response.url(),
        status: response.status(),
        timestamp: new Date().toISOString(),
        page: this.currentPage
      });
    });
  }

  async login() {
    console.log('\n🔐 Logging in...');
    this.currentPage = 'Login';

    try {
      // Navigate to login page
      await this.page.goto(CONFIG.loginUrl, {
        waitUntil: 'networkidle0',
        timeout: 60000
      });

      // Wait for React to render
      await this.page.waitForTimeout(5000);

      // Take initial screenshot
      await this.page.screenshot({ path: '/tmp/gaas-test-login-initial.png', fullPage: true });

      // Fill email
      const emailInput = await this.page.$('#email');
      if (emailInput) {
        await emailInput.type(CONFIG.credentials.email, { delay: 50 });
        console.log('  ✓ Email entered');
      } else {
        console.log('  ✗ Email input not found');
        return false;
      }

      // Fill password
      const passwordInput = await this.page.$('#password');
      if (passwordInput) {
        await passwordInput.type(CONFIG.credentials.password, { delay: 50 });
        console.log('  ✓ Password entered');
      } else {
        console.log('  ✗ Password input not found');
        return false;
      }

      // Click login button - find by text "登录"
      const buttons = await this.page.$$('button');
      let loginBtn = null;
      for (const btn of buttons) {
        const text = await btn.evaluate(el => el.innerText);
        if (text === '登录') {
          loginBtn = btn;
          break;
        }
      }

      if (loginBtn) {
        await Promise.all([
          this.page.waitForNavigation({ waitUntil: 'networkidle0', timeout: 30000 }).catch(() => null),
          loginBtn.click()
        ]);
        console.log('  ✓ Login button clicked');
      } else {
        console.log('  ✗ Login button not found');
        return false;
      }

      // Wait for response
      await this.page.waitForTimeout(5000);

      // Check current URL
      const currentUrl = this.page.url();
      console.log(`  ✓ Current URL: ${currentUrl}`);

      // Take screenshot after login
      await this.page.screenshot({ path: '/tmp/gaas-test-login-after.png', fullPage: true });

      // Check if we're still on login page
      const isLoggedIn = !currentUrl.includes('/auth/login');
      console.log(`  ✓ Login status: ${isLoggedIn ? 'SUCCESS' : 'PENDING/FAILED'}`);

      // Check storage for auth tokens
      const storage = await this.page.evaluate(() => {
        return {
          localStorage: Object.entries(localStorage).map(([k, v]) => ({ 
            key: k, 
            value: v.substring(0, 100),
            hasToken: v.includes('token') || v.includes('Token')
          })),
          sessionStorage: Object.entries(sessionStorage).map(([k, v]) => ({ 
            key: k, 
            value: v.substring(0, 100) 
          }))
        };
      });

      console.log('  📦 Storage contents:');
      storage.localStorage.forEach(item => {
        const tokenIndicator = item.hasToken ? ' [HAS TOKEN]' : '';
        console.log(`    localStorage.${item.key}: ${item.value.substring(0, 50)}...${tokenIndicator}`);
      });

      return isLoggedIn;

    } catch (e) {
      console.log(`  ✗ Login error: ${e.message}`);
      console.log(e.stack);
      return false;
    }
  }

  async testPage(path, name) {
    console.log(`\n📄 Testing: ${name} (${path})`);
    this.currentPage = name;
    const startTime = Date.now();

    const result = {
      name,
      path,
      status: 'PENDING',
      loadTime: 0,
      contentLength: 0,
      consoleErrors: [],
      apiErrors: [],
      apiSuccess: [],
      screenshot: null,
      issues: [],
      pageTitle: '',
      isAuthenticated: false,
      finalUrl: '',
      storage: null,
      hasToken: false
    };

    const prevConsoleCount = this.consoleLogs.length;
    const prevApiCount = this.apiCalls.length;

    try {
      await this.page.goto(`${CONFIG.baseUrl}${path}`, {
        waitUntil: 'networkidle0',
        timeout: 30000
      });

      await this.page.waitForTimeout(3000);

      const pageInfo = await this.page.evaluate(() => {
        const text = document.body?.innerText || '';
        return {
          title: document.title,
          contentLength: text.length,
          has404: text.toLowerCase().includes('404') || text.toLowerCase().includes('not found') || text.includes('找不到'),
          hasError: text.toLowerCase().includes('error') || text.toLowerCase().includes('错误'),
          hasCrash: text.toLowerCase().includes('crashed') || text.includes('something went wrong') || text.includes('app组件渲染失败'),
          hasContent: text.length > 500,
          isLoginPage: text.includes('登录') && text.includes('欢迎回来'),
          firstH1: document.querySelector('h1')?.textContent?.trim() || '',
          first500Chars: text.substring(0, 500)
        };
      });

      result.pageTitle = pageInfo.title;
      result.contentLength = pageInfo.contentLength;
      result.isAuthenticated = !pageInfo.isLoginPage;
      result.finalUrl = this.page.url();

      // Check storage for tokens
      const storageCheck = await this.page.evaluate(() => {
        const authData = localStorage.getItem('auth-storage');
        return {
          hasAuthStorage: !!authData,
          hasToken: authData ? authData.includes('token') || authData.includes('Token') : false,
          authDataPreview: authData ? authData.substring(0, 200) : null
        };
      });

      result.storage = storageCheck;
      result.hasToken = storageCheck.hasToken;

      const newConsoleLogs = this.consoleLogs.slice(prevConsoleCount);
      const newApiCalls = this.apiCalls.slice(prevApiCount);

      result.consoleErrors = newConsoleLogs.filter(log =>
        log.type === 'error' || log.type === 'pageerror'
      );
      result.apiErrors = newApiCalls.filter(call => call.status >= 400);
      result.apiSuccess = newApiCalls.filter(call => call.status >= 200 && call.status < 300);

      if (pageInfo.has404) {
        result.status = 'FAIL';
        result.issues.push('404 Page not found');
      } else if (pageInfo.hasCrash) {
        result.status = 'FAIL';
        result.issues.push('Page crashed or App组件渲染失败');
      } else if (!pageInfo.hasContent) {
        result.status = 'FAIL';
        result.issues.push('Insufficient content (< 500 chars)');
      } else if (pageInfo.isLoginPage) {
        result.status = 'WARNING';
        result.issues.push('Redirected to login (authentication required)');
      } else if (result.apiErrors.length > 0 || result.consoleErrors.length > 5) {
        result.status = 'WARNING';
        if (result.apiErrors.length > 0) result.issues.push(`${result.apiErrors.length} API errors`);
        if (result.consoleErrors.length > 0) result.issues.push(`${result.consoleErrors.length} console errors`);
      } else {
        result.status = 'PASS';
      }

      result.loadTime = Date.now() - startTime;

      const safeName = name.replace(/[^a-zA-Z0-9]/g, '-').toLowerCase();
      result.screenshot = `/tmp/gaas-test-${safeName}.png`;
      await this.page.screenshot({ path: result.screenshot, fullPage: true });

      console.log(`  ✓ Status: ${result.status}`);
      console.log(`  ✓ Load time: ${result.loadTime}ms`);
      console.log(`  ✓ Final URL: ${result.finalUrl}`);
      console.log(`  ✓ Page title: ${pageInfo.title}`);
      console.log(`  ✓ Content length: ${result.contentLength} chars`);
      console.log(`  ✓ Authenticated: ${result.isAuthenticated}`);
      console.log(`  ✓ Has Token: ${result.hasToken}`);
      console.log(`  ✓ Console errors: ${result.consoleErrors.length}`);
      console.log(`  ✓ API errors: ${result.apiErrors.length}`);
      console.log(`  ✓ API success: ${result.apiSuccess.length}`);
      console.log(`  ✓ First 100 chars: ${pageInfo.first500Chars.substring(0, 100)}...`);

      if (result.issues.length > 0) {
        console.log(`  ⚠ Issues: ${result.issues.join(', ')}`);
      }

    } catch (error) {
      result.status = 'ERROR';
      result.issues.push(error.message);
      console.log(`  ✗ Error: ${error.message}`);
    }

    this.results.push(result);
    return result;
  }

  generateReport() {
    console.log('\n' + '='.repeat(100));
    console.log('                         GAAS PLATFORM CONSOLE TEST REPORT');
    console.log('='.repeat(100));
    console.log(`Test Date:    ${new Date().toLocaleString()}`);
    console.log(`Base URL:     ${CONFIG.baseUrl}`);
    console.log(`Test User:    ${CONFIG.credentials.email}`);
    console.log('='.repeat(100));

    const passed = this.results.filter(r => r.status === 'PASS').length;
    const warning = this.results.filter(r => r.status === 'WARNING').length;
    const failed = this.results.filter(r => r.status === 'FAIL').length;
    const errors = this.results.filter(r => r.status === 'ERROR').length;
    const authenticated = this.results.filter(r => r.isAuthenticated).length;
    const hasTokens = this.results.filter(r => r.hasToken).length;

    console.log('\n📊 SUMMARY');
    console.log('-'.repeat(100));
    console.log(`Total Pages Tested: ${this.results.length}`);
    console.log(`✅ PASS:     ${passed}`);
    console.log(`⚠️  WARNING:  ${warning}`);
    console.log(`❌ FAIL:     ${failed}`);
    console.log(`🚨 ERROR:    ${errors}`);
    console.log(`🔐 Authenticated: ${authenticated}/${this.results.length}`);
    console.log(`🔑 Has Token: ${hasTokens}/${this.results.length}`);

    console.log('\n📋 DETAILED RESULTS');
    console.log('-'.repeat(100));

    this.results.forEach((r, i) => {
      const icon = r.status === 'PASS' ? '✅' : r.status === 'WARNING' ? '⚠️' : r.status === 'FAIL' ? '❌' : '🚨';
      const authIcon = r.isAuthenticated ? '🔐' : '🔓';
      const tokenIcon = r.hasToken ? '🔑' : '';
      console.log(`\n${i + 1}. ${icon} ${authIcon} ${tokenIcon} ${r.name}`);
      console.log(`   ├─ Path:          ${r.path}`);
      console.log(`   ├─ Final URL:     ${r.finalUrl}`);
      console.log(`   ├─ Status:        ${r.status}`);
      console.log(`   ├─ Load Time:     ${r.loadTime}ms`);
      console.log(`   ├─ Page Title:    ${r.pageTitle}`);
      console.log(`   ├─ Content:       ${r.contentLength} chars`);
      console.log(`   ├─ Authenticated: ${r.isAuthenticated}`);
      console.log(`   ├─ Has Token:     ${r.hasToken}`);
      console.log(`   ├─ Console Errors: ${r.consoleErrors.length}`);
      console.log(`   ├─ API Errors:    ${r.apiErrors.length}`);
      console.log(`   ├─ API Success:   ${r.apiSuccess.length}`);
      console.log(`   └─ Screenshot:    ${r.screenshot}`);

      if (r.issues.length > 0) {
        console.log(`      ⚠ Issues: ${r.issues.join(', ')}`);
      }

      if (r.apiErrors.length > 0) {
        console.log(`      🔴 Failed API Calls:`);
        r.apiErrors.slice(0, 5).forEach(e => {
          const shortUrl = e.url.length > 60 ? e.url.substring(0, 60) + '...' : e.url;
          console.log(`         • HTTP ${e.status}: ${shortUrl}`);
        });
      }

      if (r.storage?.authDataPreview) {
        console.log(`      📦 Auth Data: ${r.storage.authDataPreview.substring(0, 100)}...`);
      }
    });

    const allApiErrors = this.results.flatMap(r => r.apiErrors);
    if (allApiErrors.length > 0) {
      console.log('\n🔴 API ERROR SUMMARY');
      console.log('-'.repeat(100));
      const uniqueErrors = [...new Map(allApiErrors.map(e => [e.url, e])).values()];
      uniqueErrors.forEach(e => {
        console.log(`  HTTP ${e.status}: ${e.url.substring(0, 80)}`);
      });
    }

    const allConsoleErrors = this.results.flatMap(r => r.consoleErrors);
    if (allConsoleErrors.length > 0) {
      console.log('\n🟡 CONSOLE ERROR SUMMARY');
      console.log('-'.repeat(100));
      const uniqueErrors = [...new Set(allConsoleErrors.map(e => e.text))];
      uniqueErrors.slice(0, 15).forEach(err => {
        const shortErr = err.length > 120 ? err.substring(0, 120) + '...' : err;
        console.log(`  • ${shortErr}`);
      });
    }

    console.log('\n📸 SCREENSHOT FILES');
    console.log('-'.repeat(100));
    console.log('  Login Initial: /tmp/gaas-test-login-initial.png');
    console.log('  Login After:   /tmp/gaas-test-login-after.png');
    this.results.forEach(r => {
      if (r.screenshot) {
        console.log(`  ${r.name}: ${r.screenshot}`);
      }
    });

    console.log('\n' + '='.repeat(100));
    console.log('                                   END OF REPORT');
    console.log('='.repeat(100));
  }

  async cleanup() {
    if (this.browser) {
      await this.browser.close();
    }
  }
}

async function main() {
  const runner = new TestRunner();

  try {
    await runner.init();
    const loggedIn = await runner.login();

    if (loggedIn) {
      console.log('\n✅ Login successful, proceeding with authenticated page tests...');
    } else {
      console.log('\n⚠ Login may have failed or requires verification, continuing tests anyway...');
    }

    for (const page of PAGES) {
      await runner.testPage(page.path, page.name);
    }

    runner.generateReport();

  } catch (error) {
    console.error('Test failed:', error);
  } finally {
    await runner.cleanup();
  }
}

main();
