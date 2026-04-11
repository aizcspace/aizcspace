const puppeteer = require('puppeteer');

(async () => {
  const browser = await puppeteer.launch({
    headless: 'new',
    executablePath: '/usr/bin/google-chrome',
    args: ['--no-sandbox', '--disable-setuid-sandbox']
  });
  const page = await browser.newPage();

  // 尝试不同的登录路径
  const paths = ['/', '/auth/login', '/signin', '/auth', '/console'];
  
  for (const path of paths) {
    console.log('\n尝试路径:', path);
    await page.goto('https://www.aizcspace.com' + path, {
      waitUntil: 'domcontentloaded',
      timeout: 30000
    });
    await page.waitForTimeout(3000);
    
    const url = page.url();
    const title = await page.title();
    console.log('  实际URL:', url);
    console.log('  页面标题:', title);
    
    // 查找输入框
    const inputs = await page.evaluate(() => {
      return Array.from(document.querySelectorAll('input')).map(i => ({
        type: i.type,
        placeholder: i.placeholder
      }));
    });
    console.log('  输入框:', inputs);
    
    if (inputs.length > 0) {
      console.log('  ✅ 找到登录表单!');
      break;
    }
  }

  await browser.close();
})();
