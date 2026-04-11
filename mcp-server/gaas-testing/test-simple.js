const puppeteer = require('puppeteer');

(async () => {
  console.log('Starting browser test...');
  
  const browser = await puppeteer.launch({
    headless: 'new',
    executablePath: '/usr/bin/google-chrome',
    args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage']
  });
  
  const page = await browser.newPage();
  await page.setViewport({ width: 1920, height: 1080 });
  
  // Enable console logging
  page.on('console', msg => console.log('PAGE CONSOLE:', msg.type(), msg.text()));
  page.on('pageerror', err => console.log('PAGE ERROR:', err.message));
  page.on('response', response => {
    if (response.status() >= 400) {
      console.log('HTTP ERROR:', response.status(), response.url());
    }
  });
  
  console.log('Navigating to login page...');
  await page.goto('https://www.aizcspace.com/login', { 
    waitUntil: 'networkidle0', 
    timeout: 60000 
  });
  
  console.log('Waiting for page to load...');
  await page.waitForTimeout(10000); // Wait 10 seconds for React to render
  
  // Get page info
  const pageInfo = await page.evaluate(() => ({
    title: document.title,
    url: window.location.href,
    bodyLength: document.body.innerHTML.length,
    textLength: document.body.innerText.length,
    hasInput: document.querySelectorAll('input').length,
    hasButton: document.querySelectorAll('button').length
  }));
  
  console.log('Page info:', JSON.stringify(pageInfo, null, 2));
  
  // Take screenshot
  await page.screenshot({ path: '/tmp/test-simple.png', fullPage: true });
  console.log('Screenshot saved to /tmp/test-simple.png');
  
  await browser.close();
  console.log('Test completed');
})();
