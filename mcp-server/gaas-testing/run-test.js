#!/usr/bin/env node
/**
 * GAAS Platform Console Automated Test
 * Tests 9 console pages for functionality and errors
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
    this.consoleLogs = [];
    this.apiCalls = [];
  }

  async init() {
    this.browser = await puppeteer.launch({
      headless: true,
      executablePath: '/usr/bin/google-chrome',
      args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage', '--disable-gpu']
    });
    this.page = await this.browser.newPage();
    await this.page.setViewport({ width: 1920, height: 1080 });

    this.page.on('console', msg => {
      this.consoleLogs.push({
        type: msg.type(),
        text: msg.text(),
        timestamp: new Date().toISOString(),
        page: this.currentPage
      });
    });

    this.page.on('pageerror', error => {
      this.consoleLogs.push({
        type: 'pageerror',
        text: error.message,
        timestamp: new Date().toISOString(),
        page: this.currentPage
      });
    });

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
    console.log('\n🔐 Testing Login Page...');
    this.currentPage = 'Login Page';

    try {
      await this.page.goto(`${CONFIG.baseUrl}/login`, {
        waitUntil: 'networkidle0',
        timeout: 30000
      });

      await this.page.waitForTimeout(1000);

      const pageInfo = await this.page.evaluate(() => {
        const emailInput = document.querySelector('input[type="email"], input[name="email"], input[id="email"], input[placeholder*="mail" i]');
        const passwordInput = document.querySelector('input[type="password"], input[name="password"], input[id="password"]');
        const submitBtn = document.querySelector('button[type="submit"]');
        const allBtns = Array.from(document.querySelectorAll('button')).map(b => b.textContent?.trim()).filter(Boolean);

        return {
          hasEmailInput: !!emailInput,
          hasPasswordInput: !!passwordInput,
          hasSubmitButton: !!submitBtn,
          buttonTexts: allBtns.slice(0, 5),
          title: document.title,
          url: window.location.href
        };
      });

      console.log(`  ✓ Page title: ${pageInfo.title}`);
      console.log(`  ✓ URL: ${pageInfo.url}`);
      console.log(`  ✓ Email input found: ${pageInfo.hasEmailInput}`);
      console.log(`  ✓ Password input found: ${pageInfo.hasPasswordInput}`);
      console.log(`  ✓ Submit button found: ${pageInfo.hasSubmitButton}`);
      console.log(`  ✓ Available buttons: ${pageInfo.buttonTexts.join(', ')}`);

      await this.page.screenshot({ path: '/tmp/gaas-test-login-page.png', fullPage: true });
      console.log('  ✓ Screenshot saved: /tmp/gaas-test-login-page.png');

      return true;
    } catch (e) {
      console.log(`  ✗ Error: ${e.message}`);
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
      pageTitle: ''
    };

    const prevConsoleCount = this.consoleLogs.length;
    const prevApiCount = this.apiCalls.length;

    try {
      const response = await this.page.goto(`${CONFIG.baseUrl}${path}`, {
        waitUntil: 'networkidle0',
        timeout: 30000
      });

      await this.page.waitForTimeout(2000);

      const pageInfo = await this.page.evaluate(() => {
        const text = document.body?.innerText || '';
        return {
          title: document.title,
          contentLength: text.length,
          has404: text.toLowerCase().includes('404') || text.toLowerCase().includes('not found') || text.includes('找不到'),
          hasError: text.toLowerCase().includes('error') || text.toLowerCase().includes('错误'),
          hasCrash: text.toLowerCase().includes('crashed') || text.includes('something went wrong'),
          hasContent: text.length > 200,
          firstH1: document.querySelector('h1')?.textContent?.trim() || ''
        };
      });

      result.pageTitle = pageInfo.title;
      result.contentLength = pageInfo.contentLength;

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
        result.issues.push('Page crashed');
      } else if (!pageInfo.hasContent) {
        result.status = 'FAIL';
        result.issues.push('Insufficient content');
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
      console.log(`  ✓ Page title: ${pageInfo.title}`);
      console.log(`  ✓ Content length: ${result.contentLength} chars`);
      console.log(`  ✓ Console errors: ${result.consoleErrors.length}`);
      console.log(`  ✓ API errors: ${result.apiErrors.length}`);
      console.log(`  ✓ API success: ${result.apiSuccess.length}`);
      console.log(`  ✓ Screenshot: ${result.screenshot}`);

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
    console.log('\n' + '='.repeat(90));
    console.log('                    GAAS PLATFORM CONSOLE TEST REPORT');
    console.log('='.repeat(90));
    console.log(`Test Date:    ${new Date().toLocaleString()}`);
    console.log(`Base URL:     ${CONFIG.baseUrl}`);
    console.log(`Test User:    ${CONFIG.credentials.email}`);
    console.log('='.repeat(90));

    const passed = this.results.filter(r => r.status === 'PASS').length;
    const warning = this.results.filter(r => r.status === 'WARNING').length;
    const failed = this.results.filter(r => r.status === 'FAIL').length;
    const errors = this.results.filter(r => r.status === 'ERROR').length;

    console.log('\n📊 SUMMARY');
    console.log('-'.repeat(90));
    console.log(`Total Pages Tested: ${this.results.length}`);
    console.log(`✅ PASS:     ${passed}`);
    console.log(`⚠️  WARNING:  ${warning}`);
    console.log(`❌ FAIL:     ${failed}`);
    console.log(`🚨 ERROR:    ${errors}`);

    console.log('\n📋 DETAILED RESULTS');
    console.log('-'.repeat(90));

    this.results.forEach((r, i) => {
      const icon = r.status === 'PASS' ? '✅' : r.status === 'WARNING' ? '⚠️' : r.status === 'FAIL' ? '❌' : '🚨';
      console.log(`\n${i + 1}. ${icon} ${r.name}`);
      console.log(`   ├─ Path:          ${r.path}`);
      console.log(`   ├─ Status:        ${r.status}`);
      console.log(`   ├─ Load Time:     ${r.loadTime}ms`);
      console.log(`   ├─ Page Title:    ${r.pageTitle}`);
      console.log(`   ├─ Content:       ${r.contentLength} chars`);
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
    });

    const allApiErrors = this.results.flatMap(r => r.apiErrors);
    if (allApiErrors.length > 0) {
      console.log('\n🔴 API ERROR SUMMARY');
      console.log('-'.repeat(90));
      const uniqueErrors = [...new Map(allApiErrors.map(e => [e.url, e])).values()];
      uniqueErrors.forEach(e => {
        console.log(`  HTTP ${e.status}: ${e.url.substring(0, 80)}`);
      });
    }

    const allConsoleErrors = this.results.flatMap(r => r.consoleErrors);
    if (allConsoleErrors.length > 0) {
      console.log('\n🟡 CONSOLE ERROR SUMMARY');
      console.log('-'.repeat(90));
      const uniqueErrors = [...new Set(allConsoleErrors.map(e => e.text))];
      uniqueErrors.slice(0, 10).forEach(err => {
        const shortErr = err.length > 100 ? err.substring(0, 100) + '...' : err;
        console.log(`  • ${shortErr}`);
      });
    }

    console.log('\n📸 SCREENSHOT FILES');
    console.log('-'.repeat(90));
    this.results.forEach(r => {
      if (r.screenshot) {
        console.log(`  • ${r.name}: ${r.screenshot}`);
      }
    });

    console.log('\n' + '='.repeat(90));
    console.log('                              END OF REPORT');
    console.log('='.repeat(90));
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
    await runner.login();

    for (const page of PAGES.slice(1)) {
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
