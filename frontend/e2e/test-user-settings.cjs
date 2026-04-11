const { chromium } = require('playwright-core');

const BASE_URL = 'https://aizcspace.com';
const GATEWAY_URL = 'https://gateway.aizcspace.com';
const AUTH_URL = 'https://auth.aizcspace.com';
const INGRESS_IP = '10.54.1.14';
const USER_EMAIL = 'huhuimike1985@gmail.com';
const USER_PASSWORD = '49483041aA!';

(async () => {
  const browser = await chromium.launch({
    args: [
      '--ignore-certificate-errors',
      '--host-resolver-rules=MAP aizcspace.com 10.54.1.14, MAP gateway.aizcspace.com 10.54.1.14, MAP auth.aizcspace.com 10.54.1.14'
    ]
  });

  const context = await browser.newContext({
    ignoreHTTPSErrors: true,
  });

  const page = await context.newPage();

  try {
    // 1. 访问首页
    console.log('1. 访问首页...');
    await page.goto(BASE_URL, { waitUntil: 'networkidle' });
    await page.waitForTimeout(3000);
    console.log('  当前URL:', page.url());

    // 截图查看首页
    await page.screenshot({ path: '/tmp/user-homepage.png', fullPage: true });
    console.log('  首页截图已保存: /tmp/user-homepage.png');

    // 2. 查找登录链接/按钮
    console.log('2. 查找登录入口...');
    const loginSelectors = [
      'a:has-text("登录")',
      'button:has-text("登录")',
      'a:has-text("Sign In")',
      'button:has-text("Sign In")',
      'a:has-text("Login")',
      'button:has-text("Login")',
    ];

    let loginFound = false;
    for (const selector of loginSelectors) {
      const el = await page.$(selector);
      if (el) {
        console.log('  找到登录按钮:', selector);
        await el.click();
        loginFound = true;
        break;
      }
    }

    if (!loginFound) {
      console.log('  未找到明显的登录按钮，可能已在登录页');
    }

    // 3. 输入登录凭据
    console.log('3. 输入登录凭据...');
    await page.waitForTimeout(2000);

    const emailSelectors = ['input[type="email"]', 'input[name="email"]', 'input[name="username"]'];
    const passwordSelectors = ['input[type="password"]', 'input[name="password"]'];

    let emailInput = null;
    for (const s of emailSelectors) {
      emailInput = await page.$(s);
      if (emailInput) break;
    }

    let passwordInput = null;
    for (const s of passwordSelectors) {
      passwordInput = await page.$(s);
      if (passwordInput) break;
    }

    if (!emailInput || !passwordInput) {
      console.error('  未找到邮箱或密码输入框');
      await page.screenshot({ path: '/tmp/user-login-not-found.png', fullPage: true });
      await browser.close();
      return;
    }

    await emailInput.fill(USER_EMAIL);
    await passwordInput.fill(USER_PASSWORD);

    const submitBtn = await page.$('button[type="submit"]');
    if (submitBtn) await submitBtn.click();

    // 4. 等待登录完成
    console.log('4. 等待登录完成...');
    await page.waitForTimeout(5000);
    console.log('  当前URL:', page.url());

    // 登录后截图
    await page.screenshot({ path: '/tmp/user-after-login.png', fullPage: true });
    console.log('  登录后截图已保存: /tmp/user-after-login.png');

    // 5. 导航到个人设置页面
    console.log('5. 导航到个人设置页面...');
    await page.goto(`${BASE_URL}/console/personal`, { waitUntil: 'networkidle' });
    await page.waitForTimeout(3000);
    console.log('  当前URL:', page.url());

    // 6. 获取页面内容分析
    const bodyText = await page.$eval('body', el => el.innerText);
    console.log('6. 页面内容分析:');
    console.log('  包含"个人设置":', bodyText.includes('个人设置'));
    console.log('  包含"Personal Settings":', bodyText.includes('Personal Settings'));
    console.log('  包含"加载失败":', bodyText.includes('加载失败'));
    console.log('  包含"Error":', bodyText.includes('Error'));
    console.log('  包含"huhuimike1985":', bodyText.includes('huhuimike1985'));

    // 7. 检查显示名称输入框
    const inputs = await page.$$('input');
    console.log(`  页面共有 ${inputs.length} 个输入框`);
    for (let i = 0; i < Math.min(inputs.length, 10); i++) {
      const placeholder = await inputs[i].getAttribute('placeholder');
      const value = await inputs[i].inputValue().catch(() => '');
      const type = await inputs[i].getAttribute('type');
      const name = await inputs[i].getAttribute('name');
      console.log(`    输入框${i}: type=${type}, name=${name}, placeholder="${placeholder}", value="${value?.substring(0, 30)}"`);
    }

    // 8. 检查保存按钮
    const saveBtn = await page.$('button:has-text("保存更改"), button:has-text("Save Changes")');
    console.log('  保存按钮存在:', !!saveBtn);

    // 截图
    await page.screenshot({ path: '/tmp/user-settings-test.png', fullPage: true });
    console.log('  个人设置页截图已保存: /tmp/user-settings-test.png');

    // 9. 测试修改显示名称
    console.log('9. 测试修改显示名称...');
    const displayNameInput = await page.$('input[value]:not([value=""])').catch(() => null);
    if (displayNameInput) {
      const currentValue = await displayNameInput.inputValue();
      console.log('  当前显示名称:', currentValue);

      // 修改为测试名称
      await displayNameInput.fill('TestUser' + Date.now());
      console.log('  已修改为测试名称');

      // 点击保存
      if (saveBtn) {
        await saveBtn.click();
        await page.waitForTimeout(2000);
        console.log('  已点击保存');

        // 检查是否有成功提示
        const successText = await page.$eval('body', el => el.innerText);
        console.log('  包含"保存成功":', successText.includes('保存成功') || successText.includes('Saved'));
      }
    }

  } catch (err) {
    console.error('测试出错:', err.message);
    await page.screenshot({ path: '/tmp/user-settings-error.png', fullPage: true });
    console.log('  错误截图已保存: /tmp/user-settings-error.png');
  }

  await browser.close();
})();
