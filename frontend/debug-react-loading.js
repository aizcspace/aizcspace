#!/usr/bin/env node
const puppeteer = require('puppeteer');

(async () => {
  const browser = await puppeteer.launch({
    headless: true,
    args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage'],
  });
  
  const page = await browser.newPage();
  await page.setViewport({ width: 1920, height: 1080 });
  
  // Capture console logs
  const consoleLogs = [];
  page.on('console', msg => {
    consoleLogs.push({
      type: msg.type(),
      text: msg.text()
    });
    console.log(`[${msg.type()}] ${msg.text()}`);
  });
  
  // Capture page errors
  page.on('pageerror', error => {
    console.log('[PAGE ERROR]', error.message);
    consoleLogs.push({
      type: 'pageerror',
      text: error.message
    });
  });
  
  // Capture network failures
  page.on('requestfailed', request => {
    console.log('[REQUEST FAILED]', request.url(), request.failure().errorText);
  });
  
  // Capture all network responses
  page.on('response', response => {
    const status = response.status();
    if (status >= 400) {
      console.log(`[HTTP ${status}]`, response.url());
    }
  });
  
  console.log('Navigating to https://www.aizcspace.com/login...');
  await page.goto('https://www.aizcspace.com/login', { 
    waitUntil: 'networkidle0', 
    timeout: 60000 
  });
  
  console.log('\nWaiting for React to render (15 seconds)...');
  await page.waitForTimeout(15000);
  
  // Check for script tags
  const scripts = await page.evaluate(() => {
    return Array.from(document.querySelectorAll('script')).map(s => ({
      src: s.src,
      type: s.type,
      async: s.async,
      defer: s.defer
    }));
  });
  
  console.log('\n=== Script Tags ===');
  scripts.forEach((s, i) => {
    console.log(`Script ${i}:`, s.src || '(inline)', s.type || 'text/javascript');
  });
  
  // Check for link tags (CSS)
  const links = await page.evaluate(() => {
    return Array.from(document.querySelectorAll('link[rel="stylesheet"]')).map(l => l.href);
  });
  
  console.log('\n=== CSS Links ===');
  links.forEach((l, i) => console.log(`CSS ${i}:`, l));
  
  // Check the full HTML
  const html = await page.content();
  console.log('\n=== Full HTML (first 2000 chars) ===');
  console.log(html.substring(0, 2000));
  
  // Check window errors
  const windowErrors = await page.evaluate(() => {
    return window.errors || [];
  });
  
  console.log('\n=== Window Errors ===');
  console.log(windowErrors);
  
  await page.screenshot({ path: '/tmp/debug-react.png', fullPage: true });
  console.log('\nScreenshot saved to /tmp/debug-react.png');
  
  await browser.close();
})();
