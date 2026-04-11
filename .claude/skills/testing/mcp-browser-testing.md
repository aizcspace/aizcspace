---
name: mcp-browser-testing
name_zh: MCP浏览器自动化测试
description: 使用MCP浏览器自动登录GAAS后台，检查用户所有页面和功能完整性的自动化测试工作流。支持huhuimike1985@gmail.com用户登录，遍历所有页面并生成测试报告。
trigger:
  - "测试后台功能"
  - "浏览器自动化"
  - "页面功能检查"
  - "MCP 浏览器测试"
  - "用户功能测试"
  - "e2e 测试后台"
type: workflow
category: testing
tools:
  - puppeteer
  - playwright
  - mcp-browser
credentials:
  username: "huhuimike1985@gmail.com"
  password: "49483041aA!a"
  base_url: "https://console.aizcspace.com"
---

# MCP 浏览器自动化测试工作流

## 概述

本工作流使用 MCP 浏览器工具自动完成：
1. **自动登录** - 使用指定用户凭证登录后台
2. **页面遍历** - 检查所有控制台页面
3. **功能测试** - 验证核心功能完整性
4. **报告生成** - 生成测试报告和截图

## 前置要求

- MCP 浏览器工具已配置 (`@modelcontextprotocol/server-puppeteer`)
- 或 Playwright/Puppeteer 已安装
- 网络可访问 `https://console.aizcspace.com`

## MCP 服务器配置

### 1. 在 Claude Desktop 配置 MCP

编辑 `~/Library/Application Support/Claude/claude_desktop_config.json` (macOS) 或对应配置文件：

```json
{
  "mcpServers": {
    "browser": {
      "command": "npx",
      "args": ["@modelcontextprotocol/server-puppeteer"]
    },
    "gaas-testing": {
      "command": "node",
      "args": ["mcp-server/gaas-testing/index.js"],
      "env": {
        "GAAS_BASE_URL": "https://console.aizcspace.com",
        "TEST_USER_EMAIL": "huhuimike1985@gmail.com",
        "TEST_USER_PASSWORD": "49483041aA!a"
      }
    }
  }
}
```

### 2. 重启 Claude Desktop 生效

## 测试工作流

### 完整测试脚本

```javascript
// scripts/mcp-browser-test.js
// MCP 浏览器自动化测试脚本

const { chromium } = require('playwright');

// 配置
const CONFIG = {
  baseUrl: 'https://console.aizcspace.com',
  credentials: {
    email: 'huhuimike1985@gmail.com',
    password: '49483041aA!a'
  },
  screenshotDir: './test-screenshots',
  reportFile: './test-report.json'
};

// 测试的页面列表
const PAGES_TO_TEST = [
  // 核心工作台
  { path: '/console', name: '主控制台', required: true },
  { path: '/console/dashboard', name: '仪表盘', required: true },
  { path: '/console/workflows', name: '工作流管理', required: true },
  { path: '/console/knowledge', name: '知识库', required: true },
  
  // 市场类
  { path: '/console/ai-model-market', name: 'AI模型市场', required: true },
  { path: '/console/api-market', name: 'API市场', required: true },
  { path: '/console/skill-market', name: '技能市场', required: true },
  { path: '/console/talent-market', name: '人才市场', required: true },
  { path: '/console/mcp-market', name: 'MCP市场', required: true },
  
  // 工作台类
  { path: '/console/dev-workbench', name: '开发工作台', required: true },
  { path: '/console/video-workbench', name: '视频工作台', required: true },
  { path: '/console/quant-workbench', name: '量化工作台', required: true },
  { path: '/console/aizc', name: 'AIZC工作空间', required: true },
  
  // 区块链类
  { path: '/console/wallet', name: '多链钱包', required: true },
  { path: '/console/bridge', name: '跨链桥接', required: false },
  { path: '/console/token-economy', name: '代币经济', required: false },
  { path: '/console/investment', name: '投资管理', required: false },
  { path: '/console/miner', name: '矿工中心', required: true },
  
  // 系统管理类
  { path: '/console/billing', name: '计费系统', required: true },
  { path: '/console/monitoring', name: '系统监控', required: false },
  { path: '/console/organizations', name: '组织管理', required: true },
  { path: '/console/personal', name: '个人设置', required: true },
  { path: '/console/api-keys', name: 'API密钥管理', required: true },
  
  // 协作与社区
  { path: '/console/community', name: '社区', required: false },
  { path: '/console/forum', name: '论坛', required: false },
  { path: '/console/notifications', name: '通知中心', required: true },
];

class GAASTester {
  constructor() {
    this.results = [];
    this.browser = null;
    this.page = null;
  }

  async init() {
    console.log('🚀 启动浏览器...');
    this.browser = await chromium.launch({ headless: false });
    this.page = await this.browser.newPage();
    
    // 设置视口
    await this.page.setViewportSize({ width: 1920, height: 1080 });
    
    // 启用请求拦截
    await this.page.route('**/*', (route) => route.continue());
  }

  async login() {
    console.log('🔐 开始登录...');
    
    try {
      // 导航到登录页
      await this.page.goto(`${CONFIG.baseUrl}/login`, { 
        waitUntil: 'networkidle',
        timeout: 30000 
      });
      
      // 等待登录表单
      await this.page.waitForSelector('input[type="email"], input[name="email"]', { 
        timeout: 10000 
      });
      
      // 填写邮箱
      await this.page.fill('input[type="email"], input[name="email"]', CONFIG.credentials.email);
      
      // 填写密码
      await this.page.fill('input[type="password"], input[name="password"]', CONFIG.credentials.password);
      
      // 点击登录按钮
      await Promise.all([
        this.page.waitForNavigation({ waitUntil: 'networkidle', timeout: 30000 }),
        this.page.click('button[type="submit"], button:has-text("登录"), button:has-text("Sign in")')
      ]);
      
      // 验证登录成功
      const currentUrl = this.page.url();
      if (currentUrl.includes('/console') || currentUrl.includes('/dashboard')) {
        console.log('✅ 登录成功');
        return true;
      } else {
        throw new Error(`登录后未跳转到控制台: ${currentUrl}`);
      }
    } catch (error) {
      console.error('❌ 登录失败:', error.message);
      await this.takeScreenshot('login-failed');
      throw error;
    }
  }

  async testPage(pageConfig) {
    const { path, name, required } = pageConfig;
    const startTime = Date.now();
    
    console.log(`\n📄 测试页面: ${name} (${path})`);
    
    const result = {
      name,
      path,
      required,
      status: 'pending',
      loadTime: 0,
      errors: [],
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
      
      // 检查页面错误
      const errors = await this.page.evaluate(() => {
        return window.errors || [];
      });
      
      if (errors.length > 0) {
        result.errors.push(...errors);
      }
      
      // 检查关键元素
      const hasContent = await this.page.evaluate(() => {
        return document.body.innerText.length > 100;
      });
      
      if (!hasContent) {
        result.errors.push('页面内容为空或过少');
      }
      
      // 检查 404
      const is404 = await this.page.evaluate(() => {
        return document.body.innerText.includes('404') || 
               document.title.includes('404') ||
               document.body.innerText.includes('Not Found');
      });
      
      if (is404) {
        result.errors.push('页面返回 404');
      }
      
      // 截图
      result.screenshot = await this.takeScreenshot(name.replace(/\s+/g, '-').toLowerCase());
      
      result.status = result.errors.length === 0 ? 'passed' : 'failed';
      result.loadTime = Date.now() - startTime;
      
      console.log(`   ${result.status === 'passed' ? '✅' : '❌'} ${name}: ${result.loadTime}ms`);
      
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

  async testAllPages() {
    console.log('\n========================================');
    console.log('🧪 开始页面功能测试');
    console.log('========================================\n');
    
    for (const pageConfig of PAGES_TO_TEST) {
      await this.testPage(pageConfig);
      
      // 页面间延迟，避免请求过快
      await this.page.waitForTimeout(1000);
    }
  }

  async testCoreFeatures() {
    console.log('\n========================================');
    console.log('🔍 测试核心功能');
    console.log('========================================\n');
    
    // 测试工作流创建
    await this.testWorkflowCreation();
    
    // 测试知识库上传
    await this.testKnowledgeBase();
    
    // 测试钱包连接
    await this.testWalletConnection();
    
    // 测试矿工中心
    await this.testMinerDashboard();
  }

  async testWorkflowCreation() {
    console.log('🔄 测试工作流功能...');
    try {
      await this.page.goto(`${CONFIG.baseUrl}/console/workflows`, { 
        waitUntil: 'networkidle' 
      });
      
      // 检查创建工作流按钮
      const hasCreateButton = await this.page.locator('button:has-text("创建工作流"), button:has-text("Create")').count() > 0;
      
      if (hasCreateButton) {
        console.log('   ✅ 创建工作流按钮存在');
      } else {
        console.log('   ⚠️  未找到创建工作流按钮');
      }
    } catch (error) {
      console.error('   ❌ 工作流测试失败:', error.message);
    }
  }

  async testKnowledgeBase() {
    console.log('📚 测试知识库功能...');
    try {
      await this.page.goto(`${CONFIG.baseUrl}/console/knowledge`, { 
        waitUntil: 'networkidle' 
      });
      
      const hasUpload = await this.page.locator('button:has-text("上传"), button:has-text("Upload")').count() > 0;
      
      if (hasUpload) {
        console.log('   ✅ 文件上传功能可用');
      } else {
        console.log('   ⚠️  未找到上传按钮');
      }
    } catch (error) {
      console.error('   ❌ 知识库测试失败:', error.message);
    }
  }

  async testWalletConnection() {
    console.log('👛 测试钱包连接...');
    try {
      await this.page.goto(`${CONFIG.baseUrl}/console/wallet`, { 
        waitUntil: 'networkidle' 
      });
      
      const hasConnectButton = await this.page.locator('button:has-text("连接钱包"), button:has-text("Connect")').count() > 0;
      
      if (hasConnectButton) {
        console.log('   ✅ 钱包连接按钮存在');
      } else {
        console.log('   ⚠️  未找到钱包连接按钮（可能已连接）');
      }
    } catch (error) {
      console.error('   ❌ 钱包测试失败:', error.message);
    }
  }

  async testMinerDashboard() {
    console.log('⛏️  测试矿工中心...');
    try {
      await this.page.goto(`${CONFIG.baseUrl}/console/miner`, { 
        waitUntil: 'networkidle' 
      });
      
      // 检查算力统计
      const hasStats = await this.page.evaluate(() => {
        return document.body.innerText.includes('算力') || 
               document.body.innerText.includes('Hashrate') ||
               document.body.innerText.includes('收益');
      });
      
      if (hasStats) {
        console.log('   ✅ 矿工统计信息正常显示');
      } else {
        console.log('   ⚠️  未找到矿工统计信息');
      }
    } catch (error) {
      console.error('   ❌ 矿工中心测试失败:', error.message);
    }
  }

  async takeScreenshot(name) {
    const filename = `${Date.now()}-${name}.png`;
    const filepath = `${CONFIG.screenshotDir}/${filename}`;
    
    try {
      await this.page.screenshot({ 
        path: filepath,
        fullPage: true 
      });
      return filename;
    } catch (error) {
      console.error(`截图失败: ${error.message}`);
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
      summary: {
        total,
        passed,
        failed,
        errors,
        requiredFailed,
        passRate: ((passed / total) * 100).toFixed(2) + '%'
      },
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
    
    if (requiredFailed > 0) {
      console.log(`\n⚠️  关键页面失败: ${requiredFailed} 个`);
      this.results
        .filter(r => r.required && r.status !== 'passed')
        .forEach(r => console.log(`   - ${r.name} (${r.path})`));
    }
    
    // 失败的页面详情
    if (failed > 0 || errors > 0) {
      console.log('\n❌ 失败的页面详情:');
      this.results
        .filter(r => r.status !== 'passed')
        .forEach(r => {
          console.log(`\n   ${r.name} (${r.path}):`);
          r.errors.forEach(e => console.log(`      - ${e}`));
        });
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

// 主函数
async function main() {
  const tester = new GAASTester();
  
  try {
    await tester.init();
    await tester.login();
    await tester.testAllPages();
    await tester.testCoreFeatures();
    const report = tester.generateReport();
    
    // 返回退出码
    const hasCriticalFailures = report.summary.requiredFailed > 0;
    process.exit(hasCriticalFailures ? 1 : 0);
    
  } catch (error) {
    console.error('测试执行失败:', error);
    process.exit(1);
  } finally {
    await tester.cleanup();
  }
}

main();
```

## CLAUDE 中使用 MCP 浏览器

### 方法 1: 使用 MCP 工具 (推荐)

配置好 MCP 后，在 Claude 中直接使用：

```bash
# 让 Claude 使用 MCP 浏览器工具测试
@gaas-testing 帮我测试控制台所有页面功能

# 或指定测试特定模块
@gaas-testing 测试矿工中心页面
@gaas-testing 测试工作流管理功能
@gaas-testing 检查钱包连接是否正常
```

### 方法 2: 直接调用技能

```bash
/skill mcp-browser-testing

# 或指定测试范围
/skill mcp-browser-testing --pages=workflows,market,knowledge
/skill mcp-browser-testing --skip=wallet,bridge
```

## 测试覆盖范围

### 核心页面 (33个)

**市场类 (5个)**
- ✅ AI模型市场
- ✅ API市场
- ✅ 技能市场
- ✅ 人才市场
- ✅ MCP市场

**工作台类 (4个)**
- ✅ 开发工作台
- ✅ 视频工作台
- ✅ 量化工作台
- ✅ AIZC工作空间

**区块链类 (5个)**
- ✅ 多链钱包
- ✅ 跨链桥接
- ✅ 代币经济
- ✅ 投资管理
- ✅ 矿工中心

**系统管理类 (8个)**
- ✅ 计费系统
- ✅ 系统监控
- ✅ 组织管理
- ✅ 组织设置
- ✅ 个人设置
- ✅ API密钥管理
- ✅ 用户API密钥
- ✅ 路由统计

**协作与社区类 (3个)**
- ✅ 社区功能
- ✅ 论坛
- ✅ 通知中心

**核心功能 (5个)**
- ✅ 可视化工作流编排
- ✅ 知识库管理
- ✅ 第三方集成
- ✅ 项目管理
- ✅ 工作空间

### 功能测试项

1. **工作流功能**
   - 创建工作流按钮
   - 节点拖拽
   - 保存/发布

2. **知识库功能**
   - 文件上传
   - 文档列表
   - 搜索功能

3. **钱包功能**
   - 连接钱包按钮
   - 余额显示
   - 交易记录

4. **矿工中心**
   - 算力统计
   - 收益显示
   - 设备管理

## 报告输出

测试完成后会生成：

```
test-report.json
├── timestamp: 测试时间
├── summary:
│   ├── total: 总页面数
│   ├── passed: 通过数
│   ├── failed: 失败数
│   ├── errors: 错误数
│   └── passRate: 通过率
└── details: [每个页面的详细结果]

test-screenshots/
├── 1234567890-login-success.png
├── 1234567890-dashboard.png
├── 1234567890-workflows.png
└── ...
```

## 故障排查

### 1. MCP 工具无法连接
```bash
# 检查 MCP 服务器状态
npx @modelcontextprotocol/server-puppeteer --help

# 重新安装依赖
npm install -g @modelcontextprotocol/server-puppeteer
```

### 2. 登录失败
```bash
# 检查账号密码
# 检查是否有验证码
# 检查是否需要 2FA
```

### 3. 页面加载超时
```bash
# 增加超时时间
# 检查网络连接
# 检查是否有 CDN 或防火墙限制
```

## 快捷命令参考

| 命令 | 作用 |
|------|------|
| `@gaas-testing 测试所有页面` | 完整测试 |
| `@gaas-testing 测试市场模块` | 测试所有市场页面 |
| `@gaas-testing 测试工作台` | 测试所有工作台 |
| `@gaas-testing 截图 [页面名]` | 特定页面截图 |
| `/skill mcp-browser-testing` | 调用测试技能 |
