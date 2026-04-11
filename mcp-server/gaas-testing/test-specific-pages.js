#!/usr/bin/env node
/**
 * GAAS Platform - Specific Pages Test Script
 * Tests the pages that were fixed in the 2026-04-08 redeployment
 */

const puppeteer = require('puppeteer');
const fs = require('fs');
const pathModule = require('path');

// Configuration
const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
  credentials: {
    email: 'huhuimike1985@gmail.com',
    password: process.env.TEST_USER_PASSWORD || 'your-test-password'
  },
  headless: process.env.HEADLESS !== 'false',
  screenshotDir: '/tmp/gaas-test-screenshots'
};

// Ensure screenshot directory exists
if (!fs.existsSync(CONFIG.screenshotDir)) {
  fs.mkdirSync(CONFIG.screenshotDir, { recursive: true });
}

// Pages to test - previously failing and verification pages
const PAGES_TO_TEST = [
  // Previously failing pages (high priority)
  { path: '/console/ai-models', name: 'AI Model Market', priority: 'high', was: 'blank' },
  { path: '/console/settings', name: 'Personal Settings', priority: 'high', was: 'blank' },
  { path: '/console/organizations', name: 'Organizations', priority: 'high', was: 'new' },
  { path: '/console/monitoring', name: 'Monitoring', priority: 'high', was: 'new' },
  { path: '/console/forum', name: 'Forum', priority: 'high', was: 'new' },

  // Verification pages (should still work)
  { path: '/console/dashboard', name: 'Dashboard', priority: 'medium', was: 'working' },
  { path: '/console/workflows', name: 'Workflows', priority: 'medium', was: 'working' },
  { path: '/console/knowledge', name: 'Knowledge', priority: 'medium', was: 'working' },
  { path: '/console/projects', name: 'Projects', priority: 'medium', was: 'working' },
  { path: '/console/billing', name: 'Billing', priority: 'medium', was: 'working' },
  { path: '/console/wallet', name: 'Wallet', priority: 'medium', was: 'working' }
];

class GAASTestRunner {
  constructor() {
    this.browser = null;
    this.page = null;
    this.results = [];
    this.consoleLogs = [];
    this.apiCalls = [];
  }

  async init() {
    console.log('🚀 Initializing browser...');
    this.browser = await puppeteer.launch({
      headless: CONFIG.headless,
      executablePath: '/usr/bin/google-chrome',
      args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage']
    });
    this.page = await this.browser.newPage();
    await this.page.setViewport({ width: 1920, height: 1080 });

    // Setup console and network listeners
    this.page.on('console', msg => {
      const log = {
        type: msg.type(),
        text: msg.text(),
        location: msg.location(),
        timestamp: new Date().toISOString()
      };
      this.consoleLogs.push(log);
      if (msg.type() === 'error') {
        console.log(`   ⚠️ Console error: ${msg.text().substring(0, 100)}`);
      }
    });

    this.page.on('pageerror', error => {
      const log = {
        type: 'pageerror',
        text: error.message,
        stack: error.stack,
        timestamp: new Date().toISOString()
      };
      this.consoleLogs.push(log);
      console.log(`   ⚠️ Page error: ${error.message}`);
    });

    this.page.on('response', response => {
      const url = response.url();
      if (url.includes('/api/') || url.includes('/gateway/')) {
        this.apiCalls.push({
          url: url,
          status: response.status(),
          statusText: response.statusText(),
          timestamp: new Date().toISOString()
        });
      }
    });

    console.log('✅ Browser initialized\n');
  }

  async login() {
    console.log('🔐 Logging in...');

    try {
      // Navigate to root first (landing page works)
      console.log('   Navigating to landing page...');
      await this.page.goto(`${CONFIG.baseUrl}/`, { waitUntil: 'networkidle0', timeout: 60000 });
      await this.page.waitForTimeout(3000);

      // Find login button by text content
      console.log('   Looking for login button...');
      const loginButton = await this.page.evaluateHandle(() => {
        const buttons = Array.from(document.querySelectorAll('button, a'));
        return buttons.find(el => el.textContent.includes('登录') || el.textContent.includes('Login'));
      });

      const loginButtonElement = loginButton.asElement();
      
      if (loginButtonElement) {
        console.log('   ✓ Found login button, clicking...');
        await Promise.all([
          this.page.waitForNavigation({ waitUntil: 'networkidle0', timeout: 30000 }),
          loginButtonElement.click()
        ]);
      } else {
        console.log('   ⚠️ No login button found, checking current URL...');
      }

      // Now look for email/password inputs
      console.log('   Waiting for login form...');
      await this.page.waitForFunction(() => {
        return document.querySelectorAll('input[type="email"], input[type="password"]').length >= 2;
      }, { timeout: 30000 });

      console.log('   ✓ Login form found');

      // Fill in credentials
      await this.page.type('input[type="email"]', CONFIG.credentials.email);
      console.log('   ✓ Email entered');

      await this.page.type('input[type="password"]', CONFIG.credentials.password);
      console.log('   ✓ Password entered');

      // Click submit
      const submitButton = await this.page.$('button[type="submit"]');
      if (submitButton) {
        await Promise.all([
          this.page.waitForNavigation({ waitUntil: 'networkidle0', timeout: 30000 }),
          submitButton.click()
        ]);
      }

      const url = this.page.url();
      const success = url.includes('/console') || url.includes('/dashboard');

      if (success) {
        console.log(`   ✅ Login successful (redirected to ${url})\n`);
      } else {
        console.log(`   ❌ Login failed (current URL: ${url})\n`);
        await this.page.screenshot({ path: `${CONFIG.screenshotDir}/login-failure.png`, fullPage: true });
      }

      return success;
    } catch (error) {
      console.log(`   ❌ Login error: ${error.message}\n`);
      await this.page.screenshot({ path: `${CONFIG.screenshotDir}/login-error.png`, fullPage: true });
      return false;
    }
  }

  async testPage(pageConfig) {
    const { path: pagePath, name, priority, was } = pageConfig;
    const startTime = Date.now();

    console.log(`\n📄 Testing: ${name}`);
    console.log(`   Path: ${pagePath}`);
    console.log(`   Priority: ${priority}, Was: ${was}`);

    const result = {
      name,
      path: pagePath,
      priority,
      was,
      status: 'pending',
      loadTime: 0,
      errors: [],
      warnings: [],
      consoleErrors: [],
      apiErrors: [],
      screenshot: null,
      hasContent: false,
      contentLength: 0,
      title: ''
    };

    try {
      // Clear previous logs for this page
      const previousLogCount = this.consoleLogs.length;
      const previousApiCount = this.apiCalls.length;

      // Navigate to page
      await this.page.goto(`${CONFIG.baseUrl}${pagePath}`, { waitUntil: 'networkidle0', timeout: 60000 });

      // Wait for page to stabilize (React hydration)
      await this.page.waitForTimeout(5000);

      // Get page content analysis
      const pageAnalysis = await this.page.evaluate(() => {
        const bodyText = document.body.innerText || '';
        const textLower = bodyText.toLowerCase();

        return {
          title: document.title,
          hasContent: bodyText.length > 200,
          contentLength: bodyText.length,
          has404: textLower.includes('404') || textLower.includes('not found') || textLower.includes('找不到'),
          hasError: textLower.includes('error') || textLower.includes('错误'),
          hasCrash: textLower.includes('crashed') || textLower.includes('崩溃') || textLower.includes('something went wrong'),
          hasBlank: bodyText.trim().length < 100,
          visibleElements: document.querySelectorAll('button, input, a, [role="button"]').length,
          headings: Array.from(document.querySelectorAll('h1, h2, h3')).map(h => h.innerText).slice(0, 5)
        };
      });

      result.title = pageAnalysis.title;
      result.hasContent = pageAnalysis.hasContent;
      result.contentLength = pageAnalysis.contentLength;

      // Collect console errors for this page
      result.consoleErrors = this.consoleLogs.slice(previousLogCount).filter(log => log.type === 'error');
      result.apiErrors = this.apiCalls.slice(previousApiCount).filter(api => api.status >= 400);

      // Determine status
      if (pageAnalysis.has404) {
        result.status = 'FAIL';
        result.errors.push('404 - Page not found');
      } else if (pageAnalysis.hasCrash) {
        result.status = 'FAIL';
        result.errors.push('Page crashed');
      } else if (pageAnalysis.hasBlank || !pageAnalysis.hasContent) {
        result.status = 'FAIL';
        result.errors.push(`Page has no meaningful content (${pageAnalysis.contentLength} chars)`);
      } else if (result.consoleErrors.length > 0 || result.apiErrors.length > 0) {
        result.status = 'WARNING';
        if (result.consoleErrors.length > 0) {
          result.warnings.push(`${result.consoleErrors.length} console errors`);
        }
        if (result.apiErrors.length > 0) {
          result.warnings.push(`${result.apiErrors.length} API errors`);
        }
      } else {
        result.status = 'PASS';
      }

      result.loadTime = Date.now() - startTime;

      // Take screenshot
      const screenshotName = `${name.replace(/\s+/g, '-').toLowerCase()}-${Date.now()}.png`;
      const screenshotPath = pathModule.join(CONFIG.screenshotDir, screenshotName);
      await this.page.screenshot({ path: screenshotPath, fullPage: true });
      result.screenshot = screenshotPath;

      // Print result
      const icon = result.status === 'PASS' ? '✅' : result.status === 'WARNING' ? '⚠️' : '❌';
      console.log(`   ${icon} Status: ${result.status}`);
      console.log(`   ⏱️  Load time: ${result.loadTime}ms`);
      console.log(`   📊 Content length: ${pageAnalysis.contentLength} chars`);
      console.log(`   📝 Title: ${pageAnalysis.title}`);
      if (pageAnalysis.headings.length > 0) {
        console.log(`   📋 Headings: ${pageAnalysis.headings.join(' | ')}`);
      }
      if (result.errors.length > 0) {
        console.log(`   ❌ Errors: ${result.errors.join(', ')}`);
      }
      if (result.warnings.length > 0) {
        console.log(`   ⚠️ Warnings: ${result.warnings.join(', ')}`);
      }
      console.log(`   📸 Screenshot: ${screenshotPath}`);

    } catch (error) {
      result.status = 'ERROR';
      result.errors.push(`Exception: ${error.message}`);
      result.loadTime = Date.now() - startTime;
      console.log(`   🚨 ERROR: ${error.message}`);
    }

    this.results.push(result);
    return result;
  }

  async generateReport() {
    console.log('\n\n' + '='.repeat(80));
    console.log('📊 GAAS PLATFORM TEST REPORT');
    console.log('='.repeat(80));
    console.log(`Test Time: ${new Date().toLocaleString()}`);
    console.log(`Base URL: ${CONFIG.baseUrl}`);
    console.log(`User: ${CONFIG.credentials.email}`);
    console.log('');

    // Summary
    const pass = this.results.filter(r => r.status === 'PASS').length;
    const warning = this.results.filter(r => r.status === 'WARNING').length;
    const fail = this.results.filter(r => r.status === 'FAIL').length;
    const error = this.results.filter(r => r.status === 'ERROR').length;

    console.log('📈 SUMMARY');
    console.log('-'.repeat(40));
    console.log(`Total Pages: ${this.results.length}`);
    console.log(`✅ PASS: ${pass}`);
    console.log(`⚠️  WARNING: ${warning}`);
    console.log(`❌ FAIL: ${fail}`);
    console.log(`🚨 ERROR: ${error}`);
    console.log('');

    // Previously failing pages (detailed)
    console.log('🔧 PREVIOUSLY FAILING PAGES (Fix Verification)');
    console.log('-'.repeat(60));
    const highPriority = this.results.filter(r => r.priority === 'high');
    for (const r of highPriority) {
      const icon = r.status === 'PASS' ? '✅ FIXED' : r.status === 'WARNING' ? '⚠️ PARTIAL' : '❌ STILL BROKEN';
      console.log(`\n${icon} ${r.name}`);
      console.log(`   Path: ${r.path}`);
      console.log(`   Was: ${r.was}`);
      console.log(`   Status: ${r.status}`);
      console.log(`   Content: ${r.contentLength} chars`);
      if (r.errors.length > 0) {
        console.log(`   Issues: ${r.errors.join(', ')}`);
      }
      if (r.warnings.length > 0) {
        console.log(`   Warnings: ${r.warnings.join(', ')}`);
      }
      console.log(`   Screenshot: ${r.screenshot}`);
    }

    // Verification pages
    console.log('\n\n✅ VERIFICATION PAGES (Regression Check)');
    console.log('-'.repeat(60));
    const mediumPriority = this.results.filter(r => r.priority === 'medium');
    for (const r of mediumPriority) {
      const icon = r.status === 'PASS' ? '✅' : r.status === 'WARNING' ? '⚠️' : '❌';
      console.log(`${icon} ${r.name} (${r.status}) - ${r.loadTime}ms`);
    }

    // Console errors summary
    const allConsoleErrors = this.results.flatMap(r => r.consoleErrors);
    if (allConsoleErrors.length > 0) {
      console.log('\n\n🟡 CONSOLE ERRORS SUMMARY');
      console.log('-'.repeat(60));
      const uniqueErrors = [...new Map(allConsoleErrors.map(e => [e.text, e])).values()];
      uniqueErrors.slice(0, 10).forEach((err, i) => {
        console.log(`${i + 1}. ${err.text.substring(0, 150)}${err.text.length > 150 ? '...' : ''}`);
      });
    }

    // API errors summary
    const allApiErrors = this.results.filter(r => r.apiErrors.length > 0);
    if (allApiErrors.length > 0) {
      console.log('\n\n🔴 API ERRORS SUMMARY');
      console.log('-'.repeat(60));
      allApiErrors.forEach((r) => {
        console.log(`\n${r.name}:`);
        r.apiErrors.slice(0, 5).forEach(err => {
          console.log(`  - ${err.status} ${err.url.substring(0, 100)}`);
        });
      });
    }

    // Screenshots
    console.log('\n\n📸 SCREENSHOTS');
    console.log('-'.repeat(60));
    console.log(`Location: ${CONFIG.screenshotDir}`);
    for (const r of this.results) {
      if (r.screenshot) {
        console.log(`• ${r.name}: ${r.screenshot}`);
      }
    }

    // Final verdict
    console.log('\n\n' + '='.repeat(80));
    if (fail === 0 && error === 0) {
      console.log('🎉 ALL TESTS PASSED - Fixes are working correctly!');
    } else if (highPriority.every(r => r.status === 'PASS' || r.status === 'WARNING')) {
      console.log('✅ HIGH PRIORITY FIXES VERIFIED - Previously failing pages are now working!');
      if (fail > 0) {
        console.log(`   Note: ${fail} verification page(s) have issues but high priority fixes are good.`);
      }
    } else {
      console.log('❌ SOME HIGH PRIORITY PAGES STILL FAILING - Fixes need more work.');
    }
    console.log('='.repeat(80));

    // Save JSON report
    const reportPath = pathModule.join(CONFIG.screenshotDir, 'test-report.json');
    fs.writeFileSync(reportPath, JSON.stringify({
      timestamp: new Date().toISOString(),
      config: {
        baseUrl: CONFIG.baseUrl,
        user: CONFIG.credentials.email
      },
      summary: { pass, warning, fail, error, total: this.results.length },
      results: this.results
    }, null, 2));
    console.log(`\n📄 Full report saved to: ${reportPath}`);
  }

  async cleanup() {
    if (this.browser) {
      await this.browser.close();
    }
  }
}

// Main execution
async function main() {
  const runner = new GAASTestRunner();

  try {
    await runner.init();

    // Login
    const loggedIn = await runner.login();
    if (!loggedIn) {
      console.log('❌ Cannot proceed without login');
      process.exit(1);
    }

    // Test all pages
    for (const pageConfig of PAGES_TO_TEST) {
      await runner.testPage(pageConfig);
    }

    // Generate report
    await runner.generateReport();

  } catch (error) {
    console.error('🚨 Test execution failed:', error);
  } finally {
    await runner.cleanup();
  }
}

main().catch(console.error);
