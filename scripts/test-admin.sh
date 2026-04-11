#!/bin/bash
# GAAS Platform Admin Backstage Testing Script

set -e

echo "=========================================="
echo "GAAS Platform Admin Backstage Testing"
echo "=========================================="
echo ""

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
export GAAS_BASE_URL="https://www.aizcspace.com"
export ADMIN_EMAIL="${ADMIN_EMAIL:-admin@aizcspace.com}"
export ADMIN_PASSWORD="${ADMIN_PASSWORD:?ADMIN_PASSWORD environment variable is required}"
export HEADLESS="false"
export DEVTOOLS="true"

# Admin pages to test
declare -a ADMIN_PAGES=(
    "/admin:管理后台首页"
    "/admin/dashboard:管理仪表盘"
    "/admin/users:用户管理"
    "/admin/users/list:用户列表"
    "/admin/users/roles:角色权限"
    "/admin/organizations:组织管理"
    "/admin/billing:计费管理"
    "/admin/billing/transactions:交易记录"
    "/admin/billing/plans:套餐管理"
    "/admin/marketplace:市场管理"
    "/admin/marketplace/models:AI模型管理"
    "/admin/marketplace/skills:技能管理"
    "/admin/marketplace/apis:API管理"
    "/admin/miner:矿工管理"
    "/admin/miner/nodes:节点管理"
    "/admin/miner/rewards:收益管理"
    "/admin/system:系统设置"
    "/admin/system/config:系统配置"
    "/admin/system/logs:系统日志"
    "/admin/monitoring:监控告警"
    "/admin/security:安全审计"
    "/admin/content:内容管理"
    "/admin/audit:操作审计"
)

# Create test script
cat > /tmp/admin-test.js << 'EOF'
const puppeteer = require('puppeteer');

const CONFIG = {
    baseUrl: process.env.GAAS_BASE_URL || 'https://www.aizcspace.com',
    credentials: {
        email: process.env.ADMIN_EMAIL || 'admin@aizcspace.com',
        password: process.env.ADMIN_PASSWORD || ''
    },
    headless: process.env.HEADLESS === 'true',
    devtools: process.env.DEVTOOLS === 'true'
};

const ADMIN_PAGES = [
    { path: '/admin', name: '管理后台首页', required: true },
    { path: '/admin/dashboard', name: '管理仪表盘', required: true },
    { path: '/admin/users', name: '用户管理', required: true },
    { path: '/admin/users/list', name: '用户列表', required: true },
    { path: '/admin/users/roles', name: '角色权限', required: true },
    { path: '/admin/organizations', name: '组织管理', required: true },
    { path: '/admin/billing', name: '计费管理', required: true },
    { path: '/admin/billing/transactions', name: '交易记录', required: true },
    { path: '/admin/billing/plans', name: '套餐管理', required: true },
    { path: '/admin/marketplace', name: '市场管理', required: true },
    { path: '/admin/marketplace/models', name: 'AI模型管理', required: true },
    { path: '/admin/marketplace/skills', name: '技能管理', required: true },
    { path: '/admin/marketplace/apis', name: 'API管理', required: true },
    { path: '/admin/miner', name: '矿工管理', required: true },
    { path: '/admin/miner/nodes', name: '节点管理', required: true },
    { path: '/admin/miner/rewards', name: '收益管理', required: true },
    { path: '/admin/system', name: '系统设置', required: true },
    { path: '/admin/system/config', name: '系统配置', required: true },
    { path: '/admin/system/logs', name: '系统日志', required: true },
    { path: '/admin/monitoring', name: '监控告警', required: true },
    { path: '/admin/security', name: '安全审计', required: true },
    { path: '/admin/content', name: '内容管理', required: false },
    { path: '/admin/audit', name: '操作审计', required: true }
];

class AdminTester {
    constructor() {
        this.browser = null;
        this.page = null;
        this.consoleErrors = [];
        this.networkErrors = [];
        this.results = [];
    }

    async init() {
        console.log('Initializing browser...');
        this.browser = await puppeteer.launch({
            headless: CONFIG.headless,
            devtools: CONFIG.devtools,
            args: ['--window-size=1920,1080', '--disable-web-security', '--no-sandbox']
        });
        this.page = await this.browser.newPage();
        await this.page.setViewport({ width: 1920, height: 1080 });

        // Listen to console errors
        this.page.on('console', msg => {
            if (msg.type() === 'error') {
                const errorText = msg.text();
                this.consoleErrors.push({
                    type: 'console',
                    message: errorText,
                    timestamp: new Date().toISOString()
                });
            }
        });

        // Listen to page errors
        this.page.on('pageerror', error => {
            this.consoleErrors.push({
                type: 'page',
                message: error.message,
                stack: error.stack,
                timestamp: new Date().toISOString()
            });
        });

        // Listen to network errors
        this.page.on('response', response => {
            if (response.status() >= 400) {
                this.networkErrors.push({
                    url: response.url(),
                    status: response.status(),
                    statusText: response.statusText(),
                    timestamp: new Date().toISOString()
                });
            }
        });

        console.log('Browser initialized');
    }

    async login() {
        console.log('\n=== Testing Admin Login ===');
        console.log('Navigating to admin page...');
        
        try {
            await this.page.goto(`${CONFIG.baseUrl}/admin`, { 
                waitUntil: 'networkidle0',
                timeout: 30000 
            });

            // Check if already logged in
            const url = this.page.url();
            if (url.includes('/admin') && !url.includes('/login')) {
                console.log('Already logged in');
                return true;
            }

            // Wait for login form
            await this.page.waitForSelector('input[type="email"], input[name="email"], #email', { 
                timeout: 10000 
            });

            // Fill in credentials
            await this.page.type('input[type="email"], input[name="email"], #email', CONFIG.credentials.email);
            await this.page.type('input[type="password"], input[name="password"], #password', CONFIG.credentials.password);

            // Click login button
            await Promise.all([
                this.page.waitForNavigation({ waitUntil: 'networkidle0', timeout: 30000 }),
                this.page.click('button[type="submit"]')
            ]);

            const finalUrl = this.page.url();
            const success = finalUrl.includes('/admin') && !finalUrl.includes('/login');
            
            if (success) {
                console.log('Login successful');
            } else {
                console.log('Login failed - redirected to:', finalUrl);
            }
            
            return success;
        } catch (error) {
            console.error('Login error:', error.message);
            // Take screenshot of error
            await this.page.screenshot({ path: `/tmp/admin-login-error-${Date.now()}.png`, fullPage: true });
            return false;
        }
    }

    async testPage(pageInfo) {
        const startTime = Date.now();
        const result = {
            name: pageInfo.name,
            path: pageInfo.path,
            status: 'pending',
            loadTime: 0,
            errors: [],
            warnings: [],
            pageInfo: {}
        };

        try {
            console.log(`Testing: ${pageInfo.name} (${pageInfo.path})`);
            
            await this.page.goto(`${CONFIG.baseUrl}${pageInfo.path}`, {
                waitUntil: 'networkidle0',
                timeout: 30000
            });

            // Wait a bit for any dynamic content
            await this.page.waitForTimeout(2000);

            // Get page information
            result.pageInfo = await this.page.evaluate(() => {
                return {
                    title: document.title,
                    url: window.location.href,
                    bodyLength: document.body.innerText.length,
                    elementCounts: {
                        buttons: document.querySelectorAll('button').length,
                        links: document.querySelectorAll('a').length,
                        inputs: document.querySelectorAll('input').length,
                        tables: document.querySelectorAll('table').length,
                        divs: document.querySelectorAll('div').length,
                        scripts: document.querySelectorAll('script').length
                    },
                    hasError: document.body.innerText.includes('404') || 
                             document.body.innerText.includes('无权访问') || 
                             document.body.innerText.includes('Error') ||
                             document.body.innerText.includes('错误') ||
                             document.querySelector('.error') !== null ||
                             document.querySelector('[data-error]') !== null
                };
            });

            // Check for errors
            if (result.pageInfo.hasError) {
                result.status = 'failed';
                result.errors.push('Page contains error indicators');
            } else {
                result.status = 'passed';
            }

            // Check for console errors during page load
            const recentErrors = this.consoleErrors.filter(e => {
                const errorTime = new Date(e.timestamp);
                const now = new Date();
                return (now - errorTime) < 5000; // Errors in last 5 seconds
            });

            if (recentErrors.length > 0) {
                result.warnings.push(`${recentErrors.length} console errors`);
                result.errors.push(...recentErrors.map(e => e.message).slice(0, 3));
            }

            // Check for network errors
            const recentNetworkErrors = this.networkErrors.filter(e => {
                const errorTime = new Date(e.timestamp);
                const now = new Date();
                return (now - errorTime) < 5000;
            });

            if (recentNetworkErrors.length > 0) {
                result.warnings.push(`${recentNetworkErrors.length} network errors`);
                recentNetworkErrors.slice(0, 3).forEach(e => {
                    result.errors.push(`Network ${e.status}: ${e.url.split('/').pop()}`);
                });
            }

            result.loadTime = Date.now() - startTime;
            
        } catch (error) {
            result.status = 'error';
            result.errors.push(error.message);
            result.loadTime = Date.now() - startTime;
        }

        this.results.push(result);
        return result;
    }

    async runAllTests() {
        console.log('\n=== Starting Admin Page Tests ===\n');
        
        for (const page of ADMIN_PAGES) {
            await this.testPage(page);
            // Small delay between tests
            await this.page.waitForTimeout(1000);
        }

        console.log('\n=== All Tests Completed ===\n');
    }

    generateReport() {
        const passed = this.results.filter(r => r.status === 'passed').length;
        const failed = this.results.filter(r => r.status === 'failed').length;
        const errors = this.results.filter(r => r.status === 'error').length;
        const total = this.results.length;

        let report = '\n' + '='.repeat(80) + '\n';
        report += 'GAAS ADMIN BACKSTAGE TEST REPORT\n';
        report += '='.repeat(80) + '\n\n';
        
        report += `Total Pages: ${total}\n`;
        report += `Passed: ${passed} ✅\n`;
        report += `Failed: ${failed} ❌\n`;
        report += `Errors: ${errors} ⚠️\n`;
        report += `Success Rate: ${((passed / total) * 100).toFixed(1)}%\n\n`;

        report += '-'.repeat(80) + '\n';
        report += 'DETAILED RESULTS\n';
        report += '-'.repeat(80) + '\n\n';

        this.results.forEach((result, index) => {
            const icon = result.status === 'passed' ? '✅' : 
                        result.status === 'failed' ? '❌' : '⚠️';
            report += `${index + 1}. ${icon} ${result.name}\n`;
            report += `   Path: ${result.path}\n`;
            report += `   Status: ${result.status}\n`;
            report += `   Load Time: ${result.loadTime}ms\n`;
            
            if (result.pageInfo.elementCounts) {
                report += `   Elements: ${result.pageInfo.elementCounts.buttons} buttons, `;
                report += `${result.pageInfo.elementCounts.links} links, `;
                report += `${result.pageInfo.elementCounts.inputs} inputs, `;
                report += `${result.pageInfo.elementCounts.tables} tables\n`;
            }
            
            if (result.errors.length > 0) {
                report += `   Errors:\n`;
                result.errors.forEach(err => {
                    report += `     - ${err}\n`;
                });
            }
            
            if (result.warnings.length > 0) {
                report += `   Warnings: ${result.warnings.join(', ')}\n`;
            }
            
            report += '\n';
        });

        // Console errors summary
        if (this.consoleErrors.length > 0) {
            report += '-'.repeat(80) + '\n';
            report += 'CONSOLE ERRORS\n';
            report += '-'.repeat(80) + '\n\n';
            
            const uniqueErrors = [...new Set(this.consoleErrors.map(e => e.message))];
            uniqueErrors.slice(0, 10).forEach((err, index) => {
                report += `${index + 1}. ${err}\n`;
            });
            
            if (uniqueErrors.length > 10) {
                report += `... and ${uniqueErrors.length - 10} more errors\n`;
            }
            report += '\n';
        }

        // Network errors summary
        if (this.networkErrors.length > 0) {
            report += '-'.repeat(80) + '\n';
            report += 'NETWORK ERRORS\n';
            report += '-'.repeat(80) + '\n\n';
            
            const uniqueNetworkErrors = [...new Map(this.networkErrors.map(e => [e.url, e])).values()];
            uniqueNetworkErrors.slice(0, 10).forEach((err, index) => {
                report += `${index + 1}. ${err.status} ${err.statusText}: ${err.url}\n`;
            });
            
            if (uniqueNetworkErrors.length > 10) {
                report += `... and ${uniqueNetworkErrors.length - 10} more errors\n`;
            }
            report += '\n';
        }

        report += '='.repeat(80) + '\n';
        report += 'END OF REPORT\n';
        report += '='.repeat(80) + '\n';

        return report;
    }

    async cleanup() {
        if (this.browser) {
            await this.browser.close();
        }
    }
}

async function main() {
    const tester = new AdminTester();
    
    try {
        await tester.init();
        const loginSuccess = await tester.login();
        
        if (!loginSuccess) {
            console.error('Login failed, aborting tests');
            process.exit(1);
        }

        await tester.runAllTests();
        const report = tester.generateReport();
        console.log(report);

        // Save report to file
        const fs = require('fs');
        const reportPath = `/tmp/admin-test-report-${Date.now()}.txt`;
        fs.writeFileSync(reportPath, report);
        console.log(`\nReport saved to: ${reportPath}`);

        // Exit with error code if there are failures
        const failed = tester.results.filter(r => r.status !== 'passed').length;
        process.exit(failed > 0 ? 1 : 0);

    } catch (error) {
        console.error('Test error:', error);
        process.exit(1);
    } finally {
        await tester.cleanup();
    }
}

main();
EOF

echo "Test script created. Running tests..."
echo ""

# Run the test
node /tmp/admin-test.js 2>&1

