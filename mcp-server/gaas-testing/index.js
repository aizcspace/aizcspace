#!/usr/bin/env node
/**
 * GAAS Platform MCP Testing Server
 *
 * 提供 MCP 工具来自动化测试 GAAS 控制台
 * 用户: huhuimike1985@gmail.com / [password in env TEST_USER_PASSWORD]
 */

const { Server } = require('@modelcontextprotocol/sdk/server/index.js');
const { StdioServerTransport } = require('@modelcontextprotocol/sdk/server/stdio.js');
const {
  CallToolRequestSchema,
  ListToolsRequestSchema,
} = require('@modelcontextprotocol/sdk/types.js');
const puppeteer = require('puppeteer');

// 配置
const CONFIG = {
  baseUrl: process.env.GAAS_BASE_URL || 'https://console.aizcspace.com',
  credentials: {
    email: process.env.TEST_USER_EMAIL || 'huhuimike1985@gmail.com',
    password: process.env.TEST_USER_PASSWORD || process.env.TEST_USER_PASSWORD || 'your-test-password'
  },
  headless: process.env.HEADLESS !== 'false'
};

class GAASTestRunner {
  constructor() {
    this.browser = null;
    this.page = null;
    this.results = [];
  }

  async init() {
    this.browser = await puppeteer.launch({
      headless: CONFIG.headless,
      args: ['--no-sandbox', '--disable-setuid-sandbox']
    });
    this.page = await this.browser.newPage();
    await this.page.setViewport({ width: 1920, height: 1080 });
  }

  async login() {
    await this.page.goto(`${CONFIG.baseUrl}/login`, { waitUntil: 'networkidle0' });

    // 填写邮箱
    await this.page.waitForSelector('input[type="email"], input[name="email"]', { timeout: 10000 });
    await this.page.type('input[type="email"], input[name="email"]', CONFIG.credentials.email);

    // 填写密码
    await this.page.type('input[type="password"], input[name="password"]', CONFIG.credentials.password);

    // 点击登录
    await Promise.all([
      this.page.waitForNavigation({ waitUntil: 'networkidle0' }),
      this.page.click('button[type="submit"]')
    ]);

    const url = this.page.url();
    return url.includes('/console') || url.includes('/dashboard');
  }

  async testPage(path, name) {
    const startTime = Date.now();
    const result = {
      name,
      path,
      status: 'pending',
      loadTime: 0,
      errors: [],
      consoleErrors: [],
      apiErrors: [],
      screenshot: null
    };

    try {
      // 监听控制台错误
      const consoleErrors = [];
      this.page.on('console', msg => {
        if (msg.type() === 'error') {
          consoleErrors.push({
            type: 'console',
            text: msg.text(),
            location: msg.location()
          });
        }
      });

      // 监听页面错误
      this.page.on('pageerror', error => {
        consoleErrors.push({
          type: 'pageerror',
          text: error.message,
          stack: error.stack
        });
      });

      // 监听网络请求失败
      const apiErrors = [];
      this.page.on('response', response => {
        if (response.status() >= 400) {
          apiErrors.push({
            url: response.url(),
            status: response.status(),
            statusText: response.statusText()
          });
        }
      });

      await this.page.goto(`${CONFIG.baseUrl}${path}`, { waitUntil: 'networkidle0', timeout: 30000 });

      // 等待页面稳定
      await this.page.waitForTimeout(2000);

      // 检查页面错误
      const pageContent = await this.page.evaluate(() => {
        const text = document.body.innerText.toLowerCase();
        return {
          has404: text.includes('404') || text.includes('not found') || text.includes('找不到'),
          hasError: text.includes('error') || text.includes('错误') || text.includes('failed'),
          hasCrash: text.includes('crashed') || text.includes('崩溃') || text.includes('something went wrong'),
          title: document.title,
          hasContent: document.body.innerText.length > 100
        };
      });

      result.consoleErrors = consoleErrors;
      result.apiErrors = apiErrors;

      if (pageContent.has404) {
        result.errors.push('404 - Page not found');
        result.status = 'failed';
      } else if (pageContent.hasCrash) {
        result.errors.push('Page crashed');
        result.status = 'failed';
      } else if (!pageContent.hasContent) {
        result.errors.push('Page has no content');
        result.status = 'failed';
      } else if (consoleErrors.length > 0 || apiErrors.length > 0) {
        result.status = 'warning';
        if (consoleErrors.length > 0) {
          result.errors.push(`${consoleErrors.length} console errors`);
        }
        if (apiErrors.length > 0) {
          result.errors.push(`${apiErrors.length} API errors`);
        }
      } else {
        result.status = 'passed';
      }

      result.loadTime = Date.now() - startTime;

      // 截图
      const screenshotPath = `/tmp/gaas-test-${name.replace(/\s+/g, '-').toLowerCase()}.png`;
      await this.page.screenshot({ path: screenshotPath, fullPage: true });
      result.screenshot = screenshotPath;

    } catch (error) {
      result.status = 'error';
      result.errors.push(error.message);
    }

    this.results.push(result);
    return result;
  }

  async cleanup() {
    if (this.browser) {
      await this.browser.close();
    }
  }
}

// MCP 工具定义
const TOOLS = [
  {
    name: 'gaas_login',
    description: '登录 GAAS 控制台',
    inputSchema: {
      type: 'object',
      properties: {},
      required: []
    }
  },
  {
    name: 'gaas_test_page',
    description: '测试指定页面',
    inputSchema: {
      type: 'object',
      properties: {
        path: { type: 'string', description: '页面路径，如 /console/workflows' },
        name: { type: 'string', description: '页面名称' }
      },
      required: ['path', 'name']
    }
  },
  {
    name: 'gaas_test_all_pages',
    description: '测试所有控制台页面',
    inputSchema: {
      type: 'object',
      properties: {},
      required: []
    }
  },
  {
    name: 'gaas_screenshot',
    description: '截取当前页面',
    inputSchema: {
      type: 'object',
      properties: {
        filename: { type: 'string', description: '截图文件名' }
      },
      required: ['filename']
    }
  },
  {
    name: 'gaas_get_test_report',
    description: '获取测试报告',
    inputSchema: {
      type: 'object',
      properties: {},
      required: []
    }
  }
];

// 页面列表 - 33个控制台页面 (根据实际路由配置)
const PAGES = [
  // 市场类 (6个)
  { path: '/console/ai-models', name: 'AI模型市场' },
  { path: '/console/api-market', name: 'API市场' },
  { path: '/console/skill-market', name: '技能市场' },
  { path: '/console/talent-market', name: '人才市场' },
  { path: '/console/mcp-market', name: 'MCP市场' },
  { path: '/console/agent-market', name: 'Agent市场' },
  // 工作台类 (4个)
  { path: '/console/dev', name: '开发工作台' },
  { path: '/console/video', name: '视频工作台' },
  { path: '/console/financial', name: '金融工作台' },
  { path: '/console/ecommerce', name: '电商工作台' },
  // 区块链类 (7个)
  { path: '/console/wallet', name: '多链钱包' },
  { path: '/console/bridge', name: '跨链桥接' },
  { path: '/console/token-economy', name: '代币经济' },
  { path: '/console/investment', name: '投资管理' },
  { path: '/console/miner', name: '矿工中心' },
  { path: '/console/dex', name: 'DEX交易' },
  { path: '/console/launchpad', name: 'Launchpad' },
  // 系统管理类 (5个)
  { path: '/console/billing', name: '计费系统' },
  { path: '/console/monitoring', name: '系统监控' },
  { path: '/console/organizations', name: '组织管理' },
  { path: '/console/settings', name: '个人设置' },
  { path: '/console/api-keys', name: 'API密钥管理' },
  // 协作与社区类 (3个)
  { path: '/console/community', name: '社区功能' },
  { path: '/console/forum', name: '论坛' },
  { path: '/console/notifications', name: '通知中心' },
  // 核心功能 (3个)
  { path: '/console/workflows', name: '工作流管理' },
  { path: '/console/knowledge', name: '知识库' },
  { path: '/console/integrations', name: '第三方集成' },
  // Agent进化 (1个)
  { path: '/console/agent-evolution', name: 'Agent进化' },
  // Dashboard (1个)
  { path: '/console/dashboard', name: '仪表盘' },
  // 主控制台 (1个)
  { path: '/console', name: '主控制台' }
];

async function main() {
  const server = new Server(
    { name: 'gaas-testing', version: '1.0.0' },
    { capabilities: { tools: {} } }
  );

  let runner = null;

  server.setRequestHandler(ListToolsRequestSchema, async () => {
    return { tools: TOOLS };
  });

  server.setRequestHandler(CallToolRequestSchema, async (request) => {
    const { name, arguments: args } = request.params;

    try {
      switch (name) {
        case 'gaas_login': {
          if (!runner) {
            runner = new GAASTestRunner();
            await runner.init();
          }
          const success = await runner.login();
          return {
            content: [{
              type: 'text',
              text: success ? '✅ 登录成功' : '❌ 登录失败'
            }]
          };
        }

        case 'gaas_test_page': {
          if (!runner) {
            return {
              content: [{ type: 'text', text: '❌ 请先调用 gaas_login' }],
              isError: true
            };
          }
          const result = await runner.testPage(args.path, args.name);
          return {
            content: [{
              type: 'text',
              text: `${result.status === 'passed' ? '✅' : '❌'} ${result.name}: ${result.status} (${result.loadTime}ms)`
            }]
          };
        }

        case 'gaas_test_all_pages': {
          if (!runner) {
            runner = new GAASTestRunner();
            await runner.init();
            await runner.login();
          }

          const results = [];
          for (const page of PAGES) {
            const result = await runner.testPage(page.path, page.name);
            results.push(`${result.status === 'passed' ? '✅' : '❌'} ${result.name}: ${result.status}`);
          }

          return {
            content: [{
              type: 'text',
              text: results.join('\n')
            }]
          };
        }

        case 'gaas_screenshot': {
          if (!runner || !runner.page) {
            return {
              content: [{ type: 'text', text: '❌ 浏览器未初始化' }],
              isError: true
            };
          }
          const screenshotPath = `/tmp/${args.filename}.png`;
          await runner.page.screenshot({ path: screenshotPath, fullPage: true });
          return {
            content: [{
              type: 'text',
              text: `📸 截图已保存: ${screenshotPath}`
            }]
          };
        }

        case 'gaas_get_test_report': {
          if (!runner) {
            return {
              content: [{ type: 'text', text: '❌ 尚未运行测试' }],
              isError: true
            };
          }

          const passed = runner.results.filter(r => r.status === 'passed').length;
          const failed = runner.results.filter(r => r.status === 'failed').length;
          const warning = runner.results.filter(r => r.status === 'warning').length;
          const error = runner.results.filter(r => r.status === 'error').length;

          // 生成详细报告
          let report = `📊 GAAS Platform 控制台测试报告\n`;
          report += `================================\n\n`;
          report += `测试时间: ${new Date().toLocaleString()}\n`;
          report += `测试用户: ${CONFIG.credentials.email}\n`;
          report += `测试URL: ${CONFIG.baseUrl}\n\n`;

          report += `📈 统计摘要\n`;
          report += `-----------\n`;
          report += `总页面数: ${runner.results.length}\n`;
          report += `✅ 通过: ${passed}\n`;
          report += `⚠️ 警告: ${warning}\n`;
          report += `❌ 失败: ${failed}\n`;
          report += `🚨 错误: ${error}\n\n`;

          // 按类别分组
          const categories = {
            '市场类': ['AI模型市场', 'API市场', '技能市场', '人才市场', 'MCP市场'],
            '工作台类': ['开发工作台', '视频工作台', '量化工作台', 'AIZC工作空间'],
            '区块链类': ['多链钱包', '跨链桥接', '代币经济', '投资管理', '矿工中心'],
            '系统管理类': ['计费系统', '系统监控', '组织管理', '组织设置', '个人设置', 'API密钥管理', '用户API密钥', '路由统计'],
            '协作与社区类': ['社区功能', '论坛', '通知中心'],
            '核心功能类': ['工作流管理', '知识库', '第三方集成', '项目管理', '工作空间'],
            '其他功能类': ['部署管理', '汇率服务', '共享组件']
          };

          report += `📋 详细结果\n`;
          report += `----------\n`;

          for (const [category, pageNames] of Object.entries(categories)) {
            report += `\n【${category}】\n`;
            const categoryResults = runner.results.filter(r => pageNames.includes(r.name));
            for (const r of categoryResults) {
              const icon = r.status === 'passed' ? '✅' : r.status === 'warning' ? '⚠️' : r.status === 'failed' ? '❌' : '🚨';
              report += `${icon} ${r.name} (${r.loadTime}ms)\n`;
              if (r.errors.length > 0) {
                report += `   问题: ${r.errors.join(', ')}\n`;
              }
            }
          }

          // API错误汇总
          const allApiErrors = runner.results.flatMap(r => r.apiErrors || []);
          if (allApiErrors.length > 0) {
            report += `\n\n🔴 API错误汇总\n`;
            report += `-------------\n`;
            const uniqueApiErrors = [...new Set(allApiErrors.map(e => `${e.status} ${e.url}`))];
            uniqueApiErrors.slice(0, 20).forEach(err => {
              report += `• ${err}\n`;
            });
          }

          // 控制台错误汇总
          const allConsoleErrors = runner.results.flatMap(r => r.consoleErrors || []);
          if (allConsoleErrors.length > 0) {
            report += `\n\n🟡 控制台错误汇总\n`;
            report += `----------------\n`;
            const uniqueConsoleErrors = [...new Set(allConsoleErrors.map(e => e.text))];
            uniqueConsoleErrors.slice(0, 20).forEach(err => {
              report += `• ${err.substring(0, 100)}${err.length > 100 ? '...' : ''}\n`;
            });
          }

          // 截图列表
          report += `\n\n📸 截图文件\n`;
          report += `----------\n`;
          runner.results.forEach(r => {
            if (r.screenshot) {
              report += `• ${r.name}: ${r.screenshot}\n`;
            }
          });

          return {
            content: [{
              type: 'text',
              text: report
            }]
          };
        }

        default:
          throw new Error(`未知工具: ${name}`);
      }
    } catch (error) {
      return {
        content: [{ type: 'text', text: `❌ 错误: ${error.message}` }],
        isError: true
      };
    }
  });

  // 清理
  process.on('SIGINT', async () => {
    if (runner) await runner.cleanup();
    process.exit(0);
  });

  const transport = new StdioServerTransport();
  await server.connect(transport);
  console.error('GAAS Testing MCP Server 已启动');
}

main().catch(console.error);
