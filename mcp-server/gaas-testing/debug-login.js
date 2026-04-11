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
  
  await page.waitForTimeout(5000);
  
  const pageInfo = await page.evaluate(() => {
    return {
      url: window.location.href,
      title: document.title,
      bodyLength: document.body.innerHTML.length,
      textLength: document.body.innerText.length,
      first500Chars: document.body.innerText.substring(0, 500),
      hasEmailInput: !!document.querySelector('input[type="email"]'),
      hasPasswordInput: !!document.querySelector('input[type="password"]'),
      allInputs: Array.from(document.querySelectorAll('input')).map(i => ({
        type: i.type,
        name: i.name,
        id: i.id
      })),
      allButtons: Array.from(document.querySelectorAll('button')).map(b => ({
        text: b.innerText,
        type: b.type
      }))
    };
  });
  
  console.log('\n=== Page Info ===');
  console.log('URL:', pageInfo.url);
  console.log('Title:', pageInfo.title);
  console.log('Body HTML length:', pageInfo.bodyLength);
  console.log('Text length:', pageInfo.textLength);
  console.log('\nFirst 500 chars of text:');
  console.log(pageInfo.first500Chars);
  console.log('\nHas email input:', pageInfo.hasEmailInput);
  console.log('Has password input:', pageInfo.hasPasswordInput);
  console.log('\nAll inputs:', JSON.stringify(pageInfo.allInputs, null, 2));
  console.log('\nAll buttons:', JSON.stringify(pageInfo.allButtons, null, 2));
  
  await page.screenshot({ path: '/tmp/debug-login.png', fullPage: true });
  console.log('\nScreenshot saved to /tmp/debug-login.png');
  
  await browser.close();
})();
