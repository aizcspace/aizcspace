const puppeteer = require('puppeteer');

(async () => {
  console.log('Testing home page...');
  
  const browser = await puppeteer.launch({
    headless: 'new',
    executablePath: '/usr/bin/google-chrome',
    args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage']
  });
  
  const page = await browser.newPage();
  await page.setViewport({ width: 1920, height: 1080 });
  
  page.on('console', msg => console.log('CONSOLE:', msg.type(), msg.text()));
  page.on('pageerror', err => console.log('ERROR:', err.message));
  
  console.log('Navigating to home page...');
  await page.goto('https://www.aizcspace.com/', { 
    waitUntil: 'networkidle0', 
    timeout: 60000 
  });
  
  await page.waitForTimeout(10000);
  
  // Get HTML content
  const html = await page.content();
  console.log('HTML length:', html.length);
  console.log('First 3000 chars:', html.substring(0, 3000));
  
  await page.screenshot({ path: '/tmp/test-home.png', fullPage: true });
  console.log('Screenshot saved to /tmp/test-home.png');
  
  await browser.close();
})();
