#!/usr/bin/env node
/**
 * GAAS Platform Comprehensive Browser Test
 * Tests 9 console pages on https://www.aizcspace.com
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

// Pages to test
const PAGES_TO_TEST = [
  { path: '/login', name: 'Login Page', requiresAuth: false },
  { path: '/console/dashboard', name: 'Dashboard', requiresAuth: true },
  { path: '/console/workflows', name: 'Workflows', requiresAuth: true },
  { path: '/console/knowledge', name: 'Knowledge Base', requiresAuth: true },
  { path: '/console/ai-model-market', name: 'AI Model Market', requiresAuth: true },
  { path: '/console/projects', name: 'Projects', requiresAuth: true },
  { path: '/console/billing', name: 'Billing', requiresAuth: true },
  { path: '/console/wallet', name: 'Wallet', requiresAuth: true },
  { path: '/console/personal-settings', name: 'Personal Settings', requiresAuth: true }
];

class ComprehensiveTester {
  constructor() {
    this.browser = null;
    this.page = null;
    this.results = [];
    this.startTime = Date.now();
  }

  async init() {
    console.log('🚀 Initializing browser...');
    this.browser = await puppeteer.launch({
      headless: CONFIG.headless,
      args: [
        '--no-sandbox',
        '--disable-setuid-sandbox',
        '--disable-dev-shm-usage',
        '--disable-gpu',
        '--window-size=1920,1080'
      ]
    });
    this.page = await this.browser.newPage();
    await this.page.setViewport({ width: 1920, height: 1080 });
    
    // Enable console and network logging
    this.consoleLogs = [];
    this.networkLogs = [];
    
    this.page.on('console', msg => {
      this.consoleLogs.push({
        type: msg.type(),
        text: msg.text(),
        timestamp: new Date().toISOString()
      });
    });

    this.page.on('pageerror', error => {
      this.consoleLogs.push({
        type: 'pageerror',
        text: error.message,
        stack: error.stack,
        timestamp: new Date().toISOString()
      });
    });

    this.page.on('response', response => {
      this.networkLogs.push({
        url: response.url(),
        status: response.status(),
        statusText: response.statusText(),
        timestamp: new Date().toISOString()
      });
    });

    console.log('✅ Browser initialized\n');
  }

  async login() {
    console.log('🔐 Attempting login...');
    const loginStartTime = Date.now();
    
    try {
      await this.page.goto(`${CONFIG.baseUrl}/login`, { 
        waitUntil: 'networkidle0',
        timeout: 30000 
      });

      // Check if already logged in
      const currentUrl = this.page.url();
      if (currentUrl.includes('/console')) {
        console.log('✅ Already logged in\n');
        return { success: true, loadTime: Date.now() - loginStartTime };
      }

      // Wait for page to fully load and check for various login form selectors
      await this.page.waitForTimeout(3000);
      
      // Try multiple possible selectors for email input
      const emailSelectors = [
        'input[type="email"]',
        'input[name="email"]',
        'input[id="email"]',
        'input[placeholder*="email" i]',
        'input[placeholder*="邮箱"]',
        'input[inputmode="email"]'
      ];
      
      let emailInput = null;
      for (const selector of emailSelectors) {
        emailInput = await this.page.$(selector);
        if (emailInput) {
          console.log(`   Found email input: ${selector}`);
          break;
        }
      }

      if (!emailInput) {
        // Take screenshot to debug
        await this.page.screenshot({ path: '/tmp/login-debug.png', fullPage: true });
        console.log('   Screenshot saved to /tmp/login-debug.png');
        
        // Get page HTML for debugging
        const html = await this.page.content();
        fs.writeFileSync('/tmp/login-debug.html', html);
        console.log('   HTML saved to /tmp/login-debug.html');
        
        throw new Error('Could not find email input field');
      }

      // Fill email
      await this.page.type(emailSelectors.find(s => this.page.$(s) !== null) || 'input[type="email"]', CONFIG.credentials.email);
      
      // Find and fill password
      const passwordSelectors = [
        'input[type="password"]',
        'input[name="password"]',
        'input[id="password"]'
      ];
      
      let passwordSelector = null;
      for (const selector of passwordSelectors) {
        const el = await this.page.$(selector);
        if (el) {
          passwordSelector = selector;
          break;
        }
      }
      
      if (!passwordSelector) {
        throw new Error('Could not find password input field');
      }
      
      await this.page.type(passwordSelector, CONFIG.credentials.password);

      // Find and click login button
      const buttonSelectors = [
        'button[type="submit"]',
        'button:has-text("Login")',
        'button:has-text("登录")',
        'button:has-text("Sign in")',
        'button.primary',
        'input[type="submit"]'
      ];
      
      let loginButton = null;
      for (const selector of buttonSelectors) {
        try {
          loginButton = await this.page.$(selector);
          if (loginButton) break;
        } catch (e) {}
      }

      if (!loginButton) {
        throw new Error('Could not find login button');
      }

      // Click login and wait for navigation
      await Promise.all([
        this.page.waitForNavigation({ waitUntil: 'networkidle0', timeout: 30000 }).catch(() => {}),
        loginButton.click()
      ]);

      const url = this.page.url();
      const success = url.includes('/console') || url.includes('/dashboard');
      
      console.log(`${success ? '✅' : '❌'} Login ${success ? 'successful' : 'failed'} (${Date.now() - loginStartTime}ms)`);
      console.log(`   Final URL: ${url}\n`);
      
      return { 
        success, 
        loadTime: Date.now() - loginStartTime,
        finalUrl: url
      };
    } catch (error) {
      console.log(`❌ Login error: ${error.message}\n`);
      return { success: false, error: error.message };
    }
  }

  async testPage(pageConfig) {
    const { path: pagePath, name, requiresAuth } = pageConfig;
    const startTime = Date.now();
    
    console.log(`📄 Testing: ${name} (${pagePath})`);
    
    const result = {
      name,
      path: pagePath,
      status: 'PENDING',
      loadTime: 0,
      contentLength: 0,
      consoleErrors: [],
      apiErrors: [],
      screenshot: null,
      issues: [],
      finalUrl: null
    };

    try {
      // Clear previous logs for this page
      const pageConsoleLogs = [];
      const pageNetworkLogs = [];
      
      const consoleHandler = msg => {
        if (msg.type() === 'error') {
          pageConsoleLogs.push({
            type: msg.type(),
            text: msg.text()
          });
        }
      };
      
      const responseHandler = response => {
        if (response.status() >= 400) {
          pageNetworkLogs.push({
            url: response.url(),
            status: response.status(),
            statusText: response.statusText()
          });
        }
      };

      this.page.on('console', consoleHandler);
      this.page.on('response', responseHandler);

      // Navigate to page
      await this.page.goto(`${CONFIG.baseUrl}${pagePath}`, { 
        waitUntil: 'networkidle0',
        timeout: 30000 
      });

      // Wait for page to stabilize
      await this.page.waitForTimeout(2000);

      // Remove handlers
      this.page.off('console', consoleHandler);
      this.page.off('response', responseHandler);

      // Get page info
      const pageInfo = await this.page.evaluate(() => {
        const text = document.body.innerText || '';
        const html = document.body.innerHTML || '';
        return {
          title: document.title,
          contentLength: text.length,
          htmlLength: html.length,
          has404: text.toLowerCase().includes('404') || 
                  text.toLowerCase().includes('not found') || 
                  text.toLowerCase().includes('找不到') ||
                  text.toLowerCase().includes('page not found'),
          hasError: text.toLowerCase().includes('error') || 
                    text.toLowerCase().includes('错误') || 
                    text.toLowerCase().includes('failed') ||
                    text.toLowerCase().includes('something went wrong'),
          hasCrash: text.toLowerCase().includes('crashed') || 
                    text.toLowerCase().includes('崩溃') ||
                    text.toLowerCase().includes('unexpected error'),
          hasContent: text.length > 100,
          hasLoginForm: document.querySelector('input[type="password"]') !== null
        };
      });

      result.finalUrl = this.page.url();
      result.contentLength = pageInfo.contentLength;
      result.consoleErrors = pageConsoleLogs;
      result.apiErrors = pageNetworkLogs;
      result.loadTime = Date.now() - startTime;

      // Determine status
      if (pageInfo.has404) {
        result.status = 'FAIL';
        result.issues.push('404 - Page not found');
      } else if (pageInfo.hasCrash) {
        result.status = 'FAIL';
        result.issues.push('Page crashed');
      } else if (!pageInfo.hasContent) {
        result.status = 'FAIL';
        result.issues.push('Page has no content');
      } else if (requiresAuth && pageInfo.hasLoginForm) {
        result.status = 'FAIL';
        result.issues.push('Redirected to login - authentication failed');
      } else if (pageConsoleLogs.length > 0 || pageNetworkLogs.length > 0) {
        result.status = 'WARNING';
        if (pageConsoleLogs.length > 0) {
          result.issues.push(`${pageConsoleLogs.length} console errors`);
        }
        if (pageNetworkLogs.length > 0) {
          result.issues.push(`${pageNetworkLogs.length} API errors`);
        }
      } else {
        result.status = 'PASS';
      }

      // Take screenshot
      const screenshotName = name.replace(/\s+/g, '-').toLowerCase();
      const screenshotPath = `${CONFIG.screenshotDir}/${screenshotName}.png`;
      await this.page.screenshot({ path: screenshotPath, fullPage: true });
      result.screenshot = screenshotPath;

      console.log(`   Status: ${result.status} (${result.loadTime}ms)`);
      console.log(`   Content: ${result.contentLength} chars`);
      if (result.issues.length > 0) {
        console.log(`   Issues: ${result.issues.join(', ')}`);
      }
      console.log('');

    } catch (error) {
      result.status = 'FAIL';
      result.loadTime = Date.now() - startTime;
      result.issues.push(`Error: ${error.message}`);
      console.log(`   Status: FAIL - ${error.message}\n`);
    }

    this.results.push(result);
    return result;
  }

  async runAllTests() {
    console.log('╔════════════════════════════════════════════════════════════╗');
    console.log('║     GAAS Platform Comprehensive Browser Test               ║');
    console.log('║     URL: https://www.aizcspace.com                         ║');
    console.log('╚════════════════════════════════════════════════════════════╝\n');

    // Initialize browser
    await this.init();

    // Test login page first (without auth)
    const loginResult = await this.testPage(PAGES_TO_TEST[0]);
    
    // Perform login
    const loginAttempt = await this.login();
    
    if (!loginAttempt.success) {
      console.log('❌ Cannot proceed with authenticated tests - login failed\n');
    }

    // Test remaining pages
    for (let i = 1; i < PAGES_TO_TEST.length; i++) {
      await this.testPage(PAGES_TO_TEST[i]);
    }

    // Generate report
    await this.generateReport();

    // Cleanup
    await this.cleanup();
  }

  async generateReport() {
    const reportPath = '/tmp/gaas-comprehensive-test-report.txt';
    const totalTime = Date.now() - this.startTime;
    
    const passed = this.results.filter(r => r.status === 'PASS').length;
    const failed = this.results.filter(r => r.status === 'FAIL').length;
    const warnings = this.results.filter(r => r.status === 'WARNING').length;

    let report = '';
    report += '╔══════════════════════════════════════════════════════════════════════╗\n';
    report += '║           GAAS PLATFORM COMPREHENSIVE TEST REPORT                    ║\n';
    report += '╠══════════════════════════════════════════════════════════════════════╣\n';
    report += `║  URL: https://www.aizcspace.com                                      ║\n`;
    report += `║  Date: ${new Date().toLocaleString()}                              ║\n`;
    report += `║  Total Time: ${(totalTime / 1000).toFixed(2)}s                                              ║\n`;
    report += '╠══════════════════════════════════════════════════════════════════════╣\n';
    report += `║  RESULTS SUMMARY                                                     ║\n`;
    report += `║    ✅ PASS:     ${passed.toString().padStart(2)} pages                                          ║\n`;
    report += `║    ⚠️  WARNING: ${warnings.toString().padStart(2)} pages                                          ║\n`;
    report += `║    ❌ FAIL:     ${failed.toString().padStart(2)} pages                                          ║\n`;
    report += `║    ─────────────────────────────────                                 ║\n`;
    report += `║    TOTAL:      ${this.results.length.toString().padStart(2)} pages                                          ║\n`;
    report += '╚══════════════════════════════════════════════════════════════════════╝\n\n';

    // Detailed results
    report += 'DETAILED RESULTS:\n';
    report += '═════════════════\n\n';

    for (const result of this.results) {
      const icon = result.status === 'PASS' ? '✅' : result.status === 'WARNING' ? '⚠️' : '❌';
      report += `${icon} ${result.name}\n`;
      report += `   Path: ${result.path}\n`;
      report += `   Status: ${result.status}\n`;
      report += `   Load Time: ${result.loadTime}ms\n`;
      report += `   Content Length: ${result.contentLength} chars\n`;
      report += `   Final URL: ${result.finalUrl}\n`;
      
      if (result.consoleErrors.length > 0) {
        report += `   Console Errors: ${result.consoleErrors.length}\n`;
        result.consoleErrors.slice(0, 3).forEach(err => {
          report += `     - ${err.text.substring(0, 80)}${err.text.length > 80 ? '...' : ''}\n`;
        });
      }
      
      if (result.apiErrors.length > 0) {
        report += `   API Errors: ${result.apiErrors.length}\n`;
        result.apiErrors.slice(0, 3).forEach(err => {
          report += `     - ${err.status} ${err.url.substring(0, 60)}${err.url.length > 60 ? '...' : ''}\n`;
        });
      }
      
      if (result.issues.length > 0) {
        report += `   Issues: ${result.issues.join('; ')}\n`;
      }
      
      report += `   Screenshot: ${result.screenshot}\n`;
      report += '\n';
    }

    // API Errors Summary
    const allApiErrors = this.results.flatMap(r => r.apiErrors);
    if (allApiErrors.length > 0) {
      report += '\nAPI ERRORS SUMMARY:\n';
      report += '══════════════════\n';
      const uniqueErrors = [...new Map(allApiErrors.map(e => [`${e.status} ${e.url}`, e])).values()];
      uniqueErrors.forEach(err => {
        report += `  ${err.status} ${err.statusText}\n`;
        report += `    URL: ${err.url}\n`;
      });
      report += '\n';
    }

    // Console Errors Summary
    const allConsoleErrors = this.results.flatMap(r => r.consoleErrors);
    if (allConsoleErrors.length > 0) {
      report += '\nCONSOLE ERRORS SUMMARY:\n';
      report += '══════════════════════\n';
      const uniqueErrors = [...new Map(allConsoleErrors.map(e => [e.text, e])).values()];
      uniqueErrors.slice(0, 10).forEach(err => {
        report += `  [${err.type}] ${err.text.substring(0, 100)}${err.text.length > 100 ? '...' : ''}\n`;
      });
      report += '\n';
    }

    // Screenshots list
    report += '\nSCREENSHOTS:\n';
    report += '═══════════\n';
    this.results.forEach(r => {
      report += `  ${r.name}: ${r.screenshot}\n`;
    });

    fs.writeFileSync(reportPath, report);
    console.log(report);
    console.log(`\n📄 Full report saved to: ${reportPath}`);
  }

  async cleanup() {
    if (this.browser) {
      await this.browser.close();
    }
    console.log('\n✅ Test completed');
  }
}

// Run tests
const tester = new ComprehensiveTester();
tester.runAllTests().catch(error => {
  console.error('Test failed:', error);
  process.exit(1);
});
