#!/usr/bin/env node
/**
 * GAAS Platform Auth Service Diagnostic Test
 * Tests authentication flow to verify backend service status
 */

const puppeteer = require('puppeteer');

const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
  credentials: {
    email: 'huhuimike1985@gmail.com',
    password: process.env.TEST_USER_PASSWORD || 'your-test-password'
  },
  headless: process.env.HEADLESS !== 'false'
};

async function runAuthTest() {
  console.log('='.repeat(70));
  console.log('GAAS PLATFORM AUTH SERVICE DIAGNOSTIC');
  console.log('='.repeat(70));
  console.log(`Target: ${CONFIG.baseUrl}`);
  console.log(`Time: ${new Date().toISOString()}`);
  console.log('');

  const browser = await puppeteer.launch({
    headless: CONFIG.headless,
    args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage']
  });

  const page = await browser.newPage();
  await page.setViewport({ width: 1920, height: 1080 });

  // Capture all network requests
  const networkRequests = [];
  const networkErrors = [];

  page.on('request', request => {
    networkRequests.push({
      url: request.url(),
      method: request.method(),
      timestamp: new Date().toISOString()
    });
  });

  page.on('response', response => {
    const status = response.status();
    if (status >= 400) {
      networkErrors.push({
        url: response.url(),
        status: status,
        statusText: response.statusText(),
        timestamp: new Date().toISOString()
      });
    }
  });

  page.on('console', msg => {
    if (msg.type() === 'error') {
      console.log(`[Console Error] ${msg.text()}`);
    }
  });

  try {
    // Step 1: Navigate to login page
    console.log('📍 Step 1: Navigate to login page');
    console.log('-'.repeat(70));
    
    const loginResponse = await page.goto(`${CONFIG.baseUrl}/auth/login`, { 
      waitUntil: 'networkidle2', 
      timeout: 30000 
    });

    console.log(`  HTTP Status: ${loginResponse.status()}`);
    console.log(`  URL: ${page.url()}`);
    
    // Take screenshot of login page
    await page.screenshot({ path: '/tmp/gaas-auth-test-01-login-page.png', fullPage: false });
    console.log('  Screenshot: /tmp/gaas-auth-test-01-login-page.png');

    // Step 2: Fill in credentials
    console.log('\n📍 Step 2: Fill in login credentials');
    console.log('-'.repeat(70));
    
    // Wait for email input
    await page.waitForSelector('input[type="email"], input[name="email"], input[placeholder*="邮箱"], input[placeholder*="email"]', { timeout: 10000 });
    
    // Find and fill email
    const emailInput = await page.$('input[type="email"], input[name="email"], input[placeholder*="邮箱"], input[placeholder*="email"]');
    if (emailInput) {
      await emailInput.click();
      await emailInput.type(CONFIG.credentials.email, { delay: 50 });
      console.log(`  Email entered: ${CONFIG.credentials.email}`);
    }

    // Find and fill password
    const passwordInput = await page.$('input[type="password"], input[name="password"]');
    if (passwordInput) {
      await passwordInput.click();
      await passwordInput.type(CONFIG.credentials.password, { delay: 50 });
      console.log('  Password entered: ********');
    }

    await page.screenshot({ path: '/tmp/gaas-auth-test-02-filled.png', fullPage: false });
    console.log('  Screenshot: /tmp/gaas-auth-test-02-filled.png');

    // Step 3: Submit login form
    console.log('\n📍 Step 3: Submit login form');
    console.log('-'.repeat(70));

    // Clear previous network logs
    networkErrors.length = 0;
    const authRequests = [];

    // Listen for auth API calls
    page.on('response', response => {
      const url = response.url();
      if (url.includes('auth') || url.includes('login') || url.includes('token') || url.includes('user')) {
        authRequests.push({
          url: url,
          status: response.status(),
          statusText: response.statusText()
        });
      }
    });

    // Find and click submit button
    const submitButton = await page.$('button[type="submit"], button:has-text("登录"), button:has-text("Login"), .login-btn, [class*="login"]');
    
    if (submitButton) {
      console.log('  Found submit button, clicking...');
      
      // Wait for navigation or error
      await Promise.race([
        page.waitForNavigation({ waitUntil: 'networkidle2', timeout: 15000 }).catch(() => null),
        page.waitForTimeout(5000)
      ]);
      
      await submitButton.click();
      
      // Wait for response
      await page.waitForTimeout(5000);
      
      console.log(`  Current URL after submit: ${page.url()}`);
    } else {
      console.log('  ⚠️ Submit button not found');
    }

    await page.screenshot({ path: '/tmp/gaas-auth-test-03-after-submit.png', fullPage: false });
    console.log('  Screenshot: /tmp/gaas-auth-test-03-after-submit.png');

    // Step 4: Analyze results
    console.log('\n📍 Step 4: Analyze authentication results');
    console.log('-'.repeat(70));

    // Check page content for errors
    const pageAnalysis = await page.evaluate(() => {
      const text = document.body ? document.body.innerText : '';
      const html = document.documentElement ? document.documentElement.innerHTML : '';
      
      return {
        text: text.substring(0, 500),
        hasError502: text.includes('502') || html.includes('502') || text.includes('Bad Gateway'),
        hasError503: text.includes('503') || html.includes('503'),
        hasError500: text.includes('500') || html.includes('500') || text.includes('Internal Server Error'),
        hasError401: text.includes('401') || text.includes('Unauthorized') || text.includes('未授权'),
        hasError403: text.includes('403') || text.includes('Forbidden'),
        hasLoginError: text.includes('密码错误') || text.includes('账号不存在') || text.includes('登录失败') || text.includes('invalid') || text.includes('incorrect'),
        isOnDashboard: window.location.pathname.includes('dashboard') || window.location.pathname.includes('console'),
        isOnLogin: window.location.pathname.includes('login') || window.location.pathname.includes('auth'),
        title: document.title
      };
    });

    console.log(`  Page Title: ${pageAnalysis.title}`);
    console.log(`  Current Path: ${pageAnalysis.isOnDashboard ? '/console/dashboard' : pageAnalysis.isOnLogin ? '/auth/login' : 'unknown'}`);
    console.log(`  Page Preview: ${pageAnalysis.text.substring(0, 200)}...`);

    // Report auth API calls
    console.log('\n📍 Auth API Calls:');
    if (authRequests.length > 0) {
      authRequests.forEach(req => {
        const icon = req.status >= 400 ? '❌' : '✅';
        console.log(`  ${icon} ${req.status} ${req.url.substring(0, 80)}...`);
      });
    } else {
      console.log('  No auth API calls detected');
    }

    // Report network errors
    console.log('\n📍 Network Errors:');
    if (networkErrors.length > 0) {
      networkErrors.forEach(err => {
        console.log(`  ❌ ${err.status} ${err.statusText}`);
        console.log(`     URL: ${err.url.substring(0, 80)}...`);
      });
    } else {
      console.log('  No network errors detected');
    }

    // Final diagnosis
    console.log('\n' + '='.repeat(70));
    console.log('DIAGNOSIS');
    console.log('='.repeat(70));

    if (pageAnalysis.hasError502) {
      console.log('❌ CRITICAL: 502 Bad Gateway detected');
      console.log('   The backend authentication service (gaas-user-svc) is DOWN');
      console.log('   Users cannot log in to the platform');
    } else if (pageAnalysis.hasError503) {
      console.log('❌ CRITICAL: 503 Service Unavailable detected');
      console.log('   The backend authentication service is unavailable');
    } else if (pageAnalysis.hasError500) {
      console.log('❌ ERROR: 500 Internal Server Error detected');
      console.log('   The backend service has internal errors');
    } else if (pageAnalysis.hasLoginError) {
      console.log('⚠️  WARNING: Login credentials rejected');
      console.log('   The auth service is running but credentials are invalid');
    } else if (pageAnalysis.isOnDashboard) {
      console.log('✅ SUCCESS: Authentication successful');
      console.log('   User was redirected to dashboard after login');
    } else if (pageAnalysis.isOnLogin) {
      console.log('⚠️  WARNING: Still on login page');
      console.log('   Authentication may have failed or is pending');
    }

    // Check for specific backend errors
    const backendErrors = networkErrors.filter(e => 
      e.url.includes('user') || e.url.includes('auth') || e.status === 502
    );
    
    if (backendErrors.length > 0) {
      console.log('\n🔴 BACKEND SERVICE STATUS: DOWN');
      console.log('   Detected errors from authentication service:');
      backendErrors.forEach(e => {
        console.log(`   - ${e.status} ${e.statusText}: ${e.url.split('/').pop()}`);
      });
    } else if (authRequests.some(r => r.status >= 200 && r.status < 300)) {
      console.log('\n🟢 BACKEND SERVICE STATUS: OPERATIONAL');
      console.log('   Authentication API is responding successfully');
    } else {
      console.log('\n🟡 BACKEND SERVICE STATUS: UNKNOWN');
      console.log('   No definitive auth API responses detected');
    }

  } catch (error) {
    console.error('\n❌ Test execution failed:', error.message);
    await page.screenshot({ path: '/tmp/gaas-auth-test-error.png', fullPage: false });
    console.log('  Error screenshot: /tmp/gaas-auth-test-error.png');
  }

  await browser.close();
  
  console.log('\n' + '='.repeat(70));
  console.log('END OF AUTH DIAGNOSTIC');
  console.log('='.repeat(70));
}

runAuthTest().catch(console.error);
