#!/usr/bin/env node
/**
 * GAAS Platform Admin Backend Automated Testing - Version 4
 * Tests the updated admin auth with Keycloak JWT and /v1/admin/* routing
 */

const puppeteer = require('puppeteer');
const fs = require('fs');

const CONFIG = {
  baseUrl: process.env.GAAS_BASE_URL || 'https://www.aizcspace.com',
  apiUrl: process.env.GAAS_API_URL || 'https://gateway.aizcspace.com',
  adminEmail: process.env.ADMIN_EMAIL || 'admin@aizcspace.com',
  adminPassword: process.env.ADMIN_PASSWORD || process.env.TEST_USER_PASSWORD || 'your-test-password',
  userEmail: process.env.TEST_USER_EMAIL || 'huhuimike1985@gmail.com',
  userPassword: process.env.TEST_USER_PASSWORD || process.env.TEST_USER_PASSWORD || 'your-test-password',
  headless: process.env.HEADLESS !== 'false'
};

const ADMIN_PAGES = [
  { path: '/admin', name: 'Admin Dashboard', critical: true },
  { path: '/admin/dashboard', name: 'Admin Dashboard Detail', critical: true },
  { path: '/admin/users', name: 'User Management', critical: true },
  { path: '/admin/users/list', name: 'User List', critical: true },
  { path: '/admin/projects', name: 'Project Review', critical: true, testActions: true },
  { path: '/admin/organization', name: 'Organization Management', critical: true },
  { path: '/admin/organizations', name: 'Organizations', critical: true },
  { path: '/admin/billing', name: 'Billing Management', critical: true },
  { path: '/admin/marketplace', name: 'Marketplace Management', critical: false },
  { path: '/admin/miner', name: 'Miner Management', critical: false },
  { path: '/admin/system', name: 'System Settings', critical: false },
  { path: '/admin/monitoring', name: 'Monitoring', critical: false },
  { path: '/admin/security', name: 'Security', critical: false },
  { path: '/admin/audit', name: 'Audit Logs', critical: false }
];

class AdminTestRunnerV4 {
  constructor() {
    this.browser = null;
    this.page = null;
    this.results = [];
    this.allConsoleErrors = [];
    this.allApiErrors = [];
    this.allApiCalls = [];
    this.findings = [];
    this.currentUser = null;
  }

  async init() {
    console.log('Initializing browser...');
    this.browser = await puppeteer.launch({
      headless: 'new',
      executablePath: process.env.PUPPETEER_EXECUTABLE_PATH || '/usr/bin/google-chrome',
      args: [
        '--no-sandbox',
        '--disable-setuid-sandbox',
        '--disable-dev-shm-usage',
        '--window-size=1920,1080'
      ]
    });
    this.page = await this.browser.newPage();
    await this.page.setViewport({ width: 1920, height: 1080 });

    this.page.on('console', msg => {
      const text = msg.text();
      if (msg.type() === 'error') {
        this.allConsoleErrors.push({ url: this.page.url(), text, time: Date.now() });
      }
    });

    this.page.on('pageerror', error => {
      this.allConsoleErrors.push({ url: this.page.url(), text: error.message, time: Date.now() });
    });

    this.page.on('response', response => {
      const url = response.url();
      const status = response.status();
      this.allApiCalls.push({ url, status, statusText: response.statusText(), time: Date.now() });
      if (status >= 400) {
        this.allApiErrors.push({ url, status, statusText: response.statusText(), time: Date.now() });
      }
    });

    console.log('Browser initialized');
  }

  async testAdminLoginApi() {
    console.log('\n=== Testing Admin Login API ===');
    await this.page.goto(`${CONFIG.baseUrl}/auth/admin`, { waitUntil: 'networkidle0', timeout: 60000 });
    await this.page.waitForTimeout(2000);

    // Try the new admin login endpoint
    const apiResult = await this.page.evaluate(async (email, password, apiUrl) => {
      try {
        const response = await fetch(`${apiUrl}/api/v1/admin/auth/login`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ username: email, password })
        });
        const body = await response.text().catch(() => null);
        return { status: response.status, statusText: response.statusText, body: body?.substring(0, 500) };
      } catch (e) {
        return { error: e.message };
      }
    }, CONFIG.adminEmail, CONFIG.adminPassword, CONFIG.apiUrl);

    console.log('Admin login API (/api/v1/admin/auth/login):', apiResult);

    // Also try /v1/admin/auth/login (gateway routing)
    const gatewayResult = await this.page.evaluate(async (email, password, apiUrl) => {
      try {
        const response = await fetch(`${apiUrl}/v1/admin/auth/login`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ username: email, password })
        });
        const body = await response.text().catch(() => null);
        return { status: response.status, statusText: response.statusText, body: body?.substring(0, 500) };
      } catch (e) {
        return { error: e.message };
      }
    }, CONFIG.adminEmail, CONFIG.adminPassword, CONFIG.apiUrl);

    console.log('Gateway admin login API (/v1/admin/auth/login):', gatewayResult);

    return { apiResult, gatewayResult };
  }

  async loginViaKeycloak(email, password) {
    console.log(`\n=== Logging in via Keycloak as ${email} ===`);
    await this.page.goto(`${CONFIG.baseUrl}/auth/login`, { waitUntil: 'networkidle0', timeout: 60000 });
    await this.page.waitForTimeout(3000);

    const initialUrl = this.page.url();
    console.log('  Initial auth page URL:', initialUrl);

    // Take screenshot of login page
    await this.page.screenshot({ path: `/tmp/admin-login-page-${email.replace(/[@.]/g, '-')}.png`, fullPage: true });

    // Check if we're on Keycloak login page
    const pageInfo = await this.page.evaluate(() => {
      return {
        title: document.title,
        url: window.location.href,
        hasEmailInput: !!document.querySelector('input[type="email"], input[name="email"], input[id="email"], input[id="username"]'),
        hasPasswordInput: !!document.querySelector('input[type="password"]'),
        hasLoginButton: !!document.querySelector('button[type="submit"]'),
        bodyText: document.body.innerText.substring(0, 500)
      };
    });

    console.log('  Page info:', pageInfo);

    if (!pageInfo.hasEmailInput || !pageInfo.hasPasswordInput) {
      console.log('  ⚠️ No standard login form found');
      return false;
    }

    // Fill credentials - try multiple selectors
    try {
      await this.page.type('input[type="email"], input[name="email"], input[id="email"], input[id="username"]', email);
      await this.page.type('input[type="password"]', password);
      console.log('  Credentials entered');
    } catch (e) {
      console.log('  ❌ Failed to enter credentials:', e.message);
      return false;
    }

    await this.page.screenshot({ path: `/tmp/admin-login-filled-${email.replace(/[@.]/g, '-')}.png`, fullPage: true });

    // Click login
    try {
      await Promise.all([
        this.page.waitForNavigation({ waitUntil: 'networkidle0', timeout: 30000 }).catch(() => null),
        this.page.click('button[type="submit"]')
      ]);
    } catch (e) {
      console.log('  Click error:', e.message);
    }

    await this.page.waitForTimeout(5000);
    const afterLoginUrl = this.page.url();
    console.log('  URL after login attempt:', afterLoginUrl);

    await this.page.screenshot({ path: `/tmp/admin-after-login-${email.replace(/[@.]/g, '-')}.png`, fullPage: true });

    const isLoggedIn = afterLoginUrl.includes('/console') || afterLoginUrl.includes('/admin') || afterLoginUrl === CONFIG.baseUrl + '/';
    if (isLoggedIn) {
      this.currentUser = email;
      console.log(`  ✅ Login successful as ${email}`);
    } else {
      console.log(`  ⚠️ Login result unclear for ${email}`);
    }

    return isLoggedIn;
  }

  async testAdminAccess() {
    console.log('\n=== Testing Admin Panel Access ===');
    await this.page.goto(`${CONFIG.baseUrl}/admin`, { waitUntil: 'networkidle0', timeout: 60000 });
    await this.page.waitForTimeout(5000);

    const adminUrl = this.page.url();
    console.log('  URL after navigating to /admin:', adminUrl);

    await this.page.screenshot({ path: '/tmp/admin-panel-access-test.png', fullPage: true });

    const pageData = await this.page.evaluate(() => {
      const text = document.body.innerText;
      const lowerText = text.toLowerCase();
      return {
        title: document.title,
        url: window.location.href,
        isLoginPage: lowerText.includes('登录') || lowerText.includes('login') || lowerText.includes('管理员登录') || lowerText.includes('admin login'),
        isAdminPanel: lowerText.includes('admin') || lowerText.includes('管理') || lowerText.includes('dashboard') || lowerText.includes('仪表盘'),
        has403: lowerText.includes('403') || lowerText.includes('forbidden') || lowerText.includes('无权访问') || lowerText.includes('禁止访问'),
        has404: lowerText.includes('404') || lowerText.includes('not found') || lowerText.includes('找不到'),
        has500: lowerText.includes('500') || lowerText.includes('internal server error') || lowerText.includes('服务器错误'),
        bodyLength: text.length,
        first500Chars: text.substring(0, 500)
      };
    });

    console.log('  Admin page data:', {
      title: pageData.title,
      isLoginPage: pageData.isLoginPage,
      isAdminPanel: pageData.isAdminPanel,
      has403: pageData.has403,
      has404: pageData.has404,
      has500: pageData.has500,
      bodyLength: pageData.bodyLength
    });

    return pageData;
  }

  async testPage(pageInfo) {
    const { path, name, critical, testActions } = pageInfo;
    const startTime = Date.now();
    const result = {
      name,
      path,
      critical,
      status: 'pending',
      loadTime: 0,
      errors: [],
      apiErrors: [],
      consoleErrors: [],
      pageInfo: null,
      actionResults: []
    };

    console.log(`\nTesting: ${name} (${path})`);

    try {
      const apiErrorStart = this.allApiErrors.length;
      const consoleErrorStart = this.allConsoleErrors.length;

      await this.page.goto(`${CONFIG.baseUrl}${path}`, { waitUntil: 'networkidle0', timeout: 60000 });
      await this.page.waitForTimeout(4000);

      result.apiErrors = this.allApiErrors.slice(apiErrorStart);
      result.consoleErrors = this.allConsoleErrors.slice(consoleErrorStart);

      const pageData = await this.page.evaluate(() => {
        const text = document.body.innerText;
        const lowerText = text.toLowerCase();
        return {
          title: document.title,
          url: window.location.href,
          has404: lowerText.includes('404') || lowerText.includes('not found') || lowerText.includes('找不到'),
          has401: lowerText.includes('401') || lowerText.includes('unauthorized'),
          has403: lowerText.includes('403') || lowerText.includes('forbidden') || lowerText.includes('无权访问') || lowerText.includes('禁止访问'),
          has500: lowerText.includes('500') || lowerText.includes('internal server error') || lowerText.includes('服务器错误'),
          hasLoginPage: lowerText.includes('管理员登录') || lowerText.includes('admin login') || lowerText.includes('欢迎回来'),
          isAdminPanel: lowerText.includes('admin') || lowerText.includes('管理') || lowerText.includes('dashboard') || lowerText.includes('仪表盘'),
          bodyLength: text.length,
          elementCounts: {
            buttons: document.querySelectorAll('button').length,
            links: document.querySelectorAll('a').length,
            inputs: document.querySelectorAll('input').length,
            tables: document.querySelectorAll('table').length
          }
        };
      });

      result.pageInfo = pageData;
      result.loadTime = Date.now() - startTime;

      if (pageData.has404) {
        result.status = 'FAIL';
        result.errors.push('404 - Page not found');
      } else if (pageData.has500) {
        result.status = 'FAIL';
        result.errors.push('500 - Server Error');
      } else if (pageData.has403) {
        result.status = 'FAIL';
        result.errors.push('403 - Forbidden / No admin access');
      } else if (pageData.hasLoginPage) {
        result.status = 'FAIL';
        result.errors.push('Redirects to login - not authenticated as admin');
      } else if (!pageData.isAdminPanel && pageData.bodyLength < 300) {
        result.status = 'WARNING';
        result.errors.push('Page may not be loading admin content properly');
      } else {
        result.status = 'PASS';
      }

      // If Project Review page and it passed, test actions
      if (testActions && result.status === 'PASS') {
        result.actionResults = await this.testProjectReviewActions();
      }

      const icon = result.status === 'PASS' ? '✅' : result.status === 'WARNING' ? '⚠️' : '❌';
      console.log(`  ${icon} ${result.status} (${result.loadTime}ms)`);
      console.log(`  URL: ${pageData.url}`);
      console.log(`  Body: ${pageData.bodyLength} chars`);
      if (result.errors.length > 0) console.log(`  Issues: ${result.errors.join('; ')}`);
      if (result.apiErrors.length > 0) {
        console.log(`  API Errors:`);
        result.apiErrors.forEach(e => console.log(`    - ${e.status} ${e.url.substring(0, 80)}`));
      }

      const screenshotPath = `/tmp/admin-test-v4-${name.replace(/[^a-zA-Z0-9]/g, '-')}.png`;
      await this.page.screenshot({ path: screenshotPath, fullPage: true });
      result.screenshot = screenshotPath;

    } catch (error) {
      result.status = 'ERROR';
      result.errors.push(error.message);
      console.error(`  🚨 ERROR: ${error.message}`);
    }

    this.results.push(result);
    return result;
  }

  async testProjectReviewActions() {
    console.log('  Testing Project Review actions...');
    const actions = [];

    try {
      // Check for pending projects
      const pendingInfo = await this.page.evaluate(() => {
        const text = document.body.innerText;
        const buttons = Array.from(document.querySelectorAll('button'));
        return {
          hasPending: text.toLowerCase().includes('pending') || text.includes('待审核') || text.includes('待处理'),
          hasApproveButton: buttons.some(b => /approve|批准|通过/i.test(b.innerText)),
          hasRejectButton: buttons.some(b => /reject|拒绝/i.test(b.innerText)),
          projectCount: document.querySelectorAll('tr').length - 1 // approx
        };
      });

      actions.push({ name: 'pending-check', result: pendingInfo.hasPending ? 'found-pending' : 'no-pending', details: pendingInfo });
      console.log(`    Pending projects: ${pendingInfo.hasPending ? 'YES' : 'NO'} (approx ${pendingInfo.projectCount} rows)`);

      // Try clicking first approve button if exists
      const buttons = await this.page.$$('button');
      for (const btn of buttons) {
        const text = await btn.evaluate(el => el.innerText?.toLowerCase() || '');
        if (text.includes('approve') || text.includes('批准') || text.includes('通过')) {
          console.log('    Found approve button, testing click...');
          try {
            const beforeClicks = this.allApiCalls.length;
            await btn.click();
            await this.page.waitForTimeout(3000);
            const newCalls = this.allApiCalls.slice(beforeClicks);
            const approveApi = newCalls.find(c => c.status >= 200 && (c.url.includes('approve') || c.url.includes('project')));
            actions.push({ name: 'approve-click', result: 'clicked', apiStatus: approveApi?.status || 'N/A' });
          } catch (e) {
            actions.push({ name: 'approve-click', result: 'error', error: e.message });
          }
          break;
        }
      }
    } catch (e) {
      actions.push({ name: 'project-review-test', result: 'error', error: e.message });
    }

    return actions;
  }

  generateReport() {
    const passed = this.results.filter(r => r.status === 'PASS').length;
    const warning = this.results.filter(r => r.status === 'WARNING').length;
    const failed = this.results.filter(r => r.status === 'FAIL').length;
    const error = this.results.filter(r => r.status === 'ERROR').length;

    let report = '\n' + '='.repeat(80) + '\n';
    report += 'GAAS PLATFORM ADMIN BACKEND TEST REPORT V4\n';
    report += 'Tests: Keycloak JWT Admin Auth + /v1/admin/* Gateway Routing\n';
    report += '='.repeat(80) + '\n\n';

    report += `Test URL:      ${CONFIG.baseUrl}\n`;
    report += `API URL:       ${CONFIG.apiUrl}\n`;
    report += `Admin Email:   ${CONFIG.adminEmail}\n`;
    report += `Test User:     ${CONFIG.userEmail}\n`;
    report += `Logged In As:  ${this.currentUser || 'Not logged in'}\n`;
    report += `Test Time:     ${new Date().toISOString()}\n\n`;

    report += 'EXECUTIVE SUMMARY\n';
    report += '-'.repeat(40) + '\n';
    report += `Total Pages Tested: ${this.results.length}\n`;
    report += `PASS:     ${passed}\n`;
    report += `WARNING:  ${warning}\n`;
    report += `FAIL:     ${failed}\n`;
    report += `ERROR:    ${error}\n\n`;

    if (this.findings.length > 0) {
      report += 'KEY FINDINGS\n';
      report += '-'.repeat(40) + '\n';
      this.findings.forEach(f => {
        report += `[${f.severity}] ${f.category}: ${f.title}\n`;
        report += `    ${f.detail}\n\n`;
      });
    }

    report += '\nCRITICAL PAGES STATUS\n';
    report += '-'.repeat(40) + '\n';
    this.results.filter(r => r.critical).forEach(r => {
      const icon = r.status === 'PASS' ? '✅' : r.status === 'WARNING' ? '⚠️' : '❌';
      report += `${icon} ${r.name} (${r.path}) - ${r.status}\n`;
      if (r.errors.length > 0) report += `    Issues: ${r.errors.join('; ')}\n`;
      if (r.apiErrors.length > 0) {
        r.apiErrors.forEach(e => report += `    API: ${e.status} ${e.url.substring(0, 80)}\n`);
      }
    });

    report += '\nALL PAGES STATUS\n';
    report += '-'.repeat(40) + '\n';
    for (const r of this.results) {
      const icon = r.status === 'PASS' ? '✅' : r.status === 'WARNING' ? '⚠️' : r.status === 'FAIL' ? '❌' : '🚨';
      report += `${icon} ${r.name} ${r.critical ? '[CRITICAL]' : ''}\n`;
      report += `   Path:   ${r.path}\n`;
      report += `   Status: ${r.status}\n`;
      report += `   URL:    ${r.pageInfo?.url || 'N/A'}\n`;
      if (r.errors.length > 0) report += `   Issues: ${r.errors.join('; ')}\n`;
      if (r.apiErrors.length > 0) {
        report += `   API Errors:\n`;
        r.apiErrors.forEach(e => report += `      - ${e.status} ${e.url.substring(0, 100)}\n`);
      }
      if (r.actionResults && r.actionResults.length > 0) {
        report += `   Actions:\n`;
        r.actionResults.forEach(a => report += `      - ${a.name}: ${a.result}\n`);
      }
      report += '\n';
    }

    const adminApiErrors = this.allApiErrors.filter(e => {
      const isAdminUrl = e.url.includes('/admin') || e.url.includes('/v1/admin') || e.url.includes('/api/v1/admin');
      const isExpectedProbe = (e.url.includes('/admin/auth/login') || e.url.includes('/v1/admin/auth/login') || e.url.includes('/api/v1/admin/auth/login')) && e.status === 401;
      return isAdminUrl && !isExpectedProbe;
    });
    if (adminApiErrors.length > 0) {
      report += '\nADMIN API ERRORS\n';
      report += '-'.repeat(40) + '\n';
      adminApiErrors.forEach(e => {
        report += `• ${e.status} ${e.url}\n`;
      });
    }

    report += '\n\nSCREENSHOTS\n';
    report += '-'.repeat(40) + '\n';
    this.results.forEach(r => {
      if (r.screenshot) {
        report += `${r.name}: ${r.screenshot}\n`;
      }
    });

    report += '\n' + '='.repeat(80) + '\n';
    return report;
  }

  async cleanup() {
    if (this.browser) await this.browser.close();
  }
}

async function main() {
  const runner = new AdminTestRunnerV4();

  try {
    await runner.init();

    // Step 1: Test admin login APIs
    await runner.testAdminLoginApi();

    // Step 2: Try logging in with admin email
    let loggedIn = await runner.loginViaKeycloak(CONFIG.adminEmail, CONFIG.adminPassword);

    // Step 3: If admin login failed, try regular user
    if (!loggedIn) {
      console.log('\nAdmin login failed, trying regular user with potential admin role...');
      loggedIn = await runner.loginViaKeycloak(CONFIG.userEmail, CONFIG.userPassword);
    }

    // Step 4: Test admin panel access
    const adminAccess = await runner.testAdminAccess();

    if (adminAccess.isLoginPage) {
      runner.findings.push({
        severity: 'CRITICAL',
        category: 'Admin Auth',
        title: 'Cannot access admin panel - redirected to login',
        detail: `User was redirected to login page when accessing /admin. Current URL: ${adminAccess.url}. The Keycloak JWT admin auth may not be working correctly.`
      });
    }

    // Step 5: Test all admin pages
    console.log('\n=== Testing All Admin Pages ===');
    for (const pageInfo of ADMIN_PAGES) {
      await runner.testPage(pageInfo);
    }

    const report = runner.generateReport();
    console.log(report);

    fs.writeFileSync('/tmp/admin-backend-test-report-v4.txt', report);
    console.log('\nReport saved to: /tmp/admin-backend-test-report-v4.txt');

  } catch (error) {
    console.error('Test execution error:', error);
  } finally {
    await runner.cleanup();
  }
}

main();
