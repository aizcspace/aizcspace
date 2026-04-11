#!/usr/bin/env node
/**
 * GAAS Platform Comprehensive Browser Test
 * Tests 9 console pages with detailed reporting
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
  headless: process.env.HEADLESS !== 'false'
};

// Pages to test
const PAGES_TO_TEST = [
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

class ComprehensiveTester {
  constructor() {
    this.browser = null;
    this.page = null;
    this.results = [];
    this.screenshotsDir = '/tmp/gaas-test-screenshots';
  }

  async init() {
    // Create screenshots directory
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

  async login() {
    console.log('\n🔐 Testing Login Page...');
    const result = {
      name: 'Login Page',
      path: '/login',
      status: 'pending',
      loadTime: 0,
      errors: [],
      consoleErrors: [],
      apiErrors: [],
      apiCalls: [],
      contentLength: 0,
      screenshot: null
    };

    const startTime = Date.now();
    const consoleErrors = [];
    const apiErrors = [];
    const apiCalls = [];

    // Set up listeners
    this.page.on('console', msg => {
      if (msg.type() === 'error') {
        consoleErrors.push({
          type: 'console',
          text: msg.text(),
          location: msg.location()
        });
      }
    });

    this.page.on('pageerror', error => {
      consoleErrors.push({
        type: 'pageerror',
        text: error.message,
        stack: error.stack
      });
    });

    this.page.on('response', response => {
      const url = response.url();
      const status = response.status();
      apiCalls.push({ url, status });
      if (status >= 400) {
        apiErrors.push({
          url,
          status,
          statusText: response.statusText()
        });
      }
    });

    try {
      // Navigate to login
      await this.page.goto(`${CONFIG.baseUrl}/login`, { 
        waitUntil: 'networkidle0',
        timeout: 30000 
      });

      // Check form elements
      const formCheck = await this.page.evaluate(() => {
        const emailInput = document.querySelector('input[type="email"], input[name="email"]');
        const passwordInput = document.querySelector('input[type="password"], input[name="password"]');
        const submitButton = document.querySelector('button[type="submit"]');
        return {
          hasEmailInput: !!emailInput,
          hasPasswordInput: !!passwordInput,
          hasSubmitButton: !!submitButton
        };
      });

      if (!formCheck.hasEmailInput || !formCheck.hasPasswordInput) {
        result.errors.push('Login form elements missing');
      }

      // Fill in credentials
      if (formCheck.hasEmailInput) {
        await this.page.type('input[type="email"], input[name="email"]', CONFIG.credentials.email);
      }
      if (formCheck.hasPasswordInput) {
        await this.page.type('input[type="password"], input[name="password"]', CONFIG.credentials.password);
      }

      // Take screenshot before submit
      const screenshotPath = `${this.screenshotsDir}/login-form.png`;
      await this.page.screenshot({ path: screenshotPath, fullPage: true });
      result.screenshot = screenshotPath;

      // Submit login
      if (formCheck.hasSubmitButton) {
        await Promise.all([
          this.page.waitForNavigation({ waitUntil: 'networkidle0', timeout: 30000 }).catch(() => null),
          this.page.click('button[type="submit"]')
        ]);
      }

      // Check if logged in
      const currentUrl = this.page.url();
      const isLoggedIn = currentUrl.includes('/console') || currentUrl.includes('/dashboard');

      result.loadTime = Date.now() - startTime;
      result.consoleErrors = consoleErrors;
      result.apiErrors = apiErrors;
      result.apiCalls = apiCalls;

      // Get content length
      const content = await this.page.evaluate(() => document.body.innerText);
      result.contentLength = content.length;

      if (isLoggedIn) {
        result.status = 'passed';
        console.log('  ✅ Login successful');
      } else {
        result.status = 'warning';
        result.errors.push('May not have redirected to console after login');
        console.log('  ⚠️ Login may have issues - check screenshot');
      }

    } catch (error) {
      result.status = 'error';
      result.errors.push(error.message);
      console.log(`  ❌ Error: ${error.message}`);
    }

    this.results.push(result);
    return result;
  }

  async testPage(path, name) {
    console.log(`\n📄 Testing ${name}...`);
    const result = {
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

    const startTime = Date.now();
    const consoleErrors = [];
    const apiErrors = [];
    const apiCalls = [];

    // Remove old listeners and add new ones
    this.page.removeAllListeners('console');
    this.page.removeAllListeners('pageerror');
    this.page.removeAllListeners('response');

    this.page.on('console', msg => {
      if (msg.type() === 'error') {
        consoleErrors.push({
          type: 'console',
          text: msg.text()
        });
      }
    });

    this.page.on('pageerror', error => {
      consoleErrors.push({
        type: 'pageerror',
        text: error.message
      });
    });

    this.page.on('response', response => {
      const url = response.url();
      const status = response.status();
      apiCalls.push({ url, status });
      if (status >= 400) {
        apiErrors.push({
          url,
          status,
          statusText: response.statusText()
        });
      }
    });

    try {
      await this.page.goto(`${CONFIG.baseUrl}${path}`, { 
        waitUntil: 'networkidle0',
        timeout: 30000 
      });

      // Wait for page to stabilize
      await this.page.waitForTimeout(2000);

      // Check page content
      const pageCheck = await this.page.evaluate(() => {
        const text = document.body.innerText.toLowerCase();
        return {
          has404: text.includes('404') || text.includes('not found') || text.includes('找不到'),
          hasError: text.includes('error') || text.includes('错误'),
          hasCrash: text.includes('crashed') || text.includes('something went wrong'),
          title: document.title,
          contentLength: document.body.innerText.length
        };
      });

      result.loadTime = Date.now() - startTime;
      result.consoleErrors = consoleErrors;
      result.apiErrors = apiErrors;
      result.apiCalls = apiCalls;
      result.contentLength = pageCheck.contentLength;

      // Take screenshot
      const screenshotName = name.toLowerCase().replace(/\s+/g, '-');
      const screenshotPath = `${this.screenshotsDir}/${screenshotName}.png`;
      await this.page.screenshot({ path: screenshotPath, fullPage: true });
      result.screenshot = screenshotPath;

      // Determine status
      if (pageCheck.has404) {
        result.status = 'failed';
        result.errors.push('404 - Page not found');
        console.log('  ❌ 404 Error');
      } else if (pageCheck.hasCrash) {
        result.status = 'failed';
        result.errors.push('Page crashed');
        console.log('  ❌ Page crashed');
      } else if (pageCheck.contentLength < 100) {
        result.status = 'failed';
        result.errors.push('Page has no content');
        console.log('  ❌ No content');
      } else if (consoleErrors.length > 0 || apiErrors.length > 0) {
        result.status = consoleErrors.length > 5 || apiErrors.some(e => e.status >= 500) ? 'failed' : 'warning';
        if (consoleErrors.length > 0) {
          result.errors.push(`${consoleErrors.length} console errors`);
        }
        if (apiErrors.length > 0) {
          result.errors.push(`${apiErrors.length} API errors (${apiErrors.filter(e => e.status >= 500).length} server errors)`);
        }
        console.log(`  ⚠️ ${result.errors.join(', ')}`);
      } else {
        result.status = 'passed';
        console.log(`  ✅ Loaded (${result.loadTime}ms, ${result.contentLength} chars)`);
      }

    } catch (error) {
      result.status = 'error';
      result.errors.push(error.message);
      console.log(`  ❌ Error: ${error.message}`);
    }

    this.results.push(result);
    return result;
  }

  generateReport() {
    const passed = this.results.filter(r => r.status === 'passed').length;
    const failed = this.results.filter(r => r.status === 'failed').length;
    const warning = this.results.filter(r => r.status === 'warning').length;
    const error = this.results.filter(r => r.status === 'error').length;

    let report = '\n' + '='.repeat(80) + '\n';
    report += '           GAAS PLATFORM - COMPREHENSIVE BROWSER TEST REPORT\n';
    report += '='.repeat(80) + '\n\n';
    
    report += `Test Date: ${new Date().toLocaleString()}\n`;
    report += `Base URL: ${CONFIG.baseUrl}\n`;
    report += `Test User: ${CONFIG.credentials.email}\n\n`;

    report += '📊 SUMMARY\n';
    report += '-'.repeat(80) + '\n';
    report += `Total Pages Tested: ${this.results.length}\n`;
    report += `✅ PASSED:   ${passed}\n`;
    report += `⚠️  WARNING:  ${warning}\n`;
    report += `❌ FAILED:   ${failed}\n`;
    report += `🚨 ERROR:    ${error}\n\n`;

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

    // API Errors Section
    const allApiErrors = this.results.flatMap(r => r.apiErrors || []);
    if (allApiErrors.length > 0) {
      report += '\n\n🔴 API ERRORS FOUND\n';
      report += '-'.repeat(80) + '\n';
      
      const uniqueErrors = [...new Map(allApiErrors.map(e => [`${e.status} ${e.url}`, e])).values()];
      uniqueErrors.forEach(err => {
        report += `  [${err.status}] ${err.url}\n`;
      });
    }

    // Console Errors Section
    const allConsoleErrors = this.results.flatMap(r => r.consoleErrors || []);
    if (allConsoleErrors.length > 0) {
      report += '\n\n🟡 CONSOLE ERRORS\n';
      report += '-'.repeat(80) + '\n';
      
      const uniqueErrors = [...new Set(allConsoleErrors.map(e => e.text))];
      uniqueErrors.slice(0, 15).forEach(err => {
        report += `  • ${err.substring(0, 120)}${err.length > 120 ? '...' : ''}\n`;
      });
      
      if (uniqueErrors.length > 15) {
        report += `  ... and ${uniqueErrors.length - 15} more\n`;
      }
    }

    // Screenshots Section
    report += '\n\n📸 SCREENSHOTS\n';
    report += '-'.repeat(80) + '\n';
    this.results.forEach(r => {
      if (r.screenshot) {
        report += `  ${r.name}: ${r.screenshot}\n`;
      }
    });

    report += '\n' + '='.repeat(80) + '\n';
    report += '                         END OF TEST REPORT\n';
    report += '='.repeat(80) + '\n';

    return report;
  }

  async cleanup() {
    if (this.browser) {
      await this.browser.close();
    }
  }
}

// Run tests
async function main() {
  const tester = new ComprehensiveTester();
  
  try {
    console.log('🚀 Starting GAAS Platform Comprehensive Browser Test');
    console.log('=' .repeat(60));
    
    await tester.init();
    
    // Test login first
    await tester.login();
    
    // Test remaining pages
    for (const page of PAGES_TO_TEST.slice(1)) {
      await tester.testPage(page.path, page.name);
    }
    
    // Generate and display report
    const report = tester.generateReport();
    console.log(report);
    
    // Save report to file
    const reportPath = '/tmp/gaas-test-report.txt';
    fs.writeFileSync(reportPath, report);
    console.log(`\n📄 Full report saved to: ${reportPath}`);
    
  } catch (error) {
    console.error('Test failed:', error);
  } finally {
    await tester.cleanup();
  }
}

main();
