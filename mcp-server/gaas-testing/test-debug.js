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
  const consoleMessages = [];
  page.on('console', msg => {
    consoleMessages.push({
      type: msg.type(),
      text: msg.text(),
      location: msg.location()
    });
    console.log(`[${msg.type()}] ${msg.text()}`);
  });

  page.on('pageerror', error => {
    consoleMessages.push({
      type: 'pageerror',
      text: error.message
    });
    console.log(`[PAGE ERROR] ${error.message}`);
  });

  page.on('response', response => {
    if (response.status() >= 400) {
      console.log(`[HTTP ${response.status()}] ${response.url()}`);
    }
  });

  console.log('Navigating to login page...');
  await page.goto('https://www.aizcspace.com/login', { waitUntil: 'networkidle0', timeout: 60000 });
  
  console.log('\nWaiting 10 seconds for page to load...');
  await page.waitForTimeout(10000);

  // Check page state
  const state = await page.evaluate(() => {
    const scripts = Array.from(document.querySelectorAll('script')).map(s => ({
      src: s.src,
      type: s.type,
      hasError: s.getAttribute('onerror') !== null
    }));
    
    const links = Array.from(document.querySelectorAll('link[rel="stylesheet"]')).map(l => ({
      href: l.href,
      disabled: l.disabled
    }));

    return {
      title: document.title,
      rootHTML: document.getElementById('root')?.innerHTML || 'null',
      rootText: document.getElementById('root')?.innerText || 'null',
      errorDisplay: document.getElementById('error-display')?.innerText || 'null',
      scripts: scripts,
      stylesheets: links,
      bodyText: document.body.innerText.substring(0, 500)
    };
  });

  console.log('\n=== PAGE STATE ===');
  console.log(JSON.stringify(state, null, 2));

  await page.screenshot({ path: '/tmp/gaas-test-screenshots/debug-page.png', fullPage: true });
  console.log('\nScreenshot saved to /tmp/gaas-test-screenshots/debug-page.png');

  await browser.close();
})();
