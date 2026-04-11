const puppeteer = require('puppeteer');

const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
  credentials: {
    email: 'huhuimike1985@gmail.com',
    password: process.env.TEST_USER_PASSWORD || 'your-test-password'
  },
  headless: true
};

const PAGES = [
  { path: '/login', name: 'Login Page' },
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
    this.allConsoleErrors = [];
    this.allApiErrors = [];
  }

  async init() {
    this.browser = await puppeteer.launch({
      headless: CONFIG.headless,
      args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage']
    });
    this.page = await this.browser.newPage();
    await this.page.setViewport({ width: 1920, height: 1080 });
  }

  setupErrorTracking() {
    this.page.on('console', msg => {
      if (msg.type() === 'error') {
        this.allConsoleErrors.push({
          page: this.currentPageName,
          text: msg.text(),
          location: msg.location()
        });
      }
    });
    
    this.page.on('pageerror', error => {
      this.allConsoleErrors.push({
        page: this.currentPageName,
        type: 'pageerror',
        text: error.message
      });
    });
    
    this.page.on('response', response => {
      if (response.status() >= 400) {
        this.allApiErrors.push({
          page: this.currentPageName,
          url: response.url(),
          status: response.status(),
          statusText: response.statusText()
        });
      }
    });
  }

  async login() {
    console.log('\n🔄 Logging in to', CONFIG.baseUrl + '/login');
    this.currentPageName = 'Login';
    this.setupErrorTracking();
    
    await this.page.goto(CONFIG.baseUrl + '/login', { waitUntil: 'networkidle0', timeout: 30000 });
    await this.page.waitForTimeout(3000);
    
    // Check for form inputs with broader selectors
    const formInfo = await this.page.evaluate(() => {
      const inputs = document.querySelectorAll('input');
      const buttons = document.querySelectorAll('button');
      return {
        inputCount: inputs.length,
        buttonCount: buttons.length,
        inputTypes: Array.from(inputs).map(i => ({ type: i.type, name: i.name, placeholder: i.placeholder })),
        buttonTexts: Array.from(buttons).map(b => b.textContent.trim()).slice(0, 10)
      };
    });
    
    console.log('  📋 Found', formInfo.inputCount, 'inputs and', formInfo.buttonCount, 'buttons');
    
    // Try to find and fill email input
    const emailSelectors = [
      'input[type="email"]',
      'input[name="email"]',
      'input[placeholder*="邮箱" i]',
      'input[placeholder*="email" i]',
      'input[id*="email" i]'
    ];
    
    const passwordSelectors = [
      'input[type="password"]',
      'input[name="password"]',
      'input[placeholder*="密码" i]',
      'input[id*="password" i]'
    ];
    
    let emailInput = null;
    for (const selector of emailSelectors) {
      emailInput = await this.page.$(selector);
      if (emailInput) {
        console.log('  📧 Found email input:', selector);
        break;
      }
    }
    
    let passwordInput = null;
    for (const selector of passwordSelectors) {
      passwordInput = await this.page.$(selector);
      if (passwordInput) {
        console.log('  🔒 Found password input:', selector);
        break;
      }
    }
    
    if (!emailInput || !passwordInput) {
      console.log('  ❌ Could not find login form inputs');
      await this.page.screenshot({ path: '/tmp/gaas-test-login-debug.png', fullPage: true });
      return false;
    }
    
    // Fill in credentials
    await emailInput.type(CONFIG.credentials.email);
    await passwordInput.type(CONFIG.credentials.password);
    
    // Find and click login button
    const loginButtonSelectors = [
      'button[type="submit"]',
      'button:has-text("登录")',
      'button:has-text("Login")',
      'button:has-text("Sign in")'
    ];
    
    let loginButton = null;
    for (const selector of loginButtonSelectors) {
      try {
        loginButton = await this.page.$(selector);
        if (loginButton) {
          console.log('  🖱️  Found login button:', selector);
          break;
        }
      } catch (e) {}
    }
    
    if (!loginButton) {
      // Try finding button by text content
      const buttons = await this.page.$$('button');
      for (const btn of buttons) {
        const text = await btn.evaluate(el => el.textContent);
        if (text && (text.includes('登录') || text.includes('Login') || text.includes('Sign'))) {
          loginButton = btn;
          console.log('  🖱️  Found login button by text');
          break;
        }
      }
    }
    
    if (loginButton) {
      await Promise.all([
        this.page.waitForNavigation({ waitUntil: 'networkidle0', timeout: 30000 }).catch(() => {}),
        loginButton.click()
      ]);
    }
    
    await this.page.waitForTimeout(3000);
    
    const url = this.page.url();
    const success = url.includes('/console') || url.includes('/dashboard') || !url.includes('/login');
    
    console.log('  ✅ Login success:', success);
    console.log('  📍 Current URL:', url);
    
    return success;
  }

  async testPage(path, name) {
    console.log('\n🔄 Testing:', name, '(' + path + ')');
    this.currentPageName = name;
    const startTime = Date.now();
    
    const result = {
      name,
      path,
      status: 'pending',
      loadTime: 0,
      contentLength: 0,
      errors: [],
      consoleErrors: [],
      apiErrors: [],
      screenshot: null,
      details: {}
    };

    try {
      await this.page.goto(CONFIG.baseUrl + path, { waitUntil: 'networkidle0', timeout: 30000 });
      await this.page.waitForTimeout(2000);
      
      const pageInfo = await this.page.evaluate(() => {
        const text = document.body.innerText || '';
        const scripts = document.querySelectorAll('script[src]');
        const stylesheets = document.querySelectorAll('link[rel="stylesheet"]');
        const images = document.querySelectorAll('img');
        
        return {
          title: document.title,
          contentLength: text.length,
          url: window.location.href,
          has404: text.toLowerCase().includes('404') || text.toLowerCase().includes('not found') || text.toLowerCase().includes('找不到'),
          hasError: text.toLowerCase().includes('error') || text.toLowerCase().includes('错误'),
          hasCrash: text.toLowerCase().includes('crashed') || text.toLowerCase().includes('something went wrong'),
          hasContent: text.length > 100,
          isLoginPage: window.location.href.includes('/login') || window.location.href.includes('/auth'),
          scriptCount: scripts.length,
          stylesheetCount: stylesheets.length,
          imageCount: images.length
        };
      });
      
      result.details = pageInfo;
      result.contentLength = pageInfo.contentLength;
      result.loadTime = Date.now() - startTime;
      
      // Get errors for this page
      result.consoleErrors = this.allConsoleErrors.filter(e => e.page === name);
      result.apiErrors = this.allApiErrors.filter(e => e.page === name);
      
      console.log('  📍 URL:', pageInfo.url);
      console.log('  📝 Title:', pageInfo.title);
      console.log('  📊 Content length:', pageInfo.contentLength, 'chars');
      console.log('  📦 Resources:', pageInfo.scriptCount, 'scripts,', pageInfo.stylesheetCount, 'styles,', pageInfo.imageCount, 'images');
      console.log('  ⏱️  Load time:', result.loadTime, 'ms');
      console.log('  🔴 Console errors:', result.consoleErrors.length);
      console.log('  🔴 API errors:', result.apiErrors.length);
      
      if (result.apiErrors.length > 0) {
        console.log('  📋 API errors:');
        result.apiErrors.slice(0, 5).forEach(e => console.log('    -', e.status, e.url.substring(0, 80)));
      }
      
      // Determine status
      if (pageInfo.has404) {
        result.status = 'FAIL';
        result.errors.push('404 - Page not found');
      } else if (pageInfo.hasCrash) {
        result.status = 'FAIL';
        result.errors.push('Page crashed');
      } else if (!pageInfo.hasContent) {
        result.status = 'FAIL';
        result.errors.push('Page has no content');
      } else if (pageInfo.isLoginPage && path !== '/login') {
        result.status = 'WARNING';
        result.errors.push('Redirected to login page (authentication required)');
      } else if (result.consoleErrors.length > 5 || result.apiErrors.some(e => e.status >= 500)) {
        result.status = 'FAIL';
        if (result.consoleErrors.length > 5) result.errors.push(result.consoleErrors.length + ' console errors');
        if (result.apiErrors.some(e => e.status >= 500)) result.errors.push('Server errors (5xx)');
      } else if (result.consoleErrors.length > 0 || result.apiErrors.length > 0) {
        result.status = 'WARNING';
        if (result.consoleErrors.length > 0) result.errors.push(result.consoleErrors.length + ' console errors');
        if (result.apiErrors.length > 0) result.errors.push(result.apiErrors.length + ' API errors');
      } else {
        result.status = 'PASS';
      }
      
      const screenshotPath = '/tmp/gaas-test-' + name.replace(/\s+/g, '-').toLowerCase() + '-v2.png';
      await this.page.screenshot({ path: screenshotPath, fullPage: true });
      result.screenshot = screenshotPath;
      console.log('  📸 Screenshot:', screenshotPath);
      
    } catch (error) {
      result.status = 'FAIL';
      result.errors.push(error.message);
      console.log('  ❌ Error:', error.message);
    }
    
    console.log('  🏁 Status:', result.status);
    this.results.push(result);
    return result;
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
    
    // Test login page first (without logging in)
    await runner.testPage('/login', 'Login Page');
    
    // Then login and test authenticated pages
    const loginSuccess = await runner.login();
    
    if (loginSuccess) {
      // Test authenticated pages
      for (const page of PAGES.slice(1)) {
        await runner.testPage(page.path, page.name);
      }
    } else {
      console.log('\n⚠️  Login failed, testing remaining pages as unauthenticated');
      for (const page of PAGES.slice(1)) {
        await runner.testPage(page.path, page.name);
      }
    }
    
    // Generate report
    console.log('\n' + '='.repeat(80));
    console.log('GAAS PLATFORM CONSOLE TEST REPORT');
    console.log('='.repeat(80));
    console.log('Test URL:', CONFIG.baseUrl);
    console.log('Test User:', CONFIG.credentials.email);
    console.log('Test Time:', new Date().toISOString());
    console.log('Login Status:', loginSuccess ? '✅ SUCCESS' : '❌ FAILED');
    console.log('');
    
    const passed = runner.results.filter(r => r.status === 'PASS').length;
    const failed = runner.results.filter(r => r.status === 'FAIL').length;
    const warnings = runner.results.filter(r => r.status === 'WARNING').length;
    
    console.log('SUMMARY:');
    console.log('  ✅ PASS:', passed);
    console.log('  ⚠️  WARNING:', warnings);
    console.log('  ❌ FAIL:', failed);
    console.log('  📊 Total:', runner.results.length);
    console.log('');
    
    console.log('DETAILED RESULTS:');
    console.log('-'.repeat(80));
    runner.results.forEach(r => {
      const icon = r.status === 'PASS' ? '✅' : r.status === 'WARNING' ? '⚠️' : '❌';
      console.log(icon, r.name);
      console.log('   Path:', r.path);
      console.log('   Status:', r.status);
      console.log('   Load Time:', r.loadTime, 'ms');
      console.log('   Content Length:', r.contentLength, 'chars');
      console.log('   Console Errors:', r.consoleErrors.length);
      console.log('   API Errors:', r.apiErrors.length);
      if (r.errors.length > 0) {
        console.log('   Issues:', r.errors.join(', '));
      }
      if (r.apiErrors.length > 0) {
        console.log('   Failed APIs:');
        r.apiErrors.forEach(e => console.log('     -', e.status, e.url.substring(0, 70)));
      }
      console.log('   Screenshot:', r.screenshot);
      console.log('');
    });
    
    // API Errors Summary
    if (runner.allApiErrors.length > 0) {
      console.log('\nAPI ERRORS SUMMARY:');
      console.log('-'.repeat(80));
      const uniqueErrors = [...new Map(runner.allApiErrors.map(e => [e.url + '|' + e.status, e])).values()];
      uniqueErrors.forEach(e => {
        console.log('  [' + e.page + '] ' + e.status + ' ' + e.url);
      });
    }
    
    // Console Errors Summary
    if (runner.allConsoleErrors.length > 0) {
      console.log('\nCONSOLE ERRORS SUMMARY:');
      console.log('-'.repeat(80));
      const uniqueErrors = [...new Set(runner.allConsoleErrors.map(e => e.text))];
      uniqueErrors.slice(0, 20).forEach(e => {
        console.log('  •', e.substring(0, 100));
      });
    }
    
    console.log('\n' + '='.repeat(80));
    console.log('SCREENSHOTS:');
    runner.results.forEach(r => {
      console.log('  ', r.name + ':', r.screenshot);
    });
    console.log('='.repeat(80));
    
  } catch (error) {
    console.error('Test failed:', error);
  } finally {
    await runner.cleanup();
  }
}

main();
