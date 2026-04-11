import { chromium } from 'playwright-core';

async function main() {
  const browser = await chromium.launch({ headless: true });
  const page = await browser.newPage();

  // 直接请求 API（不带 cookie）
  await page.goto('https://aizcspace.com/api/v2/projects?page=1&limit=5');
  await page.waitForTimeout(2000);
  console.log('No auth URL:', page.url());
  const body1 = await page.locator('pre, body').textContent().catch(() => '');
  console.log('No auth body:', body1.substring(0, 200));

  // 登录后再请求
  await page.goto('https://aizcspace.com/auth/login');
  await page.locator('input[type="email"]').or(page.locator('input[name="email"]')).first().fill('huhuimike1985@gmail.com');
  await page.locator('input[type="password"]').first().fill('49483041aA!');
  await page.locator('button[type="submit"]').first().click();
  await page.waitForTimeout(5000);

  await page.goto('https://aizcspace.com/api/v2/projects?page=1&limit=5');
  await page.waitForTimeout(2000);
  console.log('Auth URL:', page.url());
  const body2 = await page.locator('pre, body').textContent().catch(() => '');
  console.log('Auth body:', body2.substring(0, 200));

  await browser.close();
}

main().catch(console.error);
