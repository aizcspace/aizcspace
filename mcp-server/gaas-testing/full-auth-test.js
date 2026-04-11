#!/usr/bin/env node
/**
 * GAAS Platform Full Authenticated Console Test
 * Performs login and tests authenticated console pages with proper SPA handling
 */

const puppeteer = require('puppeteer');

const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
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

  async waitForSPAContent(timeout = 15000) {
    const startTime = Date.now();
    while (Date.now() - startTime < timeout) {
      const content = await this.page.evaluate(() => {
        const body = document.body;
        const text = body ? body.innerText : '';
        const inputs = document.querySelectorAll('input');
        const buttons = document.querySelectorAll('button');
        return {
          textLength: text.length,
          hasInputs: inputs.length > 0,
          hasButtons: buttons.length > 0,
          inputCount: inputs.length,
          buttonCount: buttons.length
        };
      });
      
      if (content.textLength > 100 || content.hasInputs || content.hasButtons) {
        return content;
      }
      
      await this.page.waitForTimeout(500);
    }
    return null;
  }

  async login() {
    console.log('\n🔐 Logging in...');
    this.currentPage = 'Login';

    try {
      // Navigate to login page
      await this.page.goto(`${CONFIG.baseUrl}/login`, {
        waitUntil: 'networkidle0',
        timeout: 60000
      });

      // Wait for SPA to render
      console.log('  ⏳ Waiting for SPA to render...');
      const spaContent = await this.waitForSPAContent(20000);
      
      if (!spaContent) {
        console.log('  ⚠ SPA content not loaded after timeout');
        // Take screenshot anyway
        await this.page.screenshot({ path: '/tmp/gaas-test-login-page.png', fullPage: true });
        return false;
      }

      console.log(`  ✓ SPA loaded: ${spaContent.textLength} chars, ${spaContent.inputCount} inputs, ${spaContent.buttonCount} buttons`);
      await this.page.screenshot({ path: '/tmp/gaas-test-login-page.png', fullPage: true });

      // Get page info for debugging
      const pageInfo = await this.page.evaluate(() => {
        const inputs = Array.from(document.querySelectorAll('input')).map(i => ({
          type: i.type,
          name: i.name,
          id: i.id,
          placeholder: i.placeholder,
          className: i.className
        }));
        const buttons = Array.from(document.querySelectorAll('button')).map(b => ({
          text: b.innerText,
          type: b.type,
          className: b.className
        }));
        return { inputs, buttons, text: document.body.innerText.substring(0, 500) };
      });

      console.log('  📋 Found inputs:', JSON.stringify(pageInfo.inputs, null, 2));
      console.log('  📋 Found buttons:', JSON.stringify(pageInfo.buttons, null, 2));

      // Find and fill email input
      const emailSelectors = [
        'input[type="email"]',
        'input[name="email"]',
        'input[id="email"]',
        'input[placeholder*="mail" i]',
        'input[placeholder*="邮箱" i]',
        'input[placeholder*="email" i]'
      ];
      
      let emailInput = null;
      for (const selector of emailSelectors) {
        emailInput = await this.page.$(selector);
        if (emailInput) {
          console.log(`  ✓ Found email input with selector: ${selector}`);
          break;
        }
      }

      if (!emailInput) {
        // Try generic text inputs
        const inputs = await this.page.$$('input');
        for (let i = 0; i < inputs.length; i++) {
          const type = await inputs[i].evaluate(el => el.type);
          if (type === 'email' || type === 'text') {
            emailInput = inputs[i];
            console.log(`  ✓ Found email input (alternative method, index ${i})`);
            break;
          }
        }
      }

      if (emailInput) {
        await emailInput.type(CONFIG.credentials.email, { delay: 50 });
        console.log('  ✓ Email entered');
      } else {
        console.log('  ✗ Email input not found');
        return false;
      }

      // Find and fill password input
      const passwordSelectors = [
        'input[type="password"]',
        'input[name="password"]',
        'input[id="password"]',
        'input[placeholder*="密码" i]',
        'input[placeholder*="password" i]'
      ];
      
      let passwordInput = null;
      for (const selector of passwordSelectors) {
        passwordInput = await this.page.$(selector);
        if (passwordInput) {
          console.log(`  ✓ Found password input with selector: ${selector}`);
          break;
        }
      }

      if (!passwordInput) {
        const inputs = await this.page.$$('input');
        for (let i = 0; i < inputs.length; i++) {
          const type = await inputs[i].evaluate(el => el.type);
          if (type === 'password') {
            passwordInput = inputs[i];
            console.log(`  ✓ Found password input (alternative method, index ${i})`);
            break;
          }
        }
      }

      if (passwordInput) {
        await passwordInput.type(CONFIG.credentials.password, { delay: 50 });
        console.log('  ✓ Password entered');
      } else {
        console.log('  ✗ Password input not found');
        return false;
      }

      // Find and click login button
      const buttonSelectors = [
        'button[type="submit"]',
        'button:has-text("登录")',
        'button:has-text("Login")',
        'button:has-text("Sign in")',
        'button:has-text("Sign In")'
      ];
      
      let loginBtn = null;
      for (const selector of buttonSelectors) {
        try {
          loginBtn = await this.page.$(selector);
          if (loginBtn) {
            console.log(`  ✓ Found login button with selector: ${selector}`);
            break;
          }
        } catch (e) {
          // Invalid selector, continue
        }
      }

      if (!loginBtn) {
        // Try by text content
        const buttons = await this.page.$$('button');
        for (let i = 0; i < buttons.length; i++) {
          const text = await buttons[i].evaluate(el => el.innerText.toLowerCase());
          if (text.includes('login') || text.includes('sign in') || text.includes('登录')) {
            loginBtn = buttons[i];
            console.log(`  ✓ Found login button by text (index ${i}): ${text}`);
            break;
          }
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

      // Wait for redirect
      await this.page.waitForTimeout(3000);

      // Check if login was successful
      const currentUrl = this.page.url();
      const isLoggedIn = !currentUrl.includes('/login');
      console.log(`  ✓ Current URL: ${currentUrl}`);
      console.log(`  ✓ Login status: ${isLoggedIn ? 'SUCCESS' : 'FAILED'}`);

      // Check for tokens in storage
      const storage = await this.page.evaluate(() => {
        return {
          localStorage: Object.keys(localStorage).reduce((acc, key) => {
            if (key.toLowerCase().includes('token') || key.toLowerCase().includes('auth') || key.toLowerCase().includes('jwt')) {
              acc[key] = localStorage.getItem(key) ? '[PRESENT]' : '[EMPTY]';
            }
            return acc;
          }, {}),
          sessionStorage: Object.keys(sessionStorage).reduce((acc, key) => {
            if (key.toLowerCase().includes('token') || key.toLowerCase().includes('auth') || key.toLowerCase().includes('jwt')) {
              acc[key] = sessionStorage.getItem(key) ? '[PRESENT]' : '[EMPTY]';
            }
            return acc;
          }, {})
        };
      });

      console.log('  📦 Storage check:');
      console.log('    localStorage:', JSON.stringify(storage.localStorage, null, 2));
      console.log('    sessionStorage:', JSON.stringify(storage.sessionStorage, null, 2));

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
      storage: null
    };

    const prevConsoleCount = this.consoleLogs.length;
    const prevApiCount = this.apiCalls.length;

    try {
      const response = await this.page.goto(`${CONFIG.baseUrl}${path}`, {
        waitUntil: 'networkidle0',
        timeout: 30000
      });

      // Wait for SPA to render
      await this.waitForSPAContent(15000);
      await this.page.waitForTimeout(2000);

      const pageInfo = await this.page.evaluate(() => {
        const text = document.body?.innerText || '';
        return {
          title: document.title,
          contentLength: text.length,
          has404: text.toLowerCase().includes('404') || text.toLowerCase().includes('not found') || text.includes('找不到'),
          hasError: text.toLowerCase().includes('error') || text.toLowerCase().includes('错误'),
          hasCrash: text.toLowerCase().includes('crashed') || text.includes('something went wrong') || text.includes('app组件渲染失败'),
          hasContent: text.length > 500,
          isLoginPage: text.includes('登录') || text.includes('Login') || text.includes('欢迎回来') || text.includes('Welcome back'),
          firstH1: document.querySelector('h1')?.textContent?.trim() || '',
          first200Chars: text.substring(0, 200)
        };
      });

      result.pageTitle = pageInfo.title;
      result.contentLength = pageInfo.contentLength;
      result.isAuthenticated = !pageInfo.isLoginPage;
      result.finalUrl = this.page.url();

      // Check storage
      result.storage = await this.page.evaluate(() => {
        return {
          localStorage: Object.keys(localStorage).reduce((acc, key) => {
            if (key.toLowerCase().includes('token') || key.toLowerCase().includes('auth') || key.toLowerCase().includes('jwt')) {
              acc[key] = localStorage.getItem(key) ? '[PRESENT]' : '[EMPTY]';
            }
            return acc;
          }, {}),
          sessionStorage: Object.keys(sessionStorage).reduce((acc, key) => {
            if (key.toLowerCase().includes('token') || key.toLowerCase().includes('auth') || key.toLowerCase().includes('jwt')) {
              acc[key] = sessionStorage.getItem(key) ? '[PRESENT]' : '[EMPTY]';
            }
            return acc;
          }, {})
        };
      });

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
      console.log(`  ✓ Console errors: ${result.consoleErrors.length}`);
      console.log(`  ✓ API errors: ${result.apiErrors.length}`);
      console.log(`  ✓ API success: ${result.apiSuccess.length}`);
      console.log(`  ✓ Screenshot: ${result.screenshot}`);
      console.log(`  ✓ First 200 chars: ${pageInfo.first200Chars.substring(0, 100)}...`);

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

    console.log('\n📊 SUMMARY');
    console.log('-'.repeat(100));
    console.log(`Total Pages Tested: ${this.results.length}`);
    console.log(`✅ PASS:     ${passed}`);
    console.log(`⚠️  WARNING:  ${warning}`);
    console.log(`❌ FAIL:     ${failed}`);
    console.log(`🚨 ERROR:    ${errors}`);
    console.log(`🔐 Authenticated: ${authenticated}/${this.results.length}`);

    console.log('\n📋 DETAILED RESULTS');
    console.log('-'.repeat(100));

    this.results.forEach((r, i) => {
      const icon = r.status === 'PASS' ? '✅' : r.status === 'WARNING' ? '⚠️' : r.status === 'FAIL' ? '❌' : '🚨';
      const authIcon = r.isAuthenticated ? '🔐' : '🔓';
      console.log(`\n${i + 1}. ${icon} ${authIcon} ${r.name}`);
      console.log(`   ├─ Path:          ${r.path}`);
      console.log(`   ├─ Final URL:     ${r.finalUrl}`);
      console.log(`   ├─ Status:        ${r.status}`);
      console.log(`   ├─ Load Time:     ${r.loadTime}ms`);
      console.log(`   ├─ Page Title:    ${r.pageTitle}`);
      console.log(`   ├─ Content:       ${r.contentLength} chars`);
      console.log(`   ├─ Authenticated: ${r.isAuthenticated}`);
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

      if (r.storage && Object.keys(r.storage.localStorage).length > 0) {
        console.log(`      📦 Storage: ${JSON.stringify(r.storage.localStorage)}`);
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
    this.results.forEach(r => {
      if (r.screenshot) {
        console.log(`  • ${r.name}: ${r.screenshot}`);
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
      console.log('\n⚠ Login may have failed or requires manual verification, continuing tests anyway...');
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
