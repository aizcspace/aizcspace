#!/usr/bin/env node
const puppeteer = require('puppeteer');

const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
  credentials: {
    email: 'huhuimike1985@gmail.com',
    password: process.env.TEST_USER_PASSWORD || 'your-test-password'
  }
};

async function debugLogin() {
  const browser = await puppeteer.launch({
    headless: true,
    args: ['--no-sandbox', '--disable-setuid-sandbox']
  });

  const page = await browser.newPage();
  await page.setViewport({ width: 1920, height: 1080 });

  // Capture all network requests
  const requests = [];
  const responses = [];

  page.on('request', request => {
    requests.push({
      url: request.url(),
      method: request.method(),
      headers: request.headers()
    });
  });

  page.on('response', response => {
    responses.push({
      url: response.url(),
      status: response.status(),
      statusText: response.statusText()
    });
  });

  page.on('console', msg => {
    console.log(`[${msg.type().toUpperCase()}] ${msg.text()}`);
  });

  // Navigate to login
  console.log('=== Navigating to login page ===');
  await page.goto(`${CONFIG.baseUrl}/auth/login`, { waitUntil: 'networkidle2', timeout: 30000 });
  await page.waitForTimeout(3000);

  // Clear request log
  requests.length = 0;
  responses.length = 0;

  // Fill and submit login
  console.log('\n=== Filling login form ===');
  await page.type('input[type="email"]', CONFIG.credentials.email);
  await page.type('input[type="password"]', CONFIG.credentials.password);

  console.log('\n=== Submitting form ===');
  await page.click('button[type="submit"]');

  // Wait for response
  await page.waitForTimeout(5000);

  console.log('\n=== API Requests During Login ===');
  requests.forEach((req, i) => {
    console.log(`${i + 1}. ${req.method} ${req.url}`);
  });

  console.log('\n=== API Responses ===');
  responses.forEach((res, i) => {
    console.log(`${i + 1}. [${res.status}] ${res.url}`);
  });

  // Check current page state
  const pageState = await page.evaluate(() => ({
    url: window.location.href,
    bodyText: document.body.innerText
  }));

  console.log('\n=== Final Page State ===');
  console.log(`URL: ${pageState.url}`);
  console.log(`Body: ${pageState.bodyText.substring(0, 500)}`);

  await browser.close();
}

debugLogin().catch(console.error);
