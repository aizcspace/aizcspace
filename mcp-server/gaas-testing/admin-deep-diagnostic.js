#!/usr/bin/env node
/**
 * Deep diagnostic for admin backend blank pages
 */

const puppeteer = require('puppeteer');

const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
  credentials: {
    email: 'admin@aizcspace.com',
    password: process.env.ADMIN_PASSWORD || 'your-admin-password'
  },
  headless: true
};

const TEST_PAGES = [
  { path: '/admin', name: 'Admin Dashboard', expected: 'redirect' },
  { path: '/admin/users', name: 'User Management', expected: 'redirect' },
  { path: '/admin/users/roles', name: 'Role Permissions', expected: 'blank' },
  { path: '/admin/billing/transactions', name: 'Transaction Records', expected: 'blank' },
  { path: '/admin/marketplace/models', name: 'AI Model Management', expected: 'blank' },
  { path: '/admin/miner/nodes', name: 'Node Management', expected: 'blank' }
];

async function runDiagnostic() {
  console.log('╔══════════════════════════════════════════════════════════════════════════════╗');
  console.log('║     ADMIN BACKEND - DEEP DIAGNOSTIC                                          ║');
  console.log('╚══════════════════════════════════════════════════════════════════════════════╝');

  const browser = await puppeteer.launch({
    headless: CONFIG.headless,
    executablePath: process.env.PUPPETEER_EXECUTABLE_PATH || '/usr/bin/google-chrome',
    args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage']
  });

  const page = await browser.newPage();
  await page.setViewport({ width: 1920, height: 1080 });

  // Login first
  console.log('\n--- Logging in as admin ---');
  await page.goto(`${CONFIG.baseUrl}/auth/login`, { waitUntil: 'networkidle0', timeout: 60000 });
  await page.waitForTimeout(3000);

  const hasForm = await page.$('input[type="email"], input[name="email"]') !== null;
  if (hasForm) {
    await page.type('input[type="email"], input[name="email"]', CONFIG.credentials.email);
    await page.type('input[type="password"]', CONFIG.credentials.password);
    await Promise.all([
      page.waitForNavigation({ waitUntil: 'networkidle0', timeout: 30000 }).catch(() => null),
      page.click('button[type="submit"]')
    ]);
    await page.waitForTimeout(5000);
  }

  console.log('  Post-login URL:', page.url());

  for (const p of TEST_PAGES) {
    console.log(`\n--- Testing: ${p.name} (${p.path}) ---`);
    const response = await page.goto(`${CONFIG.baseUrl}${p.path}`, {
      waitUntil: 'networkidle0',
      timeout: 60000
    });
    await page.waitForTimeout(4000);

    const htmlInfo = await page.evaluate(() => {
      const html = document.documentElement.innerHTML;
      const body = document.body;
      return {
        url: window.location.href,
        title: document.title,
        htmlLength: html.length,
        bodyLength: body ? body.innerHTML.length : 0,
        bodyTextLength: body ? body.innerText.length : 0,
        hasRootDiv: !!document.getElementById('root'),
        hasAppDiv: !!document.getElementById('app'),
        hasReactRoot: document.querySelectorAll('[data-reactroot], [data-reactid]').length > 0,
        scripts: Array.from(document.querySelectorAll('script[src]')).map(s => s.src).length,
        links: Array.from(document.querySelectorAll('link[rel="stylesheet"]')).map(l => l.href).length,
        first300Chars: html.substring(0, 300).replace(/\s+/g, ' ')
      };
    });

    console.log('  URL:', htmlInfo.url);
    console.log('  Title:', htmlInfo.title);
    console.log('  HTML Length:', htmlInfo.htmlLength);
    console.log('  Body HTML Length:', htmlInfo.bodyLength);
    console.log('  Body Text Length:', htmlInfo.bodyTextLength);
    console.log('  Has #root:', htmlInfo.hasRootDiv);
    console.log('  Has #app:', htmlInfo.hasAppDiv);
    console.log('  Has React markers:', htmlInfo.hasReactRoot);
    console.log('  Script tags:', htmlInfo.scripts);
    console.log('  Stylesheet links:', htmlInfo.links);
    console.log('  First 300 chars:', htmlInfo.first300Chars);

    // Check for specific patterns
    const isRedirect = htmlInfo.url.includes('/auth/admin');
    const isBlankShell = htmlInfo.htmlLength < 1000 && htmlInfo.bodyLength < 100;
    const isReactNotHydrated = htmlInfo.hasRootDiv && htmlInfo.bodyTextLength === 0;

    if (isRedirect) {
      console.log('  DIAGNOSIS: Redirects to login/auth page');
    } else if (isBlankShell) {
      console.log('  DIAGNOSIS: Returns almost-empty HTML shell');
    } else if (isReactNotHydrated) {
      console.log('  DIAGNOSIS: React root exists but app did not hydrate/render');
    } else if (htmlInfo.bodyTextLength === 0) {
      console.log('  DIAGNOSIS: Page rendered with zero visible content');
    } else {
      console.log('  DIAGNOSIS: Page has content');
    }

    // Take screenshot
    const screenshotPath = `/tmp/admin-diag-${p.name.replace(/[^a-zA-Z0-9]/g, '-')}.png`;
    await page.screenshot({ path: screenshotPath, fullPage: true });
    console.log('  Screenshot:', screenshotPath);
  }

  await browser.close();
  console.log('\nDiagnostic complete.');
}

runDiagnostic().catch(console.error);
