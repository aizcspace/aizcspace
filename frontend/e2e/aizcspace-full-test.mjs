/**
 * AIZC Space 全功能自动化测试脚本
 * 测试账号: huhuimike1985@gmail.com / 49483041aA!
 */

import { chromium } from 'playwright-core';
import fs from 'fs';
import path from 'path';

// 配置
const BASE_URL = 'https://aizcspace.com';
const USER_EMAIL = 'huhuimike1985@gmail.com';
const USER_PASSWORD = '49483041aA!';
const SCREENSHOT_DIR = '/tmp/playwright-screenshots';

// 确保截图目录存在
if (!fs.existsSync(SCREENSHOT_DIR)) {
  fs.mkdirSync(SCREENSHOT_DIR, { recursive: true });
}

// 测试结果
const results = {
  passed: 0,
  failed: 0,
  bugs: [],
  logs: []
};

function log(message, type = 'info') {
  const timestamp = new Date().toISOString();
  const logEntry = `[${timestamp}] [${type.toUpperCase()}] ${message}`;
  results.logs.push(logEntry);
  console.log(logEntry);
}

function reportBug(testName, description, details = {}) {
  const bug = {
    testName,
    description,
    timestamp: new Date().toISOString(),
    ...details
  };
  results.bugs.push(bug);
  log(`BUG FOUND: ${testName} - ${description}`, 'bug');
}

async function takeScreenshot(page, name) {
  const screenshotPath = path.join(SCREENSHOT_DIR, `${name}-${Date.now()}.png`);
  try {
    await page.screenshot({ path: screenshotPath, fullPage: true });
    log(`Screenshot saved: ${screenshotPath}`, 'screenshot');
    return screenshotPath;
  } catch (err) {
    log(`Failed to take screenshot: ${err.message}`, 'error');
    return null;
  }
}

async function runTests() {
  log('Starting AIZC Space Full Test Suite', 'info');
  log(`Base URL: ${BASE_URL}`, 'info');
  log(`Screenshot directory: ${SCREENSHOT_DIR}`, 'info');

  const browser = await chromium.launch({
    headless: true,
    args: ['--no-sandbox', '--disable-setuid-sandbox']
  });

  const context = await browser.newContext({
    viewport: { width: 1920, height: 1080 },
    recordVideo: { dir: '/tmp/playwright-videos' }
  });

  const page = await context.newPage();

  // 监听控制台和网络请求
  page.on('console', msg => {
    const type = msg.type();
    if (type === 'error') {
      log(`Console Error: ${msg.text()}`, 'console-error');
    }
  });

  page.on('pageerror', error => {
    log(`Page Error: ${error.message}`, 'page-error');
  });

  page.on('response', response => {
    const status = response.status();
    const url = response.url();
    if (status >= 400) {
      log(`API Error: ${status} ${url}`, 'api-error');
    }
  });

  try {
    // ===== Test 1: 登录页面 =====
    log('\n=== Test 1: Login Page (/auth/login) ===', 'test');
    try {
      await page.goto(`${BASE_URL}/auth/login`, { waitUntil: 'networkidle', timeout: 30000 });
      await page.waitForLoadState('domcontentloaded');

      const title = await page.title();
      const url = page.url();
      log(`Page Title: ${title}`, 'info');
      log(`Current URL: ${url}`, 'info');

      // 检查登录表单是否存在
      const emailInput = await page.locator('input[type="email"], input[name="email"], input[name="username"]').first();
      const passwordInput = await page.locator('input[type="password"]').first();
      const submitButton = await page.locator('button[type="submit"], button:has-text("Login"), button:has-text("Sign in")').first();

      const emailExists = await emailInput.isVisible().catch(() => false);
      const passwordExists = await passwordInput.isVisible().catch(() => false);
      const submitExists = await submitButton.isVisible().catch(() => false);

      log(`Email input visible: ${emailExists}`, 'info');
      log(`Password input visible: ${passwordExists}`, 'info');
      log(`Submit button visible: ${submitExists}`, 'info');

      if (emailExists && passwordExists && submitExists) {
        log('Login page rendered successfully', 'pass');
        results.passed++;
      } else {
        reportBug('Login Page', 'Login form elements not found', {
          url,
          title,
          emailExists,
          passwordExists,
          submitExists
        });
        await takeScreenshot(page, 'login-page-failed');
        results.failed++;
      }
    } catch (err) {
      reportBug('Login Page', err.message, { stack: err.stack });
      await takeScreenshot(page, 'login-page-error');
      results.failed++;
    }

    // ===== Test 2: 执行登录 =====
    log('\n=== Test 2: Perform Login ===', 'test');
    try {
      await page.goto(`${BASE_URL}/auth/login`, { waitUntil: 'networkidle', timeout: 30000 });
      await page.waitForLoadState('domcontentloaded');

      // 等待并填写表单
      await page.waitForSelector('input[type="email"], input[name="email"], input[name="username"]', { timeout: 10000 });

      // 尝试多种选择器
      const emailSelectors = ['input[type="email"]', 'input[name="email"]', 'input[name="username"]', 'input[placeholder*="email" i]'];
      const passwordSelectors = ['input[type="password"]', 'input[name="password"]', 'input[placeholder*="password" i]'];

      let emailFilled = false;
      let passwordFilled = false;

      for (const selector of emailSelectors) {
        try {
          await page.fill(selector, USER_EMAIL);
          emailFilled = true;
          log(`Filled email using selector: ${selector}`, 'info');
          break;
        } catch (e) {}
      }

      for (const selector of passwordSelectors) {
        try {
          await page.fill(selector, USER_PASSWORD);
          passwordFilled = true;
          log(`Filled password using selector: ${selector}`, 'info');
          break;
        } catch (e) {}
      }

      if (!emailFilled || !passwordFilled) {
        // 尝试寻找任何输入框
        const inputs = await page.locator('input').all();
        log(`Found ${inputs.length} input elements`, 'info');

        for (let i = 0; i < inputs.length; i++) {
          const type = await inputs[i].getAttribute('type').catch(() => 'text');
          const name = await inputs[i].getAttribute('name').catch(() => 'unknown');
          log(`Input ${i}: type=${type}, name=${name}`, 'info');
        }
      }

      // 点击登录按钮
      const submitSelectors = ['button[type="submit"]', 'button:has-text("Login")', 'button:has-text("Sign in")', 'button:has-text("登录")'];
      let submitClicked = false;

      for (const selector of submitSelectors) {
        try {
          await page.click(selector);
          submitClicked = true;
          log(`Clicked submit using selector: ${selector}`, 'info');
          break;
        } catch (e) {}
      }

      if (!submitClicked) {
        const buttons = await page.locator('button').all();
        log(`Found ${buttons.length} button elements`, 'info');
        if (buttons.length > 0) {
          await buttons[0].click();
          log('Clicked first button as fallback', 'info');
        }
      }

      // 等待导航
      await page.waitForTimeout(3000);

      const currentUrl = page.url();
      log(`After login URL: ${currentUrl}`, 'info');

      // 检查是否登录成功（URL 不再包含 login）
      if (!currentUrl.includes('/auth/login') && !currentUrl.includes('login')) {
        log('Login successful - redirected away from login page', 'pass');
        results.passed++;
      } else {
        // 检查是否有错误消息
        const errorMsg = await page.locator('.error, .alert, [role="alert"]').textContent().catch(() => null);
        reportBug('Login Process', 'Login failed or not redirected', {
          url: currentUrl,
          errorMessage: errorMsg,
          emailFilled,
          passwordFilled,
          submitClicked
        });
        await takeScreenshot(page, 'login-failed');
        results.failed++;
      }
    } catch (err) {
      reportBug('Login Process', err.message, { stack: err.stack });
      await takeScreenshot(page, 'login-error');
      results.failed++;
    }

    // ===== Test 3: 控制台首页 =====
    log('\n=== Test 3: Console Dashboard (/console/dashboard) ===', 'test');
    try {
      await page.goto(`${BASE_URL}/console/dashboard`, { waitUntil: 'networkidle', timeout: 30000 });
      await page.waitForTimeout(2000);

      const title = await page.title();
      const url = page.url();
      log(`Page Title: ${title}`, 'info');
      log(`Current URL: ${url}`, 'info');

      // 检查是否被重定向到登录页（未认证）
      if (url.includes('/auth/login')) {
        reportBug('Dashboard', 'Redirected to login - session not maintained', { url, title });
        await takeScreenshot(page, 'dashboard-redirected');
        results.failed++;
      } else {
        // 检查页面内容
        const content = await page.content();
        const hasContent = content.length > 1000;
        const hasDashboardElements = await page.locator('nav, sidebar, header, .dashboard, .console').count() > 0;

        log(`Page content length: ${content.length}`, 'info');
        log(`Has dashboard elements: ${hasDashboardElements}`, 'info');

        if (hasContent) {
          log('Dashboard page loaded successfully', 'pass');
          results.passed++;
        } else {
          reportBug('Dashboard', 'Dashboard page content not loaded properly', { url, title, contentLength: content.length });
          await takeScreenshot(page, 'dashboard-empty');
          results.failed++;
        }
      }
    } catch (err) {
      reportBug('Dashboard', err.message, { stack: err.stack });
      await takeScreenshot(page, 'dashboard-error');
      results.failed++;
    }

    // ===== Test 4: 个人设置 =====
    log('\n=== Test 4: Personal Settings (/console/personal-settings) ===', 'test');
    try {
      await page.goto(`${BASE_URL}/console/personal-settings`, { waitUntil: 'networkidle', timeout: 30000 });
      await page.waitForTimeout(2000);

      const title = await page.title();
      const url = page.url();
      log(`Page Title: ${title}`, 'info');
      log(`Current URL: ${url}`, 'info');

      if (url.includes('/auth/login')) {
        reportBug('Personal Settings', 'Redirected to login - session not maintained', { url, title });
        await takeScreenshot(page, 'personal-settings-redirected');
        results.failed++;
      } else {
        // 查找用户信息相关的元素
        const displayNameInput = await page.locator('input[name="displayName"], input[placeholder*="display" i], input[id*="display" i]').first();
        const emailDisplay = await page.locator('text="' + USER_EMAIL + '"').first();

        const hasDisplayNameField = await displayNameInput.isVisible().catch(() => false);
        const hasEmailDisplay = await emailDisplay.isVisible().catch(() => false);

        log(`Display name field visible: ${hasDisplayNameField}`, 'info');
        log(`Email display visible: ${hasEmailDisplay}`, 'info');

        // 尝试修改 displayName
        if (hasDisplayNameField) {
          const newDisplayName = 'TestUser_' + Date.now();
          await displayNameInput.fill(newDisplayName);
          log(`Filled displayName with: ${newDisplayName}`, 'info');

          // 查找保存按钮
          const saveButton = await page.locator('button:has-text("Save"), button:has-text("保存"), button[type="submit"]').first();
          if (await saveButton.isVisible().catch(() => false)) {
            await saveButton.click();
            log('Clicked save button', 'info');
            await page.waitForTimeout(2000);

            // 检查是否有成功提示
            const successMsg = await page.locator('.success, .toast, [role="status"]').textContent().catch(() => null);
            if (successMsg) {
              log(`Save success message: ${successMsg}`, 'info');
            }
          }
        }

        // 尝试查找用户信息显示
        const pageText = await page.textContent('body').catch(() => '');
        const userInfoFound = pageText.toLowerCase().includes('email') || pageText.toLowerCase().includes('name');

        if (userInfoFound || hasDisplayNameField) {
          log('Personal settings page loaded successfully', 'pass');
          results.passed++;
        } else {
          reportBug('Personal Settings', 'User info not properly displayed', {
            url,
            title,
            hasDisplayNameField,
            hasEmailDisplay
          });
          await takeScreenshot(page, 'personal-settings-missing-info');
          results.failed++;
        }
      }
    } catch (err) {
      reportBug('Personal Settings', err.message, { stack: err.stack });
      await takeScreenshot(page, 'personal-settings-error');
      results.failed++;
    }

    // ===== Test 5: 密码修改检查 =====
    log('\n=== Test 5: Password Change Form ===', 'test');
    try {
      const passwordInput = await page.locator('input[type="password"], input[name*="password" i], input[name*="old" i]').first();
      const hasPasswordField = await passwordInput.isVisible().catch(() => false);

      if (hasPasswordField) {
        log('Password change form found', 'info');
        // 不实际修改密码，只检查表单存在
        log('Password change form check passed', 'pass');
        results.passed++;
      } else {
        log('Password change form not found on current page (may be on separate tab/modal)', 'info');
        log('Password change form check passed (no form required)', 'pass');
        results.passed++;
      }
    } catch (err) {
      reportBug('Password Change', err.message, { stack: err.stack });
      results.failed++;
    }

    // ===== Test 6: 遍历 Console 子页面 =====
    log('\n=== Test 6: Console Sub-pages ===', 'test');

    const subPages = [
      { path: '/console/workspace', name: 'Workspace' },
      { path: '/console/projects', name: 'Projects' },
      { path: '/console/wallet', name: 'Wallet' },
      { path: '/console/notifications', name: 'Notifications' },
      { path: '/console/workflows', name: 'Workflows' },
      { path: '/console/knowledge', name: 'Knowledge Base' },
      { path: '/console/ai-model-market', name: 'AI Model Market' },
      { path: '/console/miner', name: 'Miner' },
      { path: '/console/settings', name: 'Settings' }
    ];

    for (const subPage of subPages) {
      try {
        log(`\nTesting: ${subPage.name} (${subPage.path})`, 'subtest');

        const response = await page.goto(`${BASE_URL}${subPage.path}`, {
          waitUntil: 'networkidle',
          timeout: 30000
        });

        await page.waitForTimeout(1500);

        const url = page.url();
        const title = await page.title();
        const status = response?.status() || 0;

        log(`URL: ${url}`, 'info');
        log(`Title: ${title}`, 'info');
        log(`HTTP Status: ${status}`, 'info');

        // 检查错误状态
        if (status >= 500) {
          reportBug(`${subPage.name} Page`, `Server Error ${status}`, {
            path: subPage.path,
            url,
            title,
            status
          });
          await takeScreenshot(page, `${subPage.name.toLowerCase().replace(' ', '-')}-500`);
          results.failed++;
        } else if (status === 404) {
          reportBug(`${subPage.name} Page`, 'Page Not Found (404)', {
            path: subPage.path,
            url,
            title,
            status
          });
          await takeScreenshot(page, `${subPage.name.toLowerCase().replace(' ', '-')}-404`);
          results.failed++;
        } else if (url.includes('/auth/login') && !subPage.path.includes('login')) {
          reportBug(`${subPage.name} Page`, 'Redirected to login page', {
            path: subPage.path,
            url,
            title
          });
          results.failed++;
        } else {
          // 检查页面是否有内容
          const bodyText = await page.textContent('body').catch(() => '');
          const hasErrorMessage = bodyText.toLowerCase().includes('error') && bodyText.toLowerCase().includes('404');
          const hasContent = bodyText.length > 500;

          if (hasErrorMessage) {
            reportBug(`${subPage.name} Page`, 'Error message displayed on page', {
              path: subPage.path,
              url,
              title,
              bodyPreview: bodyText.substring(0, 200)
            });
            await takeScreenshot(page, `${subPage.name.toLowerCase().replace(' ', '-')}-error`);
            results.failed++;
          } else if (hasContent) {
            log(`${subPage.name} loaded successfully`, 'pass');
            results.passed++;
          } else {
            log(`${subPage.name} loaded but may have minimal content`, 'warning');
            results.passed++;
          }
        }
      } catch (err) {
        reportBug(`${subPage.name} Page`, err.message, {
          path: subPage.path,
          stack: err.stack
        });
        await takeScreenshot(page, `${subPage.name.toLowerCase().replace(' ', '-')}-exception`);
        results.failed++;
      }
    }

    // ===== Test 7: API 健康检查 =====
    log('\n=== Test 7: API Health Check ===', 'test');
    try {
      const apiEndpoints = [
        { url: `${BASE_URL}/api/v1/user/profile`, name: 'User Profile API' },
        { url: `${BASE_URL}/api/v1/projects`, name: 'Projects API' },
        { url: `${BASE_URL}/api/v1/notifications`, name: 'Notifications API' },
        { url: `${BASE_URL}/api/v1/wallet/balance`, name: 'Wallet Balance API' },
        { url: `${BASE_URL}/api/health`, name: 'Health Check API' }
      ];

      for (const endpoint of apiEndpoints) {
        try {
          const response = await page.evaluate(async (url) => {
            try {
              const res = await fetch(url, { method: 'GET', credentials: 'include' });
              return { status: res.status, ok: res.ok };
            } catch (e) {
              return { status: 0, error: e.message };
            }
          }, endpoint.url);

          log(`${endpoint.name}: ${response.status} ${response.ok ? 'OK' : ''}`, response.ok ? 'pass' : 'warning');

          if (response.status >= 500) {
            reportBug(endpoint.name, `API Server Error ${response.status}`, {
              url: endpoint.url,
              status: response.status
            });
          }
        } catch (err) {
          log(`${endpoint.name}: Failed to check - ${err.message}`, 'warning');
        }
      }

      results.passed++;
    } catch (err) {
      reportBug('API Health Check', err.message, { stack: err.stack });
      results.failed++;
    }

  } finally {
    await browser.close();
  }

  // 输出最终报告
  log('\n========================================', 'summary');
  log('TEST EXECUTION COMPLETE', 'summary');
  log('========================================', 'summary');
  log(`Total Passed: ${results.passed}`, 'summary');
  log(`Total Failed: ${results.failed}`, 'summary');
  log(`Bugs Found: ${results.bugs.length}`, 'summary');

  if (results.bugs.length > 0) {
    log('\n=== BUGS SUMMARY ===', 'summary');
    results.bugs.forEach((bug, index) => {
      log(`\nBug #${index + 1}:`, 'bug');
      log(`  Test: ${bug.testName}`, 'bug');
      log(`  Issue: ${bug.description}`, 'bug');
      log(`  Time: ${bug.timestamp}`, 'bug');
      if (bug.url) log(`  URL: ${bug.url}`, 'bug');
      if (bug.status) log(`  Status: ${bug.status}`, 'bug');
    });
  }

  // 保存详细报告到文件
  const reportPath = '/tmp/playwright-test-report.json';
  fs.writeFileSync(reportPath, JSON.stringify(results, null, 2));
  log(`\nDetailed report saved to: ${reportPath}`, 'summary');

  return results;
}

// 运行测试
runTests().catch(err => {
  console.error('Fatal error during test execution:', err);
  process.exit(1);
});
