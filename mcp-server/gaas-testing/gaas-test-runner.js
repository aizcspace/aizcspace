#!/usr/bin/env node
/**
 * GAAS Platform Comprehensive Browser Test
 * Tests 9 console pages and generates detailed report
 */

const puppeteer = require('puppeteer');

// Configuration
const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
  credentials: {
    email: 'huhuimike1985@gmail.com',
    password: process.env.TEST_USER_PASSWORD || 'your-test-password'
  },
  headless: true
};

// Pages to test
const PAGES = [
  { path: '/auth/login', name: 'Login Page' },
  { path: '/console/dashboard', name: 'Dashboard' },
  { path: '/console/workflows', name: 'Workflows' },
  { path: '/console/knowledge', name: 'Knowledge Base' },
  { path: '/console/ai-model-market', name: 'AI Model Market' },
  { path: '/console/projects', name: 'Projects' },
  { path: '/console/billing', name: 'Billing' },
  { path: '/console/wallet', name: 'Wallet' },
  { path: '/console/personal-settings', name: 'Personal Settings' }
];

class GAASTestRunner {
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
    
    // Enable request/response logging
    await this.page.setRequestInterception(true);
    this.page.on('request', request => {
      request.continue();
    });
  }

  async testPage(path, name) {
    const startTime = Date.now();
    const result = {
      name,
      path,
      fullUrl: `${CONFIG.baseUrl}${path}`,
      status: 'PENDING',
      loadTime: 0,
      contentLength: 0,
      errors: [],
      consoleErrors: [],
      apiErrors: [],
      screenshot: null,
      httpStatus: null,
      hasContent: false,
      pageTitle: ''
    };

    console.log(`\n📄 Testing: ${name} (${path})`);

    try {
      // Setup error listeners for this page
      const consoleErrors = [];
      const apiErrors = [];
      
      this.page.on('console', msg => {
        if (msg.type() === 'error') {
          const errorInfo = {
            type: 'console',
            text: msg.text(),
            page: name,
            timestamp: new Date().toISOString()
          };
          consoleErrors.push(errorInfo);
          this.allConsoleErrors.push(errorInfo);
        }
      });

      this.page.on('pageerror', error => {
        const errorInfo = {
          type: 'pageerror',
          text: error.message,
          stack: error.stack,
          page: name,
          timestamp: new Date().toISOString()
        };
        consoleErrors.push(errorInfo);
        this.allConsoleErrors.push(errorInfo);
      });

      this.page.on('response', async response => {
        const status = response.status();
        const url = response.url();
        
        // Only log API calls (not static assets)
        if (url.includes('/api/') || url.includes('/auth/') || url.includes('/v1/')) {
          if (status >= 400) {
            const errorInfo = {
              url: url,
              status: status,
              statusText: response.statusText(),
              page: name,
              timestamp: new Date().toISOString()
            };
            apiErrors.push(errorInfo);
            this.allApiErrors.push(errorInfo);
          }
        }
      });

      // Navigate to page
      const response = await this.page.goto(`${CONFIG.baseUrl}${path}`, { 
        waitUntil: 'networkidle2', 
        timeout: 60000 
      });

      result.httpStatus = response ? response.status() : null;
      
      // Wait for page to stabilize
      await this.page.waitForTimeout(3000);

      // Get page content analysis
      const pageAnalysis = await this.page.evaluate(() => {
        const bodyText = document.body ? document.body.innerText : '';
        const htmlContent = document.documentElement ? document.documentElement.innerHTML : '';
        
        return {
          title: document.title || '',
          contentLength: bodyText.length,
          htmlLength: htmlContent.length,
          has404: bodyText.toLowerCase().includes('404') || 
                  bodyText.toLowerCase().includes('not found') || 
                  bodyText.toLowerCase().includes('找不到') ||
                  bodyText.toLowerCase().includes('页面不存在'),
          hasError: bodyText.toLowerCase().includes('error') || 
                    bodyText.toLowerCase().includes('错误') || 
                    bodyText.toLowerCase().includes('failed') ||
                    bodyText.toLowerCase().includes('失败'),
          hasCrash: bodyText.toLowerCase().includes('crashed') || 
                    bodyText.toLowerCase().includes('崩溃') || 
                    bodyText.toLowerCase().includes('something went wrong') ||
                    bodyText.toLowerCase().includes('unexpected error'),
          hasGatewayTimeout: bodyText.toLowerCase().includes('504') || 
                             bodyText.toLowerCase().includes('gateway timeout') ||
                             bodyText.toLowerCase().includes('网关超时'),
          hasContent: bodyText.length > 100,
          textPreview: bodyText.substring(0, 500)
        };
      });

      result.pageTitle = pageAnalysis.title;
      result.contentLength = pageAnalysis.contentLength;
      result.hasContent = pageAnalysis.hasContent;
      result.consoleErrors = consoleErrors;
      result.apiErrors = apiErrors;
      result.loadTime = Date.now() - startTime;

      // Determine status
      if (pageAnalysis.has404) {
        result.status = 'FAIL';
        result.errors.push('404 - Page not found');
      } else if (pageAnalysis.hasGatewayTimeout) {
        result.status = 'FAIL';
        result.errors.push('504 Gateway Timeout - Backend service unavailable');
      } else if (pageAnalysis.hasCrash) {
        result.status = 'FAIL';
        result.errors.push('Page crashed or critical error');
      } else if (!pageAnalysis.hasContent) {
        result.status = 'FAIL';
        result.errors.push('Page has insufficient content');
      } else if (result.httpStatus >= 500) {
        result.status = 'FAIL';
        result.errors.push(`HTTP ${result.httpStatus} - Server error`);
      } else if (consoleErrors.length > 0 || apiErrors.length > 0) {
        result.status = 'WARNING';
        if (consoleErrors.length > 0) {
          result.errors.push(`${consoleErrors.length} console errors`);
        }
        if (apiErrors.length > 0) {
          result.errors.push(`${apiErrors.length} API errors`);
        }
      } else {
        result.status = 'PASS';
      }

      // Take screenshot
      const screenshotName = name.toLowerCase().replace(/\s+/g, '-');
      const screenshotPath = `/tmp/gaas-test-${screenshotName}.png`;
      await this.page.screenshot({ path: screenshotPath, fullPage: true });
      result.screenshot = screenshotPath;

      console.log(`  Status: ${result.status}`);
      console.log(`  Load Time: ${result.loadTime}ms`);
      console.log(`  Content Length: ${result.contentLength} chars`);
      console.log(`  HTTP Status: ${result.httpStatus}`);
      console.log(`  Console Errors: ${consoleErrors.length}`);
      console.log(`  API Errors: ${apiErrors.length}`);

      if (result.errors.length > 0) {
        console.log(`  Issues: ${result.errors.join(', ')}`);
      }

    } catch (error) {
      result.status = 'ERROR';
      result.errors.push(`Exception: ${error.message}`);
      result.loadTime = Date.now() - startTime;
      console.log(`  Status: ERROR - ${error.message}`);
    }

    this.results.push(result);
    return result;
  }

  async cleanup() {
    if (this.browser) {
      await this.browser.close();
    }
  }

  generateReport() {
    const passed = this.results.filter(r => r.status === 'PASS').length;
    const failed = this.results.filter(r => r.status === 'FAIL').length;
    const warning = this.results.filter(r => r.status === 'WARNING').length;
    const error = this.results.filter(r => r.status === 'ERROR').length;
    
    const report = [];
    
    report.push('='.repeat(80));
    report.push('GAAS PLATFORM - COMPREHENSIVE BROWSER AUTOMATED TEST REPORT');
    report.push('='.repeat(80));
    report.push('');
    report.push(`Test Date: ${new Date().toLocaleString()}`);
    report.push(`Target URL: ${CONFIG.baseUrl}`);
    report.push(`Total Pages Tested: ${this.results.length}`);
    report.push('');
    
    // Summary
    report.push('-'.repeat(80));
    report.push('SUMMARY');
    report.push('-'.repeat(80));
    report.push(`✅ PASS:     ${passed}`);
    report.push(`⚠️  WARNING:  ${warning}`);
    report.push(`❌ FAIL:     ${failed}`);
    report.push(`🚨 ERROR:    ${error}`);
    report.push('');
    
    // Backend Service Status
    report.push('-'.repeat(80));
    report.push('BACKEND SERVICE STATUS');
    report.push('-'.repeat(80));
    
    const hasGatewayErrors = this.allApiErrors.some(e => e.status === 504);
    if (hasGatewayErrors) {
      report.push('🔴 CRITICAL: Backend auth service is DOWN (504 Gateway Timeout detected)');
      report.push('   Impact: Login and authentication services are unavailable');
    } else {
      report.push('🟡 WARNING: Some API endpoints may be experiencing issues');
    }
    report.push('');
    
    // Detailed Results
    report.push('-'.repeat(80));
    report.push('DETAILED PAGE RESULTS');
    report.push('-'.repeat(80));
    report.push('');
    
    for (const r of this.results) {
      const icon = r.status === 'PASS' ? '✅' : r.status === 'WARNING' ? '⚠️' : r.status === 'FAIL' ? '❌' : '🚨';
      report.push(`${icon} ${r.name}`);
      report.push(`   Path: ${r.path}`);
      report.push(`   Status: ${r.status}`);
      report.push(`   HTTP Status: ${r.httpStatus || 'N/A'}`);
      report.push(`   Load Time: ${r.loadTime}ms`);
      report.push(`   Content Length: ${r.contentLength.toLocaleString()} chars`);
      report.push(`   Page Title: ${r.pageTitle || 'N/A'}`);
      report.push(`   Console Errors: ${r.consoleErrors.length}`);
      report.push(`   API Errors: ${r.apiErrors.length}`);
      
      if (r.errors.length > 0) {
        report.push(`   Issues:`);
        for (const err of r.errors) {
          report.push(`     - ${err}`);
        }
      }
      
      if (r.screenshot) {
        report.push(`   Screenshot: ${r.screenshot}`);
      }
      
      report.push('');
    }
    
    // API Errors Detail
    if (this.allApiErrors.length > 0) {
      report.push('-'.repeat(80));
      report.push('API ERRORS DETAIL');
      report.push('-'.repeat(80));
      
      const uniqueErrors = [...new Map(this.allApiErrors.map(e => [`${e.status} ${e.url}`, e])).values()];
      for (const err of uniqueErrors) {
        report.push(`• [${err.status}] ${err.url}`);
        report.push(`  Page: ${err.page}`);
        report.push(`  Time: ${err.timestamp}`);
        report.push('');
      }
    }
    
    // Console Errors Detail
    if (this.allConsoleErrors.length > 0) {
      report.push('-'.repeat(80));
      report.push('CONSOLE ERRORS DETAIL');
      report.push('-'.repeat(80));
      
      const uniqueErrors = [...new Map(this.allConsoleErrors.map(e => [e.text, e])).values()];
      for (const err of uniqueErrors.slice(0, 20)) {
        report.push(`• [${err.page}] ${err.text.substring(0, 150)}${err.text.length > 150 ? '...' : ''}`);
      }
      
      if (uniqueErrors.length > 20) {
        report.push(`... and ${uniqueErrors.length - 20} more unique errors`);
      }
      report.push('');
    }
    
    // Screenshots
    report.push('-'.repeat(80));
    report.push('SCREENSHOTS');
    report.push('-'.repeat(80));
    for (const r of this.results) {
      if (r.screenshot) {
        report.push(`• ${r.name}: ${r.screenshot}`);
      }
    }
    report.push('');
    
    // Recommendations
    report.push('-'.repeat(80));
    report.push('RECOMMENDATIONS');
    report.push('-'.repeat(80));
    
    if (hasGatewayErrors) {
      report.push('1. 🔴 URGENT: Investigate and restore backend auth service');
      report.push('   - Check auth service health');
      report.push('   - Verify load balancer configuration');
      report.push('   - Review recent deployments');
    }
    
    if (failed > 0) {
      report.push(`${hasGatewayErrors ? '2' : '1'}. Fix failing pages (${failed} pages affected)`);
    }
    
    if (warning > 0) {
      report.push(`${hasGatewayErrors ? '3' : '2'}. Address console and API errors (${warning} pages with warnings)`);
    }
    
    report.push(`${hasGatewayErrors ? '4' : '3'}. Implement health check monitoring for all services`);
    report.push('');
    
    report.push('='.repeat(80));
    report.push('END OF REPORT');
    report.push('='.repeat(80));
    
    return report.join('\n');
  }
}

async function main() {
  const runner = new GAASTestRunner();
  
  try {
    await runner.init();
    
    console.log('='.repeat(80));
    console.log('GAAS PLATFORM - COMPREHENSIVE BROWSER TEST');
    console.log('='.repeat(80));
    console.log(`Target: ${CONFIG.baseUrl}`);
    console.log(`Pages to test: ${PAGES.length}`);
    console.log('');
    
    // Test each page
    for (const page of PAGES) {
      await runner.testPage(page.path, page.name);
    }
    
    // Generate and print report
    const report = runner.generateReport();
    console.log('\n' + report);
    
    // Save report to file
    const fs = require('fs');
    const reportPath = '/tmp/gaas-test-report.txt';
    fs.writeFileSync(reportPath, report);
    console.log(`\n📄 Report saved to: ${reportPath}`);
    
  } catch (error) {
    console.error('Test failed:', error);
  } finally {
    await runner.cleanup();
  }
}

main();
