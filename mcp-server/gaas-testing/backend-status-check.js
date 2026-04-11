#!/usr/bin/env node
/**
 * GAAS Platform Backend Service Status Check
 * Checks if auth service is responding
 */

const puppeteer = require('puppeteer');

const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
  headless: process.env.HEADLESS !== 'false'
};

async function checkBackendStatus() {
  console.log('='.repeat(70));
  console.log('GAAS PLATFORM BACKEND SERVICE STATUS CHECK');
  console.log('='.repeat(70));
  console.log(`Target: ${CONFIG.baseUrl}`);
  console.log(`Time: ${new Date().toISOString()}`);
  console.log('');

  const browser = await puppeteer.launch({
    headless: CONFIG.headless,
    args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage']
  });

  const page = await browser.newPage();
  await page.setViewport({ width: 1920, height: 1080 });

  // Capture network activity
  const networkLog = [];
  
  page.on('request', request => {
    networkLog.push({
      type: 'request',
      url: request.url(),
      method: request.method(),
      timestamp: new Date().toISOString()
    });
  });

  page.on('response', response => {
    networkLog.push({
      type: 'response',
      url: response.url(),
      status: response.status(),
      statusText: response.statusText(),
      timestamp: new Date().toISOString()
    });
  });

  page.on('requestfailed', request => {
    networkLog.push({
      type: 'failed',
      url: request.url(),
      failure: request.failure() ? request.failure().errorText : 'Unknown',
      timestamp: new Date().toISOString()
    });
  });

  try {
    // Test 1: Check main page
    console.log('📍 Test 1: Main Page Load');
    console.log('-'.repeat(70));
    
    const mainResponse = await page.goto(CONFIG.baseUrl, { 
      waitUntil: 'networkidle2', 
      timeout: 30000 
    });

    console.log(`  Status: ${mainResponse.status()} ${mainResponse.statusText()}`);
    console.log(`  URL: ${page.url()}`);
    
    await page.screenshot({ path: '/tmp/gaas-status-01-main.png', fullPage: false });
    console.log('  Screenshot: /tmp/gaas-status-01-main.png');

    // Test 2: Check login page
    console.log('\n📍 Test 2: Login Page');
    console.log('-'.repeat(70));
    
    const loginResponse = await page.goto(`${CONFIG.baseUrl}/auth/login`, { 
      waitUntil: 'networkidle2', 
      timeout: 30000 
    });

    console.log(`  Status: ${loginResponse.status()} ${loginResponse.statusText()}`);
    console.log(`  URL: ${page.url()}`);

    // Check for errors in page
    const loginAnalysis = await page.evaluate(() => {
      const html = document.documentElement.innerHTML;
      const text = document.body ? document.body.innerText : '';
      
      return {
        has502: html.includes('502') || text.includes('502') || text.includes('Bad Gateway'),
        has503: html.includes('503') || text.includes('503'),
        has500: html.includes('500') || text.includes('500') || text.includes('Internal Server Error'),
        has404: html.includes('404') || text.includes('Not Found'),
        hasContent: text.length > 100,
        title: document.title
      };
    });

    console.log(`  Title: ${loginAnalysis.title}`);
    console.log(`  Has Content: ${loginAnalysis.hasContent}`);
    console.log(`  502 Error: ${loginAnalysis.has502}`);
    console.log(`  503 Error: ${loginAnalysis.has503}`);
    console.log(`  500 Error: ${loginAnalysis.has500}`);
    console.log(`  404 Error: ${loginAnalysis.has404}`);

    await page.screenshot({ path: '/tmp/gaas-status-02-login.png', fullPage: false });
    console.log('  Screenshot: /tmp/gaas-status-02-login.png');

    // Test 3: Try to trigger an API call
    console.log('\n📍 Test 3: API Endpoint Check');
    console.log('-'.repeat(70));

    // Clear network log
    networkLog.length = 0;

    // Try to access a protected page to trigger auth check
    await page.goto(`${CONFIG.baseUrl}/console/dashboard`, { 
      waitUntil: 'networkidle2', 
      timeout: 30000 
    });

    await page.waitForTimeout(3000);

    // Analyze network log for API errors
    const apiErrors = networkLog.filter(n => 
      n.type === 'response' && n.status >= 400
    );

    const authRelatedErrors = apiErrors.filter(n => 
      n.url.includes('auth') || n.url.includes('user') || n.url.includes('login') || n.url.includes('token')
    );

    console.log(`  Total Network Requests: ${networkLog.filter(n => n.type === 'request').length}`);
    console.log(`  Total API Errors (4xx/5xx): ${apiErrors.length}`);
    console.log(`  Auth-related Errors: ${authRelatedErrors.length}`);

    if (authRelatedErrors.length > 0) {
      console.log('\n  Auth API Errors:');
      authRelatedErrors.forEach(err => {
        console.log(`    ❌ ${err.status} ${err.statusText}`);
        console.log(`       URL: ${err.url}`);
      });
    }

    await page.screenshot({ path: '/tmp/gaas-status-03-dashboard-redirect.png', fullPage: false });
    console.log('  Screenshot: /tmp/gaas-status-03-dashboard-redirect.png');

    // Test 4: Check all 9 pages
    console.log('\n📍 Test 4: 9 Critical Pages Status');
    console.log('-'.repeat(70));

    const pages = [
      { path: '/auth/login', name: 'Login' },
      { path: '/console/dashboard', name: 'Dashboard' },
      { path: '/console/workflows', name: 'Workflows' },
      { path: '/console/knowledge', name: 'Knowledge' },
      { path: '/console/ai-model-market', name: 'AI Model Market' },
      { path: '/console/projects', name: 'Projects' },
      { path: '/console/billing', name: 'Billing' },
      { path: '/console/wallet', name: 'Wallet' },
      { path: '/console/personal-settings', name: 'Settings' }
    ];

    const results = [];

    for (const p of pages) {
      const response = await page.goto(`${CONFIG.baseUrl}${p.path}`, { 
        waitUntil: 'networkidle0', 
        timeout: 20000 
      });

      const analysis = await page.evaluate(() => {
        const html = document.documentElement.innerHTML;
        const text = document.body ? document.body.innerText : '';
        return {
          has502: html.includes('502') || text.includes('502') || text.includes('Bad Gateway'),
          has503: html.includes('503') || text.includes('503'),
          has500: html.includes('500') || text.includes('500'),
          has404: html.includes('404') || text.includes('Not Found'),
          isLoginPage: window.location.pathname.includes('login') || window.location.pathname.includes('auth'),
          title: document.title
        };
      });

      let status = 'UNKNOWN';
      let issue = '';

      if (analysis.has502) {
        status = 'FAIL';
        issue = '502 Bad Gateway';
      } else if (analysis.has503) {
        status = 'FAIL';
        issue = '503 Service Unavailable';
      } else if (analysis.has500) {
        status = 'FAIL';
        issue = '500 Internal Server Error';
      } else if (analysis.has404) {
        status = 'FAIL';
        issue = '404 Not Found';
      } else if (analysis.isLoginPage) {
        status = 'WARNING';
        issue = 'Redirects to login (auth required)';
      } else {
        status = 'PASS';
        issue = 'OK';
      }

      results.push({
        name: p.name,
        path: p.path,
        httpStatus: response.status(),
        status: status,
        issue: issue
      });

      const icon = status === 'PASS' ? '✅' : status === 'WARNING' ? '⚠️' : '❌';
      console.log(`  ${icon} ${p.name.padEnd(20)} ${status.padEnd(10)} ${issue}`);
    }

    // Generate final report
    console.log('\n' + '='.repeat(70));
    console.log('FINAL REPORT');
    console.log('='.repeat(70));

    const passed = results.filter(r => r.status === 'PASS').length;
    const failed = results.filter(r => r.status === 'FAIL').length;
    const warning = results.filter(r => r.status === 'WARNING').length;

    console.log(`\n📊 Summary:`);
    console.log(`  Total Pages: ${results.length}`);
    console.log(`  ✅ PASS:     ${passed}`);
    console.log(`  ⚠️  WARNING:  ${warning}`);
    console.log(`  ❌ FAIL:     ${failed}`);

    console.log(`\n🔧 Backend Service Status:`);
    if (failed > 0) {
      const failedPages = results.filter(r => r.status === 'FAIL');
      console.log(`  ❌ CRITICAL: ${failed} pages are failing`);
      failedPages.forEach(p => {
        console.log(`     - ${p.name}: ${p.issue}`);
      });
    } else if (warning > 0) {
      console.log(`  ⚠️  WARNING: Authentication service may be down`);
      console.log(`     All protected pages redirect to login`);
      console.log(`     This is expected if gaas-user-svc is unavailable`);
    } else {
      console.log(`  ✅ All services operational`);
    }

    console.log(`\n💡 Recommendations:`);
    if (failed > 0) {
      console.log(`  1. Check Kubernetes pod status: kubectl get pods -n gaas`);
      console.log(`  2. Check service logs: kubectl logs -n gaas deployment/gaas-user-svc`);
      console.log(`  3. Verify ingress configuration`);
      console.log(`  4. Check database connectivity`);
    } else if (warning === results.length) {
      console.log(`  1. Backend auth service appears to be DOWN (502 Bad Gateway)`);
      console.log(`  2. Restore gaas-user-svc to enable user login`);
      console.log(`  3. Check Keycloak integration status`);
    } else {
      console.log(`  No immediate action required`);
    }

    console.log('\n📸 Screenshots:');
    console.log('  /tmp/gaas-status-01-main.png');
    console.log('  /tmp/gaas-status-02-login.png');
    console.log('  /tmp/gaas-status-03-dashboard-redirect.png');

  } catch (error) {
    console.error('\n❌ Test execution failed:', error.message);
  }

  await browser.close();
  
  console.log('\n' + '='.repeat(70));
  console.log('END OF STATUS CHECK');
  console.log('='.repeat(70));
}

checkBackendStatus().catch(console.error);
