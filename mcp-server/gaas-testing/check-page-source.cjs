#!/usr/bin/env node
const puppeteer = require('puppeteer');

async function checkPage() {
  const browser = await puppeteer.launch({
    headless: true,
    args: ['--no-sandbox', '--disable-setuid-sandbox']
  });

  const page = await browser.newPage();
  
  // Capture console logs
  page.on('console', msg => console.log('CONSOLE:', msg.type(), msg.text()));
  page.on('pageerror', err => console.log('PAGE ERROR:', err.message));
  
  console.log('Loading page...');
  await page.goto('https://www.aizcspace.com/login', { 
    waitUntil: 'networkidle2', 
    timeout: 30000 
  });
  
  // Wait for a bit
  await page.waitForTimeout(10000);
  
  // Get HTML
  const html = await page.content();
  console.log('\n=== HTML (first 3000 chars) ===');
  console.log(html.substring(0, 3000));
  
  // Check for root element
  const rootContent = await page.evaluate(() => {
    const root = document.getElementById('root');
    return root ? root.innerHTML.substring(0, 1000) : 'No root element';
  });
  
  console.log('\n=== Root Element Content ===');
  console.log(rootContent);
  
  await browser.close();
}

checkPage().catch(console.error);
