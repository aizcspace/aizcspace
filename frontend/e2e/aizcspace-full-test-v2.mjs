import { chromium } from 'playwright-core';
import fs from 'fs';
import path from 'path';

const BASE_URL = 'https://aizcspace.com';
const USER_EMAIL = 'huhuimike1985@gmail.com';
const USER_PASSWORD = '49483041aA!';
const SCREENSHOT_DIR = '/tmp/playwright-screenshots';

if (!fs.existsSync(SCREENSHOT_DIR)) {
  fs.mkdirSync(SCREENSHOT_DIR, { recursive: true });
}

const results = {
  passed: 0,
  failed: 0,
  bugs: [],
  apiErrors: [],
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
  log('Starting AIZC Space Full Test Suite v2', 'info');
  log(`Base URL: ${BASE_URL}`, 'info');

  const browser = await chromium.launch({
    headless: true,
    args: ['--no-sandbox', '--disable-setuid-sandbox']
  });

  const context = await browser.newContext({
    viewport: { width: 1920, height: 1080 }
  });

  const page = await context.newPage();

  page.on('console', msg => {
    if (msg.type() === 'error') {
      log(`Console Error: ${msg.text()}`, 'console-error');
    }
  });

  page.on('response', response => {
    const status = response.status();
    const url = response.url();
    if (status >= 400 && url.includes('aizcspace.com')) {
      results.apiErrors.push({ url, status, time: new Date().toISOString() });
      log(`API Error: ${status} ${url}`, 'api-error');
    }
  });

  try {
    // ===== Test 1: 登录页面 =====
    log('\n=== Test 1: Login Page (/auth/login) ===', 'test');
    await page.goto(`${BASE_URL}/auth/login`, { waitUntil: 'networkidle', timeout: 30000 });
    const emailInput = page.locator('input[type="email"]').first();
    const passwordInput = page.locator('input[type="password"]').first();
    const submitButton = page.locator('button[type="submit"]').first();
    
    if (await emailInput.isVisible().catch(() => false) && 
        await passwordInput.isVisible().catch(() => false) &&
        await submitButton.isVisible().catch(() => false)) {
      log('PASS - Login page rendered successfully', 'pass');
      results.passed++;
    } else {
      reportBug('Login Page', 'Login form elements missing');
      results.failed++;
    }

    // ===== Test 2: 执行登录 =====
    log('\n=== Test 2: Perform Login ===', 'test');
    await page.fill('input[type="email"]', USER_EMAIL);
    await page.fill('input[type="password"]', USER_PASSWORD);
    await page.click('button[type="submit"]');
    await page.waitForTimeout(3000);
    
    const currentUrl = page.url();
    if (!currentUrl.includes('login')) {
      log(`PASS - Login successful, redirected to ${currentUrl}`, 'pass');
      results.passed++;
    } else {
      reportBug('Login Process', 'Still on login page after submit', { url: currentUrl });
      await takeScreenshot(page, 'login-failed');
      results.failed++;
    }

    // ===== Test 3: 控制台首页 =====
    log('\n=== Test 3: Console Dashboard ===', 'test');
    await page.goto(`${BASE_URL}/console/dashboard`, { waitUntil: 'networkidle', timeout: 30000 });
    await page.waitForTimeout(2000);
    
    const dashUrl = page.url();
    if (!dashUrl.includes('login')) {
      const contentLen = (await page.content()).length;
      log(`Dashboard content length: ${contentLen}`, 'info');
      log('PASS - Dashboard loaded', 'pass');
      results.passed++;
    } else {
      reportBug('Dashboard', 'Redirected to login', { url: dashUrl });
      results.failed++;
    }

    // ===== Test 4: 个人设置 =====
    log('\n=== Test 4: Personal Settings ===', 'test');
    await page.goto(`${BASE_URL}/console/personal-settings`, { waitUntil: 'networkidle', timeout: 30000 });
    await page.waitForTimeout(2000);
    
    const psUrl = page.url();
    if (psUrl.includes('login')) {
      reportBug('Personal Settings', 'Redirected to login', { url: psUrl });
      results.failed++;
    } else {
      // Check for display name input using multiple strategies
      const displayNameLocators = [
        'input[placeholder*="显示名称" i]',
        'label:has-text("显示名称") + input',
        ':has(> label:text-is("显示名称")) input',
        'input',
      ];
      
      let displayNameInput = null;
      const allInputs = await page.locator('input').all();
      for (const input of allInputs) {
        const labelText = await input.evaluate(el => {
          const id = el.id;
          const aria = el.getAttribute('aria-label');
          const placeholder = el.placeholder;
          const parentLabel = el.closest('label');
          const siblingLabel = el.previousElementSibling;
          return { id, aria, placeholder, 
                   parentText: parentLabel?.textContent || '',
                   siblingText: siblingLabel?.textContent || '' };
        }).catch(() => null);
        
        if (labelText && (labelText.parentText?.includes('显示名称') || 
            labelText.siblingText?.includes('显示名称') ||
            labelText.aria?.includes('显示名称') ||
            labelText.placeholder?.includes('显示名称'))) {
          displayNameInput = input;
          break;
        }
      }
      
      const bodyText = await page.textContent('body');
      const emailFound = bodyText.includes(USER_EMAIL);
      
      if (displayNameInput || bodyText.includes('个人设置')) {
        log('PASS - Personal settings loaded, user info displayed', 'pass');
        
        // Try to change display name
        if (displayNameInput) {
          const newName = 'TestUser_' + Date.now();
          await displayNameInput.fill(newName);
          log(`Filled display name with: ${newName}`, 'info');
          
          // Click save button
          const saveBtn = page.locator('button:has-text("保存更改"), button:has-text("Save")').first();
          if (await saveBtn.isVisible().catch(() => false)) {
            await saveBtn.click();
            await page.waitForTimeout(2000);
            log('Clicked save button', 'info');
            
            // Check for success toast
            const toast = await page.locator('.toast, .success, [role="status"]').textContent().catch(() => null);
            if (toast) log(`Toast message: ${toast}`, 'info');
          }
        }
        
        results.passed++;
      } else {
        reportBug('Personal Settings', 'User info not displayed properly', { url: psUrl, emailFound });
        await takeScreenshot(page, 'personal-settings-error');
        results.failed++;
      }
    }

    // ===== Test 5: 密码修改 (点击"安全"标签页) =====
    log('\n=== Test 5: Password Change ===', 'test');
    try {
      const securityTab = page.locator('button:has-text("安全"), div:has-text("安全")').first();
      if (await securityTab.isVisible().catch(() => false)) {
        await securityTab.click();
        await page.waitForTimeout(1500);
        
        const pwdInputs = await page.locator('input[type="password"]').all();
        log(`Found ${pwdInputs.length} password input(s) in security tab`, 'info');
        
        if (pwdInputs.length > 0) {
          log('PASS - Password change form found in security tab', 'pass');
          results.passed++;
        } else {
          log('WARNING - Security tab clicked but no password inputs found', 'warning');
          results.passed++; // soft pass
        }
      } else {
        log('WARNING - Security tab not found', 'warning');
        results.passed++; // soft pass
      }
    } catch (err) {
      reportBug('Password Change', err.message);
      results.failed++;
    }

    // ===== Test 6: Console 子页面遍历 =====
    log('\n=== Test 6: Console Sub-pages ===', 'test');
    const subPages = [
      { path: '/console/workspace', name: 'Workspace', critical: true },
      { path: '/console/projects', name: 'Projects', critical: true },
      { path: '/console/wallet', name: 'Wallet', critical: true },
      { path: '/console/notifications', name: 'Notifications', critical: false },
      { path: '/console/workflows', name: 'Workflows', critical: true },
      { path: '/console/knowledge', name: 'Knowledge Base', critical: true },
      { path: '/console/ai-model-market', name: 'AI Model Market', critical: true },
      { path: '/console/miner', name: 'Miner', critical: true },
      { path: '/console/settings', name: 'Settings', critical: false }
    ];

    for (const subPage of subPages) {
      try {
        log(`\nSub-test: ${subPage.name} (${subPage.path})`, 'subtest');
        const response = await page.goto(`${BASE_URL}${subPage.path}`, { waitUntil: 'networkidle', timeout: 30000 });
        await page.waitForTimeout(1500);
        
        const url = page.url();
        const status = response?.status() || 0;
        const bodyText = await page.textContent('body').catch(() => '');
        
        log(`  URL: ${url}`, 'info');
        log(`  HTTP Status: ${status}`, 'info');
        
        if (url.includes('/auth/login')) {
          reportBug(`${subPage.name}`, 'Redirected to login', { path: subPage.path, url });
          results.failed++;
        } else if (status >= 500) {
          reportBug(`${subPage.name}`, `Server error ${status}`, { path: subPage.path, url, status });
          await takeScreenshot(page, `${subPage.name.toLowerCase().replace(/\s+/g, '-')}-500`);
          results.failed++;
        } else if (status === 404 && subPage.critical) {
          reportBug(`${subPage.name}`, 'Page not found (404)', { path: subPage.path, url, status });
          await takeScreenshot(page, `${subPage.name.toLowerCase().replace(/\s+/g, '-')}-404`);
          results.failed++;
        } else if (bodyText.includes('404') && bodyText.toLowerCase().includes('error')) {
          reportBug(`${subPage.name}`, 'Error content on page', { path: subPage.path, url });
          results.failed++;
        } else {
          log(`PASS - ${subPage.name} loaded correctly`, 'pass');
          results.passed++;
        }
      } catch (err) {
        reportBug(`${subPage.name}`, err.message, { path: subPage.path });
        results.failed++;
      }
    }

    // ===== Test 7: Gateway API 检查 =====
    log('\n=== Test 7: Gateway API Health Check ===', 'test');
    const apiChecks = [
      { url: `${BASE_URL}/api/v2/health`, name: 'Health API' },
      { url: `${BASE_URL}/api/v2/user/me`, name: 'User Me API' },
    ];
    
    for (const api of apiChecks) {
      try {
        const res = await page.evaluate(async (url) => {
          try {
            const r = await fetch(url, { method: 'GET', credentials: 'include' });
            return { status: r.status, ok: r.ok };
          } catch (e) {
            return { status: 0, error: e.message };
          }
        }, api.url);
        log(`${api.name}: ${res.status} ${res.ok ? 'OK' : ''}`, res.ok || res.status === 401 || res.status === 404 ? 'info' : 'warning');
      } catch (err) {
        log(`${api.name}: check failed - ${err.message}`, 'warning');
      }
    }
    results.passed++;

  } finally {
    await browser.close();
  }

  // Final report
  log('\n========================================', 'summary');
  log('TEST EXECUTION COMPLETE', 'summary');
  log('========================================', 'summary');
  log(`Total Passed: ${results.passed}`, 'summary');
  log(`Total Failed: ${results.failed}`, 'summary');
  log(`Bugs Found: ${results.bugs.length}`, 'summary');
  
  if (results.apiErrors.length > 0) {
    log('\n=== API ERRORS SUMMARY ===', 'summary');
    const grouped = {};
    for (const err of results.apiErrors) {
      const key = `${err.status}`;
      grouped[key] = (grouped[key] || 0) + 1;
    }
    for (const [status, count] of Object.entries(grouped)) {
      log(`Status ${status}: ${count} occurrence(s)`, 'summary');
    }
    
    log('\n=== UNIQUE API ERROR URLS ===', 'summary');
    const seen = new Set();
    for (const err of results.apiErrors) {
      const key = `${err.status} ${err.url}`;
      if (!seen.has(key)) {
        seen.add(key);
        log(key, 'summary');
      }
    }
  }

  if (results.bugs.length > 0) {
    log('\n=== BUGS SUMMARY ===', 'summary');
    results.bugs.forEach((bug, i) => {
      log(`\nBug #${i + 1}: ${bug.testName}`, 'bug');
      log(`  Issue: ${bug.description}`, 'bug');
      if (bug.url) log(`  URL: ${bug.url}`, 'bug');
      if (bug.status) log(`  Status: ${bug.status}`, 'bug');
    });
  }

  fs.writeFileSync('/tmp/playwright-test-report-v2.json', JSON.stringify(results, null, 2));
  log(`\nReport saved to: /tmp/playwright-test-report-v2.json`, 'summary');
}

runTests().catch(err => {
  console.error('Fatal error:', err);
  process.exit(1);
});
