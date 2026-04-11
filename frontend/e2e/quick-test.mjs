import { chromium } from 'playwright-core';

const BASE_URL = 'https://aizcspace.com';
const USER_EMAIL = 'huhuimike1985@gmail.com';
const USER_PASSWORD = '49483041aA!';

function log(name, ok, detail = '') {
  console.log(`${ok ? '✅' : '❌'} ${name} ${detail}`);
}

async function testPage(page, name, url, checkFn) {
  try {
    await page.goto(url, { waitUntil: 'networkidle', timeout: 15000 });
    await page.waitForTimeout(2000);
    const ok = await checkFn(page);
    const errors = await page.evaluate(() =>
      performance.getEntriesByType('resource')
        .filter(r => r.name.includes('/api/') && (!r.responseStatus || r.responseStatus >= 400))
        .map(r => ({ url: r.name, status: r.responseStatus }))
    );
    log(name, ok, errors.length ? `(API errors: ${errors.length})` : '');
    if (errors.length) {
      errors.slice(0, 3).forEach(e => console.log('   ', e.status, e.url));
    }
    return ok;
  } catch (e) {
    log(name, false, e.message);
    return false;
  }
}

async function main() {
  const browser = await chromium.launch({ headless: true });
  const context = await browser.newContext();
  const page = await context.newPage();

  // 1. 登录
  await page.goto(`${BASE_URL}/auth/login`);
  await page.locator('input[type="email"]').or(page.locator('input[name="email"]')).first().fill(USER_EMAIL);
  await page.locator('input[type="password"]').first().fill(USER_PASSWORD);
  await page.locator('button[type="submit"]').first().click();
  await page.waitForTimeout(5000);

  const loggedIn = !page.url().includes('/auth/login');
  log('登录成功', loggedIn, `当前URL: ${page.url()}`);
  if (!loggedIn) {
    await browser.close();
    process.exit(1);
  }

  // 2. 测试各个页面
  await testPage(page, '个人设置 /console/personal-settings', `${BASE_URL}/console/personal-settings`, async p => {
    const body = await p.locator('body').textContent();
    return body.includes('个人设置') || body.includes('Personal Settings') || body.includes('Profile');
  });

  await testPage(page, 'Dashboard /console/dashboard', `${BASE_URL}/console/dashboard`, async p => {
    const body = await p.locator('body').textContent();
    return body.length > 50;
  });

  await testPage(page, 'Workflows /console/workflows', `${BASE_URL}/console/workflows`, async p => {
    const body = await p.locator('body').textContent();
    return body.length > 50;
  });

  await testPage(page, '个人设置-通知 /console/personal-settings/notifications', `${BASE_URL}/console/personal-settings/notifications`, async p => {
    const body = await p.locator('body').textContent();
    return body.length > 50;
  });

  await testPage(page, '个人设置-安全 /console/personal-settings/security', `${BASE_URL}/console/personal-settings/security`, async p => {
    const body = await p.locator('body').textContent();
    return body.length > 50;
  });

  await page.screenshot({ path: '/tmp/console-dashboard.png', fullPage: true });
  console.log('截图已保存 /tmp/console-dashboard.png');

  await browser.close();
}

main().catch(e => { console.error(e); process.exit(1); });
