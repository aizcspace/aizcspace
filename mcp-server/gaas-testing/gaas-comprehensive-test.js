#!/usr/bin/env node
/**
 * GAAS Platform Comprehensive Browser Test
 * Tests 9 console pages with full authentication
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
  screenshotDir: '/tmp/gaas-test-screenshots'
};

// Ensure screenshot directory exists
if (!fs.existsSync(CONFIG.screenshotDir)) {
  fs.mkdirSync(CONFIG.screenshotDir, { recursive: true });
}

// Pages to test
const PAGES = [
  { path: '/auth/login', name: 'Login Page', requiresAuth: false },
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
    this.allConsoleErrors = [];
    this.allApiErrors = [];
  }

  async init() {
    console.log('🚀 Initializing browser...');
    this.browser = await puppeteer.launch({
      headless: CONFIG.headless,
      args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage']
    });
    this.page = await this.browser.newPage();
    await this.page.setViewport({ width: 1920, height: 1080 });
    
    // Enable console and network logging
    this.page.on('console', msg => {
      const type = msg.type();
      const text = msg.text();
      if (type === 'error') {
        this.allConsoleErrors.push({ type, text, page: this.currentPageName });
      }
    });

    this.page.on('pageerror', error => {
      this.allConsoleErrors.push({ 
        type: 'pageerror', 
        text: error.message, 
        page: this.currentPageName 
      });
    });

    this.page.on('response', response => {
      const status = response.status();
      if (status >= 400) {
        this.allApiErrors.push({
          url: response.url(),
          status,
          statusText: response.statusText(),
          page: this.currentPageName
        });
      }
    });
  }

  async login() {
    console.log('\n🔐 Testing Login Page...');
    const startTime = Date.now();
    
    try {
      await this.page.goto(`${CONFIG.baseUrl}/auth/login`, { 
        waitUntil: 'networkidle0',
        timeout: 30000 
      });

      // Check if already logged in
      const currentUrl = this.page.url();
      if (currentUrl.includes('/console')) {
        console.log('  ✅ Already logged in');
        return { success: true, alreadyLoggedIn: true };
      }

      // Fill in credentials
      await this.page.waitForSelector('input[type="email"], input[name="email"]', { timeout: 10000 });
      await this.page.type('input[type="email"], input[name="email"]', CONFIG.credentials.email);
      
      await this.page.type('input[type="password"], input[name="password"]', CONFIG.credentials.password);

      // Click login button
      await Promise.all([
        this.page.waitForNavigation({ waitUntil: 'networkidle0', timeout: 30000 }),
        this.page.click('button[type="submit"]')
      ]);

      const url = this.page.url();
      const success = url.includes('/console') || url.includes('/dashboard');
      
      const result = {
        name: 'Login',
        path: '/auth/login',
        status: success ? 'passed' : 'failed',
        loadTime: Date.now() - startTime,
        errors: success ? [] : ['Login failed - redirect did not occur'],
        url: url
      };

      console.log(`  ${success ? '✅' : '❌'} Login ${success ? 'successful' : 'failed'}`);
      
      // Screenshot
      await this.page.screenshot({ 
        path: `${CONFIG.screenshotDir}/01-login.png`, 
        fullPage: true 
      });

      return { success, result };
    } catch (error) {
      console.log(`  ❌ Login error: ${error.message}`);
      return { success: false, error: error.message };
    }
  }

  async testPage(pageConfig) {
    this.currentPageName = pageConfig.name;
    const startTime = Date.now();
    const result = {
      name: pageConfig.name,
      path: pageConfig.path,
      status: 'pending',
      loadTime: 0,
      contentLength: 0,
      errors: [],
      consoleErrors: [],
      apiErrors: [],
      screenshot: null,
      url: null
    };

    try {
      console.log(`\n📄 Testing: ${pageConfig.name} (${pageConfig.path})`);

      // Navigate to page
      await this.page.goto(`${CONFIG.baseUrl}${pageConfig.path}`, { 
        waitUntil: 'networkidle0',
        timeout: 30000 
      });

      // Wait for page to stabilize
      await this.page.waitForTimeout(3000);

      const url = this.page.url();
      result.url = url;

      // Get page content info
      const pageInfo = await this.page.evaluate(() => {
        const text = document.body.innerText || '';
        return {
          title: document.title,
          contentLength: text.length,
          has404: text.toLowerCase().includes('404') || 
                  text.toLowerCase().includes('not found') || 
                  text.toLowerCase().includes('找不到'),
          hasError: text.toLowerCase().includes('error') || 
                    text.toLowerCase().includes('错误') || 
                    text.toLowerCase().includes('failed'),
          hasCrash: text.toLowerCase().includes('crashed') || 
                    text.toLowerCase().includes('崩溃') || 
                    text.toLowerCase().includes('something went wrong'),
          hasContent: text.length > 200,
          headings: Array.from(document.querySelectorAll('h1, h2, h3')).map(h => h.innerText).slice(0, 5)
        };
      });

      result.contentLength = pageInfo.contentLength;

      // Collect errors for this page
      const pageConsoleErrors = this.allConsoleErrors.filter(e => e.page === pageConfig.name);
      const pageApiErrors = this.allApiErrors.filter(e => e.page === pageConfig.name);
      
      result.consoleErrors = pageConsoleErrors;
      result.apiErrors = pageApiErrors;

      // Determine status
      if (pageInfo.has404) {
        result.status = 'failed';
        result.errors.push('404 - Page not found');
      } else if (pageInfo.hasCrash) {
        result.status = 'failed';
        result.errors.push('Page crashed');
      } else if (!pageInfo.hasContent) {
        result.status = 'failed';
        result.errors.push('Insufficient content (less than 200 chars)');
      } else if (pageConsoleErrors.length > 0 || pageApiErrors.length > 0) {
        result.status = 'warning';
        if (pageConsoleErrors.length > 0) {
          result.errors.push(`${pageConsoleErrors.length} console errors`);
        }
        if (pageApiErrors.length > 0) {
          result.errors.push(`${pageApiErrors.length} API errors`);
        }
      } else {
        result.status = 'passed';
      }

      result.loadTime = Date.now() - startTime;

      // Take screenshot
      const screenshotName = pageConfig.name.toLowerCase().replace(/\s+/g, '-');
      const screenshotPath = `${CONFIG.screenshotDir}/${screenshotName}.png`;
      await this.page.screenshot({ path: screenshotPath, fullPage: true });
      result.screenshot = screenshotPath;

      console.log(`  ${result.status === 'passed' ? '✅' : result.status === 'warning' ? '⚠️' : '❌'} ${pageConfig.name}: ${result.status.toUpperCase()}`);
      console.log(`     Load time: ${result.loadTime}ms`);
      console.log(`     Content: ${result.contentLength} chars`);
      console.log(`     Title: ${pageInfo.title}`);
      
      if (result.errors.length > 0) {
        console.log(`     Issues: ${result.errors.join(', ')}`);
      }

      this.results.push(result);
      return result;

    } catch (error) {
      result.status = 'error';
      result.errors.push(`Exception: ${error.message}`);
      result.loadTime = Date.now() - startTime;
      
      console.log(`  🚨 ${pageConfig.name}: ERROR - ${error.message}`);
      
      this.results.push(result);
      return result;
    }
  }

  generateReport() {
    const passed = this.results.filter(r => r.status === 'passed').length;
    const failed = this.results.filter(r => r.status === 'failed').length;
    const warning = this.results.filter(r => r.status === 'warning').length;
    const error = this.results.filter(r => r.status === 'error').length;

    let report = `
╔══════════════════════════════════════════════════════════════════════════════╗
║           GAAS PLATFORM - COMPREHENSIVE BROWSER TEST REPORT                  ║
╚══════════════════════════════════════════════════════════════════════════════╝

📊 TEST SUMMARY
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
Test Date: ${new Date().toLocaleString()}
Base URL: ${CONFIG.baseUrl}
Test User: ${CONFIG.credentials.email}
Total Pages Tested: ${this.results.length}

┌─────────────────────────────────────────────────────────────────────────────┐
│  Status          │  Count  │  Percentage                                     │
├─────────────────────────────────────────────────────────────────────────────┤
│  ✅ PASSED       │   ${passed.toString().padStart(2)}    │  ${((passed/this.results.length)*100).toFixed(1)}%                                        │
│  ⚠️  WARNING     │   ${warning.toString().padStart(2)}    │  ${((warning/this.results.length)*100).toFixed(1)}%                                        │
│  ❌ FAILED       │   ${failed.toString().padStart(2)}    │  ${((failed/this.results.length)*100).toFixed(1)}%                                        │
│  🚨 ERROR        │   ${error.toString().padStart(2)}    │  ${((error/this.results.length)*100).toFixed(1)}%                                        │
└─────────────────────────────────────────────────────────────────────────────┘

`;

    // Detailed Results
    report += `📋 DETAILED RESULTS
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n`;
    
    this.results.forEach((r, index) => {
      const icon = r.status === 'passed' ? '✅' : r.status === 'warning' ? '⚠️' : r.status === 'failed' ? '❌' : '🚨';
      report += `${index + 1}. ${icon} ${r.name}\n`;
      report += `   Path: ${r.path}\n`;
      report += `   Status: ${r.status.toUpperCase()}\n`;
      report += `   Load Time: ${r.loadTime}ms\n`;
      report += `   Content Length: ${r.contentLength} characters\n`;
      report += `   Screenshot: ${r.screenshot}\n`;
      
      if (r.errors.length > 0) {
        report += `   Issues:\n`;
        r.errors.forEach(e => report += `     - ${e}\n`);
      }
      
      if (r.apiErrors.length > 0) {
        report += `   API Errors (${r.apiErrors.length}):\n`;
        r.apiErrors.forEach(e => {
          report += `     • ${e.status} ${e.url.substring(0, 80)}${e.url.length > 80 ? '...' : ''}\n`;
        });
      }
      
      if (r.consoleErrors.length > 0) {
        report += `   Console Errors (${r.consoleErrors.length}):\n`;
        r.consoleErrors.slice(0, 3).forEach(e => {
          report += `     • ${e.text.substring(0, 100)}${e.text.length > 100 ? '...' : ''}\n`;
        });
        if (r.consoleErrors.length > 3) {
          report += `     ... and ${r.consoleErrors.length - 3} more\n`;
        }
      }
      
      report += `\n`;
    });

    // API Errors Summary
    if (this.allApiErrors.length > 0) {
      report += `\n🔴 API ERRORS SUMMARY
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n`;
      const uniqueApiErrors = [...new Map(this.allApiErrors.map(e => [e.url, e])).values()];
      uniqueApiErrors.forEach(e => {
        report += `  • [${e.status}] ${e.url}\n`;
        report += `    Page: ${e.page}\n`;
      });
      report += `\n`;
    }

    // Console Errors Summary
    if (this.allConsoleErrors.length > 0) {
      report += `\n🟡 CONSOLE ERRORS SUMMARY
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n`;
      const uniqueConsoleErrors = [...new Map(this.allConsoleErrors.map(e => [e.text, e])).values()];
      uniqueConsoleErrors.slice(0, 10).forEach(e => {
        report += `  • [${e.type}] ${e.text.substring(0, 120)}${e.text.length > 120 ? '...' : ''}\n`;
        report += `    Page: ${e.page}\n`;
      });
      if (uniqueConsoleErrors.length > 10) {
        report += `  ... and ${uniqueConsoleErrors.length - 10} more unique errors\n`;
      }
      report += `\n`;
    }

    // Screenshots
    report += `\n📸 SCREENSHOTS
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n`;
    this.results.forEach(r => {
      if (r.screenshot) {
        report += `  • ${r.name}: ${r.screenshot}\n`;
      }
    });

    // Recommendations
    report += `\n\n💡 RECOMMENDATIONS
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n`;
    
    if (failed > 0) {
      report += `  ⚠️  ${failed} page(s) failed - Review failed pages immediately\n`;
    }
    if (warning > 0) {
      report += `  ⚠️  ${warning} page(s) have warnings - Check console and API errors\n`;
    }
    if (this.allApiErrors.length > 0) {
      report += `  ⚠️  ${this.allApiErrors.length} API error(s) detected - Verify backend services\n`;
    }
    if (this.allConsoleErrors.length > 0) {
      report += `  ⚠️  ${this.allConsoleErrors.length} console error(s) found - Check frontend code\n`;
    }
    if (passed === this.results.length) {
      report += `  ✅ All tests passed! System is healthy.\n`;
    }

    report += `\n═══════════════════════════════════════════════════════════════════════════════\n`;
    report += `                    END OF TEST REPORT\n`;
    report += `═══════════════════════════════════════════════════════════════════════════════\n`;

    return report;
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
  console.log('║     GAAS PLATFORM - COMPREHENSIVE BROWSER AUTOMATED TEST                     ║');
  console.log('║     Target: https://www.aizcspace.com                                        ║');
  console.log('╚══════════════════════════════════════════════════════════════════════════════╝');

  const tester = new ComprehensiveTester();
  
  try {
    await tester.init();
    
    // Test login first
    const loginResult = await tester.login();
    if (!loginResult.success) {
      console.log('\n❌ Login failed - aborting tests');
      process.exit(1);
    }

    // Test all pages
    for (const pageConfig of PAGES) {
      if (pageConfig.requiresAuth) {
        await tester.testPage(pageConfig);
      }
    }

    // Generate and display report
    const report = tester.generateReport();
    console.log(report);

    // Save report to file
    const reportPath = '/tmp/gaas-comprehensive-test-report.txt';
    fs.writeFileSync(reportPath, report);
    console.log(`\n📄 Full report saved to: ${reportPath}`);

    // Summary
    const passed = tester.results.filter(r => r.status === 'passed').length;
    const failed = tester.results.filter(r => r.status === 'failed' || r.status === 'error').length;
    
    console.log(`\n📊 FINAL SUMMARY: ${passed} passed, ${failed} failed out of ${tester.results.length} pages`);
    
    process.exit(failed > 0 ? 1 : 0);

  } catch (error) {
    console.error('\n🚨 Fatal error:', error);
    process.exit(1);
  } finally {
    await tester.cleanup();
  }
}

main();
