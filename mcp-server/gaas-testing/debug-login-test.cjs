#!/usr/bin/env node
/**
 * Debug Login Test - Check page structure and attempt login
 */

const puppeteer = require('puppeteer');

const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
  credentials: {
    email: 'huhuimike1985@gmail.com',
    password: process.env.TEST_USER_PASSWORD || 'your-test-password'
  }
};

async function debugLogin() {
  console.log('🔍 Debugging Login Page Structure\n');

  const browser = await puppeteer.launch({
    headless: true,
    args: ['--no-sandbox', '--disable-setuid-sandbox']
  });

  const page = await browser.newPage();
  await page.setViewport({ width: 1920, height: 1080 });

  // Navigate to login
  console.log('1. Navigating to login page...');
  await page.goto(`${CONFIG.baseUrl}/login`, { waitUntil: 'networkidle2', timeout: 30000 });
  
  // Wait for React to render
  console.log('2. Waiting for React to render (5s)...');
  await page.waitForTimeout(5000);

  // Get page structure
  console.log('\n3. Analyzing page structure...');
  const pageInfo = await page.evaluate(() => {
    const inputs = Array.from(document.querySelectorAll('input')).map(input => ({
      type: input.type,
      name: input.name,
      id: input.id,
      placeholder: input.placeholder,
      className: input.className
    }));
    
    const buttons = Array.from(document.querySelectorAll('button')).map(btn => ({
      type: btn.type,
      text: btn.innerText,
      className: btn.className
    }));

    const forms = Array.from(document.querySelectorAll('form')).map(form => ({
      action: form.action,
      method: form.method,
      childCount: form.children.length
    }));

    return {
      title: document.title,
      url: window.location.href,
      bodyContent: document.body.innerText.substring(0, 500),
      inputs,
      buttons: buttons.slice(0, 10),
      forms,
      hasReactRoot: !!document.getElementById('root'),
      reactRootContent: document.getElementById('root')?.innerText?.substring(0, 200) || 'No root'
    };
  });

  console.log(`   Title: ${pageInfo.title}`);
  console.log(`   URL: ${pageInfo.url}`);
  console.log(`   Has React Root: ${pageInfo.hasReactRoot}`);
  console.log(`\n   Body Content (first 500 chars):`);
  console.log(`   ${pageInfo.bodyContent}`);
  
  console.log(`\n   Inputs found: ${pageInfo.inputs.length}`);
  pageInfo.inputs.forEach((input, i) => {
    console.log(`   [${i}] type=${input.type}, name=${input.name}, id=${input.id}, placeholder=${input.placeholder}`);
  });

  console.log(`\n   Buttons found (first 10):`);
  pageInfo.buttons.forEach((btn, i) => {
    console.log(`   [${i}] type=${btn.type}, text="${btn.text?.substring(0, 50)}"`);
  });

  console.log(`\n   Forms found: ${pageInfo.forms.length}`);
  pageInfo.forms.forEach((form, i) => {
    console.log(`   [${i}] action=${form.action}, method=${form.method}, children=${form.childCount}`);
  });

  // Try to find and fill login form
  console.log('\n4. Attempting to find login form...');
  
  // Try different selectors
  const emailSelectors = [
    'input[type="email"]',
    'input[name="email"]',
    'input[id="email"]',
    'input[placeholder*="email" i]',
    'input[placeholder*="邮箱" i]',
    'input[placeholder*="mail" i]'
  ];
  
  const passwordSelectors = [
    'input[type="password"]',
    'input[name="password"]',
    'input[id="password"]'
  ];

  let emailInput = null;
  let passwordInput = null;

  for (const selector of emailSelectors) {
    emailInput = await page.$(selector);
    if (emailInput) {
      console.log(`   Found email input with selector: ${selector}`);
      break;
    }
  }

  for (const selector of passwordSelectors) {
    passwordInput = await page.$(selector);
    if (passwordInput) {
      console.log(`   Found password input with selector: ${selector}`);
      break;
    }
  }

  if (emailInput && passwordInput) {
    console.log('\n5. Attempting login...');
    
    // Fill email
    await emailInput.click();
    await emailInput.type(CONFIG.credentials.email, { delay: 50 });
    console.log('   ✓ Email filled');
    
    // Fill password
    await passwordInput.click();
    await passwordInput.type(CONFIG.credentials.password, { delay: 50 });
    console.log('   ✓ Password filled');
    
    // Find submit button
    const submitButton = await page.$('button[type="submit"]');
    if (submitButton) {
      console.log('   Found submit button, clicking...');
      await submitButton.click();
      
      // Wait for navigation
      await page.waitForTimeout(5000);
      
      const finalUrl = page.url();
      console.log(`\n   Final URL: ${finalUrl}`);
      
      if (finalUrl.includes('/console') || finalUrl.includes('/dashboard')) {
        console.log('   ✅ Login successful!');
      } else {
        console.log('   ❌ Login failed - still on login page');
        
        // Check for error messages
        const errorMsg = await page.evaluate(() => {
          const errorElements = document.querySelectorAll('.error, .alert, [role="alert"], .text-red-500, .text-red-600');
          return Array.from(errorElements).map(el => el.innerText).join('; ');
        });
        
        if (errorMsg) {
          console.log(`   Error message: ${errorMsg}`);
        }
      }
    } else {
      console.log('   ❌ Submit button not found');
    }
  } else {
    console.log('   ❌ Could not find email or password input');
  }

  // Take screenshot
  await page.screenshot({ path: '/tmp/debug-login.png', fullPage: true });
  console.log('\n6. Screenshot saved: /tmp/debug-login.png');

  await browser.close();
  console.log('\n✅ Debug test complete');
}

debugLogin().catch(console.error);
