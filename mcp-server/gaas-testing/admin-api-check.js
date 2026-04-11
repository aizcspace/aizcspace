#!/usr/bin/env node
const puppeteer = require('puppeteer');

async function main() {
  const browser = await puppeteer.launch({
    headless: 'new',
    executablePath: process.env.PUPPETEER_EXECUTABLE_PATH || '/usr/bin/google-chrome',
    args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage']
  });
  const page = await browser.newPage();
  await page.setViewport({ width: 1920, height: 1080 });

  const errors = [];
  page.on('response', response => {
    const status = response.status();
    if (status >= 400) {
      errors.push({
        url: response.url(),
        status,
        statusText: response.statusText()
      });
    }
  });

  // Inject auth and navigate to admin users page
  await page.goto('https://www.aizcspace.com/auth/admin', { waitUntil: 'networkidle0', timeout: 30000 });
  await page.evaluate(() => {
    const authData = {
      isAuthenticated: true,
      isAdmin: true,
      accessToken: 'fake-token',
      userInfo: { id: '1', email: 'admin@aizcspace.com', name: 'Admin', role: 'admin', is_superuser: true },
      expiresAt: new Date(Date.now() + 24 * 60 * 60 * 1000).toISOString()
    };
    localStorage.setItem('r2r_auth', JSON.stringify(authData));
    localStorage.setItem('access_token', 'fake-token');
  });

  // Test multiple pages and collect all API errors
  const pages = [
    '/admin/users',
    '/admin/projects',
    '/admin/organization',
    '/admin/billing',
    '/admin/monitoring'
  ];

  for (const path of pages) {
    console.log(`\nChecking ${path}...`);
    errors.length = 0; // reset for each page
    await page.goto(`https://www.aizcspace.com${path}`, { waitUntil: 'networkidle0', timeout: 60000 });
    await page.waitForTimeout(5000); // Wait for API calls
    
    if (errors.length > 0) {
      console.log(`  API Errors (${errors.length}):`);
      errors.forEach(e => console.log(`    ${e.status} ${e.url}`));
    } else {
      console.log('  No API errors detected');
    }
  }

  await browser.close();
}
main().catch(console.error);
