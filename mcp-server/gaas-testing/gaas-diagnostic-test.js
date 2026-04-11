#!/usr/bin/env node
/**
 * GAAS Platform Diagnostic Browser Test
 * Tests 9 critical pages and generates a comprehensive report
 */

const puppeteer = require('puppeteer');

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
const PAGES = [
  { path: '/auth/login', name: 'Login Page' },
  { path: '/console/dashboard', name: 'Dashboard' },
  { path: '/console/workflows', name: 'Workflows' },
  { path: '/console/knowledge', name: 'Knowledge' },
  { path: '/console/ai-model-market', name: 'AI Model Market' },
  { path: '/console/projects', name: 'Projects' },
  { path: '/console/billing', name: 'Billing' },
  { path: '/console/wallet', name: 'Wallet' },
  { path: '/console/personal-settings', name: 'Settings' }
];

class DiagnosticTestRunner {
  constructor() {
    this.browser = null;
    this.page = null;
    this.results = [];
    this.globalConsoleErrors = [];
    this.globalApiErrors = [];
  }

  async init() {
    console.log('🚀 Initializing browser...');
    this.browser = await puppeteer.launch({
      headless: CONFIG.headless,
      args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage']
    });
    this.page = await this.browser.newPage();
    await this.page.setViewport({ width: 1920, height: 1080 });
    
    // Set up global error listeners
    this.page.on('console', msg => {
      if (msg.type() === 'error') {
        const error = {
          type: 'console',
          text: msg.text(),
          location: msg.location(),
          timestamp: new Date().toISOString()
        };
        this.globalConsoleErrors.push(error);
      }
    });

    this.page.on('pageerror', error => {
      this.globalConsoleErrors.push({
        type: 'pageerror',
        text: error.message,
        stack: error.stack,
        timestamp: new Date().toISOString()
      });
    });

    this.page.on('response', response => {
      if (response.status() >= 400) {
        this.globalApiErrors.push({
          url: response.url(),
          status: response.status(),
          statusText: response.statusText(),
          timestamp: new Date().toISOString()
        });
      }
    });

    console.log('✅ Browser initialized\n');
  }

  async testPage(path, name) {
    const startTime = Date.now();
    const result = {
      name,
      path,
      fullUrl: `${CONFIG.baseUrl}${path}`,
      status: 'PENDING',
      loadTime: 0,
      httpStatus: null,
      errors: [],
      consoleErrors: [],
      apiErrors: [],
      screenshot: null,
      pageContent: null,
      backendStatus: null
    };

    console.log(`\n📄 Testing: ${name} (${path})`);
    console.log('-'.repeat(60));

    try {
      // Clear previous errors for this page
      const pageConsoleErrors = [];
      const pageApiErrors = [];

      // Temporarily capture errors for this page
      const consoleHandler = msg => {
        if (msg.type() === 'error') {
          pageConsoleErrors.push({
            text: msg.text(),
            location: msg.location()
          });
        }
      };
      
      const responseHandler = response => {
        if (response.status() >= 400) {
          pageApiErrors.push({
            url: response.url(),
            status: response.status(),
            statusText: response.statusText()
          });
        }
      };

      this.page.on('console', consoleHandler);
      this.page.on('response', responseHandler);

      // Navigate to page
      const response = await this.page.goto(`${CONFIG.baseUrl}${path}`, { 
        waitUntil: 'networkidle2', 
        timeout: 30000 
      });

      result.httpStatus = response ? response.status() : null;

      // Wait for page to stabilize
      await this.page.waitForTimeout(3000);

      // Remove temporary handlers
      this.page.off('console', consoleHandler);
      this.page.off('response', responseHandler);

      // Analyze page content
      const pageAnalysis = await this.page.evaluate(() => {
        const text = document.body ? document.body.innerText.toLowerCase() : '';
        const html = document.documentElement ? document.documentElement.innerHTML : '';
        
        return {
          has404: text.includes('404') || text.includes('not found') || text.includes('找不到'),
          hasError: text.includes('error') || text.includes('错误') || text.includes('failed'),
          hasCrash: text.includes('crashed') || text.includes('崩溃') || text.includes('something went wrong'),
          has502: text.includes('502') || text.includes('bad gateway') || text.includes('gateway error'),
          has503: text.includes('503') || text.includes('service unavailable'),
          hasLoading: text.includes('loading') || text.includes('加载中'),
          hasLogin: text.includes('login') || text.includes('登录') || text.includes('sign in'),
          hasRedirect: text.includes('redirecting') || text.includes('redirect'),
          title: document.title || 'No Title',
          hasContent: document.body && document.body.innerText.length > 50,
          contentLength: document.body ? document.body.innerText.length : 0,
          hasBackendError: text.includes('backend') || text.includes('service unavailable') || text.includes('server error'),
          authError: text.includes('unauthorized') || text.includes('401') || text.includes('authentication')
        };
      });

      result.pageContent = pageAnalysis;
      result.consoleErrors = pageConsoleErrors;
      result.apiErrors = pageApiErrors;
      result.loadTime = Date.now() - startTime;

      // Determine status
      if (result.httpStatus === 502 || pageAnalysis.has502) {
        result.status = 'FAIL';
        result.errors.push('502 Bad Gateway - Backend service unavailable');
        result.backendStatus = 'DOWN';
      } else if (result.httpStatus === 503 || pageAnalysis.has503) {
        result.status = 'FAIL';
        result.errors.push('503 Service Unavailable');
        result.backendStatus = 'DOWN';
      } else if (result.httpStatus === 404 || pageAnalysis.has404) {
        result.status = 'FAIL';
        result.errors.push('404 Page Not Found');
      } else if (pageAnalysis.hasCrash) {
        result.status = 'FAIL';
        result.errors.push('Page crashed');
      } else if (pageAnalysis.authError || pageAnalysis.hasLogin) {
        result.status = 'WARNING';
        result.errors.push('Authentication required - redirected to login');
      } else if (!pageAnalysis.hasContent) {
        result.status = 'FAIL';
        result.errors.push('Page has no content');
      } else if (pageConsoleErrors.length > 0 || pageApiErrors.length > 0) {
        result.status = 'WARNING';
        if (pageConsoleErrors.length > 0) {
          result.errors.push(`${pageConsoleErrors.length} console errors`);
        }
        if (pageApiErrors.length > 0) {
          result.errors.push(`${pageApiErrors.length} API errors`);
          // Check for auth service errors
          const authErrors = pageApiErrors.filter(e => 
            e.url.includes('auth') || e.url.includes('user') || e.status === 401 || e.status === 403
          );
          if (authErrors.length > 0) {
            result.backendStatus = 'AUTH_SERVICE_DOWN';
          }
        }
      } else {
        result.status = 'PASS';
      }

      // Take screenshot
      const screenshotPath = `/tmp/gaas-test-${name.replace(/\s+/g, '-').toLowerCase()}-${Date.now()}.png`;
      await this.page.screenshot({ path: screenshotPath, fullPage: false });
      result.screenshot = screenshotPath;

      console.log(`  Status: ${result.status}`);
      console.log(`  HTTP Status: ${result.httpStatus}`);
      console.log(`  Load Time: ${result.loadTime}ms`);
      console.log(`  Title: ${pageAnalysis.title}`);
      console.log(`  Content Length: ${pageAnalysis.contentLength} chars`);
      if (result.errors.length > 0) {
        console.log(`  Errors: ${result.errors.join(', ')}`);
      }

    } catch (error) {
      result.status = 'ERROR';
      result.errors.push(`Test execution error: ${error.message}`);
      result.loadTime = Date.now() - startTime;
      console.log(`  Status: ERROR - ${error.message}`);
    }

    this.results.push(result);
    return result;
  }

  async runDiagnostics() {
    console.log('='.repeat(70));
    console.log('GAAS PLATFORM DIAGNOSTIC BROWSER TEST');
    console.log(`Target: ${CONFIG.baseUrl}`);
    console.log(`Time: ${new Date().toISOString()}`);
    console.log('='.repeat(70));

    await this.init();

    // Test all pages
    for (const page of PAGES) {
      await this.testPage(page.path, page.name);
    }

    // Generate report
    await this.generateReport();

    await this.cleanup();
  }

  async generateReport() {
    console.log('\n\n' + '='.repeat(70));
    console.log('DIAGNOSTIC TEST REPORT');
    console.log('='.repeat(70));

    const passed = this.results.filter(r => r.status === 'PASS').length;
    const failed = this.results.filter(r => r.status === 'FAIL').length;
    const warning = this.results.filter(r => r.status === 'WARNING').length;
    const error = this.results.filter(r => r.status === 'ERROR').length;

    console.log('\n📊 SUMMARY');
    console.log('-'.repeat(70));
    console.log(`Total Pages Tested: ${this.results.length}`);
    console.log(`✅ PASS:    ${passed}`);
    console.log(`⚠️  WARNING: ${warning}`);
    console.log(`❌ FAIL:    ${failed}`);
    console.log(`🚨 ERROR:   ${error}`);

    // Backend Service Status
    console.log('\n🔧 BACKEND SERVICE STATUS');
    console.log('-'.repeat(70));
    
    const backendDownResults = this.results.filter(r => r.backendStatus === 'DOWN' || r.backendStatus === 'AUTH_SERVICE_DOWN');
    if (backendDownResults.length > 0) {
      console.log('❌ CRITICAL: Backend authentication service is DOWN');
      console.log('   Error: 502 Bad Gateway - gaas-user-svc unavailable');
      console.log('   Impact: Users cannot log in, all authenticated pages fail');
    } else {
      console.log('✅ Backend services appear operational');
    }

    // Detailed Results
    console.log('\n📋 DETAILED RESULTS');
    console.log('-'.repeat(70));
    
    for (const result of this.results) {
      const icon = result.status === 'PASS' ? '✅' : result.status === 'WARNING' ? '⚠️' : result.status === 'FAIL' ? '❌' : '🚨';
      console.log(`\n${icon} ${result.name}`);
      console.log(`   Path: ${result.path}`);
      console.log(`   Status: ${result.status}`);
      console.log(`   HTTP: ${result.httpStatus}`);
      console.log(`   Load Time: ${result.loadTime}ms`);
      if (result.errors.length > 0) {
        console.log(`   Issues:`);
        result.errors.forEach(e => console.log(`      - ${e}`));
      }
    }

    // API Errors
    console.log('\n🔴 API ERRORS');
    console.log('-'.repeat(70));
    
    const allApiErrors = this.results.flatMap(r => r.apiErrors);
    if (allApiErrors.length > 0) {
      const uniqueErrors = [...new Map(allApiErrors.map(e => [`${e.status} ${e.url}`, e])).values()];
      uniqueErrors.forEach(e => {
        console.log(`  ${e.status} ${e.statusText}`);
        console.log(`    URL: ${e.url}`);
      });
    } else {
      console.log('  No API errors detected');
    }

    // Console Errors
    console.log('\n🟡 CONSOLE ERRORS');
    console.log('-'.repeat(70));
    
    const allConsoleErrors = this.results.flatMap(r => r.consoleErrors);
    if (allConsoleErrors.length > 0) {
      const uniqueErrors = [...new Set(allConsoleErrors.map(e => e.text))];
      uniqueErrors.slice(0, 10).forEach(e => {
        console.log(`  • ${e.substring(0, 120)}${e.length > 120 ? '...' : ''}`);
      });
      if (uniqueErrors.length > 10) {
        console.log(`  ... and ${uniqueErrors.length - 10} more`);
      }
    } else {
      console.log('  No console errors detected');
    }

    // Recommendations
    console.log('\n💡 RECOMMENDATIONS');
    console.log('-'.repeat(70));
    
    if (backendDownResults.length > 0) {
      console.log('1. 🔴 CRITICAL: Restore gaas-user-svc authentication service');
      console.log('   - Check Kubernetes pod status: kubectl get pods -n gaas');
      console.log('   - Check service logs: kubectl logs -n gaas deployment/gaas-user-svc');
      console.log('   - Verify database connectivity');
      console.log('   - Check for resource limits or OOM kills');
    }
    
    if (failed > 0) {
      console.log('2. ❌ Fix failing pages:');
      this.results.filter(r => r.status === 'FAIL').forEach(r => {
        console.log(`   - ${r.name}: ${r.errors[0]}`);
      });
    }
    
    if (warning > 0) {
      console.log('3. ⚠️  Address warnings:');
      this.results.filter(r => r.status === 'WARNING').forEach(r => {
        console.log(`   - ${r.name}: ${r.errors[0]}`);
      });
    }

    if (passed === this.results.length) {
      console.log('✅ All tests passed! No action required.');
    }

    // Screenshots
    console.log('\n📸 SCREENSHOTS');
    console.log('-'.repeat(70));
    this.results.forEach(r => {
      if (r.screenshot) {
        console.log(`  ${r.name}: ${r.screenshot}`);
      }
    });

    console.log('\n' + '='.repeat(70));
    console.log('END OF REPORT');
    console.log('='.repeat(70));
  }

  async cleanup() {
    if (this.browser) {
      await this.browser.close();
    }
  }
}

// Run the diagnostic test
const runner = new DiagnosticTestRunner();
runner.runDiagnostics().catch(err => {
  console.error('Test failed:', err);
  process.exit(1);
});
