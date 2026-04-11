#!/usr/bin/env node
/**
 * GAAS Platform Admin Backend Test Runner
 * Runs comprehensive tests on the admin backend using Puppeteer
 * Based on admin-index.js MCP server logic
 */

const puppeteer = require('puppeteer');
const fs = require('fs');

// Configuration
const CONFIG = {
  baseUrl: process.env.GAAS_BASE_URL || 'https://www.aizcspace.com',
  credentials: {
    email: process.env.ADMIN_EMAIL || 'admin@aizcspace.com',
    password: process.env.ADMIN_PASSWORD || process.env.ADMIN_PASSWORD || 'your-admin-password'
  },
  headless: process.env.HEADLESS !== 'false',
  screenshotDir: '/tmp/admin-test-screenshots'
};

// Ensure screenshot directory exists
if (!fs.existsSync(CONFIG.screenshotDir)) {
  fs.mkdirSync(CONFIG.screenshotDir, { recursive: true });
}

// Admin pages to test
const ADMIN_PAGES = [
  { path: '/admin', name: 'Admin Dashboard', category: 'Core' },
  { path: '/admin/dashboard', name: 'Dashboard Detail', category: 'Core' },
  { path: '/admin/users', name: 'User Management', category: 'Users' },
  { path: '/admin/users/list', name: 'User List', category: 'Users' },
  { path: '/admin/users/roles', name: 'Role Permissions', category: 'Users' },
  { path: '/admin/organizations', name: 'Organization Management', category: 'Users' },
  { path: '/admin/billing', name: 'Billing Management', category: 'Finance' },
  { path: '/admin/billing/transactions', name: 'Transaction Records', category: 'Finance' },
  { path: '/admin/billing/plans', name: 'Plan Management', category: 'Finance' },
  { path: '/admin/marketplace', name: 'Marketplace Management', category: 'Market' },
  { path: '/admin/marketplace/models', name: 'AI Model Management', category: 'Market' },
  { path: '/admin/marketplace/skills', name: 'Skill Management', category: 'Market' },
  { path: '/admin/marketplace/apis', name: 'API Management', category: 'Market' },
  { path: '/admin/miner', name: 'Miner Management', category: 'Miner' },
  { path: '/admin/miner/nodes', name: 'Node Management', category: 'Miner' },
  { path: '/admin/miner/rewards', name: 'Reward Management', category: 'Miner' },
  { path: '/admin/system', name: 'System Settings', category: 'System' },
  { path: '/admin/system/config', name: 'System Config', category: 'System' },
  { path: '/admin/system/logs', name: 'System Logs', category: 'System' },
  { path: '/admin/monitoring', name: 'Monitoring & Alerts', category: 'System' },
  { path: '/admin/security', name: 'Security Audit', category: 'System' },
  { path: '/admin/content', name: 'Content Management', category: 'Content' },
  { path: '/admin/audit', name: 'Operation Audit', category: 'System' }
];

class AdminTestRunner {
  constructor() {
    this.browser = null;
    this.page = null;
    this.results = [];
    this.allConsoleErrors = [];
    this.allApiCalls = [];
    this.allApiErrors = [];
    this.mockDataIndicators = [];
  }

  async init() {
    console.log('Initializing browser...');
    this.browser = await puppeteer.launch({
      headless: CONFIG.headless,
      executablePath: process.env.PUPPETEER_EXECUTABLE_PATH || '/usr/bin/google-chrome',
      args: [
        '--no-sandbox',
        '--disable-setuid-sandbox',
        '--disable-dev-shm-usage',
        '--window-size=1920,1080',
        '--disable-web-security'
      ]
    });
    this.page = await this.browser.newPage();
    await this.page.setViewport({ width: 1920, height: 1080 });

    // Console error listener
    this.page.on('console', msg => {
      const text = msg.text();
      if (msg.type() === 'error') {
        this.allConsoleErrors.push({ url: this.page.url(), text, time: Date.now() });
      }
    });

    // Page error listener
    this.page.on('pageerror', error => {
      this.allConsoleErrors.push({ url: this.page.url(), text: error.message, time: Date.now() });
    });

    // Network response listener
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

  async login() {
    console.log('\n=== Admin Login ===');
    console.log(`Email: ${CONFIG.credentials.email}`);

    await this.page.goto(`${CONFIG.baseUrl}/admin`, {
      waitUntil: 'networkidle0',
      timeout: 60000
    });
    await this.page.waitForTimeout(3000);

    const currentUrl = this.page.url();
    console.log('  Initial URL:', currentUrl);

    // Check if already logged in
    if (currentUrl.includes('/admin') && !currentUrl.includes('/login')) {
      console.log('  Already logged in as admin');
      return true;
    }

    // Try to find login form
    const hasEmailInput = await this.page.$('input[type="email"], input[name="email"], input[id="email"], input[id="username"]') !== null;
    const hasPasswordInput = await this.page.$('input[type="password"]') !== null;

    if (!hasEmailInput || !hasPasswordInput) {
      console.log('  No standard login form found. Taking screenshot...');
      await this.page.screenshot({
        path: `${CONFIG.screenshotDir}/admin-login-no-form.png`,
        fullPage: true
      });
      return false;
    }

    // Fill credentials
    await this.page.type('input[type="email"], input[name="email"], input[id="email"], input[id="username"]', CONFIG.credentials.email);
    await this.page.type('input[type="password"]', CONFIG.credentials.password);

    // Take screenshot before login
    await this.page.screenshot({
      path: `${CONFIG.screenshotDir}/admin-login-filled.png`,
      fullPage: true
    });

    // Click login and wait for navigation
    try {
      await Promise.all([
        this.page.waitForNavigation({ waitUntil: 'networkidle0', timeout: 30000 }).catch(() => null),
        this.page.click('button[type="submit"]')
      ]);
    } catch (e) {
      console.log('  Click/navigation warning:', e.message);
    }

    await this.page.waitForTimeout(5000);

    const afterLoginUrl = this.page.url();
    console.log('  URL after login:', afterLoginUrl);

    const isLoggedIn = afterLoginUrl.includes('/admin') && !afterLoginUrl.includes('/login');

    if (isLoggedIn) {
      console.log('  Login successful');
    } else {
      console.log('  Login may have failed');
      await this.page.screenshot({
        path: `${CONFIG.screenshotDir}/admin-login-failed.png`,
        fullPage: true
      });
    }

    return isLoggedIn;
  }

  async testPage(pageConfig) {
    const { path, name, category } = pageConfig;
    const startTime = Date.now();
    const result = {
      name,
      path,
      category,
      status: 'pending',
      loadTime: 0,
      errors: [],
      apiErrors: [],
      consoleErrors: [],
      pageInfo: null,
      mockDataIndicators: [],
      screenshot: null,
      url: null
    };

    console.log(`\nTesting: ${name} (${path})`);

    try {
      const apiErrorStart = this.allApiErrors.length;
      const consoleErrorStart = this.allConsoleErrors.length;

      await this.page.goto(`${CONFIG.baseUrl}${path}`, {
        waitUntil: 'networkidle0',
        timeout: 60000
      });
      await this.page.waitForTimeout(4000);

      result.apiErrors = this.allApiErrors.slice(apiErrorStart);
      result.consoleErrors = this.allConsoleErrors.slice(consoleErrorStart);

      const pageData = await this.page.evaluate(() => {
        const text = document.body.innerText || '';
        const lowerText = text.toLowerCase();
        const html = document.body.innerHTML || '';

        // Check for mock data indicators
        const mockPatterns = [
          'mock', 'placeholder', 'dummy', 'sample data', 'test data',
          '暂无数据', 'no data available', 'example', 'sandbox',
          '演示数据', '演示', 'simulate', 'fake', 'stub'
        ];
        const foundMockPatterns = mockPatterns.filter(p => lowerText.includes(p));

        // Check for table loading states
        const hasSkeleton = !!document.querySelector('.skeleton, [class*="skeleton"], [class*="loading"]');
        const hasSpinners = !!document.querySelector('.ant-spin, [class*="spinner"], [class*="loader"]');
        const hasEmptyState = lowerText.includes('暂无') || lowerText.includes('empty') || lowerText.includes('no data');

        // Detect API calls from network or scripts
        const scriptTags = Array.from(document.querySelectorAll('script')).map(s => s.src || s.innerText?.substring(0, 100));

        return {
          title: document.title,
          url: window.location.href,
          has404: lowerText.includes('404') || lowerText.includes('not found') || lowerText.includes('找不到'),
          has401: lowerText.includes('401') || lowerText.includes('unauthorized'),
          has403: lowerText.includes('403') || lowerText.includes('forbidden') || lowerText.includes('无权访问') || lowerText.includes('禁止访问'),
          has500: lowerText.includes('500') || lowerText.includes('internal server error') || lowerText.includes('服务器错误'),
          hasLoginPage: lowerText.includes('登录') || lowerText.includes('login') || lowerText.includes('欢迎回来'),
          isAdminPanel: lowerText.includes('admin') || lowerText.includes('管理') || lowerText.includes('dashboard'),
          bodyLength: text.length,
          elementCounts: {
            buttons: document.querySelectorAll('button').length,
            links: document.querySelectorAll('a').length,
            inputs: document.querySelectorAll('input').length,
            tables: document.querySelectorAll('table').length,
            rows: document.querySelectorAll('tr').length,
            cards: document.querySelectorAll('[class*="card"]').length
          },
          mockPatterns: foundMockPatterns,
          hasSkeleton,
          hasSpinners,
          hasEmptyState,
          first500Chars: text.substring(0, 500)
        };
      });

      result.pageInfo = pageData;
      result.url = pageData.url;
      result.loadTime = Date.now() - startTime;

      // Determine page status
      if (pageData.has404) {
        result.status = 'FAIL';
        result.errors.push('404 - Page not found');
      } else if (pageData.has500) {
        result.status = 'FAIL';
        result.errors.push('500 - Server Error');
      } else if (pageData.has403) {
        result.status = 'FAIL';
        result.errors.push('403 - Forbidden / No admin access');
      } else if (pageData.has401) {
        result.status = 'FAIL';
        result.errors.push('401 - Unauthorized');
      } else if (pageData.hasLoginPage && pageData.bodyLength < 1000) {
        result.status = 'FAIL';
        result.errors.push('Redirected to login page');
      } else if (!pageData.isAdminPanel && pageData.bodyLength < 300) {
        result.status = 'WARNING';
        result.errors.push('Page may not be loading admin content properly');
      } else {
        result.status = 'PASS';
      }

      // Check for mock data indicators
      if (pageData.mockPatterns.length > 0) {
        result.mockDataIndicators.push(`Mock keywords found: ${pageData.mockPatterns.join(', ')}`);
      }
      if (pageData.hasEmptyState && pageData.elementCounts.tables === 0 && pageData.elementCounts.rows < 3) {
        result.mockDataIndicators.push('Empty state with no table data');
      }

      // Log result
      const icon = result.status === 'PASS' ? '✅' : result.status === 'WARNING' ? '⚠️' : '❌';
      console.log(`  ${icon} ${result.status} (${result.loadTime}ms)`);
      console.log(`  URL: ${pageData.url}`);
      console.log(`  Body: ${pageData.bodyLength} chars, Buttons: ${pageData.elementCounts.buttons}, Tables: ${pageData.elementCounts.tables}, Rows: ${pageData.elementCounts.rows}`);

      if (result.errors.length > 0) {
        console.log(`  Issues: ${result.errors.join('; ')}`);
      }
      if (result.apiErrors.length > 0) {
        console.log(`  API Errors:`);
        result.apiErrors.forEach(e => console.log(`    - ${e.status} ${e.url.substring(0, 80)}`));
      }
      if (result.mockDataIndicators.length > 0) {
        console.log(`  Mock Data Indicators: ${result.mockDataIndicators.join('; ')}`);
      }

      // Screenshot
      const screenshotName = `admin-${name.replace(/[^a-zA-Z0-9]/g, '-')}`;
      const screenshotPath = `${CONFIG.screenshotDir}/${screenshotName}.png`;
      await this.page.screenshot({ path: screenshotPath, fullPage: true });
      result.screenshot = screenshotPath;

    } catch (error) {
      result.status = 'ERROR';
      result.errors.push(`Exception: ${error.message}`);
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
    report += 'GAAS PLATFORM ADMIN BACKEND TEST REPORT\n';
    report += '='.repeat(80) + '\n\n';

    report += `Test URL:      ${CONFIG.baseUrl}\n`;
    report += `Admin Email:   ${CONFIG.credentials.email}\n`;
    report += `Test Time:     ${new Date().toISOString()}\n\n`;

    report += 'EXECUTIVE SUMMARY\n';
    report += '-'.repeat(40) + '\n';
    report += `Total Pages Tested: ${this.results.length}\n`;
    report += `PASS:     ${passed}\n`;
    report += `WARNING:  ${warning}\n`;
    report += `FAIL:     ${failed}\n`;
    report += `ERROR:    ${error}\n\n`;

    report += 'ALL PAGES STATUS\n';
    report += '-'.repeat(40) + '\n';

    for (const r of this.results) {
      const icon = r.status === 'PASS' ? '✅' : r.status === 'WARNING' ? '⚠️' : r.status === 'FAIL' ? '❌' : '🚨';
      report += `${icon} ${r.name} [${r.category}]\n`;
      report += `   Path:   ${r.path}\n`;
      report += `   Status: ${r.status}\n`;
      report += `   URL:    ${r.url || 'N/A'}\n`;
      report += `   Load:   ${r.loadTime}ms\n`;
      report += `   Elements: ${JSON.stringify(r.pageInfo?.elementCounts || {})}\n`;

      if (r.errors.length > 0) {
        report += `   Issues: ${r.errors.join('; ')}\n`;
      }
      if (r.apiErrors.length > 0) {
        report += `   API Errors:\n`;
        r.apiErrors.forEach(e => report += `      - ${e.status} ${e.url.substring(0, 100)}\n`);
      }
      if (r.mockDataIndicators.length > 0) {
        report += `   Mock Data Indicators: ${r.mockDataIndicators.join('; ')}\n`;
      }
      if (r.consoleErrors.length > 0) {
        report += `   Console Errors: ${r.consoleErrors.length}\n`;
      }
      report += '\n';
    }

    // API errors summary
    const adminApiErrors = this.allApiErrors.filter(e =>
      e.url.includes('/admin') || e.url.includes('/api/') || e.url.includes('/v1/')
    );
    if (adminApiErrors.length > 0) {
      report += '\nADMIN API ERRORS\n';
      report += '-'.repeat(40) + '\n';
      adminApiErrors.forEach(e => {
        report += `• ${e.status} ${e.url}\n`;
      });
      report += '\n';
    }

    // Mock data summary
    const pagesWithMockData = this.results.filter(r => r.mockDataIndicators.length > 0);
    if (pagesWithMockData.length > 0) {
      report += '\nPAGES WITH MOCK DATA INDICATORS\n';
      report += '-'.repeat(40) + '\n';
      pagesWithMockData.forEach(r => {
        report += `• ${r.name}: ${r.mockDataIndicators.join('; ')}\n`;
      });
      report += '\n';
    }

    // Screenshots
    report += '\nSCREENSHOTS\n';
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
    if (this.browser) {
      await this.browser.close();
    }
  }
}

async function main() {
  console.log('╔══════════════════════════════════════════════════════════════════════════════╗');
  console.log('║     GAAS PLATFORM - ADMIN BACKEND AUTOMATED TEST                             ║');
  console.log('║     Target: https://www.aizcspace.com/admin                                  ║');
  console.log('╚══════════════════════════════════════════════════════════════════════════════╝');

  const runner = new AdminTestRunner();

  try {
    await runner.init();

    const loggedIn = await runner.login();
    if (!loggedIn) {
      console.log('\n❌ Failed to log in as admin. Aborting page tests.');
      // Still test a few pages to see what happens
      console.log('Attempting to test pages anyway to diagnose the issue...\n');
    }

    for (const pageConfig of ADMIN_PAGES) {
      await runner.testPage(pageConfig);
    }

    const report = runner.generateReport();
    console.log(report);

    const reportPath = '/tmp/admin-backend-test-report.txt';
    fs.writeFileSync(reportPath, report);
    console.log(`\nFull report saved to: ${reportPath}`);

    const failed = runner.results.filter(r => r.status === 'FAIL' || r.status === 'ERROR').length;
    process.exit(failed > 0 ? 1 : 0);

  } catch (error) {
    console.error('\nFatal error:', error);
    process.exit(1);
  } finally {
    await runner.cleanup();
  }
}

main();
