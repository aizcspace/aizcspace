#!/usr/bin/env node
/**
 * GAAS Platform Admin Backstage MCP Server
 *
 * 提供 MCP 工具来自动化测试管理员后台
 * 用户: admin@aizcspace.com / [password in env ADMIN_PASSWORD]
 * URL: https://www.aizcspace.com/admin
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
  baseUrl: process.env.GAAS_BASE_URL || 'https://www.aizcspace.com',
  credentials: {
    email: process.env.ADMIN_EMAIL || 'admin@aizcspace.com',
    password: process.env.ADMIN_PASSWORD || process.env.TEST_USER_PASSWORD || 'your-test-password'
  },
  headless: process.env.HEADLESS !== 'false',
  devtools: process.env.DEVTOOLS === 'true'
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
  { path: '/admin/audit', name: '操作审计', required: true }
];

class AdminTester {
  constructor() {
    this.browser = null;
    this.page = null;
    this.consoleErrors = [];
  }

  async init() {
    this.browser = await puppeteer.launch({
      headless: CONFIG.headless,
      devtools: CONFIG.devtools,
      args: ['--window-size=1920,1080', '--disable-web-security']
    });
    this.page = await this.browser.newPage();
    await this.page.setViewport({ width: 1920, height: 1080 });

    // 监听控制台错误
    this.page.on('console', msg => {
      if (msg.type() === 'error') {
        this.consoleErrors.push(msg.text());
      }
    });
  }

  async login() {
    await this.page.goto(`${CONFIG.baseUrl}/admin`, { waitUntil: 'networkidle0' });

    // 填写登录表单
    await this.page.waitForSelector('input[type="email"], input[name="email"]', { timeout: 10000 });
    await this.page.type('input[type="email"], input[name="email"]', CONFIG.credentials.email);
    await this.page.type('input[type="password"], input[name="password"]', CONFIG.credentials.password);

    // 点击登录
    await Promise.all([
      this.page.waitForNavigation({ waitUntil: 'networkidle0' }),
      this.page.click('button[type="submit"]')
    ]);

    const url = this.page.url();
    return url.includes('/admin') && !url.includes('/login');
  }

  async testPage(path, name) {
    const startTime = Date.now();
    const result = { name, path, status: 'pending', loadTime: 0, errors: [] };

    try {
      await this.page.goto(`${CONFIG.baseUrl}${path}`, {
        waitUntil: 'networkidle0',
        timeout: 30000
      });

      // 检查错误
      const hasError = await this.page.evaluate(() => {
        const text = document.body.innerText;
        return text.includes('404') || text.includes('无权访问') || text.includes('Error');
      });

      if (hasError) {
        result.errors.push('页面错误');
        result.status = 'failed';
      } else {
        result.status = 'passed';
      }

      result.loadTime = Date.now() - startTime;
    } catch (error) {
      result.status = 'error';
      result.errors.push(error.message);
    }

    return result;
  }

  async getPageInfo() {
    return await this.page.evaluate(() => {
      return {
        title: document.title,
        url: window.location.href,
        bodyLength: document.body.innerText.length,
        elementCounts: {
          buttons: document.querySelectorAll('button').length,
          links: document.querySelectorAll('a').length,
          inputs: document.querySelectorAll('input').length,
          tables: document.querySelectorAll('table').length
        }
      };
    });
  }

  async screenshot(name) {
    const path = `/tmp/admin-${name}-${Date.now()}.png`;
    await this.page.screenshot({ path, fullPage: true });
    return path;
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
    name: 'admin_login',
    description: '登录管理员后台',
    inputSchema: { type: 'object', properties: {}, required: [] }
  },
  {
    name: 'admin_test_page',
    description: '测试指定管理页面',
    inputSchema: {
      type: 'object',
      properties: {
        path: { type: 'string', description: '页面路径，如 /admin/users' },
        name: { type: 'string', description: '页面名称' }
      },
      required: ['path', 'name']
    }
  },
  {
    name: 'admin_test_all_pages',
    description: '测试所有管理后台页面',
    inputSchema: { type: 'object', properties: {}, required: [] }
  },
  {
    name: 'admin_get_page_info',
    description: '获取当前页面信息',
    inputSchema: { type: 'object', properties: {}, required: [] }
  },
  {
    name: 'admin_screenshot',
    description: '截取当前页面',
    inputSchema: {
      type: 'object',
      properties: { name: { type: 'string', description: '截图文件名' } },
      required: ['name']
    }
  },
  {
    name: 'admin_inspect_element',
    description: '检查页面元素',
    inputSchema: {
      type: 'object',
      properties: { selector: { type: 'string', description: 'CSS选择器' } },
      required: ['selector']
    }
  }
];

async function main() {
  const server = new Server(
    { name: 'gaas-admin-testing', version: '1.0.0' },
    { capabilities: { tools: {} } }
  );

  let tester = null;

  server.setRequestHandler(ListToolsRequestSchema, async () => ({ tools: TOOLS }));

  server.setRequestHandler(CallToolRequestSchema, async (request) => {
    const { name, arguments: args } = request.params;

    try {
      switch (name) {
        case 'admin_login': {
          if (!tester) {
            tester = new AdminTester();
            await tester.init();
          }
          const success = await tester.login();
          return {
            content: [{ type: 'text', text: success ? '✅ 管理员登录成功' : '❌ 登录失败' }]
          };
        }

        case 'admin_test_page': {
          if (!tester) return { content: [{ type: 'text', text: '❌ 请先登录' }], isError: true };
          const result = await tester.testPage(args.path, args.name);
          return {
            content: [{
              type: 'text',
              text: `${result.status === 'passed' ? '✅' : '❌'} ${result.name}: ${result.status} (${result.loadTime}ms)`
            }]
          };
        }

        case 'admin_test_all_pages': {
          if (!tester) {
            tester = new AdminTester();
            await tester.init();
            await tester.login();
          }

          const results = [];
          for (const page of ADMIN_PAGES) {
            const result = await tester.testPage(page.path, page.name);
            results.push(`${result.status === 'passed' ? '✅' : '❌'} ${result.name}: ${result.status}`);
          }

          return { content: [{ type: 'text', text: results.join('\n') }] };
        }

        case 'admin_get_page_info': {
          if (!tester || !tester.page) {
            return { content: [{ type: 'text', text: '❌ 页面未初始化' }], isError: true };
          }
          const info = await tester.getPageInfo();
          return {
            content: [{
              type: 'text',
              text: `📊 页面信息:\n标题: ${info.title}\nURL: ${info.url}\n内容长度: ${info.bodyLength}\n按钮: ${info.elementCounts.buttons} 个\n链接: ${info.elementCounts.links} 个\n输入框: ${info.elementCounts.inputs} 个\n表格: ${info.elementCounts.tables} 个`
            }]
          };
        }

        case 'admin_screenshot': {
          if (!tester || !tester.page) {
            return { content: [{ type: 'text', text: '❌ 浏览器未初始化' }], isError: true };
          }
          const path = await tester.screenshot(args.name);
          return {
            content: [{ type: 'text', text: `📸 截图已保存: ${path}` }]
          };
        }

        case 'admin_inspect_element': {
          if (!tester || !tester.page) {
            return { content: [{ type: 'text', text: '❌ 浏览器未初始化' }], isError: true };
          }
          const element = await tester.page.locator(args.selector).first();
          const info = await element.evaluate(el => ({
            tagName: el.tagName,
            id: el.id,
            className: el.className,
            text: el.innerText?.substring(0, 50)
          }));
          return {
            content: [{
              type: 'text',
              text: `📋 元素信息:\n标签: ${info.tagName}\nID: ${info.id}\n类名: ${info.className}\n文本: ${info.text}`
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

  process.on('SIGINT', async () => {
    if (tester) await tester.cleanup();
    process.exit(0);
  });

  const transport = new StdioServerTransport();
  await server.connect(transport);
  console.error('GAAS Admin Testing MCP Server 已启动');
}

main().catch(console.error);
