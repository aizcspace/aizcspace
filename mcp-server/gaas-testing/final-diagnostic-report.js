#!/usr/bin/env node
/**
 * GAAS Platform Final Diagnostic Report
 * Comprehensive test of 9 critical pages
 */

const puppeteer = require('puppeteer');

const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
  headless: true
};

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

async function generateReport() {
  console.log('\n' + '='.repeat(80));
  console.log('                    GAAS PLATFORM DIAGNOSTIC TEST REPORT');
  console.log('='.repeat(80));
  console.log(`Target URL:    ${CONFIG.baseUrl}`);
  console.log(`Test Time:     ${new Date().toISOString()}`);
  console.log(`Pages Tested:  ${PAGES.length}`);
  console.log('='.repeat(80));

  const browser = await puppeteer.launch({
    headless: CONFIG.headless,
    args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage']
  });

  const page = await browser.newPage();
  await page.setViewport({ width: 1920, height: 1080 });

  // Capture all network activity
  const networkLog = [];
  const consoleErrors = [];

  page.on('request', request => {
    networkLog.push({ type: 'request', url: request.url(), method: request.method() });
  });

  page.on('response', response => {
    const status = response.status();
    if (status >= 400) {
      networkLog.push({ 
        type: 'error', 
        url: response.url(), 
        status: status, 
        statusText: response.statusText() 
      });
    }
  });

  page.on('console', msg => {
    if (msg.type() === 'error') {
      consoleErrors.push({ text: msg.text(), location: msg.location() });
    }
  });

  const results = [];

  for (const p of PAGES) {
    console.log(`\n📄 Testing: ${p.name}`);
    console.log('-'.repeat(80));

    const startTime = Date.now();
    
    try {
      const response = await page.goto(`${CONFIG.baseUrl}${p.path}`, { 
        waitUntil: 'networkidle0', 
        timeout: 30000 
      });

      const loadTime = Date.now() - startTime;
      const httpStatus = response.status();
      const finalUrl = page.url();

      // Analyze page content
      const analysis = await page.evaluate(() => {
        const html = document.documentElement.innerHTML.toLowerCase();
        const text = document.body ? document.body.innerText.toLowerCase() : '';
        
        return {
          title: document.title,
          textLength: document.body ? document.body.innerText.length : 0,
          isLoginPage: text.includes('欢迎回来') || text.includes('登录') || text.includes('login') || 
                       window.location.pathname.includes('login') || window.location.pathname.includes('auth'),
          hasErrorMessage: text.includes('error') || text.includes('错误') || text.includes('failed') || text.includes('失败'),
          has502: text.includes('502') && (text.includes('bad gateway') || text.includes('gateway error')),
          has503: text.includes('503') && text.includes('service unavailable'),
          has404: text.includes('404') && text.includes('not found'),
          hasContent: text.length > 100 && !text.includes('loading') && !text.includes('加载中')
        };
      });

      // Determine status
      let status = 'UNKNOWN';
      let issues = [];

      if (httpStatus >= 500) {
        status = 'FAIL';
        issues.push(`HTTP ${httpStatus} Server Error`);
      } else if (httpStatus === 404) {
        status = 'FAIL';
        issues.push('404 Page Not Found');
      } else if (httpStatus >= 400) {
        status = 'FAIL';
        issues.push(`HTTP ${httpStatus} Client Error`);
      } else if (analysis.has502) {
        status = 'FAIL';
        issues.push('502 Bad Gateway - Backend service down');
      } else if (analysis.has503) {
        status = 'FAIL';
        issues.push('503 Service Unavailable');
      } else if (analysis.isLoginPage && !p.path.includes('login') && !p.path.includes('auth')) {
        status = 'WARNING';
        issues.push('Redirects to login (authentication required)');
      } else if (analysis.hasErrorMessage) {
        status = 'WARNING';
        issues.push('Page contains error messages');
      } else if (!analysis.hasContent) {
        status = 'WARNING';
        issues.push('Page has minimal content');
      } else {
        status = 'PASS';
        issues.push('OK');
      }

      // Take screenshot
      const screenshotPath = `/tmp/gaas-report-${p.name.replace(/\s+/g, '-').toLowerCase()}.png`;
      await page.screenshot({ path: screenshotPath, fullPage: false });

      const result = {
        name: p.name,
        path: p.path,
        httpStatus,
        finalUrl,
        loadTime,
        status,
        issues,
        title: analysis.title,
        contentLength: analysis.textLength,
        screenshot: screenshotPath
      };

      results.push(result);

      const icon = status === 'PASS' ? '✅' : status === 'WARNING' ? '⚠️' : '❌';
      console.log(`  ${icon} Status:      ${status}`);
      console.log(`     HTTP:        ${httpStatus}`);
      console.log(`     Load Time:   ${loadTime}ms`);
      console.log(`     Final URL:   ${finalUrl}`);
      console.log(`     Title:       ${analysis.title}`);
      console.log(`     Content:     ${analysis.textLength} chars`);
      console.log(`     Issues:      ${issues.join(', ')}`);
      console.log(`     Screenshot:  ${screenshotPath}`);

    } catch (error) {
      results.push({
        name: p.name,
        path: p.path,
        status: 'ERROR',
        issues: [`Test execution error: ${error.message}`],
        screenshot: null
      });
      console.log(`  🚨 ERROR: ${error.message}`);
    }
  }

  await browser.close();

  // Generate Summary
  console.log('\n' + '='.repeat(80));
  console.log('                              SUMMARY');
  console.log('='.repeat(80));

  const passed = results.filter(r => r.status === 'PASS').length;
  const failed = results.filter(r => r.status === 'FAIL').length;
  const warning = results.filter(r => r.status === 'WARNING').length;
  const error = results.filter(r => r.status === 'ERROR').length;

  console.log(`\n📊 Test Results:`);
  console.log(`   Total Pages:  ${results.length}`);
  console.log(`   ✅ PASS:      ${passed}`);
  console.log(`   ⚠️  WARNING:   ${warning}`);
  console.log(`   ❌ FAIL:      ${failed}`);
  console.log(`   🚨 ERROR:     ${error}`);

  // API Errors Summary
  console.log(`\n🔴 API Errors Detected:`);
  const apiErrors = networkLog.filter(n => n.type === 'error');
  if (apiErrors.length > 0) {
    const uniqueErrors = [...new Map(apiErrors.map(e => [`${e.status} ${e.url}`, e])).values()];
    uniqueErrors.forEach(e => {
      console.log(`   ❌ ${e.status} ${e.statusText}`);
      console.log(`      ${e.url}`);
    });
  } else {
    console.log(`   None detected`);
  }

  // Console Errors
  console.log(`\n🟡 Console Errors:`);
  if (consoleErrors.length > 0) {
    consoleErrors.forEach(e => {
      console.log(`   • ${e.text.substring(0, 100)}${e.text.length > 100 ? '...' : ''}`);
    });
  } else {
    console.log(`   None detected`);
  }

  // Backend Status
  console.log(`\n🔧 Backend Service Status:`);
  const has502Errors = results.some(r => r.issues.some(i => i.includes('502')));
  const has503Errors = results.some(r => r.issues.some(i => i.includes('503')));
  const allRedirectToLogin = results.filter(r => !r.path.includes('login')).every(r => r.issues.some(i => i.includes('login')));

  if (has502Errors) {
    console.log(`   ❌ CRITICAL: 502 Bad Gateway detected`);
    console.log(`      gaas-user-svc authentication service is DOWN`);
  } else if (has503Errors) {
    console.log(`   ❌ CRITICAL: 503 Service Unavailable detected`);
    console.log(`      Backend services are unavailable`);
  } else if (allRedirectToLogin) {
    console.log(`   ⚠️  WARNING: All protected pages redirect to login`);
    console.log(`      Authentication service may be unavailable`);
  } else if (failed === 0) {
    console.log(`   ✅ Backend services appear operational`);
  } else {
    console.log(`   ⚠️  Some pages are failing - check details above`);
  }

  // Detailed Results Table
  console.log(`\n📋 Detailed Results:`);
  console.log('-'.repeat(80));
  console.log(`${'Page'.padEnd(25)} ${'Status'.padEnd(12)} ${'HTTP'.padEnd(8)} ${'Load(ms)'.padEnd(10)} Issues`);
  console.log('-'.repeat(80));
  
  results.forEach(r => {
    const icon = r.status === 'PASS' ? '✅' : r.status === 'WARNING' ? '⚠️' : '❌';
    const http = r.httpStatus ? r.httpStatus.toString() : 'N/A';
    const loadTime = r.loadTime ? r.loadTime.toString() : 'N/A';
    const issue = r.issues[0] || '';
    console.log(`${icon} ${r.name.padEnd(22)} ${r.status.padEnd(12)} ${http.padEnd(8)} ${loadTime.padEnd(10)} ${issue.substring(0, 35)}`);
  });

  // Recommendations
  console.log('\n' + '='.repeat(80));
  console.log('                          RECOMMENDATIONS');
  console.log('='.repeat(80));

  if (failed > 0 || has502Errors || has503Errors) {
    console.log(`\n🔴 CRITICAL ACTIONS REQUIRED:`);
    console.log(`   1. Check Kubernetes pod status:`);
    console.log(`      kubectl get pods -n gaas`);
    console.log(`   2. Check gaas-user-svc logs:`);
    console.log(`      kubectl logs -n gaas deployment/gaas-user-svc --tail=100`);
    console.log(`   3. Check Keycloak service status:`);
    console.log(`      kubectl get pods -n keycloak`);
    console.log(`   4. Verify ingress configuration:`);
    console.log(`      kubectl get ingress -n gaas`);
    console.log(`   5. Check database connectivity:`);
    console.log(`      kubectl exec -n gaas deployment/gaas-user-svc -- nc -zv postgres 5432`);
  } else if (warning > 0 && allRedirectToLogin) {
    console.log(`\n⚠️  AUTHENTICATION ISSUE DETECTED:`);
    console.log(`   All protected pages redirect to login. This suggests:`);
    console.log(`   1. Backend auth service (gaas-user-svc) may be down`);
    console.log(`   2. Keycloak integration may be failing`);
    console.log(`   3. JWT token validation may be misconfigured`);
    console.log(`\n   Recommended checks:`);
    console.log(`   - Verify gaas-user-svc is running: kubectl get pods -n gaas`);
    console.log(`   - Check auth service logs for errors`);
    console.log(`   - Test Keycloak connectivity from the cluster`);
  } else if (passed === results.length) {
    console.log(`\n✅ All tests passed! No action required.`);
  } else {
    console.log(`\n⚠️  Review the WARNING pages above for potential issues.`);
  }

  // Screenshots
  console.log(`\n📸 Screenshots Generated:`);
  results.forEach(r => {
    if (r.screenshot) {
      console.log(`   ${r.screenshot}`);
    }
  });

  console.log('\n' + '='.repeat(80));
  console.log('                         END OF REPORT');
  console.log('='.repeat(80));
  console.log('');
}

generateReport().catch(err => {
  console.error('Report generation failed:', err);
  process.exit(1);
});
