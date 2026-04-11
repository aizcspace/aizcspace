import { chromium } from 'playwright-core';

const BASE_URL = 'https://aizcspace.com';
const ADMIN_EMAIL = 'admin@aizcspace.com';
const ADMIN_PASSWORD = '49483041aA!';

async function main() {
  const browser = await chromium.launch({ headless: true });
  const context = await browser.newContext();
  const page = await context.newPage();

  // 测试管理员登录页面 - 使用正确的路由 /auth/admin
  console.log('=== Testing Admin Login Page ===');
  await page.goto(`${BASE_URL}/auth/admin`, { waitUntil: 'networkidle', timeout: 15000 });
  await page.waitForTimeout(3000);

  console.log('URL:', page.url());
  const title = await page.title();
  console.log('Title:', title);

  // 检查页面内容
  const body = await page.locator('body').textContent();
  console.log('Body preview:', body?.substring(0, 500).replace(/\s+/g, ' '));

  // 检查是否有输入框
  const inputs = await page.locator('input').count();
  console.log('Input fields count:', inputs);

  // 检查是否有登录表单
  const hasEmailInput = await page.locator('input#email, input[type="email"]').count() > 0;
  const hasPasswordInput = await page.locator('input#password, input[type="password"]').count() > 0;
  console.log('Has email input:', hasEmailInput);
  console.log('Has password input:', hasPasswordInput);

  // 如果页面正确加载，尝试登录
  if (hasEmailInput && hasPasswordInput) {
    console.log('\n=== Attempting Admin Login ===');

    // 填写邮箱
    const emailInput = page.locator('input#email, input[type="email"]').first();
    await emailInput.fill(ADMIN_EMAIL);
    console.log('Filled email:', ADMIN_EMAIL);

    // 填写密码
    const passwordInput = page.locator('input#password, input[type="password"]').first();
    await passwordInput.fill(ADMIN_PASSWORD);
    console.log('Filled password');

    // 点击登录按钮
    const submitButton = page.locator('button[type="submit"]').first();
    await submitButton.click();
    console.log('Clicked submit button');

    // 等待响应
    await page.waitForTimeout(5000);

    console.log('Current URL after login:', page.url());
    console.log('Page title:', await page.title());

    // 检查是否有错误消息
    const errorMsg = await page.locator('.text-red-500, [role="alert"], .error-message').textContent().catch(() => '');
    if (errorMsg) {
      console.log('Error message:', errorMsg);
    }

    // 检查是否登录成功（跳转到 /admin）
    if (page.url().includes('/admin')) {
      console.log('✅ Admin login successful!');

      // 截图保存
      await page.screenshot({ path: '/tmp/admin-dashboard.png', fullPage: true });
      console.log('Screenshot saved to /tmp/admin-dashboard.png');
    } else {
      console.log('❌ Admin login may have failed');
      await page.screenshot({ path: '/tmp/admin-login-failed.png', fullPage: true });
    }
  } else {
    console.log('❌ Login form not found on page');
    await page.screenshot({ path: '/tmp/admin-login-page.png', fullPage: true });
  }

  await browser.close();
}

main().catch(e => { console.error(e); process.exit(1); });
