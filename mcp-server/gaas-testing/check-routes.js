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
  page.on('console', msg => {
    console.log(`[${msg.type()}] ${msg.text()}`);
  });
  
  // Test different routes
  const routes = ['/', '/auth', '/auth/login', '/console'];
  
  for (const route of routes) {
    console.log(`\n=== Testing route: ${route} ===`);
    await page.goto(`https://www.aizcspace.com${route}`, { 
      waitUntil: 'networkidle0', 
      timeout: 60000 
    });
    await page.waitForTimeout(5000);
    
    const info = await page.evaluate(() => ({
      url: window.location.href,
      title: document.title,
      hasContent: document.body.innerText.length > 100,
      contentLength: document.body.innerText.length,
      text: document.body.innerText.substring(0, 300)
    }));
    
    console.log('URL:', info.url);
    console.log('Title:', info.title);
    console.log('Has content:', info.hasContent);
    console.log('Content length:', info.contentLength);
    console.log('Text preview:', info.text);
    
    // Check for inputs
    const inputs = await page.$$('input');
    console.log('Input fields found:', inputs.length);
    
    for (const input of inputs) {
      const details = await input.evaluate(el => ({
        type: el.type,
        placeholder: el.placeholder,
        name: el.name
      }));
      console.log('  Input:', details);
    }
    
    await page.screenshot({ path: `/tmp/route-${route.replace(/\//g, '-')}.png`, fullPage: true });
  }
  
  await browser.close();
})();
