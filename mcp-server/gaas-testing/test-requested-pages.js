#!/usr/bin/env node
/**
 * GAAS Platform - Requested Pages Test Script
 * Tests 9 specific console pages as requested
 */

const puppeteer = require('puppeteer');
const fs = require('fs');
const path = require('path');

// Configuration
const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
  credentials: {
    email: 'huhuimike1985@gmail.com',
    password: process.env.TEST_USER_PASSWORD || 'your-test-password'
  },
  headless: process.env.HEADLESS !== 'false',
  screenshotDir: '/tmp/gaas-testing'
};

// Ensure screenshot directory exists
if (!fs.existsSync(CONFIG.screenshotDir)) {
  fs.mkdirSync(CONFIG.screenshotDir, { recursive: true });
}

// Pages to test
const PAGES_TO_TEST = [
  { urlPath: '/login', name: 'Login', requiresAuth: false },
  { urlPath: '/console/dashboard', name: 'Dashboard', requiresAuth: true },
  { urlPath: '/console/workflows', name: 'Workflows', requiresAuth: true },
  { urlPath: '/console/knowledge', name: 'Knowledge', requiresAuth: true },
  { urlPath: '/console/ai-models', name: 'AI Model Market', requiresAuth: true },
  { urlPath: '/console/projects', name: 'Projects', requiresAuth: true },
  { urlPath: '/console/billing', name: 'Billing', requiresAuth: true },
  { urlPath: '/console/wallet', name: 'Wallet', requiresAuth: true },
  { urlPath: '/console/settings', name: 'Settings', requiresAuth: true }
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
      args: [
        '--no-sandbox',
        '--disable-setuid-sandbox',
        '--disable-dev-shm-usage',
        '--disable-accelerated-2d-canvas',
        '--disable-gpu'
      ]
    });
    this.page = await this.browser.newPage();
    await this.page.setViewport({ width: 1920, height: 1080 });

    // Set up console log collection
    this.page.on('console', msg => {
      const logEntry = {
        type: msg.type(),
        text: msg.text(),
        location: msg.location(),
        timestamp: new Date().toISOString()
      };
      this.consoleLogs.push(logEntry);
    });

    // Set up page error collection
    this.page.on('pageerror', error => {
      this.consoleLogs.push({
        type: 'pageerror',
        text: error.message,
        stack: error.stack,
        timestamp: new Date().toISOString()
      });
    });

    // Set up network request/response monitoring
    this.page.on('request', request => {
      if (request.resourceType() === 'xhr' || request.resourceType() === 'fetch') {
        this.apiCalls.push({
          type: 'request',
          url: request.url(),
          method: request.method(),
          timestamp: new Date().toISOString()
        });
      }
    });

    this.page.on('response', response => {
      if (response.request().resourceType() === 'xhr' || response.request().resourceType() === 'fetch') {
        this.apiCalls.push({
          type: 'response',
          url: response.url(),
          status: response.status(),
          statusText: response.statusText(),
          timestamp: new Date().toISOString()
        });
      }
    });

    console.log('✅ Browser initialized');
  }

  async login() {
    console.log('\n🔐 Attempting login...');

    try {
      await this.page.goto(`${CONFIG.baseUrl}/login`, {
        waitUntil: 'networkidle2',
        timeout: 30000
      });

      // Wait for login form
      await this.page.waitForSelector('input[type="email"], input[name="email"], input[name="username"]', {
        timeout: 10000
      });

      // Find and fill email input
      const emailInput = await this.page.$('input[type="email"], input[name="email"], input[name="username"]');
      if (emailInput) {
        await emailInput.type(CONFIG.credentials.email, { delay: 50 });
      }

      // Find and fill password input
      const passwordInput = await this.page.$('input[type="password"], input[name="password"]');
      if (passwordInput) {
        await passwordInput.type(CONFIG.credentials.password, { delay: 50 });
      }

      // Click login button
      const loginButton = await this.page.$('button[type="submit"]');
      if (loginButton) {
        await Promise.all([
          this.page.waitForNavigation({ waitUntil: 'networkidle2', timeout: 30000 }),
          loginButton.click()
        ]);
      }

      const currentUrl = this.page.url();
      const isLoggedIn = !currentUrl.includes('/login') && (currentUrl.includes('/console') || currentUrl.includes('/dashboard'));

      console.log(`   Current URL: ${currentUrl}`);
      console.log(`   Login status: ${isLoggedIn ? '✅ SUCCESS' : '❌ FAILED'}`);

      return isLoggedIn;
    } catch (error) {
      console.error(`   ❌ Login error: ${error.message}`);
      return false;
    }
  }

  async testPage(pageConfig) {
    const { urlPath, name, requiresAuth } = pageConfig;
    const startTime = Date.now();

    console.log(`\n📄 Testing: ${name} (${urlPath})`);

    const result = {
      name,
      path: urlPath,
      status: 'pending',
      loadTime: 0,
      errors: [],
      consoleErrors: [],
      apiErrors: [],
      screenshot: null,
      pageTitle: null,
      hasContent: false
    };

    // Clear logs for this page
    const pageConsoleLogs = [];
    const pageApiCalls = [];

    try {
      // Navigate to page
      const response = await this.page.goto(`${CONFIG.baseUrl}${urlPath}`, {
        waitUntil: 'networkidle2',
        timeout: 30000
      });

      // Wait for page to stabilize
      await this.page.waitForTimeout(3000);

      // Get page info
      const pageInfo = await this.page.evaluate(() => {
        return {
          title: document.title,
          url: window.location.href,
          hasContent: document.body && document.body.innerText.length > 100,
          contentLength: document.body ? document.body.innerText.length : 0,
          has404: document.body.innerText.toLowerCase().includes('404') ||
                  document.body.innerText.toLowerCase().includes('not found') ||
                  document.body.innerText.toLowerCase().includes('找不到'),
          hasError: document.body.innerText.toLowerCase().includes('error') ||
                    document.body.innerText.toLowerCase().includes('错误') ||
                    document.body.innerText.toLowerCase().includes('failed'),
          hasCrash: document.body.innerText.toLowerCase().includes('crashed') ||
                    document.body.innerText.toLowerCase().includes('崩溃') ||
                    document.body.innerText.toLowerCase().includes('something went wrong')
        };
      });

      result.pageTitle = pageInfo.title;
      result.hasContent = pageInfo.hasContent;
      result.loadTime = Date.now() - startTime;

      // Collect console errors for this page
      const pageErrors = this.consoleLogs.filter(log =>
        log.type === 'error' || log.type === 'pageerror'
      );
      result.consoleErrors = pageErrors;

      // Collect API errors
      const apiErrors = this.apiCalls.filter(call =>
        call.type === 'response' && call.status >= 400
      );
      result.apiErrors = apiErrors;

      // Determine status
      if (pageInfo.has404) {
        result.status = 'FAIL';
        result.errors.push('404 - Page not found');
      } else if (pageInfo.hasCrash) {
        result.status = 'FAIL';
        result.errors.push('Page crashed');
      } else if (!pageInfo.hasContent) {
        result.status = 'FAIL';
        result.errors.push('Page has insufficient content');
      } else if (pageErrors.length > 0 || apiErrors.length > 0) {
        result.status = 'WARNING';
        if (pageErrors.length > 0) {
          result.errors.push(`${pageErrors.length} console errors`);
        }
        if (apiErrors.length > 0) {
          result.errors.push(`${apiErrors.length} API errors`);
        }
      } else {
        result.status = 'PASS';
      }

      // Take screenshot
      const screenshotName = name.toLowerCase().replace(/\s+/g, '-');
      const screenshotPath = path.join(CONFIG.screenshotDir, `${screenshotName}.png`);
      await this.page.screenshot({ path: screenshotPath, fullPage: true });
      result.screenshot = screenshotPath;

      console.log(`   Status: ${result.status}`);
      console.log(`   Load time: ${result.loadTime}ms`);
      console.log(`   Title: ${result.pageTitle}`);
      console.log(`   Content: ${pageInfo.contentLength} chars`);
      console.log(`   Console errors: ${pageErrors.length}`);
      console.log(`   API errors: ${apiErrors.length}`);
      if (result.errors.length > 0) {
        console.log(`   Issues: ${result.errors.join(', ')}`);
      }

    } catch (error) {
      result.status = 'ERROR';
      result.errors.push(error.message);
      console.error(`   ❌ Error: ${error.message}`);
    }

    this.results.push(result);
    return result;
  }

  async generateReport() {
    const timestamp = new Date().toISOString();
    const passed = this.results.filter(r => r.status === 'PASS').length;
    const failed = this.results.filter(r => r.status === 'FAIL').length;
    const warning = this.results.filter(r => r.status === 'WARNING').length;
    const error = this.results.filter(r => r.status === 'ERROR').length;

    let report = `
================================================================================
                    GAAS PLATFORM - CONSOLE TEST REPORT
================================================================================

Test Date: ${timestamp}
Base URL: ${CONFIG.baseUrl}
Test User: ${CONFIG.credentials.email}

================================================================================
                              SUMMARY
================================================================================

Total Pages Tested: ${this.results.length}
✅ PASS:     ${passed}
⚠️  WARNING:  ${warning}
❌ FAIL:     ${failed}
🚨 ERROR:    ${error}

Pass Rate: ${((passed / this.results.length) * 100).toFixed(1)}%

================================================================================
                           DETAILED RESULTS
================================================================================
`;

    for (const result of this.results) {
      const icon = result.status === 'PASS' ? '✅' :
                   result.status === 'WARNING' ? '⚠️' :
                   result.status === 'FAIL' ? '❌' : '🚨';

      report += `
${icon} ${result.name}
   Path: ${result.path}
   Status: ${result.status}
   Load Time: ${result.loadTime}ms
   Page Title: ${result.pageTitle || 'N/A'}
   Has Content: ${result.hasContent ? 'Yes' : 'No'}
`;

      if (result.errors.length > 0) {
        report += `   Issues:\n`;
        for (const error of result.errors) {
          report += `      - ${error}\n`;
        }
      }

      if (result.consoleErrors.length > 0) {
        report += `   Console Errors (${result.consoleErrors.length}):\n`;
        for (const err of result.consoleErrors.slice(0, 3)) {
          report += `      - ${err.text.substring(0, 100)}${err.text.length > 100 ? '...' : ''}\n`;
        }
      }

      if (result.apiErrors.length > 0) {
        report += `   API Errors (${result.apiErrors.length}):\n`;
        for (const err of result.apiErrors.slice(0, 3)) {
          report += `      - ${err.status} ${err.url.substring(0, 80)}${err.url.length > 80 ? '...' : ''}\n`;
        }
      }

      if (result.screenshot) {
        report += `   Screenshot: ${result.screenshot}\n`;
      }
    }

    // Console Errors Summary
    const allConsoleErrors = this.results.flatMap(r => r.consoleErrors || []);
    if (allConsoleErrors.length > 0) {
      report += `
================================================================================
                        CONSOLE ERRORS SUMMARY
================================================================================

Total Console Errors: ${allConsoleErrors.length}

Unique Errors:
`;
      const uniqueErrors = [...new Set(allConsoleErrors.map(e => e.text))];
      for (const err of uniqueErrors.slice(0, 10)) {
        report += `  • ${err.substring(0, 120)}${err.length > 120 ? '...' : ''}\n`;
      }
    }

    // API Errors Summary
    const allApiErrors = this.results.flatMap(r => r.apiErrors || []);
    if (allApiErrors.length > 0) {
      report += `
================================================================================
                          API ERRORS SUMMARY
================================================================================

Total API Errors: ${allApiErrors.length}

Error Details:
`;
      const uniqueApiErrors = [...new Set(allApiErrors.map(e => `${e.status} ${e.url}`))];
      for (const err of uniqueApiErrors.slice(0, 10)) {
        report += `  • ${err.substring(0, 120)}${err.length > 120 ? '...' : ''}\n`;
      }
    }

    // Screenshots Summary
    report += `
================================================================================
                          SCREENSHOTS
================================================================================

`;
    for (const result of this.results) {
      if (result.screenshot) {
        report += `  ${result.name}: ${result.screenshot}\n`;
      }
    }

    // Critical Issues
    const criticalIssues = this.results.filter(r => r.status === 'FAIL' || r.status === 'ERROR');
    if (criticalIssues.length > 0) {
      report += `
================================================================================
                        ⚠️  CRITICAL ISSUES
================================================================================

The following pages require immediate attention:

`;
      for (const issue of criticalIssues) {
        report += `  ❌ ${issue.name} (${issue.path})\n`;
        report += `     Status: ${issue.status}\n`;
        report += `     Issues: ${issue.errors.join(', ')}\n\n`;
      }
    }

    report += `
================================================================================
                              END OF REPORT
================================================================================
`;

    // Save report to file
    const reportPath = path.join(CONFIG.screenshotDir, 'test-report.txt');
    fs.writeFileSync(reportPath, report);

    return { report, reportPath };
  }

  async cleanup() {
    if (this.browser) {
      await this.browser.close();
    }
  }
}

// Main execution
async function main() {
  console.log('╔══════════════════════════════════════════════════════════════════════════════╗');
  console.log('║           GAAS PLATFORM - CONSOLE AUTOMATED TESTING                          ║');
  console.log('║           Testing 9 Core Console Pages                                       ║');
  console.log('╚══════════════════════════════════════════════════════════════════════════════╝');

  const runner = new GAASTestRunner();

  try {
    // Initialize browser
    await runner.init();

    // Test login page first (no auth required)
    const loginPage = PAGES_TO_TEST.find(p => p.urlPath === '/login');
    if (loginPage) {
      await runner.testPage(loginPage);
    }

    // Perform login
    const isLoggedIn = await runner.login();

    if (!isLoggedIn) {
      console.log('\n⚠️  Login failed, but continuing with available pages...');
    }

    // Test remaining pages
    const pagesToTest = PAGES_TO_TEST.filter(p => p.urlPath !== '/login');
    for (const pageConfig of pagesToTest) {
      await runner.testPage(pageConfig);
    }

    // Generate and display report
    const { report, reportPath } = await runner.generateReport();
    console.log(report);
    console.log(`\n📄 Full report saved to: ${reportPath}`);

    // Summary
    const passed = runner.results.filter(r => r.status === 'PASS').length;
    const total = runner.results.length;
    console.log(`\n✅ Testing complete: ${passed}/${total} pages passed`);

  } catch (error) {
    console.error('\n❌ Test execution failed:', error.message);
    process.exit(1);
  } finally {
    await runner.cleanup();
  }
}

main();
