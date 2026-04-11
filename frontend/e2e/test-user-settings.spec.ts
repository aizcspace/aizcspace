import { test, expect } from '@playwright/test';

const BASE_URL = process.env.GAAS_BASE_URL || 'https://aizcspace.com';
const USER_EMAIL = process.env.TEST_USER_EMAIL || '';
const USER_PASSWORD = process.env.TEST_USER_PASSWORD || '';

test('用户前端 - 登录并测试个人设置页面', async ({ page }) => {
  // 1. 访问首页
  console.log('访问首页...');
  await page.goto(BASE_URL);
  await page.waitForTimeout(3000);

  // 2. 点击登录按钮
  console.log('查找登录按钮...');
  const loginBtn = page.locator('text=登录').or(page.locator('text=Sign In')).or(page.locator('text=Login')).first();
  if (await loginBtn.isVisible().catch(() => false)) {
    await loginBtn.click();
  } else {
    // 可能已经在登录页面
    console.log('未找到登录按钮，可能已在登录页');
  }

  // 3. 输入邮箱密码
  console.log('输入登录凭据...');
  await page.waitForTimeout(2000);

  const emailInput = page.locator('input[type="email"]').or(page.locator('input[name="email"]')).or(page.locator('input[placeholder*="mail" i]')).first();
  const passwordInput = page.locator('input[type="password"]').first();
  const submitBtn = page.locator('button[type="submit"]').first();

  await emailInput.fill(USER_EMAIL);
  await passwordInput.fill(USER_PASSWORD);
  await submitBtn.click();

  // 4. 等待登录完成
  console.log('等待登录完成...');
  await page.waitForTimeout(5000);

  // 检查是否登录成功（通过URL或页面元素）
  const currentUrl = page.url();
  console.log('当前URL:', currentUrl);

  // 5. 导航到个人设置页面
  console.log('导航到个人设置页面...');
  await page.goto(`${BASE_URL}/console/personal`);
  await page.waitForTimeout(3000);

  // 检查页面标题
  const pageTitle = await page.title();
  console.log('页面标题:', pageTitle);

  // 6. 检查个人设置页面是否加载了用户资料
  console.log('检查页面内容...');
  const pageContent = await page.locator('body').textContent();
  console.log('页面包含"个人设置":', pageContent?.includes('个人设置') || pageContent?.includes('Personal Settings'));

  // 查看是否有API错误提示
  const errorToast = page.locator('text=加载失败').or(page.locator('text=Error')).or(page.locator('text=failed')).first();
  if (await errorToast.isVisible().catch(() => false)) {
    console.log('发现错误提示:', await errorToast.textContent());
  }

  // 7. 检查显示名称输入框
  const displayNameInput = page.locator('input').filter({ hasText: /Display Name|显示名称/ }).or(page.locator('label:has-text("显示名称") + input')).or(page.locator('label:has-text("Display Name") + input')).first();
  if (await displayNameInput.isVisible().catch(() => false)) {
    const value = await displayNameInput.inputValue();
    console.log('显示名称当前值:', value);
  }

  // 8. 检查密码修改区域
  const changePasswordBtn = page.locator('text=修改密码').or(page.locator('text=Change Password')).first();
  console.log('密码修改按钮可见:', await changePasswordBtn.isVisible().catch(() => false));

  // 保存截图
  await page.screenshot({ path: '/tmp/user-settings-test.png', fullPage: true });
  console.log('截图已保存到 /tmp/user-settings-test.png');
});
