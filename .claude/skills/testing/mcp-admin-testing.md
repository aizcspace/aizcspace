---
name: mcp-admin-testing
name_zh: MCP管理员后台测试
description: 使用MCP浏览器访问https://www.aizcspace.com/admin，使用admin@aizcspace.com账号登录，在开发模式下查看前端代码，辅助修复和设计管理员后台界面。
trigger:
  - "测试管理员后台"
  - "admin后台"
  - "管理后台测试"
  - "修复后台界面"
  - "设计管理后台"
  - "admin页面检查"
  - "后台开发模式"
type: workflow
category: testing
tools:
  - puppeteer
  - playwright
  - mcp-browser
credentials:
  admin_email: "admin@aizcspace.com"
  admin_password: "49483041aA!a"
  base_url: "https://www.aizcspace.com"
  admin_path: "/admin"
---

# MCP 管理员后台测试工作流

## 概述

本工作流专门用于管理员后台的开发和测试：
1. **自动登录** - 使用管理员账号登录后台
2. **开发模式** - 打开浏览器开发者工具
3. **前端检查** - 检查DOM结构、样式、控制台错误
4. **截图分析** - 截取页面用于设计和修复参考
5. **性能监控** - 分析页面加载性能

## 前置要求

- MCP 浏览器工具已配置
- 管理员账号有效 (admin@aizcspace.com)
- 网络可访问 `https://www.aizcspace.com/admin`

## MCP 服务器配置

### 1. 在 Claude Desktop 配置 MCP

```json
{
  "mcpServers": {
    "gaas-admin-testing": {
      "command": "node",
      "args": ["mcp-server/gaas-testing/admin-index.js"],
      "env": {
        "GAAS_BASE_URL": "https://www.aizcspace.com",
        "ADMIN_EMAIL": "admin@aizcspace.com",
        "ADMIN_PASSWORD": "49483041aA!a",
        "HEADLESS": "false",
        "DEVTOOLS": "true"
      }
    }
  }
}
```

## 测试工作流

### 完整测试脚本

```javascript
// scripts/mcp-admin-test.js
// 管理员后台 MCP 浏览器测试脚本

const { chromium } = require('playwright');

const CONFIG = {
  baseUrl: 'https://www.aizcspace.com',
  adminPath: '/admin',
  credentials: {
    email: 'admin@aizcspace.com',
    password: '49483041aA!a'
  },
  screenshotDir: './admin-test-screenshots',
  reportFile: './admin-test-report.json'
};

// 管理员后台页面列表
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
  { path: '/admin/audit', name: '操作审计', required: true },
];

class AdminBackstageTester {
  constructor() {
    this.browser = null;
    this.page = null;
    this.results = [];
    this.consoleErrors = [];
    this.networkErrors = [];
  }

  async init() {
    console.log('🚀 启动浏览器（开发模式）...');
    this.browser = await chromium.launch({
      headless: false,
      devtools: true,  // 自动打开开发者工具
      args: [
        '--window-size=1920,1080',
        '--disable-web-security',
        '--disable-features=IsolateOrigins,site-per-process'
      ]
    });
    
    this.page = await this.browser.newPage();
    
    // 设置视口
    await this.page.setViewportSize({ width: 1920, height: 1080 });
    
    // 监听控制台错误
    this.page.on('console', msg => {
      if (msg.type() === 'error') {
        this.consoleErrors.push(msg.text());
        console.error(`❌ 控制台错误: ${msg.text()}`);
      }
    });
    
    // 监听网络错误
    this.page.on('response', response => {
      if (response.status() >= 400) {
        const error = {
          url: response.url(),
          status: response.status(),
          statusText: response.statusText()
        };
        this.networkErrors.push(error);
        console.error(`❌ 网络错误: ${response.status()} ${response.url()}`);
      }
    });
    
    // 监听页面错误
    this.page.on('pageerror', error => {
      console.error(`❌ 页面错误: ${error.message}`);
    });
  }

  async login() {
    console.log('🔐 管理员登录...');
    
    try {
      await this.page.goto(`${CONFIG.baseUrl}${CONFIG.adminPath}`, { 
        waitUntil: 'networkidle',
        timeout: 30000 
      });
      
      // 等待登录表单
      await this.page.waitForSelector('input[type="email"], input[name="email"]', { timeout: 10000 });
      
      // 填写邮箱
      await this.page.fill('input[type="email"], input[name="email"]', CONFIG.credentials.email);
      
      // 填写密码
      await this.page.fill('input[type="password"], input[name="password"]', CONFIG.credentials.password);
      
      // 点击登录
      await Promise.all([
        this.page.waitForNavigation({ waitUntil: 'networkidle', timeout: 30000 }),
        this.page.click('button[type="submit"], button:has-text("登录"), button:has-text("Sign in")')
      ]);
      
      // 验证登录成功
      const currentUrl = this.page.url();
      if (currentUrl.includes('/admin') && !currentUrl.includes('/login')) {
        console.log('✅ 管理员登录成功');
        
        // 等待页面完全加载
        await this.page.waitForTimeout(2000);
        
        return true;
      } else {
        throw new Error(`登录后未跳转到管理后台: ${currentUrl}`);
      }
    } catch (error) {
      console.error('❌ 登录失败:', error.message);
      await this.takeScreenshot('admin-login-failed');
      throw error;
    }
  }

  async analyzePage() {
    console.log('🔍 分析页面结构...');
    
    const analysis = await this.page.evaluate(() => {
      // 获取页面基本信息
      const title = document.title;
      const bodyText = document.body.innerText;
      const html = document.documentElement.innerHTML;
      
      // 分析关键元素
      const sidebar = document.querySelector('[class*="sidebar"], [class*="sider"], nav');
      const header = document.querySelector('header, [class*="header"]');
      const main = document.querySelector('main, [class*="main"], [class*="content"]');
      
      // 统计元素
      const buttons = document.querySelectorAll('button').length;
      const links = document.querySelectorAll('a').length;
      const inputs = document.querySelectorAll('input').length;
      const tables = document.querySelectorAll('table').length;
      
      // 获取样式信息
      const styles = Array.from(document.querySelectorAll('style, link[rel="stylesheet"]'))
        .map(s => s.href || 'inline')
        .filter(Boolean);
      
      // 获取脚本错误
      const scripts = Array.from(document.querySelectorAll('script'))
        .filter(s => !s.src)
        .length;
      
      return {
        title,
        bodyLength: bodyText.length,
        hasSidebar: !!sidebar,
        hasHeader: !!header,
        hasMain: !!main,
        elementCounts: {
          buttons,
          links,
          inputs,
          tables,
          scripts
        },
        styles: styles.slice(0, 10)  // 前10个样式
      };
    });
    
    console.log('📊 页面分析结果:');
    console.log(`   标题: ${analysis.title}`);
    console.log(`   内容长度: ${analysis.bodyLength} 字符`);
    console.log(`   侧边栏: ${analysis.hasSidebar ? '✅' : '❌'}`);
    console.log(`   头部: ${analysis.hasHeader ? '✅' : '❌'}`);
    console.log(`   主内容区: ${analysis.hasMain ? '✅' : '❌'}`);
    console.log(`   按钮: ${analysis.elementCounts.buttons} 个`);
    console.log(`   链接: ${analysis.elementCounts.links} 个`);
    console.log(`   输入框: ${analysis.elementCounts.inputs} 个`);
    console.log(`   表格: ${analysis.elementCounts.tables} 个`);
    
    return analysis;
  }

  async testAdminPage(pageConfig) {
    const { path, name, required } = pageConfig;
    const startTime = Date.now();
    
    console.log(`\n📄 测试管理页面: ${name} (${path})`);
    
    const result = {
      name,
      path,
      required,
      status: 'pending',
      loadTime: 0,
      errors: [],
      consoleErrors: 0,
      screenshot: null
    };
    
    try {
      // 导航到页面
      await this.page.goto(`${CONFIG.baseUrl}${path}`, { 
        waitUntil: 'networkidle',
        timeout: 30000 
      });
      
      // 等待页面加载
      await this.page.waitForLoadState('domcontentloaded');
      await this.page.waitForTimeout(1500);
      
      // 检查页面错误
      const pageErrors = await this.page.evaluate(() => {
        const errors = [];
        if (document.body.innerText.includes('404')) errors.push('页面返回404');
        if (document.body.innerText.includes('无权访问')) errors.push('权限不足');
        if (document.body.innerText.includes('Error')) errors.push('页面错误');
        if (document.title.includes('Error')) errors.push('标题包含Error');
        return errors;
      });
      
      if (pageErrors.length > 0) {
        result.errors.push(...pageErrors);
      }
      
      // 检查关键元素
      const hasContent = await this.page.evaluate(() => {
        return document.body.innerText.length > 50;
      });
      
      if (!hasContent) {
        result.errors.push('页面内容为空');
      }
      
      // 统计控制台错误
      result.consoleErrors = this.consoleErrors.length;
      
      // 截图
      result.screenshot = await this.takeScreenshot(name.replace(/\s+/g, '-').toLowerCase());
      
      // 判定结果
      result.status = result.errors.length === 0 ? 'passed' : 'failed';
      result.loadTime = Date.now() - startTime;
      
      console.log(`   ${result.status === 'passed' ? '✅' : '❌'} ${name}: ${result.loadTime}ms`);
      if (result.consoleErrors > 0) {
        console.log(`   ⚠️  控制台错误: ${result.consoleErrors} 个`);
      }
      
    } catch (error) {
      result.status = 'error';
      result.errors.push(error.message);
      result.loadTime = Date.now() - startTime;
      console.error(`   ❌ ${name} 测试失败:`, error.message);
      await this.takeScreenshot(`${name.replace(/\s+/g, '-').toLowerCase()}-error`);
    }
    
    this.results.push(result);
    return result;
  }

  async testAllAdminPages() {
    console.log('\n========================================');
    console.log('🧪 开始管理员后台页面测试');
    console.log('========================================\n');
    
    for (const pageConfig of ADMIN_PAGES) {
      await this.testAdminPage(pageConfig);
      await this.page.waitForTimeout(1000);
    }
  }

  async inspectElement(selector) {
    console.log(`🔍 检查元素: ${selector}`);
    
    try {
      const element = await this.page.locator(selector).first();
      
      const info = await element.evaluate(el => {
        const rect = el.getBoundingClientRect();
        const computedStyle = window.getComputedStyle(el);
        
        return {
          tagName: el.tagName,
          id: el.id,
          className: el.className,
          text: el.innerText?.substring(0, 100),
          rect: {
            x: rect.x,
            y: rect.y,
            width: rect.width,
            height: rect.height
          },
          styles: {
            display: computedStyle.display,
            position: computedStyle.position,
            backgroundColor: computedStyle.backgroundColor,
            color: computedStyle.color,
            fontSize: computedStyle.fontSize
          }
        };
      });
      
      console.log('📋 元素信息:');
      console.log(JSON.stringify(info, null, 2));
      
      return info;
    } catch (error) {
      console.error(`❌ 元素检查失败: ${error.message}`);
      return null;
    }
  }

  async checkResponsive() {
    console.log('\n📱 测试响应式布局...');
    
    const viewports = [
      { name: 'Desktop', width: 1920, height: 1080 },
      { name: 'Laptop', width: 1366, height: 768 },
      { name: 'Tablet', width: 768, height: 1024 },
      { name: 'Mobile', width: 375, height: 667 }
    ];
    
    for (const viewport of viewports) {
      console.log(`\n   测试 ${viewport.name} (${viewport.width}x${viewport.height})`);
      
      await this.page.setViewportSize({ 
        width: viewport.width, 
        height: viewport.height 
      });
      
      await this.page.reload({ waitUntil: 'networkidle' });
      await this.page.waitForTimeout(1000);
      
      const screenshot = await this.takeScreenshot(`responsive-${viewport.name.toLowerCase()}`);
      
      // 检查布局是否适配
      const isResponsive = await this.page.evaluate(() => {
        const body = document.body;
        return body.scrollWidth <= window.innerWidth;
      });
      
      console.log(`      ${isResponsive ? '✅' : '❌'} 布局${isResponsive ? '正常' : '超出屏幕'}`);
    }
    
    // 恢复桌面尺寸
    await this.page.setViewportSize({ width: 1920, height: 1080 });
  }

  async takeScreenshot(name) {
    const filename = `${Date.now()}-${name}.png`;
    const filepath = `${CONFIG.screenshotDir}/${filename}`;
    
    try {
      await this.page.screenshot({ 
        path: filepath,
        fullPage: true 
      });
      console.log(`   📸 截图: ${filename}`);
      return filename;
    } catch (error) {
      console.error(`   ❌ 截图失败: ${error.message}`);
      return null;
    }
  }

  generateReport() {
    console.log('\n========================================');
    console.log('📊 生成测试报告');
    console.log('========================================\n');
    
    const total = this.results.length;
    const passed = this.results.filter(r => r.status === 'passed').length;
    const failed = this.results.filter(r => r.status === 'failed').length;
    const errors = this.results.filter(r => r.status === 'error').length;
    const requiredFailed = this.results.filter(r => r.required && r.status !== 'passed').length;
    
    const report = {
      timestamp: new Date().toISOString(),
      credentials: {
        email: CONFIG.credentials.email,
        // 密码不记录
      },
      summary: {
        total,
        passed,
        failed,
        errors,
        requiredFailed,
        consoleErrors: this.consoleErrors.length,
        networkErrors: this.networkErrors.length,
        passRate: ((passed / total) * 100).toFixed(2) + '%'
      },
      consoleErrors: this.consoleErrors.slice(0, 20),  // 前20个
      networkErrors: this.networkErrors.slice(0, 20),
      details: this.results
    };
    
    // 保存报告
    const fs = require('fs');
    if (!fs.existsSync(CONFIG.screenshotDir)) {
      fs.mkdirSync(CONFIG.screenshotDir, { recursive: true });
    }
    fs.writeFileSync(CONFIG.reportFile, JSON.stringify(report, null, 2));
    
    // 输出摘要
    console.log('📈 测试结果摘要:');
    console.log(`   总页面数: ${total}`);
    console.log(`   ✅ 通过: ${passed}`);
    console.log(`   ❌ 失败: ${failed}`);
    console.log(`   💥 错误: ${errors}`);
    console.log(`   通过率: ${report.summary.passRate}`);
    console.log(`   控制台错误: ${this.consoleErrors.length} 个`);
    console.log(`   网络错误: ${this.networkErrors.length} 个`);
    
    if (requiredFailed > 0) {
      console.log(`\n⚠️  关键页面失败: ${requiredFailed} 个`);
      this.results
        .filter(r => r.required && r.status !== 'passed')
        .forEach(r => console.log(`   - ${r.name} (${r.path})`));
    }
    
    console.log(`\n📁 报告已保存: ${CONFIG.reportFile}`);
    console.log(`📸 截图保存位置: ${CONFIG.screenshotDir}`);
    
    return report;
  }

  async cleanup() {
    if (this.browser) {
      await this.browser.close();
      console.log('\n👋 浏览器已关闭');
    }
  }
}

// 导出模块
module.exports = { AdminBackstageTester, CONFIG, ADMIN_PAGES };

// 主函数
async function main() {
  const tester = new AdminBackstageTester();
  
  try {
    await tester.init();
    await tester.login();
    await tester.analyzePage();
    await tester.testAllAdminPages();
    await tester.checkResponsive();
    const report = tester.generateReport();
    
    process.exit(report.summary.requiredFailed > 0 ? 1 : 0);
    
  } catch (error) {
    console.error('测试执行失败:', error);
    process.exit(1);
  } finally {
    await tester.cleanup();
  }
}

if (require.main === module) {
  main();
}
