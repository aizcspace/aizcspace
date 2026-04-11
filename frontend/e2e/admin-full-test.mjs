import { chromium } from 'playwright-core';

const BASE_URL = 'https://aizcspace.com';
const ADMIN_EMAIL = 'admin@aizcspace.com';
const ADMIN_PASSWORD = '49483041aA!';

// 测试结果汇总
const results = [];
const bugs = [];

function logResult(pageName, status, url, title, apiErrors = [], note = '') {
  const result = {
    pageName,
    status,
    url,
    title,
    apiErrors,
    note,
    timestamp: new Date().toISOString(),
  };
  results.push(result);
  const icon = status === 'SUCCESS' ? '✅' : status === 'WARNING' ? '⚠️' : '❌';
  console.log(`\n${icon} [${status}] ${pageName}`);
  console.log(`   URL: ${url}`);
  console.log(`   Title: ${title}`);
  if (apiErrors.length > 0) {
    console.log(`   API Errors: ${apiErrors.length}`);
    apiErrors.forEach(e => console.log(`      - ${e.method || 'GET'} ${e.url} => ${e.status}`));
  }
  if (note) console.log(`   Note: ${note}`);
}

function logBug(pageName, type, message, details = {}) {
  bugs.push({ pageName, type, message, details, timestamp: new Date().toISOString() });
  console.log(`   🐛 BUG: [${type}] ${message}`);
}

async function checkApiErrors(page) {
  const entries = await page.evaluate(() => {
    return performance.getEntriesByType('resource')
      .filter(r => r.name.includes('/api/'))
      .map(r => {
        // fetch response status from the resource if possible
        // performance API doesn't expose status directly in a cross-origin safe way
        // but we can try to get it from the ResponseStatus if available
        return {
          url: r.name,
          duration: r.duration,
          initiatorType: r.initiatorType,
        };
      });
  });

  // Also check console for network errors and 4xx/5xx responses
  return entries;
}

async function testPage(page, pageName, expectedPath, options = {}) {
  console.log(`\n--- Testing: ${pageName} ---`);
  try {
    await page.goto(`${BASE_URL}${expectedPath}`, { 
      waitUntil: 'networkidle', 
      timeout: options.timeout || 20000 
    });
    await page.waitForTimeout(options.waitAfter || 3000);

    const url = page.url();
    const title = await page.title().catch(() => '');

    // 检查是否被重定向到登录页或其他非预期页面
    if (url.includes('/auth/') && !expectedPath.includes('/auth/')) {
      logResult(pageName, 'FAIL', url, title, [], 'Redirected to auth page');
      logBug(pageName, 'AUTH_REDIRECT', `Page redirected to auth page: ${url}`, { expectedPath, actualUrl: url });
      await page.screenshot({ path: `/tmp/admin-${pageName.replace(/\s+/g, '-').toLowerCase()}-fail.png`, fullPage: true });
      return;
    }

    // 检查 URL 是否正确
    const urlCorrect = url.includes(expectedPath) || options.urlMatch?.some(p => url.includes(p));
    if (!urlCorrect) {
      logResult(pageName, 'WARNING', url, title, [], `URL does not contain expected path ${expectedPath}`);
      logBug(pageName, 'URL_MISMATCH', `Expected path ${expectedPath} but got ${url}`, { expectedPath, actualUrl: url });
    }

    // 获取 API 请求信息（页面加载期间的）
    // 通过监听页面上的 fetch/xhr 响应来获取状态码
    const apiErrors = await page.evaluate(() => {
      return window.__adminTestApiErrors || [];
    });

    const failedApi = apiErrors.filter(e => e.status >= 400);

    if (failedApi.length > 0) {
      logBug(pageName, 'API_ERROR', `Found ${failedApi.length} failed API requests`, { errors: failedApi });
    }

    // 检查页面是否有明显的错误状态（如 "Error", "Not Found", "Access Denied"）
    const bodyText = await page.locator('body').textContent().catch(() => '');
    const errorIndicators = ['Access Denied', 'Forbidden', 'Unauthorized', 'Not Found', 'Error 404', 'Something went wrong'];
    const foundErrorIndicator = errorIndicators.find(ind => bodyText.includes(ind));

    if (foundErrorIndicator) {
      logResult(pageName, 'WARNING', url, title, failedApi, `Page may contain error indicator: "${foundErrorIndicator}"`);
      logBug(pageName, 'PAGE_ERROR_INDICATOR', `Page body contains error indicator: "${foundErrorIndicator}"`);
    } else if (failedApi.length > 0) {
      logResult(pageName, 'WARNING', url, title, failedApi, 'Page loaded but some API requests failed');
    } else {
      logResult(pageName, 'SUCCESS', url, title, []);
    }

    // Save screenshot for important/failing pages
    if (options.saveScreenshot || failedApi.length > 0 || foundErrorIndicator) {
      await page.screenshot({ 
        path: `/tmp/admin-${pageName.replace(/\s+/g, '-').toLowerCase()}.png`, 
        fullPage: true 
      });
    }
  } catch (error) {
    logResult(pageName, 'FAIL', page.url(), '', [], error.message);
    logBug(pageName, 'NAVIGATION_ERROR', error.message);
    await page.screenshot({ 
      path: `/tmp/admin-${pageName.replace(/\s+/g, '-').toLowerCase()}-error.png`, 
      fullPage: true 
    }).catch(() => {});
  }
}

async function main() {
  console.log('╔════════════════════════════════════════════════════════════╗');
  console.log('║      GAAS Admin Panel - Playwright E2E Test Suite         ║');
  console.log('╚════════════════════════════════════════════════════════════╝');

  const browser = await chromium.launch({ headless: true });
  const context = await browser.newContext({
    viewport: { width: 1920, height: 1080 },
    userAgent: 'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36'
  });
  const page = await context.newPage();

  // 设置 API 错误监听
  await page.addInitScript(() => {
    window.__adminTestApiErrors = [];
    const originalFetch = window.fetch;
    window.fetch = async function(...args) {
      const response = await originalFetch.apply(this, args);
      if (response.status >= 400) {
        window.__adminTestApiErrors.push({
          url: args[0],
          status: response.status,
          statusText: response.statusText,
          method: args[1]?.method || 'GET'
        });
      }
      return response;
    };
  });

  // ========== 1. 测试管理员登录页面 ==========
  console.log('\n========== STEP 1: Admin Login Page (/auth/admin) ==========');
  await page.goto(`${BASE_URL}/auth/admin`, { waitUntil: 'networkidle', timeout: 20000 });
  await page.waitForTimeout(3000);

  const loginUrl = page.url();
  const loginTitle = await page.title().catch(() => '');
  const hasEmail = await page.locator('input[type="email"], input#email').count() > 0;
  const hasPassword = await page.locator('input[type="password"], input#password').count() > 0;
  const hasSubmit = await page.locator('button[type="submit"]').count() > 0;

  if (hasEmail && hasPassword && hasSubmit) {
    logResult('Admin Login Page', 'SUCCESS', loginUrl, loginTitle, [], 'Login form rendered correctly');
  } else {
    logResult('Admin Login Page', 'FAIL', loginUrl, loginTitle, [], 'Missing login form elements');
    logBug('Admin Login Page', 'RENDER_ERROR', 'Email, password or submit button not found');
  }

  // ========== 2. 执行登录 ==========
  console.log('\n========== STEP 2: Admin Login ==========');
  await page.locator('input[type="email"], input#email').first().fill(ADMIN_EMAIL);
  await page.locator('input[type="password"], input#password').first().fill(ADMIN_PASSWORD);
  await page.locator('button[type="submit"]').first().click();

  // 等待导航
  await page.waitForURL(/\/admin/, { timeout: 15000 }).catch(() => {});
  await page.waitForTimeout(5000);

  const afterLoginUrl = page.url();
  const afterLoginTitle = await page.title().catch(() => '');

  if (afterLoginUrl.includes('/admin')) {
    logResult('Admin Login', 'SUCCESS', afterLoginUrl, afterLoginTitle, [], 'Redirected to /admin after login');
    await page.screenshot({ path: '/tmp/admin-dashboard.png', fullPage: true });
  } else {
    logResult('Admin Login', 'FAIL', afterLoginUrl, afterLoginTitle, [], `Expected /admin but got ${afterLoginUrl}`);
    logBug('Admin Login', 'LOGIN_FAILED', `Login did not redirect to /admin. Current URL: ${afterLoginUrl}`);
    await page.screenshot({ path: '/tmp/admin-login-failed.png', fullPage: true });
    await browser.close();
    return;
  }

  // ========== 3. 测试 Dashboard ==========
  console.log('\n========== STEP 3: Admin Dashboard ==========');
  await testPage(page, 'Dashboard', '/admin', { saveScreenshot: true });

  // ========== 4. 遍历左侧菜单管理页面 ==========
  console.log('\n========== STEP 4: Admin Sub-pages ==========');

  const adminPages = [
    { name: 'User Management', path: '/admin/users' },
    { name: 'Project Management', path: '/admin/projects' },
    { name: 'Tenant Management', path: '/admin/tenants' },
    { name: 'Organization Management', path: '/admin/organization' },
    { name: 'Model Management', path: '/admin/models' },
    { name: 'AI Models', path: '/admin/ai-models' },
    { name: 'API Market Governance', path: '/admin/api-market' },
    { name: 'MCP Market Governance', path: '/admin/mcp-market' },
    { name: 'AI Agents', path: '/admin/ai-agents' },
    { name: 'Gateway', path: '/admin/gateway' },
    { name: 'Workflows', path: '/admin/workflows' },
    { name: 'Launchpad Governance', path: '/admin/launchpad' },
    { name: 'Billing', path: '/admin/billing' },
    { name: 'Monitoring', path: '/admin/monitoring' },
    { name: 'Audit', path: '/admin/audit' },
    { name: 'Security/Risk Control', path: '/admin/security' },
    { name: 'Talent Market', path: '/admin/talent' },
    { name: 'Community', path: '/admin/community' },
  ];

  for (const adminPage of adminPages) {
    await testPage(page, adminPage.name, adminPage.path);
  }

  await browser.close();

  // ========== 输出完整测试报告 ==========
  console.log('\n');
  console.log('╔════════════════════════════════════════════════════════════╗');
  console.log('║                     TEST REPORT SUMMARY                    ║');
  console.log('╚════════════════════════════════════════════════════════════╝');

  const successCount = results.filter(r => r.status === 'SUCCESS').length;
  const warningCount = results.filter(r => r.status === 'WARNING').length;
  const failCount = results.filter(r => r.status === 'FAIL').length;

  console.log(`\nTotal Pages Tested: ${results.length}`);
  console.log(`  ✅ Success:   ${successCount}`);
  console.log(`  ⚠️  Warning:  ${warningCount}`);
  console.log(`  ❌ Failed:    ${failCount}`);
  console.log(`  🐛 Bugs Found: ${bugs.length}`);

  console.log('\n---------- DETAILED RESULTS ----------');
  for (const r of results) {
    const icon = r.status === 'SUCCESS' ? '✅' : r.status === 'WARNING' ? '⚠️' : '❌';
    console.log(`${icon} ${r.pageName} | ${r.status} | ${r.url}`);
    if (r.apiErrors?.length > 0) {
      for (const e of r.apiErrors) {
        console.log(`   └─ API ${e.status}: ${e.url}`);
      }
    }
    if (r.note) console.log(`   └─ Note: ${r.note}`);
  }

  if (bugs.length > 0) {
    console.log('\n---------- BUGS & ERRORS ----------');
    for (const b of bugs) {
      console.log(`🐛 [${b.type}] ${b.pageName}: ${b.message}`);
      if (b.details?.errors) {
        for (const e of b.details.errors) {
          console.log(`   └─ API ${e.status} (${e.method}): ${e.url}`);
        }
      }
      if (b.details?.expectedPath && b.details?.actualUrl) {
        console.log(`   └─ Expected: ${b.details.expectedPath}, Got: ${b.details.actualUrl}`);
      }
    }
  }

  console.log('\n---------- SCREENSHOTS ----------');
  const { execSync } = await import('child_process');
  try {
    const screenshots = execSync('ls /tmp/admin-*.png 2>/dev/null').toString().trim().split('\n');
    for (const s of screenshots) {
      if (s) console.log(`📸 ${s}`);
    }
  } catch {
    console.log('No screenshots captured.');
  }

  console.log('\nTest run completed.\n');
}

main().catch(e => {
  console.error('Fatal error:', e);
  process.exit(1);
});
