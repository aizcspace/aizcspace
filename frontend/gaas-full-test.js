#!/usr/bin/env node
/**
 * GAAS Platform - Full Browser Test with Authentication
 */

const puppeteer = require('puppeteer');
const fs = require('fs');

const CONFIG = {
  baseUrl: process.env.GAAS_BASE_URL || 'https://www.aizcspace.com',
  credentials: {
    email: process.env.TEST_USER_EMAIL || '',
    password: process.env.TEST_USER_PASSWORD || ''
  }
};

const PAGES = [
  { path: '/login', name: 'Login Page', requiresAuth: false },
  { path: '/console/dashboard', name: 'Dashboard', requiresAuth: true },
  { path: '/console/workflows', name: 'Workflows', requiresAuth: true },
  { path: '/console/knowledge', name: 'Knowledge Base', requiresAuth: true },
  { path: '/console/ai-model-market', name: 'AI Model Market', requiresAuth: true },
  { path: '/console/projects', name: 'Projects', requiresAuth: true },
  { path: '/console/billing', name: 'Billing', requiresAuth: true },
  { path: '/console/wallet', name: 'Wallet', requiresAuth: true },
  { path: '/console/personal-settings', name: 'Personal Settings', requiresAuth: true }
];

async function runTest() {
  console.log('╔════════════════════════════════════════════════════════════╗');
  console.log('║     GAAS Platform - Full Browser Test with Auth           ║');
  console.log('╚════════════════════════════════════════════════════════════╝\n');

  const browser = await puppeteer.launch({
    headless: true,
    args: ['--no-sandbox', '--disable-setuid-sandbox']
  });

  const page = await browser.newPage();
  await page.setViewport({ width: 1920, height: 1080 });

  // Track console and network errors
  const consoleErrors = [];
  const apiErrors = [];
  const apiCalls = [];

  page.on('console', msg => {
    if (msg.type() === 'error') {
      consoleErrors.push({ text: msg.text(), timestamp: new Date().toISOString() });
    }
  });

  page.on('response', response => {
    const url = response.url();
    const status = response.status();
    apiCalls.push({ url, status });
    if (status >= 400) {
      apiErrors.push({ url, status, statusText: response.statusText() });
    }
  });

  const results = [];

  // Test 1: Login Page
  console.log('📄 Test 1: Login Page');
  console.log(`   URL: ${CONFIG.baseUrl}/login`);
  
  await page.goto(`${CONFIG.baseUrl}/login`, { waitUntil: 'networkidle2', timeout: 30000 });
  await page.waitForTimeout(3000);

  const loginPageInfo = await page.evaluate(() => ({
    title: document.title,
    url: window.location.href,
    hasEmailInput: !!document.querySelector('input[type="email"], input[name="email"]'),
    hasPasswordInput: !!document.querySelector('input[type="password"], input[name="password"]'),
    hasSubmitButton: !!document.querySelector('button[type="submit"]'),
    contentLength: document.body.innerText.length
  }));

  console.log(`   Title: ${loginPageInfo.title}`);
  console.log(`   Has Email Input: ${loginPageInfo.hasEmailInput}`);
  console.log(`   Has Password Input: ${loginPageInfo.hasPasswordInput}`);
  console.log(`   Has Submit Button: ${loginPageInfo.hasSubmitButton}`);
  console.log(`   Content Length: ${loginPageInfo.contentLength}`);

  results.push({
    name: 'Login Page',
    status: loginPageInfo.hasEmailInput && loginPageInfo.hasPasswordInput ? 'PASS' : 'FAIL',
    details: loginPageInfo,
    consoleErrors: [],
    apiErrors: []
  });

  // Try to login
  console.log('\n🔐 Attempting Login...');
  console.log(`   Email: ${CONFIG.credentials.email}`);
  
  try {
    // Clear and fill email
    await page.evaluate(() => {
      const emailInput = document.querySelector('input[type="email"], input[name="email"]');
      if (emailInput) emailInput.value = '';
    });
    await page.type('input[type="email"], input[name="email"]', CONFIG.credentials.email, { delay: 50 });
    
    // Fill password
    await page.type('input[type="password"], input[name="password"]', CONFIG.credentials.password, { delay: 50 });
    
    // Click submit and wait
    await page.click('button[type="submit"]');
    await page.waitForTimeout(5000);

    const afterLoginUrl = page.url();
    console.log(`   URL after login attempt: ${afterLoginUrl}`);

    const isLoggedIn = !afterLoginUrl.includes('/login') && !afterLoginUrl.includes('/auth');
    console.log(`   Login Status: ${isLoggedIn ? '✅ SUCCESS' : '❌ FAILED (Still on login page)'}`);

  } catch (error) {
    console.log(`   ❌ Login error: ${error.message}`);
  }

  // Test remaining pages
  for (let i = 1; i < PAGES.length; i++) {
    const pageConfig = PAGES[i];
    console.log(`\n📄 Test ${i + 1}: ${pageConfig.name}`);
    console.log(`   Path: ${pageConfig.path}`);

    try {
      await page.goto(`${CONFIG.baseUrl}${pageConfig.path}`, { 
        waitUntil: 'networkidle2', 
        timeout: 30000 
      });
      await page.waitForTimeout(2000);

      const pageInfo = await page.evaluate(() => ({
        title: document.title,
        url: window.location.href,
        contentLength: document.body.innerText.length,
        htmlLength: document.documentElement.innerHTML.length,
        isLoginPage: document.querySelector('input[type="password"]') !== null,
        hasReactRoot: !!document.getElementById('root'),
        h1Text: document.querySelector('h1')?.innerText || 'No H1'
      }));

      console.log(`   Title: ${pageInfo.title}`);
      console.log(`   Final URL: ${pageInfo.url}`);
      console.log(`   Content Length: ${pageInfo.contentLength}`);
      console.log(`   Is Login Page: ${pageInfo.isLoginPage}`);
      console.log(`   H1: ${pageInfo.h1Text.substring(0, 50)}`);

      const status = pageInfo.isLoginPage && pageConfig.requiresAuth ? 'FAIL (Auth Required)' : 
                    pageInfo.contentLength < 100 ? 'FAIL (No Content)' : 'PASS';

      results.push({
        name: pageConfig.name,
        status,
        details: pageInfo,
        consoleErrors: [...consoleErrors],
        apiErrors: [...apiErrors]
      });

      // Clear errors for next page
      consoleErrors.length = 0;
      apiErrors.length = 0;

      console.log(`   Status: ${status}`);

    } catch (error) {
      console.log(`   ❌ Error: ${error.message}`);
      results.push({
        name: pageConfig.name,
        status: 'ERROR',
        error: error.message,
        consoleErrors: [],
        apiErrors: []
      });
    }
  }

  // Generate Report
  console.log('\n\n╔════════════════════════════════════════════════════════════╗');
  console.log('║                    TEST REPORT                             ║');
  console.log('╚════════════════════════════════════════════════════════════╝\n');

  const passed = results.filter(r => r.status === 'PASS').length;
  const failed = results.filter(r => r.status.includes('FAIL')).length;
  const errors = results.filter(r => r.status === 'ERROR').length;

  console.log('📊 SUMMARY');
  console.log('══════════');
  console.log(`Total: ${results.length}`);
  console.log(`✅ PASS: ${passed}`);
  console.log(`❌ FAIL: ${failed}`);
  console.log(`🚨 ERROR: ${errors}`);

  console.log('\n📋 DETAILED RESULTS');
  console.log('═════════════════════');
  console.log(`${'Page'.padEnd(25)} ${'Status'.padEnd(20)} ${'Content'}`);
  console.log('-'.repeat(70));
  for (const result of results) {
    const content = result.details?.contentLength || 0;
    console.log(`${result.name.padEnd(25)} ${result.status.padEnd(20)} ${content}`);
  }

  // API Errors
  if (apiErrors.length > 0) {
    console.log('\n🔴 API ERRORS');
    console.log('══════════════');
    apiErrors.forEach((err, i) => {
      console.log(`${i + 1}. [${err.status}] ${err.url}`);
    });
  }

  // Console Errors
  if (consoleErrors.length > 0) {
    console.log('\n🟡 CONSOLE ERRORS');
    console.log('══════════════════');
    consoleErrors.slice(0, 10).forEach((err, i) => {
      console.log(`${i + 1}. ${err.text.substring(0, 100)}`);
    });
  }

  await browser.close();
  
  console.log('\n═══════════════════════════════════════════════════════════════');
  console.log('                    END OF TEST REPORT                          ');
  console.log('═══════════════════════════════════════════════════════════════\n');
}

runTest().catch(console.error);
