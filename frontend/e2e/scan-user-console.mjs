import { chromium } from 'playwright-core';

const BASE_URL = 'https://aizcspace.com';
const USER_EMAIL = 'huhuimike1985@gmail.com';
const USER_PASSWORD = '49483041aA!';

const PAGES = [
  { name: 'Dashboard', path: '/console/dashboard' },
  { name: 'Workflows', path: '/console/workflows' },
  { name: 'Projects', path: '/console/projects' },
  { name: 'Knowledge', path: '/console/knowledge' },
  { name: 'Workspace', path: '/console/workspace' },
  { name: 'Wallet', path: '/console/wallet' },
  { name: 'Community', path: '/console/community' },
  { name: 'Billing', path: '/console/billing' },
  { name: 'Settings', path: '/console/settings' },
  { name: 'API Keys', path: '/console/api-keys' },
  { name: 'Notifications', path: '/console/notifications' },
  { name: 'Personal Settings', path: '/console/personal-settings' },
  { name: 'Token Economy', path: '/console/token-economy' },
  { name: 'Miner', path: '/console/miner' },
  { name: 'Launchpad', path: '/console/launchpad' },
  { name: 'AI Model Market', path: '/console/ai-model-market' },
  { name: 'API Market', path: '/console/api-market' },
  { name: 'MCP Market', path: '/console/mcp-market' },
  { name: 'Skill Market', path: '/console/skill-market' },
  { name: 'Talent Market', path: '/console/talent-market' },
  { name: 'DEX', path: '/console/dex' },
  { name: 'Bridge', path: '/console/bridge' },
  { name: 'Dev Workbench', path: '/console/dev-workbench' },
  { name: 'Video Workbench', path: '/console/video-workbench' },
  { name: 'Quant Workbench', path: '/console/quant-workbench' },
  { name: 'AIZC', path: '/console/aizc' },
  { name: 'Monitoring', path: '/console/monitoring' },
  { name: 'Investments', path: '/console/investment' },
  { name: 'Forum', path: '/console/forum' },
];

async function main() {
  const browser = await chromium.launch({ headless: true });
  const context = await browser.newContext();
  const page = await context.newPage();

  // Login
  await page.goto(`${BASE_URL}/auth/login`, { waitUntil: 'networkidle' });
  await page.locator('input[type="email"]').or(page.locator('input[name="email"]')).first().fill(USER_EMAIL);
  await page.locator('input[type="password"]').first().fill(USER_PASSWORD);
  await page.locator('button[type="submit"]').first().click();
  await page.waitForTimeout(5000);

  if (page.url().includes('/auth/login')) {
    console.log('❌ Login failed');
    await browser.close();
    process.exit(1);
  }
  console.log('✅ Login success');

  const apiErrors = [];

  for (const p of PAGES) {
    try {
      await page.goto(`${BASE_URL}${p.path}`, { waitUntil: 'networkidle', timeout: 15000 });
      await page.waitForTimeout(2500);

      const errors = await page.evaluate(() =>
        performance.getEntriesByType('resource')
          .filter(r => r.name.includes('/api/') && (!r.responseStatus || r.responseStatus >= 400))
          .map(r => ({ url: r.name, status: r.responseStatus || 0 }))
      );

      const ok = errors.length === 0;
      console.log(`${ok ? '✅' : '⚠️'} ${p.name} (${errors.length} API errors)`);
      if (errors.length) {
        errors.slice(0, 5).forEach(e => {
          console.log(`   ${e.status} ${e.url}`);
          apiErrors.push({ page: p.name, status: e.status, url: e.url });
        });
      }
    } catch (e) {
      console.log(`❌ ${p.name} - ${e.message}`);
    }
  }

  console.log('\n--- Summary ---');
  if (apiErrors.length === 0) {
    console.log('No API errors found.');
  } else {
    const byUrl = {};
    for (const e of apiErrors) {
      byUrl[e.url] = byUrl[e.url] || [];
      byUrl[e.url].push(e);
    }
    for (const [url, arr] of Object.entries(byUrl)) {
      console.log(`${arr[0].status} ${url} (affected ${arr.length} times)`);
    }
  }

  await browser.close();
}

main().catch(e => { console.error(e); process.exit(1); });
