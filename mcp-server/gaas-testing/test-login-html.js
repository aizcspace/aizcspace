#!/usr/bin/env node
const puppeteer = require('puppeteer');

(async () => {
  const browser = await puppeteer.launch({
    headless: true,
    args: ['--no-sandbox', '--disable-setuid-sandbox'],
    executablePath: '/usr/bin/google-chrome'
  });
  
  const page = await browser.newPage();
  await page.setViewport({ width: 1920, height: 1080 });
  
  console.log('Navigating to https://www.aizcspace.com/login...');
  await page.goto('https://www.aizcspace.com/login', { 
    waitUntil: 'networkidle0', 
    timeout: 60000 
  });
  
  console.log('Waiting for page to stabilize...');
  await page.waitForTimeout(5000);
  
  // Get the full HTML content
  const html = await page.content();
  console.log('\n=== HTML Content (first 2000 chars) ===');
  console.log(html.substring(0, 2000));
  
  // Check for specific elements
  const hasForm = html.includes('<form');
  const hasInput = html.includes('<input');
  const hasButton = html.includes('<button');
  
  console.log('\n=== Element Check ===');
  console.log('Has form:', hasForm);
  console.log('Has input:', hasInput);
  console.log('Has button:', hasButton);
  
  // Get input details from DOM
  const inputs = await page.evaluate(() => {
    return Array.from(document.querySelectorAll('input')).map(i => ({
      type: i.type,
      name: i.name,
      id: i.id,
      placeholder: i.placeholder,
      outerHTML: i.outerHTML.substring(0, 200)
    }));
  });
  
  console.log('\n=== DOM Inputs ===');
  console.log(JSON.stringify(inputs, null, 2));
  
  // Get button details from DOM
  const buttons = await page.evaluate(() => {
    return Array.from(document.querySelectorAll('button')).map(b => ({
      type: b.type,
      text: b.innerText,
      outerHTML: b.outerHTML.substring(0, 200)
    }));
  });
  
  console.log('\n=== DOM Buttons ===');
  console.log(JSON.stringify(buttons, null, 2));
  
  await page.screenshot({ path: '/tmp/test-login-html.png', fullPage: true });
  console.log('\nScreenshot saved to /tmp/test-login-html.png');
  
  await browser.close();
})();
