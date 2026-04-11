import { chromium } from 'playwright-core';

async function main() {
  const browser = await chromium.launch({ headless: true });
  const page = await browser.newPage();

  // 直接发请求不带认证看看
  const resp1 = await page.evaluate(async () => {
    try {
      const r = await fetch('/api/v2/projects?page=1&limit=5', { credentials: 'omit' });
      return { status: r.status, text: await r.text() };
    } catch (e) {
      return { error: e.message };
    }
  });
  console.log('No auth:', resp1);

  // 登录
  await page.goto('https://aizcspace.com/auth/login');
  await page.locator('input[type="email"]').or(page.locator('input[name="email"]')).first().fill('huhuimike1985@gmail.com');
  await page.locator('input[type="password"]').first().fill('49483041aA!');
  await page.locator('button[type="submit"]').first().click();
  await page.waitForTimeout(5000);

  // 用页面 cookie 发请求
  const resp2 = await page.evaluate(async () => {
    try {
      const r = await fetch('/api/v2/projects?page=1&limit=5', { credentials: 'include' });
      return { status: r.status, text: await r.text() };
    } catch (e) {
      return { error: e.message };
    }
  });
  console.log('With auth:', resp2);

  await browser.close();
}

main().catch(console.error);
