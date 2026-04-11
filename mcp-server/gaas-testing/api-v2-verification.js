#!/usr/bin/env node
/**
 * GAAS Platform v1.2.2 API Verification Test
 * Verifies specific v2 API endpoints return 200 OK
 */

const puppeteer = require('puppeteer');

const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
  credentials: {
    email: 'huhuimike1985@gmail.com',
    password: process.env.TEST_USER_PASSWORD || 'your-test-password'
  },
  headless: true
};

// API endpoints to verify (from 1.2.2 deployment requirements)
const API_ENDPOINTS = [
  { path: '/v2/user/header', name: 'User Header', method: 'GET' },
  { path: '/v2/workflows', name: 'Workflows List', method: 'GET' },
  { path: '/v2/projects', name: 'Projects List', method: 'GET' },
  { path: '/v2/knowledge/documents', name: 'Knowledge Documents', method: 'GET' },
  { path: '/api/v2/user/billing', name: 'User Billing', method: 'GET' },
  { path: '/api/v2/user/wallets', name: 'User Wallets', method: 'GET' },
  { path: '/v2/user/profile', name: 'User Profile', method: 'GET' }
];

async function verifyAPIs() {
  console.log('╔══════════════════════════════════════════════════════════════════════════════╗');
  console.log('║     GAAS PLATFORM v1.2.2 API VERIFICATION TEST                               ║');
  console.log('╚══════════════════════════════════════════════════════════════════════════════╝\n');

  const browser = await puppeteer.launch({
    headless: CONFIG.headless,
    args: ['--no-sandbox', '--disable-setuid-sandbox']
  });

  const page = await browser.newPage();
  await page.setViewport({ width: 1920, height: 1080 });

  // Store API responses
  const apiResponses = [];

  // Capture all API responses
  page.on('response', async response => {
    const url = response.url();
    const status = response.status();
    
    // Check if this is one of our target APIs
    const matchedEndpoint = API_ENDPOINTS.find(endpoint => 
      url.includes(endpoint.path) || url.endsWith(endpoint.path)
    );
    
    if (matchedEndpoint) {
      let responseBody = null;
      try {
        responseBody = await response.text();
        // Try to parse as JSON
        if (responseBody) {
          try {
            responseBody = JSON.parse(responseBody);
          } catch (e) {
            // Keep as string if not JSON
          }
        }
      } catch (e) {
        responseBody = 'Unable to read response body';
      }

      apiResponses.push({
        endpoint: matchedEndpoint,
        url: url,
        status: status,
        statusText: response.statusText(),
        timestamp: new Date().toISOString(),
        body: responseBody
      });
    }
  });

  try {
    // Step 1: Login
    console.log('🔐 Step 1: Authenticating...');
    await page.goto(`${CONFIG.baseUrl}/auth/login`, { 
      waitUntil: 'networkidle0',
      timeout: 30000 
    });

    // Fill credentials
    await page.waitForSelector('input[type="email"]', { timeout: 10000 });
    await page.type('input[type="email"]', CONFIG.credentials.email);
    await page.type('input[type="password"]', CONFIG.credentials.password);

    // Submit login
    await Promise.all([
      page.waitForNavigation({ waitUntil: 'networkidle0', timeout: 30000 }),
      page.click('button[type="submit"]')
    ]);

    const currentUrl = page.url();
    if (!currentUrl.includes('/console')) {
      console.log('❌ Login failed - could not reach console');
      await browser.close();
      process.exit(1);
    }
    console.log('✅ Login successful\n');

    // Step 2: Navigate to pages that trigger API calls
    console.log('📡 Step 2: Testing API endpoints...\n');
    
    const pagesToVisit = [
      '/console/dashboard',
      '/console/workflows',
      '/console/knowledge',
      '/console/projects',
      '/console/billing',
      '/console/wallet',
      '/console/personal-settings'
    ];

    for (const path of pagesToVisit) {
      console.log(`  Navigating to ${path}...`);
      await page.goto(`${CONFIG.baseUrl}${path}`, { 
        waitUntil: 'networkidle0',
        timeout: 30000 
      });
      await page.waitForTimeout(2000); // Wait for API calls to complete
    }

    // Step 3: Generate Report
    console.log('\n📊 Step 3: Generating API Verification Report\n');
    console.log('━'.repeat(80));
    
    // Group responses by endpoint
    const endpointStatus = {};
    
    API_ENDPOINTS.forEach(endpoint => {
      const responses = apiResponses.filter(r => 
        r.url.includes(endpoint.path) || r.endpoint.name === endpoint.name
      );
      
      endpointStatus[endpoint.name] = {
        endpoint: endpoint,
        responses: responses,
        has200: responses.some(r => r.status === 200),
        has401: responses.some(r => r.status === 401),
        has404: responses.some(r => r.status === 404),
        has500: responses.some(r => r.status >= 500),
        statuses: responses.map(r => r.status)
      };
    });

    // Display results
    let passCount = 0;
    let failCount = 0;
    let warnCount = 0;

    for (const [name, status] of Object.entries(endpointStatus)) {
      const icon = status.has200 ? '✅' : status.has401 ? '⚠️' : '❌';
      const result = status.has200 ? 'PASS' : status.has401 ? 'AUTH_REQUIRED' : 'FAIL';
      
      if (status.has200) passCount++;
      else if (status.has401) warnCount++;
      else failCount++;

      console.log(`${icon} ${name}`);
      console.log(`   Path: ${status.endpoint.path}`);
      console.log(`   Status: ${result}`);
      
      if (status.responses.length > 0) {
        console.log(`   HTTP Status Codes: ${[...new Set(status.statuses)].join(', ')}`);
        status.responses.forEach(r => {
          const bodyPreview = typeof r.body === 'object' 
            ? JSON.stringify(r.body).substring(0, 100) + '...'
            : String(r.body).substring(0, 100);
          console.log(`   Response Preview: ${bodyPreview}`);
        });
      } else {
        console.log(`   ⚠️  No API calls captured for this endpoint`);
      }
      console.log('');
    }

    // Summary
    console.log('━'.repeat(80));
    console.log('\n📈 VERIFICATION SUMMARY');
    console.log(`   Total Endpoints: ${API_ENDPOINTS.length}`);
    console.log(`   ✅ PASS (200 OK): ${passCount}`);
    console.log(`   ⚠️  AUTH REQUIRED (401): ${warnCount}`);
    console.log(`   ❌ FAIL (Other): ${failCount}`);
    console.log('');

    // v1.2.2 Specific Checks
    console.log('🔍 v1.2.2 Deployment Fix Verification:');
    console.log('   Checking if /v2/user/header returns 200 with user data...');
    const userHeaderStatus = endpointStatus['User Header'];
    if (userHeaderStatus && userHeaderStatus.has200) {
      console.log('   ✅ /v2/user/header - WORKING (Fix verified)');
    } else if (userHeaderStatus && userHeaderStatus.has401) {
      console.log('   ⚠️  /v2/user/header - Returns 401 (Authentication issue)');
    } else {
      console.log('   ❌ /v2/user/header - Not responding correctly');
    }

    console.log('\n   Checking if /v2/workflows returns 200...');
    const workflowsStatus = endpointStatus['Workflows List'];
    if (workflowsStatus && workflowsStatus.has200) {
      console.log('   ✅ /v2/workflows - WORKING');
    } else if (workflowsStatus && workflowsStatus.has401) {
      console.log('   ⚠️  /v2/workflows - Returns 401 (Authentication issue)');
    } else {
      console.log('   ❌ /v2/workflows - Not responding correctly');
    }

    console.log('\n   Checking if /v2/projects returns 200...');
    const projectsStatus = endpointStatus['Projects List'];
    if (projectsStatus && projectsStatus.has200) {
      console.log('   ✅ /v2/projects - WORKING');
    } else if (projectsStatus && projectsStatus.has401) {
      console.log('   ⚠️  /v2/projects - Returns 401 (Authentication issue)');
    } else {
      console.log('   ❌ /v2/projects - Not responding correctly');
    }

    // Save detailed report
    const reportPath = '/tmp/gaas-api-v2-verification-report.json';
    fs = require('fs');
    fs.writeFileSync(reportPath, JSON.stringify({
      timestamp: new Date().toISOString(),
      baseUrl: CONFIG.baseUrl,
      summary: { pass: passCount, warn: warnCount, fail: failCount },
      endpoints: endpointStatus,
      rawResponses: apiResponses
    }, null, 2));
    console.log(`\n📄 Detailed report saved to: ${reportPath}`);

    await browser.close();
    
    console.log('\n═══════════════════════════════════════════════════════════════════════════════');
    console.log('                    END OF API VERIFICATION TEST');
    console.log('═══════════════════════════════════════════════════════════════════════════════\n');

  } catch (error) {
    console.error('\n❌ Test execution failed:', error.message);
    await browser.close();
    process.exit(1);
  }
}

verifyAPIs().catch(console.error);
