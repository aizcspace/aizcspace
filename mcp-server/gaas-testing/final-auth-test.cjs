#!/usr/bin/env node
/**
 * GAAS Platform Final Auth Test
 * Uses correct /auth/login route
 */

const puppeteer = require('puppeteer');
const fs = require('fs');

const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
  credentials: {
    email: 'huhuimike1985@gmail.com',
    password: process.env.TEST_USER_PASSWORD || 'your-test-password'
  }
};

const PAGES = [
  { path: '/auth/login', name: 'Login Page', requiresAuth: false },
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
  console.log('║  GAAS Platform - Final Auth Test (Correct Login Route)    ║');
  console.log('╚════════════════════════════════════════════════════════════╝\n');

  const browser = await puppeteer.launch({
    headless: true,
    args: ['--no-sandbox', '--disable-setuid-sandbox']
  });

  const page = await browser.newPage();
  await page.setViewport({ width: 1920, height: 1080 });

  // Track errors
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
  let isAuthenticated = false;

  // Test 1: Login Page
  console.log('📄 Test 1: Login Page (/auth/login)');
  await page.goto(`${CONFIG.baseUrl}/auth/login`, { waitUntil: 'networkidle2', timeout: 30000 });
  await page.waitForTimeout(3000);

  const loginInfo = await page.evaluate(() => ({
    url: window.location.href,
    title: document.title,
    hasEmailInput: !!document.querySelector('input[type="email"]'),
    hasPasswordInput: !!document.querySelector('input[type="password"]'),
    hasSubmitButton: !!document.querySelector('button[type="submit"]'),
    contentLength: document.body.innerText.length
  }));

  console.log(`   URL: ${loginInfo.url}`);
  console.log(`   Title: ${loginInfo.title}`);
  console.log(`   Has Login Form: ${loginInfo.hasEmailInput && loginInfo.hasPasswordInput}`);
  console.log(`   Content Length: ${loginInfo.contentLength}`);

  results.push({
    name: 'Login Page',
    status: loginInfo.hasEmailInput && loginInfo.hasPasswordInput ? 'PASS' : 'FAIL',
    details: loginInfo
  });

  // Attempt Login
  if (loginInfo.hasEmailInput && loginInfo.hasPasswordInput) {
    console.log('\n🔐 Attempting Login...');
    console.log(`   Email: ${CONFIG.credentials.email}`);
    
    await page.type('input[type="email"]', CONFIG.credentials.email, { delay: 50 });
    await page.type('input[type="password"]', CONFIG.credentials.password, { delay: 50 });
    
    await page.click('button[type="submit"]');
    await page.waitForTimeout(5000);

    const afterLoginUrl = page.url();
    console.log(`   URL after submit: ${afterLoginUrl}`);
    
    isAuthenticated = afterLoginUrl.includes('/console') && !afterLoginUrl.includes('/login');
    console.log(`   Login Status: ${isAuthenticated ? '✅ SUCCESS' : '❌ FAILED (Still on auth page)'}`);
    
    if (!isAuthenticated) {
      // Check for error message
      const errorText = await page.evaluate(() => {
        const errorElements = document.querySelectorAll('.text-red-500, .text-red-600, .error, [role="alert"]');
        return Array.from(errorElements).map(el => el.innerText).join('; ');
      });
      if (errorText) {
        console.log(`   Error Message: ${errorText}`);
      }
    }
  }

  // Test remaining pages
  for (let i = 1; i < PAGES.length; i++) {
    const pageConfig = PAGES[i];
    console.log(`\n📄 Test ${i + 1}: ${pageConfig.name}`);
    console.log(`   Path: ${pageConfig.path}`);

    try {
      await page.goto(`${CONFIG.baseUrl}${pageConfig.path}`, { waitUntil: 'networkidle2', timeout: 30000 });
      await page.waitForTimeout(2000);

      const pageInfo = await page.evaluate(() => ({
        url: window.location.href,
        title: document.title,
        contentLength: document.body.innerText.length,
        htmlLength: document.documentElement.innerHTML.length,
        isLoginPage: document.querySelector('input[type="password"]') !== null,
        hasReactRoot: !!document.getElementById('root'),
        bodyText: document.body.innerText.substring(0, 100)
      }));

      console.log(`   Final URL: ${pageInfo.url}`);
      console.log(`   Title: ${pageInfo.title}`);
      console.log(`   Content Length: ${pageInfo.contentLength}`);
      console.log(`   Is Login Page: ${pageInfo.isLoginPage}`);

      let status;
      let issues = [];
      
      if (pageInfo.isLoginPage && pageConfig.requiresAuth) {
        status = 'FAIL';
        issues.push('Auth Required - Redirected to login');
      } else if (pageInfo.contentLength < 100) {
        status = 'FAIL';
        issues.push('Insufficient content');
      } else {
        status = 'PASS';
      }

      results.push({
        name: pageConfig.name,
        status,
        issues,
        details: pageInfo,
        consoleErrors: [...consoleErrors],
        apiErrors: [...apiErrors]
      });

      console.log(`   Status: ${status}`);
      if (issues.length > 0) {
        console.log(`   Issues: ${issues.join(', ')}`);
      }

      // Clear errors for next page
      consoleErrors.length = 0;
      apiErrors.length = 0;

    } catch (error) {
      console.log(`   Error: ${error.message}`);
      results.push({
        name: pageConfig.name,
        status: 'ERROR',
        error: error.message
      });
    }
  }

  // Generate Final Report
  console.log('\n\n╔════════════════════════════════════════════════════════════╗');
  console.log('║                    TEST REPORT                             ║');
  console.log('╚════════════════════════════════════════════════════════════╝\n');

  const passed = results.filter(r => r.status === 'PASS').length;
  const failed = results.filter(r => r.status === 'FAIL').length;
  const errors = results.filter(r => r.status === 'ERROR').length;

  console.log('📊 SUMMARY');
  console.log('══════════');
  console.log(`Authentication: ${isAuthenticated ? '✅ SUCCESS' : '❌ FAILED'}`);
  console.log(`Total Pages: ${results.length}`);
  console.log(`✅ PASS: ${passed}`);
  console.log(`❌ FAIL: ${failed}`);
  console.log(`🚨 ERROR: ${errors}`);

  console.log('\n📋 DETAILED RESULTS');
  console.log('═════════════════════');
  console.log(`${'Page'.padEnd(25)} ${'Status'.padEnd(10)} ${'Content'}`);
  console.log('-'.repeat(60));
  for (const result of results) {
    const content = result.details?.contentLength || 0;
    const icon = result.status === 'PASS' ? '✅' : result.status === 'ERROR' ? '🚨' : '❌';
    console.log(`${icon} ${result.name.padEnd(22)} ${result.status.padEnd(10)} ${content}`);
  }

  // API Errors
  const allApiErrors = results.flatMap(r => r.apiErrors || []);
  if (allApiErrors.length > 0) {
    console.log('\n🔴 API ERRORS');
    console.log('══════════════');
    allApiErrors.slice(0, 10).forEach((err, i) => {
      console.log(`${i + 1}. [${err.status}] ${err.url}`);
    });
  }

  // Console Errors
  const allConsoleErrors = results.flatMap(r => r.consoleErrors || []);
  if (allConsoleErrors.length > 0) {
    console.log('\n🟡 CONSOLE ERRORS');
    console.log('══════════════════');
    allConsoleErrors.slice(0, 10).forEach((err, i) => {
      console.log(`${i + 1}. ${err.text.substring(0, 100)}`);
    });
  }

  // Failed pages
  const failedPages = results.filter(r => r.status === 'FAIL');
  if (failedPages.length > 0) {
    console.log('\n❌ FAILED PAGES');
    console.log('════════════════');
    for (const page of failedPages) {
      console.log(`\n${page.name}:`);
      console.log(`  Issues: ${page.issues?.join(', ') || 'Unknown'}`);
    }
  }

  await browser.close();
  
  console.log('\n═══════════════════════════════════════════════════════════════');
  console.log('                    END OF TEST REPORT                          ');
  console.log('═══════════════════════════════════════════════════════════════\n');
}

runTest().catch(console.error);
