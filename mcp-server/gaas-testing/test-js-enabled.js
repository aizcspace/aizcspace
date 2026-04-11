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
  
  // Enable JavaScript
  await page.setJavaScriptEnabled(true);
  
  console.log('JavaScript enabled:', await page.evaluate(() => typeof window !== 'undefined'));
  
  console.log('\nNavigating to https://www.aizcspace.com/login...');
  await page.goto('https://www.aizcspace.com/login', { 
    waitUntil: 'networkidle0', 
    timeout: 60000 
  });
  
  console.log('Waiting for React to render (10 seconds)...');
  await page.waitForTimeout(10000);
  
  // Check if React has rendered
  const reactCheck = await page.evaluate(() => {
    return {
      hasReactRoot: !!document.getElementById('root'),
      hasReactContent: document.body.innerText.length > 100,
      bodyText: document.body.innerText.substring(0, 300),
      bodyHTML: document.body.innerHTML.substring(0, 500)
    };
  });
  
  console.log('\n=== React Render Check ===');
  console.log('Has #root element:', reactCheck.hasReactRoot);
  console.log('Has content:', reactCheck.hasReactContent);
  console.log('Body text:', reactCheck.bodyText);
  console.log('Body HTML (first 500 chars):', reactCheck.bodyHTML);
  
  // Try to find inputs with different methods
  const inputs = await page.$$('input');
  console.log('\n=== Input Elements ===');
  console.log('Found inputs:', inputs.length);
  
  for (let i = 0; i < inputs.length; i++) {
    const details = await inputs[i].evaluate(el => ({
      type: el.type,
      name: el.name,
      id: el.id,
      placeholder: el.placeholder
    }));
    console.log(`Input ${i}:`, details);
  }
  
  // Try to find buttons
  const buttons = await page.$$('button');
  console.log('\n=== Button Elements ===');
  console.log('Found buttons:', buttons.length);
  
  for (let i = 0; i < buttons.length; i++) {
    const text = await buttons[i].evaluate(el => el.innerText);
    console.log(`Button ${i}: "${text}"`);
  }
  
  await page.screenshot({ path: '/tmp/test-js-enabled.png', fullPage: true });
  console.log('\nScreenshot saved to /tmp/test-js-enabled.png');
  
  await browser.close();
})();
