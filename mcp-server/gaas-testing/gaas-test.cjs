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
  }

  async init() {
    this.browser = await puppeteer.launch({
      headless: CONFIG.headless,
      args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage']
    });
    this.page = await this.browser.newPage();
    await this.page.setViewport({ width: 1920, height: 1080 });
  }

  async login() {
    console.log('\n🔄 Logging in to', CONFIG.baseUrl + '/login');
    
    const consoleErrors = [];
    const apiErrors = [];
    
    this.page.on('console', msg => {
      if (msg.type() === 'error') {
        consoleErrors.push({ type: 'console', text: msg.text() });
      }
    });
    
    this.page.on('pageerror', error => {
      consoleErrors.push({ type: 'pageerror', text: error.message });
    });
    
    this.page.on('response', response => {
      if (response.status() >= 400) {
        apiErrors.push({
          url: response.url(),
          status: response.status(),
          statusText: response.statusText()
        });
      }
    });

    await this.page.goto(CONFIG.baseUrl + '/login', { waitUntil: 'networkidle0', timeout: 30000 });
    await this.page.waitForTimeout(2000);
    
    const hasEmailInput = await this.page.evaluate(() => {
      return !!document.querySelector('input[type="email"], input[name="email"], input[placeholder*="email" i]');
    });
    
    const hasPasswordInput = await this.page.evaluate(() => {
      return !!document.querySelector('input[type="password"], input[name="password"]');
    });
    
    console.log('  📧 Email input found:', hasEmailInput);
    console.log('  🔒 Password input found:', hasPasswordInput);
    
    if (!hasEmailInput || !hasPasswordInput) {
      console.log('  ⚠️ Login form not found, taking screenshot...');
      await this.page.screenshot({ path: '/tmp/gaas-test-login-form.png', fullPage: true });
      return { success: false, consoleErrors, apiErrors };
    }
    
    await this.page.type('input[type="email"], input[name="email"]', CONFIG.credentials.email);
    await this.page.type('input[type="password"], input[name="password"]', CONFIG.credentials.password);
    
    try {
      await Promise.all([
        this.page.waitForNavigation({ waitUntil: 'networkidle0', timeout: 30000 }).catch(() => {}),
        this.page.click('button[type="submit"]').catch(async () => {
          const buttons = await this.page.$$('button');
          for (const btn of buttons) {
            const text = await btn.evaluate(el => el.textContent);
            if (text && (text.toLowerCase().includes('login') || text.toLowerCase().includes('sign'))) {
              await btn.click();
              break;
            }
          }
        })
      ]);
    } catch (e) {
      console.log('  ⚠️ Navigation/click error:', e.message);
    }
    
    await this.page.waitForTimeout(3000);
    
    const url = this.page.url();
    const success = url.includes('/console') || url.includes('/dashboard') || !url.includes('/login');
    
    console.log('  ✅ Login success:', success);
    console.log('  📍 Current URL:', url);
    
    return { success, consoleErrors, apiErrors };
  }

  async testPage(path, name) {
    console.log('\n🔄 Testing:', name, '(' + path + ')');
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

    this.page.removeAllListeners('console');
    this.page.removeAllListeners('pageerror');
    this.page.removeAllListeners('response');

    const consoleErrors = [];
    const apiErrors = [];
    
    this.page.on('console', msg => {
      if (msg.type() === 'error') {
        consoleErrors.push({ type: 'console', text: msg.text(), location: msg.location() });
      }
    });
    
    this.page.on('pageerror', error => {
      consoleErrors.push({ type: 'pageerror', text: error.message, stack: error.stack });
    });
    
    this.page.on('response', response => {
      if (response.status() >= 400) {
        apiErrors.push({
          url: response.url(),
          status: response.status(),
          statusText: response.statusText()
        });
      }
    });

    try {
      await this.page.goto(CONFIG.baseUrl + path, { waitUntil: 'networkidle0', timeout: 30000 });
      await this.page.waitForTimeout(2000);
      
      const pageInfo = await this.page.evaluate(() => {
        const text = document.body.innerText || '';
        return {
          title: document.title,
          contentLength: text.length,
          has404: text.toLowerCase().includes('404') || text.toLowerCase().includes('not found') || text.toLowerCase().includes('找不到'),
          hasError: text.toLowerCase().includes('error') || text.toLowerCase().includes('错误'),
          hasCrash: text.toLowerCase().includes('crashed') || text.toLowerCase().includes('something went wrong'),
          hasContent: text.length > 100,
          url: window.location.href
        };
      });
      
      result.details = pageInfo;
      result.contentLength = pageInfo.contentLength;
      result.loadTime = Date.now() - startTime;
      result.consoleErrors = consoleErrors;
      result.apiErrors = apiErrors;
      
      console.log('  📍 URL:', pageInfo.url);
      console.log('  📝 Title:', pageInfo.title);
      console.log('  📊 Content length:', pageInfo.contentLength, 'chars');
      console.log('  ⏱️  Load time:', result.loadTime, 'ms');
      console.log('  🔴 Console errors:', consoleErrors.length);
      console.log('  🔴 API errors:', apiErrors.length);
      
      if (apiErrors.length > 0) {
        console.log('  📋 API errors:');
        apiErrors.slice(0, 5).forEach(e => console.log('    -', e.status, e.url.substring(0, 80)));
      }
      
      if (pageInfo.has404) {
        result.status = 'FAIL';
        result.errors.push('404 - Page not found');
      } else if (pageInfo.hasCrash) {
        result.status = 'FAIL';
        result.errors.push('Page crashed');
      } else if (!pageInfo.hasContent) {
        result.status = 'FAIL';
        result.errors.push('Page has no content');
      } else if (consoleErrors.length > 5 || apiErrors.some(e => e.status >= 500)) {
        result.status = 'FAIL';
        if (consoleErrors.length > 5) result.errors.push(consoleErrors.length + ' console errors');
        if (apiErrors.some(e => e.status >= 500)) result.errors.push('Server errors (5xx)');
      } else if (consoleErrors.length > 0 || apiErrors.length > 0) {
        result.status = 'WARNING';
        if (consoleErrors.length > 0) result.errors.push(consoleErrors.length + ' console errors');
        if (apiErrors.length > 0) result.errors.push(apiErrors.length + ' API errors');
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
    
    const loginResult = await runner.login();
    
    for (const page of PAGES) {
      await runner.testPage(page.path, page.name);
    }
    
    console.log('\n' + '='.repeat(80));
    console.log('GAAS PLATFORM CONSOLE TEST REPORT');
    console.log('='.repeat(80));
    console.log('Test URL:', CONFIG.baseUrl);
    console.log('Test User:', CONFIG.credentials.email);
    console.log('Test Time:', new Date().toISOString());
    console.log('');
    
    const passed = runner.results.filter(r => r.status === 'PASS').length;
    const failed = runner.results.filter(r => r.status === 'FAIL').length;
    const warnings = runner.results.filter(r => r.status === 'WARNING').length;
    
    console.log('SUMMARY:');
    console.log('  ✅ PASS:', passed);
    console.log('  ⚠️  WARNING:', warnings);
    console.log('  ❌ FAIL:', failed);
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
        r.apiErrors.forEach(e => console.log('     -', e.status, e.url.substring(0, 60)));
      }
      console.log('   Screenshot:', r.screenshot);
      console.log('');
    });
    
    const allApiErrors = runner.results.flatMap(r => r.apiErrors);
    if (allApiErrors.length > 0) {
      console.log('\nAPI ERRORS SUMMARY:');
      console.log('-'.repeat(80));
      const uniqueErrors = [...new Map(allApiErrors.map(e => [e.url + '|' + e.status, e])).values()];
      uniqueErrors.forEach(e => {
        console.log('  ', e.status, e.url);
      });
    }
    
    const allConsoleErrors = runner.results.flatMap(r => r.consoleErrors);
    if (allConsoleErrors.length > 0) {
      console.log('\nCONSOLE ERRORS SUMMARY:');
      console.log('-'.repeat(80));
      const uniqueErrors = [...new Set(allConsoleErrors.map(e => e.text))];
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
