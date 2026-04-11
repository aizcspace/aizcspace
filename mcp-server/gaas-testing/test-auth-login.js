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
  });
  
  page.on('pageerror', error => {
    consoleMessages.push({
      type: 'pageerror',
      text: error.message
    });
  });
  
  console.log('Navigating to https://www.aizcspace.com/auth/login...');
  await page.goto('https://www.aizcspace.com/auth/login', { 
    waitUntil: 'networkidle0', 
    timeout: 60000 
  });
  
  console.log('Waiting for page to load (10 seconds)...');
  await page.waitForTimeout(10000);
  
  // Get page info
  const pageInfo = await page.evaluate(() => {
    return {
      url: window.location.href,
      title: document.title,
      bodyText: document.body.innerText,
      bodyTextLength: document.body.innerText.length,
      rootHTML: document.getElementById('root')?.innerHTML?.substring(0, 1000) || 'no root'
    };
  });
  
  console.log('\n=== Page Info ===');
  console.log('URL:', pageInfo.url);
  console.log('Title:', pageInfo.title);
  console.log('Body text length:', pageInfo.bodyTextLength);
  console.log('Body text (first 500 chars):', pageInfo.bodyText.substring(0, 500));
  console.log('Root HTML (first 1000 chars):', pageInfo.rootHTML);
  
  // Find inputs
  const inputs = await page.$$('input');
  console.log('\n=== Inputs Found:', inputs.length, '===');
  for (let i = 0; i < inputs.length; i++) {
    const details = await inputs[i].evaluate(el => ({
      type: el.type,
      name: el.name,
      id: el.id,
      placeholder: el.placeholder
    }));
    console.log(`Input ${i}:`, details);
  }
  
  // Find buttons
  const buttons = await page.$$('button');
  console.log('\n=== Buttons Found:', buttons.length, '===');
  for (let i = 0; i < buttons.length; i++) {
    const text = await buttons[i].evaluate(el => el.innerText);
    console.log(`Button ${i}: "${text}"`);
  }
  
  console.log('\n=== Console Messages ===');
  consoleMessages.forEach(m => console.log(`[${m.type}] ${m.text.substring(0, 100)}`));
  
  await page.screenshot({ path: '/tmp/test-auth-login.png', fullPage: true });
  console.log('\nScreenshot saved to /tmp/test-auth-login.png');
  
  await browser.close();
})();
