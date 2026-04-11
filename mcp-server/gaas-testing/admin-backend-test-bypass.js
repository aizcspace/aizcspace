#!/usr/bin/env node
/**
 * GAAS Platform Admin Backend - Auth Bypass Test
 * Injects fake admin auth to test if frontend admin pages render correctly
 */

const puppeteer = require('puppeteer');

const CONFIG = {
  baseUrl: process.env.GAAS_BASE_URL || 'https://www.aizcspace.com',
  headless: process.env.HEADLESS !== 'false'
};

const ADMIN_PAGES = [
  { path: '/admin', name: 'Admin Dashboard', critical: true },
  { path: '/admin/users', name: 'User Management', critical: true },
  { path: '/admin/projects', name: 'Project Review', critical: true },
  { path: '/admin/organization', name: 'Organization Management', critical: true },
  { path: '/admin/billing', name: 'Billing Management', critical: true },
  { path: '/admin/monitoring', name: 'Monitoring', critical: false },
  { path: '/admin/settings', name: 'Admin Settings', critical: false }
];

class AdminBypassTest {
  constructor() {
    this.browser = null;
    this.page = null;
    this.results = [];
  }

  async init() {
    this.browser = await puppeteer.launch({
      headless: 'new',
      executablePath: process.env.PUPPETEER_EXECUTABLE_PATH || '/usr/bin/google-chrome',
      args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage', '--window-size=1920,1080']
    });
    this.page = await this.browser.newPage();
    await this.page.setViewport({ width: 1920, height: 1080 });
  }

  async injectAdminAuth() {
    console.log('Injecting admin auth into localStorage...');
    await this.page.goto(`${CONFIG.baseUrl}/auth/admin`, { waitUntil: 'networkidle0', timeout: 30000 });
    
    await this.page.evaluate(() => {
      const authData = {
        isAuthenticated: true,
        isAdmin: true,
        accessToken: 'fake-admin-token-for-testing',
        refreshToken: 'fake-refresh-token',
        userId: 'admin-test-user',
        userInfo: {
          id: 'admin-test-user',
          email: 'admin@aizcspace.com',
          name: 'Test Admin',
          role: 'admin',
          is_superuser: true
        },
        expiresAt: new Date(Date.now() + 24 * 60 * 60 * 1000).toISOString()
      };
      localStorage.setItem('r2r_auth', JSON.stringify(authData));
      localStorage.setItem('access_token', authData.accessToken);
      window.dispatchEvent(new StorageEvent('storage', { key: 'r2r_auth' }));
    });
    console.log('Admin auth injected');
  }

  async testPage(pageInfo) {
    const { path, name, critical } = pageInfo;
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
          isRedirected: !window.location.href.includes('/admin'),
          has404: lowerText.includes('404') || lowerText.includes('not found'),
          has500: lowerText.includes('500') || lowerText.includes('server error'),
          has501: lowerText.includes('501') || lowerText.includes('not implemented'),
          hasCrash: lowerText.includes('crashed') || lowerText.includes('something went wrong'),
          bodyLength: bodyText.length,
          hasAdminContent: lowerText.includes('管理后台') || lowerText.includes('dashboard') || lowerText.includes('用户') || lowerText.includes('项目'),
          elementCounts: {
            buttons: document.querySelectorAll('button').length,
            links: document.querySelectorAll('a').length,
            inputs: document.querySelectorAll('input').length,
            tables: document.querySelectorAll('table').length
          }
        };
      });

      const result = {
        name,
        path,
        critical,
        ...pageData,
        screenshot: `/tmp/admin-bypass-${name.replace(/[^a-zA-Z0-9]/g, '-')}.png`
      };

      await this.page.screenshot({ path: result.screenshot, fullPage: true });

      const status = pageData.isRedirected ? 'REDIRECTED' : 
                    (pageData.has404 || pageData.has500 || pageData.has501 || pageData.hasCrash) ? 'BROKEN' : 
                    pageData.hasAdminContent ? 'RENDERED' : 'EMPTY';

      console.log(`  Status: ${status}`);
      console.log(`  URL: ${pageData.url}`);
      console.log(`  Elements: ${JSON.stringify(pageData.elementCounts)}`);
      console.log(`  Body length: ${pageData.bodyLength}`);
      console.log(`  Has admin content: ${pageData.hasAdminContent}`);

      this.results.push({ ...result, testStatus: status });
      return result;

    } catch (error) {
      console.error(`  ERROR: ${error.message}`);
      this.results.push({ name, path, critical, testStatus: 'ERROR', error: error.message });
    }
  }

  async cleanup() {
    if (this.browser) await this.browser.close();
  }
}

async function main() {
  const tester = new AdminBypassTest();
  try {
    await tester.init();
    await tester.injectAdminAuth();

    for (const page of ADMIN_PAGES) {
      await tester.testPage(page);
    }

    console.log('\n=== BYPASS TEST SUMMARY ===');
    tester.results.forEach(r => {
      console.log(`${r.testStatus}: ${r.name} -> ${r.url || 'N/A'}`);
    });

  } finally {
    await tester.cleanup();
  }
}

main();
