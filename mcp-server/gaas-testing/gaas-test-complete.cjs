const puppeteer = require('puppeteer');

const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
  credentials: {
    email: 'huhuimike1985@gmail.com',
    password: process.env.TEST_USER_PASSWORD || 'your-test-password'
  },
  headless: 'new'
};

const PAGES = [
  { path: '/auth/login', name: 'Auth Login Page' },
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
    this.isAuthenticated = false;
  }

  async init() {
    this.browser = await puppeteer.launch({
      headless: CONFIG.headless,
      args: [
        '--no-sandbox',
        '--disable-setuid-sandbox',
        '--disable-dev-shm-usage',
        '--disable-accelerated-2d-canvas',
        '--disable-gpu',
        '--window-size=1920,1080'
      ]
    });
    this.page = await this.browser.newPage();
    await this.page.setViewport({ width: 1920, height: 1080 });
    await this.page.setUserAgent('Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36');
  }

  setupErrorTracking() {
    this.page.on('console', msg => {
      const type = msg.type();
      const text = msg.text();
      if (type === 'error' || text.toLowerCase().includes('error')) {
        this.allConsoleErrors.push({
          page: this.currentPageName,
          type: type,
          text: text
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
      const status = response.status();
      if (status >= 400) {
        this.allApiErrors.push({
          page: this.currentPageName,
          url: response.url(),
          status: status,
          statusText: response.statusText()
        });
      }
    });
  }

  async waitForReactApp() {
    try {
      await this.page.waitForFunction(() => {
        return document.querySelectorAll('input, button, div').length > 5;
      }, { timeout: 15000 });
      return true;
    } catch (e) {
      return false;
    }
  }

  async performLogin() {
    console.log('\n🔐 Attempting login...');
    
    // Wait for form to be ready
    await this.page.waitForTimeout(2000);
    
    // Find and fill email input
    const emailInput = await this.page.$('input[type="email"], input[name="email"], input[placeholder*="邮箱"], input[placeholder*="email"]');
    if (emailInput) {
      await emailInput.click();
      await emailInput.type(CONFIG.credentials.email);
      console.log('  ✉️  Email entered');
    }
    
    // Find and fill password input
    const passwordInput = await this.page.$('input[type="password"], input[name="password"], input[placeholder*="密码"]');
    if (passwordInput) {
      await passwordInput.click();
      await passwordInput.type(CONFIG.credentials.password);
      console.log('  🔑 Password entered');
    }
    
    // Find and click login button
    const loginButton = await this.page.$('button[type="submit"]');
    if (loginButton) {
      await Promise.all([
        this.page.waitForNavigation({ waitUntil: 'networkidle0', timeout: 30000 }).catch(() => {}),
        loginButton.click()
      ]);
      console.log('  🖱️  Login button clicked');
    }
    
    await this.page.waitForTimeout(3000);
    
    const url = this.page.url();
    this.isAuthenticated = !url.includes('/login') && !url.includes('/auth');
    
    console.log('  📍 Current URL:', url);
    console.log('  ✅ Authenticated:', this.isAuthenticated);
    
    return this.isAuthenticated;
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
      await this.page.goto(CONFIG.baseUrl + path, { 
        waitUntil: ['networkidle0', 'domcontentloaded'], 
        timeout: 30000 
      });
      
      const reactLoaded = await this.waitForReactApp();
      await this.page.waitForTimeout(2000);
      
      const pageInfo = await this.page.evaluate(() => {
        const text = document.body?.innerText || '';
        const inputs = document.querySelectorAll('input');
        const buttons = document.querySelectorAll('button');
        const links = document.querySelectorAll('a');
        const headings = document.querySelectorAll('h1, h2, h3');
        
        return {
          title: document.title,
          contentLength: text.length,
          url: window.location.href,
          inputCount: inputs.length,
          buttonCount: buttons.length,
          linkCount: links.length,
          headingCount: headings.length,
          firstHeading: headings[0]?.textContent?.trim() || '',
          has404: text.toLowerCase().includes('404') || text.toLowerCase().includes('not found'),
          hasError: text.toLowerCase().includes('error') || text.toLowerCase().includes('错误'),
          hasCrash: text.toLowerCase().includes('crashed') || text.toLowerCase().includes('something went wrong'),
          hasContent: text.length > 50,
          isLoginPage: window.location.href.includes('/login') || window.location.href.includes('/auth'),
          pageText: text.substring(0, 200)
        };
      });
      
      result.details = pageInfo;
      result.contentLength = pageInfo.contentLength;
      result.loadTime = Date.now() - startTime;
      result.consoleErrors = this.allConsoleErrors.filter(e => e.page === name);
      result.apiErrors = this.allApiErrors.filter(e => e.page === name);
      
      console.log('  📍 URL:', pageInfo.url);
      console.log('  📝 Title:', pageInfo.title);
      console.log('  📊 Content:', pageInfo.contentLength, 'chars |', pageInfo.inputCount, 'inputs |', pageInfo.buttonCount, 'buttons');
      console.log('  🏷️  First heading:', pageInfo.firstHeading || '(none)');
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
      } else if (pageInfo.isLoginPage && name !== 'Auth Login Page') {
        result.status = 'WARNING';
        result.errors.push('Redirected to login (auth required)');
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
      
      const screenshotPath = '/tmp/gaas-test-' + name.replace(/\s+/g, '-').toLowerCase() + '.png';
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
    runner.setupErrorTracking();
    
    // Test login page first
    await runner.testPage('/auth/login', 'Auth Login Page');
    
    // Try to login
    const loginSuccess = await runner.performLogin();
    
    // Test authenticated pages
    for (const page of PAGES.slice(1)) {
      await runner.testPage(page.path, page.name);
    }
    
    // Generate comprehensive report
    console.log('\n' + '='.repeat(80));
    console.log('GAAS PLATFORM CONSOLE - COMPREHENSIVE TEST REPORT');
    console.log('='.repeat(80));
    console.log('Test URL:', CONFIG.baseUrl);
    console.log('Test User:', CONFIG.credentials.email);
    console.log('Test Time:', new Date().toISOString());
    console.log('Authentication:', loginSuccess ? '✅ SUCCESS' : '❌ FAILED');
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
      console.log('   Elements:', r.details.inputCount, 'inputs,', r.details.buttonCount, 'buttons,', r.details.headingCount, 'headings');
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
      console.log('\n🔴 API ERRORS SUMMARY:');
      console.log('-'.repeat(80));
      const uniqueErrors = [...new Map(runner.allApiErrors.map(e => [e.url + '|' + e.status, e])).values()];
      uniqueErrors.forEach(e => {
        console.log('  [' + e.page + '] ' + e.status + ' ' + e.url);
      });
    } else {
      console.log('\n✅ No API errors found');
    }
    
    // Console Errors Summary
    if (runner.allConsoleErrors.length > 0) {
      console.log('\n🟡 CONSOLE ERRORS SUMMARY:');
      console.log('-'.repeat(80));
      const uniqueErrors = [...new Set(runner.allConsoleErrors.map(e => e.text))];
      uniqueErrors.slice(0, 20).forEach(e => {
        console.log('  •', e.substring(0, 100));
      });
    } else {
      console.log('\n✅ No console errors found');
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
