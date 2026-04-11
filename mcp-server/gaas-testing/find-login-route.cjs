#!/usr/bin/env node
const puppeteer = require('puppeteer');

const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
  credentials: {
    email: 'huhuimike1985@gmail.com',
    password: process.env.TEST_USER_PASSWORD || 'your-test-password'
  }
};

const ROUTES_TO_TRY = [
  '/login',
  '/auth/login',
  '/signin',
  '/auth/signin',
  '/console',
  '/console/login',
  '/',
  '/auth'
];

async function findLoginRoute() {
  const browser = await puppeteer.launch({
    headless: true,
    args: ['--no-sandbox', '--disable-setuid-sandbox']
  });

  const page = await browser.newPage();
  await page.setViewport({ width: 1920, height: 1080 });

  for (const route of ROUTES_TO_TRY) {
    console.log(`\n🔍 Testing route: ${route}`);
    
    try {
      await page.goto(`${CONFIG.baseUrl}${route}`, { 
        waitUntil: 'networkidle2', 
        timeout: 30000 
      });
      await page.waitForTimeout(3000);
      
      const info = await page.evaluate(() => ({
        url: window.location.href,
        title: document.title,
        hasEmailInput: !!document.querySelector('input[type="email"]'),
        hasPasswordInput: !!document.querySelector('input[type="password"]'),
        bodyText: document.body.innerText.substring(0, 200)
      }));
      
      console.log(`   Final URL: ${info.url}`);
      console.log(`   Title: ${info.title}`);
      console.log(`   Has Email Input: ${info.hasEmailInput}`);
      console.log(`   Has Password Input: ${info.hasPasswordInput}`);
      console.log(`   Body Preview: ${info.bodyText.substring(0, 100)}...`);
      
      if (info.hasEmailInput && info.hasPasswordInput) {
        console.log('   ✅ Found login form!');
        
        // Try to login
        console.log('\n   Attempting login...');
        await page.type('input[type="email"]', CONFIG.credentials.email);
        await page.type('input[type="password"]', CONFIG.credentials.password);
        await page.click('button[type="submit"]');
        
        await page.waitForTimeout(5000);
        
        const finalUrl = page.url();
        console.log(`   URL after login: ${finalUrl}`);
        
        if (finalUrl.includes('/console') && !finalUrl.includes('/login')) {
          console.log('   ✅ Login successful!');
          
          // Save screenshot
          await page.screenshot({ path: '/tmp/logged-in-dashboard.png', fullPage: true });
          console.log('   📸 Screenshot saved: /tmp/logged-in-dashboard.png');
        } else {
          console.log('   ❌ Login failed');
        }
        
        break;
      }
    } catch (error) {
      console.log(`   Error: ${error.message}`);
    }
  }

  await browser.close();
}

findLoginRoute().catch(console.error);
