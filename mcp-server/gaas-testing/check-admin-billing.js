const puppeteer = require('puppeteer');

(async () => {
  const browser = await puppeteer.launch({
    headless: 'new',
    executablePath: '/usr/bin/google-chrome',
    args: ['--no-sandbox', '--disable-setuid-sandbox']
  });
  const page = await browser.newPage();
  
  const consoleLogs = [];
  page.on('console', msg => {
    consoleLogs.push({type: msg.type(), text: msg.text()});
  });
  page.on('pageerror', err => {
    consoleLogs.push({type: 'pageerror', text: err.message});
  });
  
  // Login
  await page.goto('https://www.aizcspace.com/auth/login', { waitUntil: 'networkidle0' });
  await page.waitForTimeout(2000);
  await page.type('input[type="email"], input[id="email"], input[id="username"]', 'admin@aizcspace.com');
  await page.type('input[type="password"]', process.env.TEST_USER_PASSWORD || 'your-test-password');
  await Promise.all([
    page.waitForNavigation({ waitUntil: 'networkidle0' }).catch(() => null),
    page.click('button[type="submit"]')
  ]);
  await page.waitForTimeout(3000);
  
  // Go to billing
  await page.goto('https://www.aizcspace.com/admin/billing', { waitUntil: 'networkidle0' });
  await page.waitForTimeout(5000);
  
  const bodyText = await page.evaluate(() => document.body.innerText);
  console.log('BODY LENGTH:', bodyText.length);
  console.log('BODY TEXT (first 300):', bodyText.substring(0, 300));
  console.log('--- CONSOLE LOGS ---');
  consoleLogs.forEach(l => console.log(`[${l.type}] ${l.text}`));
  
  await browser.close();
})();
