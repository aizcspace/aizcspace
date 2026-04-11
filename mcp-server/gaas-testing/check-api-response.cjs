#!/usr/bin/env node
const puppeteer = require('puppeteer');

const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
  credentials: {
    email: 'huhuimike1985@gmail.com',
    password: process.env.TEST_USER_PASSWORD || 'your-test-password'
  }
};

async function checkApiResponse() {
  const browser = await puppeteer.launch({
    headless: true,
    args: ['--no-sandbox', '--disable-setuid-sandbox']
  });

  const page = await browser.newPage();
  await page.setViewport({ width: 1920, height: 1080 });

  // Capture response bodies
  page.on('response', async response => {
    const url = response.url();
    if (url.includes('/auth/login')) {
      console.log(`\n=== Response from ${url} ===`);
      console.log(`Status: ${response.status()} ${response.statusText}`);
      console.log('Headers:', JSON.stringify(response.headers(), null, 2));
      
      try {
        const body = await response.text();
        console.log('Body:', body.substring(0, 1000));
      } catch (e) {
        console.log('Could not get body:', e.message);
      }
    }
  });

  page.on('console', msg => {
    console.log(`[${msg.type().toUpperCase()}] ${msg.text()}`);
  });

  // Navigate to login
  await page.goto(`${CONFIG.baseUrl}/auth/login`, { waitUntil: 'networkidle2', timeout: 30000 });
  await page.waitForTimeout(3000);

  // Fill and submit
  await page.type('input[type="email"]', CONFIG.credentials.email);
  await page.type('input[type="password"]', CONFIG.credentials.password);
  
  console.log('\n=== Submitting form ===');
  await page.click('button[type="submit"]');
  
  await page.waitForTimeout(5000);

  // Check localStorage for auth data
  const localStorage = await page.evaluate(() => {
    const data = {};
    for (let i = 0; i < window.localStorage.length; i++) {
      const key = window.localStorage.key(i);
      data[key] = window.localStorage.getItem(key);
    }
    return data;
  });

  console.log('\n=== localStorage ===');
  console.log(JSON.stringify(localStorage, null, 2));

  await browser.close();
}

checkApiResponse().catch(console.error);
