import { chromium } from 'playwright-core';

const BASE_URL = 'https://aizcspace.com';
const ADMIN_EMAIL = 'admin@aizcspace.com';
const ADMIN_PASSWORD = '49483041aA!';

async function main() {
  const browser = await chromium.launch({ headless: true });
  const context = await browser.newContext();
  const page = await context.newPage();

  // 登录
  console.log('=== Admin Login ===');
  await page.goto(`${BASE_URL}/auth/admin`, { waitUntil: 'networkidle', timeout: 15000 });
  await page.locator('input#email, input[type="email"]').first().fill(ADMIN_EMAIL);
  await page.locator('input#password, input[type="password"]').first().fill(ADMIN_PASSWORD);
  await page.locator('button[type="submit"]').first().click();
  await page.waitForTimeout(5000);

  if (!page.url().includes('/admin')) {
    console.log('❌ Login failed, URL:', page.url());
    await browser.close();
    process.exit(1);
  }
  console.log('✅ Login success, URL:', page.url());

  // 测试多个 admin V2 API 端点
  const endpoints = [
    '/v2/admin/users',
    '/v2/admin/organizations',
    '/v2/admin/monitoring/services',
    '/v2/admin/billing/transactions',
    '/v2/admin/audit/events',
    '/v2/admin/security/kpis',
    '/v2/admin/workflows/runs',
    '/v2/admin/gateway/status',
    '/v2/admin/talent/applications',
    '/v2/admin/community/posts',
    '/v2/admin/models/providers',
    '/v2/admin/mcp-market/servers',
    '/v2/admin/external-api/connectors',
  ];

  console.log('\n=== Testing Admin V2 APIs ===');
  for (const path of endpoints) {
    try {
      const resp = await page.evaluate(async (url) => {
        try {
          const r = await fetch(url, { credentials: 'include' });
          return { status: r.status, ok: r.ok };
        } catch (e) {
          return { status: 0, error: e.message };
        }
      }, path);
      const icon = resp.status === 404 ? '❌' : resp.ok ? '✅' : '⚠️';
      console.log(`${icon} ${path} => ${resp.status}${resp.error ? ' (' + resp.error + ')' : ''}`);
    } catch (e) {
      console.log(`❌ ${path} => error: ${e.message}`);
    }
  }

  // 页面功能测试
  const pages = [
    { path: '/admin/users', name: '用户管理' },
    { path: '/admin/tenants', name: '租户管理' },
    { path: '/admin/organization', name: '组织管理' },
    { path: '/admin/monitoring', name: '监控' },
    { path: '/admin/billing', name: '计费' },
    { path: '/admin/audit', name: '审计' },
    { path: '/admin/security', name: '风控' },
    { path: '/admin/workflows', name: '工作流' },
    { path: '/admin/talent', name: '人才市场' },
    { path: '/admin/community', name: '社区' },
  ];

  console.log('\n=== Testing Admin Pages ===');
  for (const p of pages) {
    await page.goto(`${BASE_URL}${p.path}`, { waitUntil: 'networkidle', timeout: 15000 });
    await page.waitForTimeout(2000);

    const errors = await page.evaluate(() =>
      performance.getEntriesByType('resource')
        .filter(r => r.name.includes('/api/') && (!r.responseStatus || r.responseStatus >= 400))
        .map(r => ({ url: r.name.split('?')[0], status: r.responseStatus }))
    );

    const uniqueErrors = [...new Map(errors.map(e => [e.url, e])).values()];
    const notFounds = uniqueErrors.filter(e => e.status === 404);

    if (notFounds.length === 0) {
      console.log(`✅ ${p.name} (${p.path}) - no 404s`);
    } else {
      console.log(`⚠️ ${p.name} (${p.path}) - ${notFounds.length} API 404(s):`);
      for (const e of notFounds.slice(0, 3)) {
        console.log(`   ${e.url} => ${e.status}`);
      }
    }
  }

  await browser.close();
}

main().catch(e => { console.error(e); process.exit(1); });
