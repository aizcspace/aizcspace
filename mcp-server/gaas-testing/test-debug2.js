#!/usr/bin/env node
const puppeteer = require('puppeteer');

(async () => {
  const browser = await puppeteer.launch({
    headless: true,
    executablePath: '/usr/bin/google-chrome',
    args: ['--no-sandbox', '--disable-setuid-sandbox']
  });
  
  const page = await browser.newPage();
  await page.setViewport({ width: 1920, height: 1080 });

  // Collect all console messages
  page.on('console', msg => {
    console.log(`[${msg.type()}] ${msg.text()}`);
  });

  page.on('pageerror', error => {
    console.log(`[PAGE ERROR] ${error.message}`);
  });

  // Test different paths
  const paths = ['/', '/auth/login', '/auth/signin', '/signin', '/console'];
  
  for (const path of paths) {
    console.log(`\n\n=== Testing path: ${path} ===`);
    await page.goto(`https://www.aizcspace.com${path}`, { waitUntil: 'networkidle0', timeout: 30000 });
    await page.waitForTimeout(3000);
    
    const state = await page.evaluate(() => ({
      url: window.location.href,
      title: document.title,
      rootHTML: document.getElementById('root')?.innerHTML?.substring(0, 500) || 'null',
      bodyText: document.body.innerText.substring(0, 300)
    }));
    
    console.log('State:', JSON.stringify(state, null, 2));
    
    // Check if we have any inputs (login form)
    const hasLoginForm = await page.evaluate(() => {
      return document.querySelectorAll('input[type="email"], input[type="password"]').length > 0;
    });
    
    if (hasLoginForm) {
      console.log('✅ Found login form!');
      await page.screenshot({ path: `/tmp/gaas-test-screenshots/path-${path.replace(/\//g, '-')}.png`, fullPage: true });
      break;
    }
  }

  await browser.close();
})();
