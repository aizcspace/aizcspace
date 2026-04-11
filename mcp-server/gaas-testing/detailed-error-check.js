#!/usr/bin/env node
/**
 * Detailed Error Check - Examine page source for error messages
 */

const puppeteer = require('puppeteer');

const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
  headless: true
};

async function checkDetailedErrors() {
  console.log('='.repeat(70));
  console.log('GAAS PLATFORM DETAILED ERROR ANALYSIS');
  console.log('='.repeat(70));

  const browser = await puppeteer.launch({
    headless: CONFIG.headless,
    args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage']
  });

  const page = await browser.newPage();
  await page.setViewport({ width: 1920, height: 1080 });

  const pages = [
    { path: '/auth/login', name: 'Login' },
    { path: '/console/dashboard', name: 'Dashboard' },
    { path: '/console/billing', name: 'Billing' }
  ];

  for (const p of pages) {
    console.log(`\n📍 ${p.name} (${p.path})`);
    console.log('-'.repeat(70));

    const response = await page.goto(`${CONFIG.baseUrl}${p.path}`, { 
      waitUntil: 'networkidle0', 
      timeout: 30000 
    });

    // Get page content
    const content = await page.evaluate(() => {
      const html = document.documentElement.innerHTML;
      const text = document.body ? document.body.innerText : '';
      
      // Look for specific error patterns
      const errorPatterns = {
        error502: html.includes('502') || text.includes('502') || text.includes('Bad Gateway'),
        error503: html.includes('503') || text.includes('503') || text.includes('Service Unavailable'),
        error500: html.includes('500') || text.includes('500') || text.includes('Internal Server Error'),
        error404: html.includes('404') || text.includes('Not Found'),
        nginxError: html.includes('nginx') || html.includes('Nginx'),
        cloudflareError: html.includes('cloudflare') || html.includes('Cloudflare'),
        maintenance: html.includes('maintenance') || html.includes('维护'),
        timeout: html.includes('timeout') || text.includes('timeout') || text.includes('time out'),
        connectionRefused: html.includes('Connection refused') || text.includes('Connection refused'),
        gaasUserSvc: html.includes('gaas-user-svc') || text.includes('gaas-user-svc'),
        keycloakError: html.includes('keycloak') || html.includes('Keycloak') || html.includes('KEYCLOAK')
      };

      // Extract error messages
      const errorMessages = [];
      if (errorPatterns.error502) errorMessages.push('502 Bad Gateway');
      if (errorPatterns.error503) errorMessages.push('503 Service Unavailable');
      if (errorPatterns.error500) errorMessages.push('500 Internal Server Error');
      if (errorPatterns.error404) errorMessages.push('404 Not Found');
      if (errorPatterns.nginxError) errorMessages.push('Nginx Error Page');
      if (errorPatterns.cloudflareError) errorMessages.push('Cloudflare Error');
      if (errorPatterns.maintenance) errorMessages.push('Maintenance Mode');
      if (errorPatterns.timeout) errorMessages.push('Connection Timeout');
      if (errorPatterns.connectionRefused) errorMessages.push('Connection Refused');
      if (errorPatterns.gaasUserSvc) errorMessages.push('gaas-user-svc mentioned');
      if (errorPatterns.keycloakError) errorMessages.push('Keycloak Error');

      return {
        url: window.location.href,
        title: document.title,
        textLength: text.length,
        htmlLength: html.length,
        errorPatterns,
        errorMessages,
        first500Chars: text.substring(0, 500),
        htmlSnippet: html.substring(0, 1000)
      };
    });

    console.log(`  HTTP Status: ${response.status()}`);
    console.log(`  Final URL: ${content.url}`);
    console.log(`  Title: ${content.title}`);
    console.log(`  Content Length: ${content.textLength} chars`);
    
    if (content.errorMessages.length > 0) {
      console.log(`  Detected Errors:`);
      content.errorMessages.forEach(e => console.log(`    - ${e}`));
    }

    // Check for actual error page vs login page
    if (content.first500Chars.includes('欢迎回来') || content.first500Chars.includes('登录')) {
      console.log(`  Page Type: Login Page (no error)`);
    } else if (content.errorMessages.length > 0) {
      console.log(`  Page Type: ERROR PAGE`);
      console.log(`  Content Preview: ${content.first500Chars.substring(0, 200)}...`);
    } else {
      console.log(`  Page Type: Normal Content`);
    }
  }

  await browser.close();
  
  console.log('\n' + '='.repeat(70));
  console.log('END OF ANALYSIS');
  console.log('='.repeat(70));
}

checkDetailedErrors().catch(console.error);
