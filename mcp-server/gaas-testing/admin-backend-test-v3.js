#!/usr/bin/env node
/**
 * GAAS Platform Admin Backend Automated Testing - Version 3
 * Tests multiple auth approaches and gives a comprehensive report
 */

const puppeteer = require('puppeteer');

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
  { path: '/admin', name: 'Admin Dashboard (SimpleAdminPage)', critical: true },
  { path: '/admin/dashboard', name: 'Admin Dashboard', critical: true },
  { path: '/admin/users', name: 'User Management', critical: true },
  { path: '/admin/projects', name: 'Project Review List', critical: true },
  { path: '/admin/tenants', name: 'Tenant Management', critical: true },
  { path: '/admin/models', name: 'Models Management', critical: false },
  { path: '/admin/ai-models', name: 'AI Models Management', critical: false },
  { path: '/admin/organization', name: 'Organization Management', critical: true },
  { path: '/admin/talent', name: 'Talent Management', critical: false },
  { path: '/admin/community', name: 'Community Management', critical: false },
  { path: '/admin/aizc', name: 'AIZC Management', critical: false },
  { path: '/admin/workflows', name: 'Workflows Management', critical: false },
  { path: '/admin/openhands', name: 'OpenHands Management', critical: false },
  { path: '/admin/ai-agents', name: 'AI Agents Management', critical: false },
  { path: '/admin/api-market', name: 'API Market Management', critical: false },
  { path: '/admin/mcp-market', name: 'MCP Market Management', critical: false },
  { path: '/admin/launchpad', name: 'Launchpad Management', critical: false },
  { path: '/admin/security', name: 'Security Management', critical: false },
  { path: '/admin/billing', name: 'Billing Management', critical: true },
  { path: '/admin/monitoring', name: 'Monitoring Management', critical: false },
  { path: '/admin/audit', name: 'Audit Logs', critical: false },
  { path: '/admin/settings', name: 'Admin Settings', critical: false },
  { path: '/admin/gateway', name: 'Gateway Management', critical: false }
];

class AdminTestRunner {
  constructor() {
    this.browser = null;
    this.page = null;
    this.results = [];
    this.allConsoleErrors = [];
    this.allApiErrors = [];
    this.findings = [];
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
        this.allConsoleErrors.push({ url: this.page.url(), text });
      }
    });

    this.page.on('pageerror', error => {
      this.allConsoleErrors.push({ url: this.page.url(), text: error.message });
    });

    this.page.on('response', response => {
      const url = response.url();
      const status = response.status();
      if (status >= 400) {
        this.allApiErrors.push({ url, status, statusText: response.statusText() });
      }
    });

    console.log('Browser initialized');
  }

  async testAdminLoginApi() {
    console.log('\n=== Testing Admin Login API ===');
    await this.page.goto(`${CONFIG.baseUrl}/auth/admin`, { waitUntil: 'networkidle0', timeout: 60000 });
    
    const apiResult = await this.page.evaluate(async (email, password, apiUrl) => {
      try {
        const response = await fetch(`${apiUrl}/v1/admin/auth/login`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ username: email, password })
        });
        return { status: response.status, statusText: response.statusText };
      } catch (e) {
        return { error: e.message };
      }
    }, CONFIG.adminEmail, CONFIG.adminPassword, CONFIG.apiUrl);

    console.log('Admin login API response:', apiResult);
    if (apiResult.status === 404) {
      this.findings.push({
        severity: 'CRITICAL',
        category: 'Backend API',
        title: 'Admin login API returns 404 Not Found',
        detail: `POST ${CONFIG.apiUrl}/v1/admin/auth/login returns 404. The admin authentication backend is not implemented.`
      });
    }
    return apiResult;
  }

  async testUserLoginAndAdminAccess() {
    console.log('\n=== Testing Regular User Login + Admin Access ===');
    await this.page.goto(`${CONFIG.baseUrl}/auth/login`, { waitUntil: 'networkidle0', timeout: 60000 });
    await this.page.waitForTimeout(2000);

    // Try login with regular user credentials
    try {
      const emailInput = await this.page.$('input[type="email"], input[name="email"], input[id="email"]');
      const passwordInput = await this.page.$('input[type="password"]');
      const submitButton = await this.page.$('button[type="submit"]');

      if (emailInput && passwordInput && submitButton) {
        await emailInput.type(CONFIG.userEmail);
        await passwordInput.type(CONFIG.userPassword);
        await Promise.all([
          this.page.waitForNavigation({ waitUntil: 'networkidle0', timeout: 30000 }).catch(() => null),
          submitButton.click()
        ]);
        await this.page.waitForTimeout(3000);

        const currentUrl = this.page.url();
        console.log('After user login, URL:', currentUrl);

        if (currentUrl.includes('/console') || currentUrl === CONFIG.baseUrl + '/') {
          console.log('Regular user login SUCCESS');

          // Navigate to admin panel
          await this.page.goto(`${CONFIG.baseUrl}/admin`, { waitUntil: 'networkidle0', timeout: 30000 });
          await this.page.waitForTimeout(3000);
          const adminUrl = this.page.url();
          console.log('After navigating to /admin, URL:', adminUrl);

          if (adminUrl.includes('/auth/admin') || adminUrl.includes('/auth/login')) {
            this.findings.push({
              severity: 'INFO',
              category: 'Auth Behavior',
              title: 'Regular users are redirected away from admin panel',
              detail: `User ${CONFIG.userEmail} successfully logged in but was redirected from /admin to ${adminUrl}. This is expected behavior if user lacks admin privileges.`
            });
          } else if (adminUrl.includes('/admin')) {
            this.findings.push({
              severity: 'INFO',
              category: 'Auth Behavior',
              title: 'Regular user CAN access admin panel',
              detail: `User ${CONFIG.userEmail} was able to access ${adminUrl}. This user may have admin privileges.`
            });
          }
        } else {
          console.log('Regular user login may have failed, URL:', currentUrl);
        }
      }
    } catch (e) {
      console.error('User login test error:', e.message);
    }
  }

  async testPage(pageInfo) {
    const { path, name, critical } = pageInfo;
    const startTime = Date.now();
    const result = {
      name,
      path,
      critical,
      status: 'pending',
      loadTime: 0,
      errors: [],
      pageInfo: null
    };

    console.log(`\nTesting: ${name} (${path})`);

    try {
      await this.page.goto(`${CONFIG.baseUrl}${path}`, { waitUntil: 'networkidle0', timeout: 60000 });
      await this.page.waitForTimeout(3000);

      const pageData = await this.page.evaluate(() => {
        const bodyText = document.body.innerText;
        const lowerText = bodyText.toLowerCase();
        return {
          title: document.title,
          url: window.location.href,
          has404: lowerText.includes('404') || lowerText.includes('not found') || lowerText.includes('找不到'),
          has401: lowerText.includes('401') || lowerText.includes('unauthorized') || lowerText.includes('无权访问'),
          has403: lowerText.includes('403') || lowerText.includes('forbidden') || lowerText.includes('禁止访问'),
          has500: lowerText.includes('500') || lowerText.includes('internal server error'),
          has501: lowerText.includes('501') || lowerText.includes('not implemented') || lowerText.includes('尚未实现'),
          hasAdminPanel: lowerText.includes('管理后台') && (lowerText.includes('用户管理') || lowerText.includes('dashboard') || lowerText.includes('仪表盘')),
          isLoginPage: lowerText.includes('管理员登录') || lowerText.includes('admin login'),
          bodyLength: bodyText.length,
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
      } else if (pageData.has501) {
        result.status = 'FAIL';
        result.errors.push('501 - Not Implemented');
      } else if (pageData.isLoginPage) {
        result.status = 'FAIL';
        result.errors.push('Redirects to login - admin auth not working');
      } else if (!pageData.hasAdminPanel) {
        result.status = 'WARNING';
        result.errors.push('Page does not appear to load admin panel content');
      } else {
        result.status = 'PASS';
      }

      const icon = result.status === 'PASS' ? '✅' : result.status === 'WARNING' ? '⚠️' : '❌';
      console.log(`  ${icon} ${result.status} (${result.loadTime}ms)`);
      console.log(`  URL after load: ${pageData.url}`);
      console.log(`  Is login page: ${pageData.isLoginPage}`);
      if (result.errors.length > 0) console.log(`  Issues: ${result.errors.join('; ')}`);

      // Screenshot
      const screenshotPath = `/tmp/admin-test-v3-${name.replace(/[^a-zA-Z0-9]/g, '-')}.png`;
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

  generateReport() {
    const passed = this.results.filter(r => r.status === 'PASS').length;
    const warning = this.results.filter(r => r.status === 'WARNING').length;
    const failed = this.results.filter(r => r.status === 'FAIL').length;
    const error = this.results.filter(r => r.status === 'ERROR').length;

    let report = '\n' + '='.repeat(80) + '\n';
    report += 'GAAS PLATFORM ADMIN BACKEND COMPREHENSIVE TEST REPORT\n';
    report += '='.repeat(80) + '\n\n';

    report += `Test URL:      ${CONFIG.baseUrl}\n`;
    report += `API URL:       ${CONFIG.apiUrl}\n`;
    report += `Admin Email:   ${CONFIG.adminEmail}\n`;
    report += `Test User:     ${CONFIG.userEmail}\n`;
    report += `Test Time:     ${new Date().toISOString()}\n\n`;

    report += 'EXECUTIVE SUMMARY\n';
    report += '-'.repeat(40) + '\n';
    report += `Total Pages Tested: ${this.results.length}\n`;
    report += `PASS:               ${passed}\n`;
    report += `WARNING:            ${warning}\n`;
    report += `FAIL:               ${failed}\n`;
    report += `ERROR:              ${error}\n\n`;

    // Findings
    if (this.findings.length > 0) {
      report += 'KEY FINDINGS\n';
      report += '-'.repeat(40) + '\n';
      this.findings.forEach(f => {
        report += `[${f.severity}] ${f.category}: ${f.title}\n`;
        report += `    ${f.detail}\n\n`;
      });
    }

    // Critical pages
    report += '\nCRITICAL PAGES STATUS\n';
    report += '-'.repeat(40) + '\n';
    this.results.filter(r => r.critical).forEach(r => {
      const icon = r.status === 'PASS' ? '✅' : r.status === 'WARNING' ? '⚠️' : '❌';
      report += `${icon} ${r.name} (${r.path}) - ${r.status}\n`;
      if (r.errors.length > 0) report += `    ${r.errors.join('; ')}\n`;
    });

    // All pages
    report += '\nALL PAGES STATUS\n';
    report += '-'.repeat(40) + '\n';
    for (const r of this.results) {
      const icon = r.status === 'PASS' ? '✅' : r.status === 'WARNING' ? '⚠️' : r.status === 'FAIL' ? '❌' : '🚨';
      report += `${icon} ${r.name} ${r.critical ? '[CRITICAL]' : ''}\n`;
      report += `   Path:   ${r.path}\n`;
      report += `   Status: ${r.status}\n`;
      if (r.errors.length > 0) report += `   Issues: ${r.errors.join('; ')}\n`;
      report += `   Final URL: ${r.pageInfo?.url || 'N/A'}\n`;
      report += '\n';
    }

    // API errors
    const adminApiErrors = this.allApiErrors.filter(e => e.url.includes('/admin') || e.url.includes('/v1/admin'));
    if (adminApiErrors.length > 0) {
      report += '\nADMIN API ERRORS\n';
      report += '-'.repeat(40) + '\n';
      adminApiErrors.forEach(e => {
        report += `• ${e.status} ${e.url}\n`;
      });
    }

    report += '\n' + '='.repeat(80) + '\n';
    return report;
  }

  async cleanup() {
    if (this.browser) await this.browser.close();
  }
}

async function main() {
  const runner = new AdminTestRunner();

  try {
    await runner.init();

    // Test 1: Admin Login API
    await runner.testAdminLoginApi();

    // Test 2: Regular user login and admin access
    await runner.testUserLoginAndAdminAccess();

    // Test 3: Test all admin pages (as unauthenticated)
    console.log('\n=== Testing Admin Pages Direct Access ===');
    for (const pageInfo of ADMIN_PAGES) {
      await runner.testPage(pageInfo);
    }

    const report = runner.generateReport();
    console.log(report);

    const fs = require('fs');
    fs.writeFileSync('/tmp/admin-backend-test-report-v3.txt', report);
    console.log('\nReport saved to: /tmp/admin-backend-test-report-v3.txt');

  } catch (error) {
    console.error('Test execution error:', error);
  } finally {
    await runner.cleanup();
  }
}

main();
