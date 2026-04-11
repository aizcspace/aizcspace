#!/usr/bin/env node
/**
 * GAAS Platform Detailed Browser Test
 * Enhanced version with better React app detection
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

class DetailedTester {
  constructor() {
    this.browser = null;
    this.page = null;
    this.results = [];
    this.screenshotsDir = '/tmp/gaas-test-screenshots';
    this.allConsoleLogs = [];
    this.allApiCalls = [];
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

  async testLogin() {
    console.log('\n🔐 Testing Login Page...');
    const result = this.createResult('Login Page', '/login');
    const startTime = Date.now();

    try {
      // Navigate to login
      await this.page.goto(`${CONFIG.baseUrl}/login`, { 
        waitUntil: 'networkidle0',
        timeout: 30000 
      });

      // Wait a bit for any dynamic content
      await this.page.waitForTimeout(1000);

      // Check what's on the page
      const pageInfo = await this.page.evaluate(() => {
        const emailInput = document.querySelector('input[type="email"], input[name="email"]');
        const passwordInput = document.querySelector('input[type="password"], input[name="password"]');
        const submitButton = document.querySelector('button[type="submit"]');
        const rootElement = document.getElementById('root');
        
        return {
          hasEmailInput: !!emailInput,
          hasPasswordInput: !!passwordInput,
          hasSubmitButton: !!submitButton,
          hasRoot: !!rootElement,
          title: document.title,
          bodyText: document.body.innerText.substring(0, 500),
          bodyLength: document.body.innerText.length
        };
      });

      result.contentLength = pageInfo.bodyLength;
      result.pageInfo = pageInfo;

      console.log(`  Page title: ${pageInfo.title}`);
      console.log(`  Content length: ${pageInfo.bodyLength}`);
      console.log(`  Has email input: ${pageInfo.hasEmailInput}`);
      console.log(`  Has password input: ${pageInfo.hasPasswordInput}`);

      // Take screenshot
      const screenshotPath = `${this.screenshotsDir}/01-login-page.png`;
      await this.page.screenshot({ path: screenshotPath, fullPage: true });
      result.screenshot = screenshotPath;

      // Try to fill in credentials
      if (pageInfo.hasEmailInput && pageInfo.hasPasswordInput) {
        await this.page.type('input[type="email"], input[name="email"]', CONFIG.credentials.email);
        await this.page.type('input[type="password"], input[name="password"]', CONFIG.credentials.password);
        
        // Screenshot after filling
        await this.page.screenshot({ path: `${this.screenshotsDir}/01-login-filled.png`, fullPage: true });

        // Click submit
        if (pageInfo.hasSubmitButton) {
          console.log('  Clicking submit button...');
          await this.page.click('button[type="submit"]');
          
          // Wait for navigation
          await this.page.waitForTimeout(5000);
          
          const currentUrl = this.page.url();
          console.log(`  Current URL after login: ${currentUrl}`);
          
          result.redirectUrl = currentUrl;
          result.loginSuccess = currentUrl.includes('/console') || currentUrl.includes('/dashboard');
        }
      }

      result.loadTime = Date.now() - startTime;
      result.status = pageInfo.hasEmailInput && pageInfo.hasPasswordInput ? 'passed' : 'failed';
      
      if (result.status === 'passed') {
        console.log('  ✅ Login page loaded successfully');
      } else {
        console.log('  ❌ Login form not found');
        result.errors.push('Login form elements missing');
      }

    } catch (error) {
      result.status = 'error';
      result.errors.push(error.message);
      console.log(`  ❌ Error: ${error.message}`);
    }

    this.results.push(result);
    return result;
  }

  async testConsolePage(path, name, index) {
    console.log(`\n📄 Testing ${name} (${path})...`);
    const result = this.createResult(name, path);
    const startTime = Date.now();

    // Collect logs for this page
    const pageConsoleLogs = [];
    const pageApiCalls = [];
    const pageApiErrors = [];

    this.page.on('console', msg => {
      const log = {
        type: msg.type(),
        text: msg.text(),
        page: name
      };
      pageConsoleLogs.push(log);
      this.allConsoleLogs.push(log);
    });

    this.page.on('pageerror', error => {
      const log = {
        type: 'pageerror',
        text: error.message,
        page: name
      };
      pageConsoleLogs.push(log);
      this.allConsoleLogs.push(log);
    });

    this.page.on('response', response => {
      const url = response.url();
      const status = response.status();
      const call = { url, status, page: name };
      pageApiCalls.push(call);
      this.allApiCalls.push(call);
      
      if (status >= 400) {
        pageApiErrors.push({ url, status });
      }
    });

    try {
      // Navigate to page
      await this.page.goto(`${CONFIG.baseUrl}${path}`, { 
        waitUntil: 'networkidle0',
        timeout: 30000 
      });

      // Wait for React to potentially load
      await this.page.waitForTimeout(3000);

      // Check page state
      const pageState = await this.page.evaluate(() => {
        const text = document.body.innerText.toLowerCase();
        const loadingIndicators = [
          'loading', '加载中', '请稍候', 'please wait',
          'spinner', 'progress', '初始化'
        ];
        
        return {
          title: document.title,
          url: window.location.href,
          bodyLength: document.body.innerText.length,
          has404: text.includes('404') || text.includes('not found') || text.includes('找不到页面'),
          hasError: text.includes('error') || text.includes('错误') || text.includes('failed'),
          hasCrash: text.includes('crashed') || text.includes('something went wrong') || text.includes('崩溃'),
          isLoading: loadingIndicators.some(ind => text.includes(ind)),
          hasReactRoot: !!document.getElementById('root'),
          hasAppDiv: !!document.querySelector('[data-reactroot]') || !!document.querySelector('#app'),
          firstH1: document.querySelector('h1')?.innerText || 'No H1 found'
        };
      });

      result.loadTime = Date.now() - startTime;
      result.contentLength = pageState.bodyLength;
      result.pageState = pageState;
      result.consoleErrors = pageConsoleLogs.filter(l => l.type === 'error' || l.type === 'pageerror');
      result.apiCalls = pageApiCalls;
      result.apiErrors = pageApiErrors;

      console.log(`  Title: ${pageState.title}`);
      console.log(`  Content length: ${pageState.bodyLength}`);
      console.log(`  Has React root: ${pageState.hasReactRoot}`);
      console.log(`  First H1: ${pageState.firstH1}`);

      // Take screenshot
      const screenshotPath = `${this.screenshotsDir}/${String(index).padStart(2, '0')}-${name.toLowerCase().replace(/\s+/g, '-')}.png`;
      await this.page.screenshot({ path: screenshotPath, fullPage: true });
      result.screenshot = screenshotPath;

      // Determine status
      if (pageState.has404) {
        result.status = 'failed';
        result.errors.push('404 - Page not found');
        console.log('  ❌ 404 Error');
      } else if (pageState.hasCrash) {
        result.status = 'failed';
        result.errors.push('Page crashed');
        console.log('  ❌ Page crashed');
      } else if (pageState.bodyLength < 50) {
        result.status = 'failed';
        result.errors.push('Page has insufficient content');
        console.log('  ❌ Insufficient content');
      } else if (pageState.isLoading) {
        result.status = 'warning';
        result.errors.push('Page appears to still be loading');
        console.log('  ⚠️ Still loading');
      } else if (result.consoleErrors.length > 0 || pageApiErrors.length > 0) {
        result.status = 'warning';
        if (result.consoleErrors.length > 0) {
          result.errors.push(`${result.consoleErrors.length} console errors`);
        }
        if (pageApiErrors.length > 0) {
          result.errors.push(`${pageApiErrors.length} API errors`);
        }
        console.log(`  ⚠️ ${result.errors.join(', ')}`);
      } else {
        result.status = 'passed';
        console.log(`  ✅ Loaded successfully`);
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
    report += '      GAAS PLATFORM - DETAILED BROWSER TEST REPORT\n';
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
      
      if (result.pageState) {
        report += `   Page Title: ${result.pageState.title}\n`;
        report += `   Has React Root: ${result.pageState.hasReactRoot}\n`;
      }
      
      if (result.loginSuccess !== undefined) {
        report += `   Login Success: ${result.loginSuccess}\n`;
        if (result.redirectUrl) {
          report += `   Redirect URL: ${result.redirectUrl}\n`;
        }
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

    // API Errors Summary
    const allApiErrors = this.results.flatMap(r => r.apiErrors || []);
    if (allApiErrors.length > 0) {
      report += '\n\n🔴 API ERRORS SUMMARY\n';
      report += '-'.repeat(80) + '\n';
      
      const grouped = {};
      allApiErrors.forEach(err => {
        const key = `[${err.status}] ${err.url}`;
        grouped[key] = (grouped[key] || 0) + 1;
      });
      
      Object.entries(grouped).forEach(([key, count]) => {
        report += `  ${key}${count > 1 ? ` (${count} occurrences)` : ''}\n`;
      });
    }

    // Console Errors Summary
    const allConsoleErrors = this.results.flatMap(r => r.consoleErrors || []);
    if (allConsoleErrors.length > 0) {
      report += '\n\n🟡 CONSOLE ERRORS SUMMARY\n';
      report += '-'.repeat(80) + '\n';
      
      const uniqueErrors = [...new Map(allConsoleErrors.map(e => [e.text, e])).values()];
      uniqueErrors.slice(0, 20).forEach(err => {
        report += `  [${err.page}] ${err.text.substring(0, 100)}${err.text.length > 100 ? '...' : ''}\n`;
      });
      
      if (uniqueErrors.length > 20) {
        report += `  ... and ${uniqueErrors.length - 20} more unique errors\n`;
      }
    }

    report += '\n' + '='.repeat(80) + '\n';
    report += '                    END OF DETAILED TEST REPORT\n';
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
  const tester = new DetailedTester();
  
  try {
    console.log('🚀 Starting GAAS Platform Detailed Browser Test');
    console.log('=' .repeat(60));
    
    await tester.init();
    
    // Test login
    await tester.testLogin();
    
    // Test console pages
    let index = 2;
    for (const page of PAGES_TO_TEST.slice(1)) {
      await tester.testConsolePage(page.path, page.name, index++);
    }
    
    // Generate report
    const report = tester.generateReport();
    console.log(report);
    
    // Save report
    const reportPath = '/tmp/gaas-detailed-test-report.txt';
    fs.writeFileSync(reportPath, report);
    console.log(`\n📄 Report saved to: ${reportPath}`);
    
  } catch (error) {
    console.error('Test failed:', error);
  } finally {
    await tester.cleanup();
  }
}

main();
