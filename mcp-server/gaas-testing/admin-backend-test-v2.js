#!/usr/bin/env node
/**
 * GAAS Platform Admin Backend Automated Testing - Version 2
 * Uses API-based authentication with session cookies
 */

const puppeteer = require('puppeteer');

const CONFIG = {
  baseUrl: process.env.GAAS_BASE_URL || 'https://www.aizcspace.com',
  apiUrl: process.env.GAAS_API_URL || 'https://gateway.aizcspace.com',
  credentials: {
    email: process.env.ADMIN_EMAIL || 'admin@aizcspace.com',
    password: process.env.ADMIN_PASSWORD || process.env.TEST_USER_PASSWORD || 'your-test-password'
  },
  headless: process.env.HEADLESS !== 'false'
};

// Actual admin routes from frontend/src/App.tsx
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
    this.allApiCalls = [];
    this.authToken = null;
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

    // Capture console logs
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
      const isApi = url.includes('/api/') || url.includes('/v1/');
      if (isApi) {
        this.allApiCalls.push({ url, status });
        if (status >= 400) {
          this.allApiErrors.push({ url, status, statusText: response.statusText() });
        }
      }
    });

    console.log('Browser initialized');
  }

  async loginViaApi() {
    console.log('\nAttempting login via API...');
    
    try {
      // First navigate to set cookies
      await this.page.goto(`${CONFIG.baseUrl}/auth/admin`, { waitUntil: 'networkidle0', timeout: 60000 });
      await this.page.waitForTimeout(2000);

      // Try to perform login via JavaScript injection in the page context
      const loginResult = await this.page.evaluate(async (email, password, apiUrl) => {
        try {
          const response = await fetch(`${apiUrl}/v1/admin/auth/login`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username: email, password })
          });
          
          if (!response.ok) {
            return { success: false, error: `HTTP ${response.status}` };
          }
          
          const data = await response.json();
          return { success: true, data };
        } catch (e) {
          return { success: false, error: e.message };
        }
      }, CONFIG.credentials.email, CONFIG.credentials.password, CONFIG.apiUrl);

      console.log('  Login API result:', loginResult.success ? 'Success' : 'Failed');
      
      if (!loginResult.success) {
        console.log('  Error:', loginResult.error);
        return false;
      }

      // Extract token and set it in localStorage/sessionStorage
      if (loginResult.data?.data?.token) {
        this.authToken = loginResult.data.data.token;
        
        // Set token in page context
        await this.page.evaluate((token, userData) => {
          localStorage.setItem('access_token', token);
          localStorage.setItem('refresh_token', token);
          localStorage.setItem('auth_user', JSON.stringify(userData));
          
          // Trigger storage events for React to pick up
          window.dispatchEvent(new StorageEvent('storage', { key: 'access_token' }));
        }, this.authToken, loginResult.data.data.admin || {});

        console.log('  Token stored in localStorage');
      }

      // Navigate to admin dashboard to verify
      await this.page.goto(`${CONFIG.baseUrl}/admin`, { waitUntil: 'networkidle0', timeout: 30000 });
      await this.page.waitForTimeout(3000);
      
      const url = this.page.url();
      const bodyText = await this.page.evaluate(() => document.body.innerText);
      
      console.log('  Current URL:', url);
      console.log('  Page title:', await this.page.title());
      
      // Check if we're actually on admin panel
      const isAdminPanel = bodyText.includes('管理后台') || 
                          bodyText.includes('Admin') || 
                          bodyText.includes('Dashboard') ||
                          url.includes('/admin');
      
      if (isAdminPanel) {
        console.log('✅ Login successful, admin panel accessible');
        return true;
      } else {
        console.log('⚠️ Login may have succeeded but admin panel not detected');
        console.log('  Body text preview:', bodyText.substring(0, 200));
        return false;
      }
    } catch (error) {
      console.error('Login error:', error.message);
      return false;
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
      consoleErrors: [],
      apiErrors: [],
      apiCalls: [],
      screenshot: null,
      pageInfo: null
    };

    console.log(`\nTesting: ${name} (${path})`);

    try {
      await this.page.goto(`${CONFIG.baseUrl}${path}`, { waitUntil: 'networkidle0', timeout: 60000 });
      await this.page.waitForTimeout(3000);

      // Gather page information
      const pageData = await this.page.evaluate(() => {
        const bodyText = document.body.innerText;
        const lowerText = bodyText.toLowerCase();
        return {
          title: document.title,
          url: window.location.href,
          has404: lowerText.includes('404') || lowerText.includes('not found') || lowerText.includes('找不到'),
          has401: lowerText.includes('401') || lowerText.includes('unauthorized') || lowerText.includes('无权访问') || lowerText.includes('未授权'),
          has403: lowerText.includes('403') || lowerText.includes('forbidden') || lowerText.includes('禁止访问'),
          has500: lowerText.includes('500') || lowerText.includes('internal server error') || lowerText.includes('服务器内部错误'),
          has501: lowerText.includes('501') || lowerText.includes('not implemented') || lowerText.includes('尚未实现'),
          hasError: lowerText.includes('error') || lowerText.includes('错误') || lowerText.includes('failed') || lowerText.includes('失败'),
          hasCrash: lowerText.includes('crashed') || lowerText.includes('崩溃') || lowerText.includes('something went wrong'),
          bodyLength: bodyText.length,
          hasContent: bodyText.length > 100,
          elementCounts: {
            buttons: document.querySelectorAll('button').length,
            links: document.querySelectorAll('a').length,
            inputs: document.querySelectorAll('input').length,
            tables: document.querySelectorAll('table').length,
            selects: document.querySelectorAll('select').length
          }
        };
      });

      result.pageInfo = pageData;
      result.loadTime = Date.now() - startTime;

      // Filter errors
      const pageUrl = `${CONFIG.baseUrl}${path}`;
      result.consoleErrors = this.allConsoleErrors.filter(e => e.url.includes(path) || e.url === pageData.url).slice(-20);
      result.apiErrors = this.allApiErrors.filter(e => e.url.includes(path) || e.url.includes('/api/')).slice(-20);
      result.apiCalls = this.allApiCalls.filter(e => e.url.includes(path) || e.url.includes('/api/')).slice(-50);

      // Determine status
      if (pageData.has404) {
        result.status = 'FAIL';
        result.errors.push('404 - Page not found');
      } else if (pageData.has401 || pageData.has403) {
        result.status = 'FAIL';
        result.errors.push('Unauthorized/Forbidden access');
      } else if (pageData.has500) {
        result.status = 'FAIL';
        result.errors.push('500 - Internal Server Error');
      } else if (pageData.has501) {
        result.status = 'FAIL';
        result.errors.push('501 - Not Implemented');
      } else if (pageData.hasCrash) {
        result.status = 'FAIL';
        result.errors.push('Page crashed');
      } else if (!pageData.hasContent) {
        result.status = 'FAIL';
        result.errors.push('Page has no content');
      } else if (result.apiErrors.length > 3 || result.consoleErrors.length > 5) {
        result.status = 'FAIL';
        result.errors.push(`${result.consoleErrors.length} console errors, ${result.apiErrors.length} API errors`);
      } else if (result.apiErrors.length > 0 || result.consoleErrors.length > 0 || pageData.hasError) {
        result.status = 'WARNING';
        if (pageData.hasError) result.errors.push('Page contains error text');
        if (result.apiErrors.length > 0) result.errors.push(`${result.apiErrors.length} API errors`);
        if (result.consoleErrors.length > 0) result.errors.push(`${result.consoleErrors.length} console errors`);
      } else {
        result.status = 'PASS';
      }

      // Screenshot
      const safeName = name.replace(/[^a-zA-Z0-9]/g, '-');
      const screenshotPath = `/tmp/admin-test-${safeName}-${Date.now()}.png`;
      await this.page.screenshot({ path: screenshotPath, fullPage: true });
      result.screenshot = screenshotPath;

      const icon = result.status === 'PASS' ? '✅' : result.status === 'WARNING' ? '⚠️' : '❌';
      console.log(`  ${icon} ${result.status} (${result.loadTime}ms)`);
      console.log(`  Title: ${pageData.title}`);
      console.log(`  Elements: ${JSON.stringify(pageData.elementCounts)}`);
      if (result.errors.length > 0) {
        console.log(`  Issues: ${result.errors.join('; ')}`);
      }

      // Log API errors
      if (result.apiErrors.length > 0) {
        result.apiErrors.slice(0, 3).forEach(e => {
          console.log(`  API Error: ${e.status} ${e.url.substring(0, 100)}`);
        });
      }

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
    const criticalFailed = this.results.filter(r => r.critical && (r.status === 'FAIL' || r.status === 'ERROR')).length;

    let report = '\n' + '='.repeat(80) + '\n';
    report += 'GAAS PLATFORM ADMIN BACKEND TEST REPORT\n';
    report += '='.repeat(80) + '\n\n';

    report += `Test URL:    ${CONFIG.baseUrl}\n`;
    report += `API URL:     ${CONFIG.apiUrl}\n`;
    report += `Test User:   ${CONFIG.credentials.email}\n`;
    report += `Test Time:   ${new Date().toISOString()}\n\n`;

    report += 'SUMMARY\n';
    report += '-'.repeat(40) + '\n';
    report += `Total Pages:   ${this.results.length}\n`;
    report += `PASS:          ${passed}\n`;
    report += `WARNING:       ${warning}\n`;
    report += `FAIL:          ${failed}\n`;
    report += `ERROR:         ${error}\n`;
    report += `Critical Fail: ${criticalFailed}\n\n`;

    // Critical pages status
    report += 'CRITICAL PAGES STATUS\n';
    report += '-'.repeat(40) + '\n';
    this.results.filter(r => r.critical).forEach(r => {
      const icon = r.status === 'PASS' ? '✅' : r.status === 'WARNING' ? '⚠️' : '❌';
      report += `${icon} ${r.name} (${r.path}) - ${r.status}\n`;
      if (r.errors.length > 0) {
        report += `    Issues: ${r.errors.join('; ')}\n`;
      }
    });
    report += '\n';

    // All pages detail
    report += 'ALL PAGES DETAIL\n';
    report += '-'.repeat(40) + '\n';
    for (const r of this.results) {
      const icon = r.status === 'PASS' ? '✅' : r.status === 'WARNING' ? '⚠️' : r.status === 'FAIL' ? '❌' : '🚨';
      report += `${icon} ${r.name} ${r.critical ? '[CRITICAL]' : ''}\n`;
      report += `   Path:        ${r.path}\n`;
      report += `   Status:      ${r.status} (${r.loadTime}ms)\n`;
      if (r.errors.length > 0) {
        report += `   Issues:      ${r.errors.join('; ')}\n`;
      }
      if (r.apiErrors.length > 0) {
        report += `   API Errors:\n`;
        r.apiErrors.slice(0, 3).forEach(e => {
          report += `     - ${e.status} ${e.url}\n`;
        });
      }
      report += `   Elements:    buttons=${r.pageInfo?.elementCounts?.buttons || 0}, links=${r.pageInfo?.elementCounts?.links || 0}, inputs=${r.pageInfo?.elementCounts?.inputs || 0}, tables=${r.pageInfo?.elementCounts?.tables || 0}\n`;
      report += '\n';
    }

    // API errors summary
    if (this.allApiErrors.length > 0) {
      report += '\nAPI ERRORS SUMMARY (Unique)\n';
      report += '-'.repeat(40) + '\n';
      const uniqueErrors = [...new Map(this.allApiErrors.map(e => [`${e.status} ${e.url}`, e])).values()];
      uniqueErrors.forEach(e => {
        report += `• ${e.status} ${e.url}\n`;
      });
    }

    // Console errors summary
    if (this.allConsoleErrors.length > 0) {
      report += '\nCONSOLE ERRORS SUMMARY (Unique, first 20)\n';
      report += '-'.repeat(40) + '\n';
      const uniqueErrors = [...new Set(this.allConsoleErrors.map(e => e.text))];
      uniqueErrors.slice(0, 20).forEach(err => {
        report += `• ${err.substring(0, 150)}${err.length > 150 ? '...' : ''}\n`;
      });
    }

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
  const runner = new AdminTestRunner();

  try {
    await runner.init();

    const loginSuccess = await runner.loginViaApi();
    if (!loginSuccess) {
      console.log('\n⚠️ Login may have failed, but continuing with tests...');
    }

    console.log(`\nStarting admin backend tests for ${ADMIN_PAGES.length} pages...`);
    for (const pageInfo of ADMIN_PAGES) {
      await runner.testPage(pageInfo);
    }

    const report = runner.generateReport();
    console.log(report);

    const fs = require('fs');
    const reportPath = '/tmp/admin-backend-test-report-v2.txt';
    fs.writeFileSync(reportPath, report);
    console.log(`\nFull report saved to: ${reportPath}`);

    const failedCount = runner.results.filter(r => r.status === 'FAIL' || r.status === 'ERROR').length;
    process.exit(failedCount > 0 ? 1 : 0);

  } catch (error) {
    console.error('\nTest execution error:', error);
    process.exit(1);
  } finally {
    await runner.cleanup();
  }
}

main();
