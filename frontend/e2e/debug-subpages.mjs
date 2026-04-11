import { chromium } from 'playwright-core';

const BASE_URL = 'https://aizcspace.com';
const USER_EMAIL = 'huhuimike1985@gmail.com';
const USER_PASSWORD = '49483041aA!';

async function main() {
  const browser = await chromium.launch({ headless: true });
  const context = await browser.newContext();
  const page = await context.newPage();

  // 登录
  await page.goto(`${BASE_URL}/auth/login`);
  await page.locator('input[type="email"]').or(page.locator('input[name="email"]')).first().fill(USER_EMAIL);
  await page.locator('input[type="password"]').first().fill(USER_PASSWORD);
  await page.locator('button[type="submit"]').first().click();
  await page.waitForTimeout(5000);

  for (const path of ['/console/personal-settings/notifications', '/console/personal-settings/security']) {
    console.log(`\n--- Testing ${path} ---`);
    try {
      await page.goto(`${BASE_URL}${path}`, { waitUntil: 'networkidle', timeout: 15000 });
      await page.waitForTimeout(2000);
      console.log('URL:', page.url());
      const title = await page.title();
      console.log('Title:', title);
      const body = await page.locator('body').textContent();
      console.log('Body preview:', body.substring(0, 200).replace(/\s+/g, ' '));

      const errors = await page.evaluate(() =>
        performance.getEntriesByType('resource')
          .filter(r => r.name.includes('/api/') && (!r.responseStatus || r.responseStatus >= 400))
          .map(r => ({ url: r.name, status: r.responseStatus }))
      );
      if (errors.length) {
        console.log('API errors:', errors);
      } else {
        console.log('No API errors');
      }
    } catch (e) {
      console.log('Error:', e.message);
    }
  }

  await browser.close();
}

main().catch(e => { console.error(e); process.exit(1); });
