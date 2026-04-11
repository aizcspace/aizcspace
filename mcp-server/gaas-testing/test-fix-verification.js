#!/usr/bin/env node
/**
 * GAAS Platform - Fix Verification Test
 * Tests the 9 specific pages to verify fixes are working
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
  screenshotDir: '/tmp/gaas-fix-verification'
};

// Ensure screenshot directory exists
if (!fs.existsSync(CONFIG.screenshotDir)) {
  fs.mkdirSync(CONFIG.screenshotDir, { recursive: true });
}

// Pages to test - the 9 specific pages mentioned
const PAGES_TO_TEST = [
  { path: '/login', name: 'Login Page', priority: 'high', type: 'auth' },
  { path: '/console/dashboard', name: 'Dashboard', priority: 'high', type: 'core' },
  { path: '/console/workflows', name: 'Workflows', priority: 'high', type: 'core' },
  { path: '/console/knowledge', name: 'Knowledge', priority: 'high', type: 'core' },
  { path: '/console/ai-models', name: 'AI Model Market', priority: 'high', type: 'previously_blank' },
  { path: '/console/projects', name: 'Projects', priority: 'medium', type: 'core' },
  { path: '/console/billing', name: 'Billing', priority: 'medium', type: 'core' },
  { path: '/console/wallet', name: 'Wallet', priority: 'medium', type: 'core' },
  { path: '/console/settings', name: 'Settings', priority: 'high', type: 'previously_blank' }
];

class FixVerificationTest {
  constructor() {
    this.browser = null;
    this.page = null;
    this.results = [];
    this.consoleLogs = [];
    this.apiErrors = [];
  }

  async init() {
    console.log('🚀 Initializing browser...');
    this.browser = await puppeteer.launch({
      headless: CONFIG.headless,
      args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage'],
      executablePath: process.env.PUPPETEER_EXECUTABLE_PATH || undefined
    });
    this.page = await this.browser.newPage();
    await this.page.setViewport({ width: 1920, height: 1080 });
    console.log('✅ Browser initialized\n');
  }

  async testLoginPage() {
    console.log('🔐 Testing Login Page...');
    const startTime = Date.now();
    
    try {
      // Navigate directly to login page
      await this.page.goto(`${CONFIG.baseUrl}/login`, { 
        waitUntil: 'networkidle0', 
        timeout: 60000 
      });
      
      await this.page.waitForTimeout(3000);
      
      // Check if login form exists
      const loginForm = await this.page.evaluate(() => {
        const emailInput = document.querySelector('input[type="email"]');
        const passwordInput = document.querySelector('input[type="password"]');
        const submitButton = document.querySelector('button[type="submit"]');
        return {
          hasEmail: !!emailInput,
          hasPassword: !!passwordInput,
          hasSubmit: !!submitButton,
          title: document.title,
          contentLength: document.body.innerText.length
        };
      });
      
      console.log(`   Email input: ${loginForm.hasEmail ? '✅' : '❌'}`);
      console.log(`   Password input: ${loginForm.hasPassword ? '✅' : '❌'}`);
      console.log(`   Submit button: ${loginForm.hasSubmit ? '✅' : '❌'}`);
      console.log(`   Content length: ${loginForm.contentLength} chars`);
      
      const screenshotPath = path.join(CONFIG.screenshotDir, '01-login-page.png');
      await this.page.screenshot({ path: screenshotPath, fullPage: true });
      
      const success = loginForm.hasEmail && loginForm.hasPassword && loginForm.hasSubmit;
      
      this.results.push({
        name: 'Login Page',
        path: '/login',
        status: success ? 'PASS' : 'FAIL',
        loadTime: Date.now() - startTime,
        screenshot: screenshotPath,
        details: loginForm
      });
      
      return success;
    } catch (error) {
      console.log(`   ❌ Error: ${error.message}`);
      this.results.push({
        name: 'Login Page',
        path: '/login',
        status: 'ERROR',
        error: error.message
      });
      return false;
    }
  }

  async performLogin() {
    console.log('\n🔐 Performing login...');
    
    try {
      // Fill in credentials
      await this.page.type('input[type="email"]', CONFIG.credentials.email, { delay: 50 });
      console.log('   ✅ Email entered');
      
      await this.page.type('input[type="password"]', CONFIG.credentials.password, { delay: 50 });
      console.log('   ✅ Password entered');
      
      // Click submit and wait for navigation
      await Promise.all([
        this.page.waitForNavigation({ waitUntil: 'networkidle0', timeout: 30000 }),
        this.page.click('button[type="submit"]')
      ]);
      
      const currentUrl = this.page.url();
      console.log(`   ✅ Navigated to: ${currentUrl}`);
      
      // Wait for console to load
      await this.page.waitForTimeout(5000);
      
      return currentUrl.includes('/console');
    } catch (error) {
      console.log(`   ❌ Login failed: ${error.message}`);
      
      // Take screenshot of failure
      const screenshotPath = path.join(CONFIG.screenshotDir, 'login-failure.png');
      await this.page.screenshot({ path: screenshotPath, fullPage: true });
      console.log(`   📸 Screenshot saved: ${screenshotPath}`);
      
      return false;
    }
  }

  async testPage(pageConfig, index) {
    const { path: pagePath, name, priority, type } = pageConfig;
    const startTime = Date.now();
    
    console.log(`\n📄 [${index + 1}/9] Testing: ${name}`);
    console.log(`   Path: ${pagePath}`);
    console.log(`   Type: ${type}, Priority: ${priority}`);
    
    const result = {
      name,
      path: pagePath,
      type,
      priority,
      status: 'pending',
      loadTime: 0,
      errors: [],
      warnings: [],
      hasContent: false,
      contentLength: 0,
      title: '',
      screenshot: null
    };

    try {
      // Navigate to page
      await this.page.goto(`${CONFIG.baseUrl}${pagePath}`, { 
        waitUntil: 'networkidle0', 
        timeout: 60000 
      });
      
      // Wait for React hydration
      await this.page.waitForTimeout(5000);
      
      // Get page analysis
      const pageAnalysis = await this.page.evaluate(() => {
        const bodyText = document.body.innerText || '';
        const textLower = bodyText.toLowerCase();
        
        return {
          title: document.title,
          hasContent: bodyText.length > 300,
          contentLength: bodyText.length,
          has404: textLower.includes('404') || textLower.includes('not found') || textLower.includes('找不到'),
          hasError: textLower.includes('error') || textLower.includes('错误') || textLower.includes('failed'),
          hasCrash: textLower.includes('crashed') || textLower.includes('崩溃') || textLower.includes('something went wrong'),
          hasBlank: bodyText.trim().length < 200,
          headings: Array.from(document.querySelectorAll('h1, h2, h3')).map(h => h.innerText).slice(0, 5),
          visibleElements: document.querySelectorAll('button, input, a, [role="button"]').length
        };
      });
      
      result.title = pageAnalysis.title;
      result.hasContent = pageAnalysis.hasContent;
      result.contentLength = pageAnalysis.contentLength;
      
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
      } else if (pageAnalysis.hasError) {
        result.status = 'WARNING';
        result.warnings.push('Page contains error text');
      } else {
        result.status = 'PASS';
      }
      
      result.loadTime = Date.now() - startTime;
      
      // Take screenshot
      const screenshotName = `${String(index + 1).padStart(2, '0')}-${name.replace(/\s+/g, '-').toLowerCase()}.png`;
      const screenshotPath = path.join(CONFIG.screenshotDir, screenshotName);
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
    console.log('📊 GAAS PLATFORM FIX VERIFICATION REPORT');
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
    
    // Previously blank pages (high priority verification)
    console.log('🔧 PREVIOUSLY BLANK PAGES (Fix Verification)');
    console.log('-'.repeat(60));
    const previouslyBlank = this.results.filter(r => r.type === 'previously_blank');
    for (const r of previouslyBlank) {
      const icon = r.status === 'PASS' ? '✅ FIXED' : r.status === 'WARNING' ? '⚠️ PARTIAL' : '❌ STILL BROKEN';
      console.log(`\n${icon} ${r.name}`);
      console.log(`   Path: ${r.path}`);
      console.log(`   Status: ${r.status}`);
      console.log(`   Content: ${r.contentLength} chars`);
      if (r.errors.length > 0) {
        console.log(`   Issues: ${r.errors.join(', ')}`);
      }
      console.log(`   Screenshot: ${r.screenshot}`);
    }
    
    // Core pages
    console.log('\n\n✅ CORE PAGES (Regression Check)');
    console.log('-'.repeat(60));
    const corePages = this.results.filter(r => r.type === 'core');
    for (const r of corePages) {
      const icon = r.status === 'PASS' ? '✅' : r.status === 'WARNING' ? '⚠️' : '❌';
      console.log(`${icon} ${r.name} (${r.status}) - ${r.loadTime}ms - ${r.contentLength} chars`);
    }
    
    // Auth page
    console.log('\n\n🔐 AUTH PAGE');
    console.log('-'.repeat(60));
    const authPage = this.results.find(r => r.type === 'auth');
    if (authPage) {
      const icon = authPage.status === 'PASS' ? '✅' : '❌';
      console.log(`${icon} ${authPage.name} (${authPage.status})`);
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
    const allPreviouslyBlankFixed = previouslyBlank.every(r => r.status === 'PASS' || r.status === 'WARNING');
    const noFailures = fail === 0 && error === 0;
    
    if (noFailures && allPreviouslyBlankFixed) {
      console.log('🎉 ALL TESTS PASSED - Fixes are working correctly!');
      console.log('✅ Previously blank pages now have content');
      console.log('✅ All core pages are functional');
    } else if (allPreviouslyBlankFixed) {
      console.log('✅ HIGH PRIORITY FIXES VERIFIED');
      console.log('   Previously blank pages are now working!');
      if (fail > 0) {
        console.log(`   Note: ${fail} page(s) have issues but fixes are successful.`);
      }
    } else {
      console.log('❌ SOME PAGES STILL FAILING');
      console.log('   Previously blank pages may still have issues.');
    }
    console.log('='.repeat(80));
    
    // Save JSON report
    const reportPath = path.join(CONFIG.screenshotDir, 'fix-verification-report.json');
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
    
    return { pass, warning, fail, error, allPreviouslyBlankFixed };
  }

  async cleanup() {
    if (this.browser) {
      await this.browser.close();
    }
  }
}

// Main execution
async function main() {
  const tester = new FixVerificationTest();
  
  try {
    await tester.init();
    
    // Test 1: Login Page
    const loginPageWorks = await tester.testLoginPage();
    if (!loginPageWorks) {
      console.log('\n❌ Login page is not accessible, cannot proceed');
      process.exit(1);
    }
    
    // Test 2: Perform Login
    const loggedIn = await tester.performLogin();
    if (!loggedIn) {
      console.log('\n❌ Login failed, cannot proceed with page tests');
      // Continue anyway to test public pages
    }
    
    // Test 3-9: All other pages
    const pagesToTest = PAGES_TO_TEST.filter(p => p.type !== 'auth');
    for (let i = 0; i < pagesToTest.length; i++) {
      await tester.testPage(pagesToTest[i], i);
    }
    
    // Generate report
    const report = await tester.generateReport();
    
    // Exit with appropriate code
    process.exit(report.fail > 0 || report.error > 0 ? 1 : 0);
    
  } catch (error) {
    console.error('🚨 Test execution failed:', error);
    process.exit(1);
  } finally {
    await tester.cleanup();
  }
}

main().catch(console.error);
