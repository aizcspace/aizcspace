#!/usr/bin/env node
const puppeteer = require('puppeteer');

(async () => {
  const browser = await puppeteer.launch({
    headless: true,
    args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage'],
    executablePath: '/usr/bin/google-chrome'
  });
  
  const page = await browser.newPage();
  await page.setViewport({ width: 1920, height: 1080 });
  
  // Collect console messages
  const consoleMessages = [];
  page.on('console', msg => {
    consoleMessages.push({
      type: msg.type(),
      text: msg.text()
    });
    console.log(`[${msg.type()}] ${msg.text()}`);
  });
  
  // Collect page errors
  page.on('pageerror', error => {
    consoleMessages.push({
      type: 'pageerror',
      text: error.message
    });
    console.log(`[PAGE ERROR] ${error.message}`);
  });
  
  // Collect request failures
  page.on('requestfailed', request => {
    console.log(`[REQUEST FAILED] ${request.url()}: ${request.failure().errorText}`);
  });
  
  console.log('Navigating to https://www.aizcspace.com/login...');
  await page.goto('https://www.aizcspace.com/login', { 
    waitUntil: 'networkidle0', 
    timeout: 60000 
  });
  
  console.log('\nWaiting for page to load (15 seconds)...');
  await page.waitForTimeout(15000);
  
  // Check if scripts loaded
  const scripts = await page.evaluate(() => {
    return Array.from(document.querySelectorAll('script')).map(s => ({
      src: s.src,
      type: s.type
    }));
  });
  
  console.log('\n=== Scripts Loaded ===');
  scripts.forEach(s => console.log(s.src || 'inline'));
  
  // Check for error display
  const errorDisplay = await page.evaluate(() => {
    const el = document.getElementById('error-display');
    return el ? { display: el.style.display, content: el.innerText } : null;
  });
  
  if (errorDisplay) {
    console.log('\n=== Error Display ===');
    console.log(errorDisplay);
  }
  
  console.log('\n=== Console Messages Summary ===');
  console.log(`Total messages: ${consoleMessages.length}`);
  console.log(`Errors: ${consoleMessages.filter(m => m.type === 'error').length}`);
  console.log(`Warnings: ${consoleMessages.filter(m => m.type === 'warning').length}`);
  
  await browser.close();
})();
