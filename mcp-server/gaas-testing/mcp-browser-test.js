#!/usr/bin/env node
/**
 * GAAS Platform MCP Browser Test
 * Enhanced version with better React SPA support
 */

const puppeteer = require('puppeteer');

// 配置
const CONFIG = {
  baseUrl: process.env.GAAS_BASE_URL || 'https://www.aizcspace.com',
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
    this.consoleLogs = [];
    this.apiCalls = [];
  }

  async init() {
    console.log('🚀 初始化浏览器...');
    this.browser = await puppeteer.launch({
      headless: 'new',
      executablePath: process.env.PUPPETEER_EXECUTABLE_PATH || '/usr/bin/google-chrome',
      args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage']
    });
    this.page = await this.browser.newPage();
    await this.page.setViewport({ width: 1920, height: 1080 });

    // 设置全局监听器
    this.page.on('console', msg => {
      this.consoleLogs.push({
        type: msg.type(),
        text: msg.text(),
        timestamp: new Date().toISOString()
      });
    });

    this.page.on('pageerror', error => {
      this.consoleLogs.push({
        type: 'pageerror',
        text: error.message,
        timestamp: new Date().toISOString()
      });
    });

    this.page.on('response', response => {
      const url = response.url();
      if (url.includes('/api/') || url.includes('/v1/') || url.includes('/v2/') || url.includes('/graphql')) {
        this.apiCalls.push({
          url: url,
          status: response.status(),
          statusText: response.statusText(),
          timestamp: new Date().toISOString()
        });
      }
    });

    console.log('✅ 浏览器初始化完成');
  }

  async waitForReactApp(timeout = 30000) {
    console.log('  等待React应用加载...');
    try {
      // 等待页面有实际内容
      await this.page.waitForFunction(() => {
        const body = document.body;
        return body && body.innerText.length > 50 && body.innerText !== 'Loading...';
      }, { timeout });

      // 额外等待React渲染
      await this.page.waitForTimeout(3000);
      return true;
    } catch (e) {
      console.log('  等待React加载超时，继续尝试...');
      return false;
    }
  }

  async login() {
    console.log(`\n🔐 正在登录: ${CONFIG.credentials.email}`);

    try {
      await this.page.goto(`${CONFIG.baseUrl}/login`, { waitUntil: 'networkidle0', timeout: 60000 });

      // 等待React应用渲染
      await this.waitForReactApp();

      // 截图登录页面
      await this.page.screenshot({ path: '/tmp/gaas-test-01-login-page.png', fullPage: true });
      console.log('  已保存登录页面截图');

      // 查找输入框 - 使用更灵活的选择器
      const findElement = async (selectors) => {
        for (const selector of selectors) {
          try {
            const element = await this.page.$(selector);
            if (element) {
              console.log(`    找到元素: ${selector}`);
              return element;
            }
          } catch (e) {}
        }
        return null;
      };

      // 邮箱输入框
      const emailInput = await findElement([
        'input[type="email"]',
        'input[name="email"]',
        'input[id="email"]',
        'input[placeholder*="邮箱" i]',
        'input[placeholder*="email" i]',
        'input[id*="username" i]',
        'input[name*="username" i]',
        'input[type="text"]'
      ]);

      if (!emailInput) {
        // 尝试查找任何输入框
        const inputs = await this.page.$$('input');
        console.log(`  页面中找到 ${inputs.length} 个输入框`);

        if (inputs.length >= 2) {
          // 使用第一个和第二个作为邮箱和密码
          await inputs[0].type(CONFIG.credentials.email);
          await inputs[1].type(CONFIG.credentials.password);
        } else {
          throw new Error('未找到足够的输入框');
        }
      } else {
        await emailInput.type(CONFIG.credentials.email);

        // 密码输入框
        const passwordInput = await findElement([
          'input[type="password"]',
          'input[name="password"]',
          'input[id="password"]',
          'input[placeholder*="密码" i]',
          'input[placeholder*="password" i]'
        ]);

        if (!passwordInput) {
          throw new Error('未找到密码输入框');
        }
        await passwordInput.type(CONFIG.credentials.password);
      }

      // 截图填写后的表单
      await this.page.screenshot({ path: '/tmp/gaas-test-02-login-filled.png', fullPage: true });

      // 查找并点击提交按钮
      const submitButton = await findElement([
        'button[type="submit"]',
        'button:has-text("登录")',
        'button:has-text("Login")',
        'button:has-text("Sign in")',
        'button:has-text("登录")',
        'button[class*="primary"]',
        'button'
      ]);

      if (!submitButton) {
        // 尝试查找任何按钮
        const buttons = await this.page.$$('button');
        console.log(`  找到 ${buttons.length} 个按钮，使用第一个`);
        if (buttons.length > 0) {
          await Promise.all([
            this.page.waitForNavigation({ waitUntil: 'networkidle0', timeout: 30000 }).catch(() => {}),
            buttons[0].click()
          ]);
        } else {
          throw new Error('未找到提交按钮');
        }
      } else {
        await Promise.all([
          this.page.waitForNavigation({ waitUntil: 'networkidle0', timeout: 30000 }).catch(() => {}),
          submitButton.click()
        ]);
      }

      // 等待页面加载
      await this.waitForReactApp();
      await this.page.screenshot({ path: '/tmp/gaas-test-03-after-login.png', fullPage: true });

      const url = this.page.url();
      const success = url.includes('/console') || url.includes('/dashboard') || url === CONFIG.baseUrl + '/';

      if (success) {
        console.log('✅ 登录成功');
        return true;
      } else {
        console.log(`❌ 登录可能失败，当前URL: ${url}`);
        // 检查是否有错误信息
        const errorText = await this.page.evaluate(() => {
          const body = document.body.innerText;
          return body.includes('错误') || body.includes('error') || body.includes('失败') || body.includes('invalid');
        });
        return !errorText;
      }
    } catch (error) {
      console.log(`❌ 登录出错: ${error.message}`);
      await this.page.screenshot({ path: '/tmp/gaas-test-02-login-error.png', fullPage: true });
      return false;
    }
  }

  async testPage(path, name) {
    const startTime = Date.now();
    const result = {
      name,
      path,
      status: 'PENDING',
      loadTime: 0,
      errors: [],
      consoleErrors: [],
      apiErrors: [],
      apiCalls: [],
      screenshot: null
    };

    console.log(`\n📄 测试页面: ${name} (${path})`);

    try {
      // 记录测试开始时的日志数量
      const consoleStartIdx = this.consoleLogs.length;
      const apiStartIdx = this.apiCalls.length;

      // 导航到页面
      await this.page.goto(`${CONFIG.baseUrl}${path}`, { waitUntil: 'networkidle0', timeout: 60000 });

      // 等待React渲染
      await this.waitForReactApp();

      // 获取页面内容信息
      const pageContent = await this.page.evaluate(() => {
        const text = document.body.innerText.toLowerCase();
        return {
          has404: text.includes('404') || text.includes('not found') || text.includes('找不到'),
          hasError: text.includes('error') || text.includes('错误') || text.includes('failed') || text.includes('失败'),
          hasCrash: text.includes('crashed') || text.includes('崩溃') || text.includes('something went wrong') || text.includes('unexpected error'),
          title: document.title,
          hasContent: document.body.innerText.length > 200,
          contentLength: document.body.innerText.length
        };
      });

      // 收集该页面的日志
      result.consoleErrors = this.consoleLogs.slice(consoleStartIdx).filter(log => log.type === 'error' || log.type === 'pageerror');
      result.apiCalls = this.apiCalls.slice(apiStartIdx);
      result.apiErrors = result.apiCalls.filter(call => call.status >= 400);
      result.loadTime = Date.now() - startTime;

      // 截图
      const safeName = name.replace(/[^a-zA-Z0-9一-龥]/g, '-');
      const screenshotPath = `/tmp/gaas-test-${safeName}.png`;
      await this.page.screenshot({ path: screenshotPath, fullPage: true });
      result.screenshot = screenshotPath;

      // 判断状态
      if (pageContent.has404) {
        result.status = 'FAIL';
        result.errors.push('404 - Page not found');
      } else if (pageContent.hasCrash) {
        result.status = 'FAIL';
        result.errors.push('Page crashed');
      } else if (!pageContent.hasContent) {
        result.status = 'FAIL';
        result.errors.push(`Page has insufficient content (${pageContent.contentLength} chars)`);
      } else if (result.apiErrors.length > 5 || result.consoleErrors.length > 10) {
        result.status = 'FAIL';
        result.errors.push(`${result.consoleErrors.length} console errors, ${result.apiErrors.length} API errors`);
      } else if (result.apiErrors.length > 0 || result.consoleErrors.length > 0) {
        result.status = 'WARNING';
        result.errors.push(`${result.consoleErrors.length} console errors, ${result.apiErrors.length} API errors`);
      } else {
        result.status = 'PASS';
      }

      console.log(`  ${result.status === 'PASS' ? '✅' : result.status === 'WARNING' ? '⚠️' : '❌'} ${result.status} (${result.loadTime}ms)`);
      console.log(`  内容长度: ${pageContent.contentLength} chars | API调用: ${result.apiCalls.length}次`);

    } catch (error) {
      result.status = 'ERROR';
      result.errors.push(error.message);
      console.log(`  ❌ ERROR: ${error.message}`);
    }

    this.results.push(result);
    return result;
  }

  async testAllPages() {
    const pages = [
      { path: '/console/dashboard', name: '仪表盘' },
      { path: '/console/workflows', name: '工作流管理' },
      { path: '/console/knowledge', name: '知识库' },
      { path: '/console/ai-models', name: 'AI模型市场' },
      { path: '/console/projects', name: '项目管理' },
      { path: '/console/billing', name: '计费系统' },
      { path: '/console/wallet', name: '多链钱包' },
      { path: '/console/settings', name: '个人设置' }
    ];

    console.log(`\n🧪 开始测试 ${pages.length} 个页面...`);

    for (const page of pages) {
      await this.testPage(page.path, page.name);
      // 页面间等待
      await new Promise(resolve => setTimeout(resolve, 2000));
    }
  }

  generateReport() {
    const passed = this.results.filter(r => r.status === 'PASS').length;
    const warning = this.results.filter(r => r.status === 'WARNING').length;
    const failed = this.results.filter(r => r.status === 'FAIL').length;
    const error = this.results.filter(r => r.status === 'ERROR').length;

    let report = '\n' + '='.repeat(70) + '\n';
    report += '📊 GAAS Platform 控制台自动化测试报告\n';
    report += '='.repeat(70) + '\n\n';

    report += `测试时间: ${new Date().toLocaleString()}\n`;
    report += `测试URL: ${CONFIG.baseUrl}\n`;
    report += `测试用户: ${CONFIG.credentials.email}\n\n`;

    report += '📈 统计摘要\n';
    report += '-'.repeat(50) + '\n';
    report += `总页面数: ${this.results.length}\n`;
    report += `✅ PASS:     ${passed}  (${Math.round(passed/this.results.length*100)}%)\n`;
    report += `⚠️  WARNING:  ${warning}  (${Math.round(warning/this.results.length*100)}%)\n`;
    report += `❌ FAIL:     ${failed}  (${Math.round(failed/this.results.length*100)}%)\n`;
    report += `🚨 ERROR:    ${error}  (${Math.round(error/this.results.length*100)}%)\n\n`;

    report += '📋 详细结果\n';
    report += '-'.repeat(50) + '\n';

    for (const r of this.results) {
      const icon = r.status === 'PASS' ? '✅' : r.status === 'WARNING' ? '⚠️' : r.status === 'FAIL' ? '❌' : '🚨';
      report += `${icon} ${r.name}\n`;
      report += `   路径: ${r.path}\n`;
      report += `   状态: ${r.status}\n`;
      report += `   加载时间: ${r.loadTime}ms\n`;
      if (r.errors.length > 0) {
        report += `   问题: ${r.errors.join('; ')}\n`;
      }
      report += `   API调用: ${r.apiCalls?.length || 0}次 | 控制台错误: ${r.consoleErrors?.length || 0}个 | API错误: ${r.apiErrors?.length || 0}个\n`;

      if (r.apiErrors?.length > 0) {
        report += `   API错误详情:\n`;
        r.apiErrors.slice(0, 3).forEach(e => {
          report += `     - ${e.status} ${e.url.substring(0, 80)}\n`;
        });
      }
      report += '\n';
    }

    // API错误汇总
    const allApiErrors = this.results.flatMap(r => r.apiErrors || []);
    if (allApiErrors.length > 0) {
      report += '\n🔴 API错误汇总 (前15个)\n';
      report += '-'.repeat(50) + '\n';
      const uniqueErrors = [...new Map(allApiErrors.map(e => [`${e.status} ${e.url}`, e])).values()];
      uniqueErrors.slice(0, 15).forEach(e => {
        report += `• ${e.status} ${e.url.substring(0, 100)}\n`;
      });
    }

    // 控制台错误汇总
    const allConsoleErrors = this.results.flatMap(r => r.consoleErrors || []);
    if (allConsoleErrors.length > 0) {
      report += '\n\n🟡 控制台错误汇总 (前15个)\n';
      report += '-'.repeat(50) + '\n';
      const uniqueErrors = [...new Set(allConsoleErrors.map(e => e.text))];
      uniqueErrors.slice(0, 15).forEach(err => {
        report += `• ${err.substring(0, 120)}${err.length > 120 ? '...' : ''}\n`;
      });
    }

    // 截图文件列表
    report += '\n\n📸 截图文件列表\n';
    report += '-'.repeat(50) + '\n';
    report += '登录页面: /tmp/gaas-test-01-login-page.png\n';
    report += '登录表单: /tmp/gaas-test-02-login-filled.png\n';
    report += '登录结果: /tmp/gaas-test-03-after-login.png\n';
    this.results.forEach(r => {
      if (r.screenshot) {
        report += `${r.name}: ${r.screenshot}\n`;
      }
    });

    report += '\n' + '='.repeat(70) + '\n';
    return report;
  }

  async cleanup() {
    if (this.browser) {
      await this.browser.close();
    }
  }
}

// 主函数
async function main() {
  const runner = new GAASTestRunner();

  try {
    await runner.init();

    // 登录
    const loginSuccess = await runner.login();
    if (!loginSuccess) {
      console.log('\n❌ 登录失败，测试终止');
      await runner.cleanup();
      process.exit(1);
    }

    // 测试所有页面
    await runner.testAllPages();

    // 生成报告
    const report = runner.generateReport();
    console.log(report);

    // 保存报告到文件
    const fs = require('fs');
    const reportPath = '/tmp/gaas-test-report.txt';
    fs.writeFileSync(reportPath, report);
    console.log(`\n📄 完整报告已保存到: ${reportPath}`);

    // 返回退出码
    const failed = runner.results.filter(r => r.status === 'FAIL' || r.status === 'ERROR').length;
    await runner.cleanup();
    process.exit(failed > 0 ? 1 : 0);

  } catch (error) {
    console.error(`\n❌ 测试执行出错: ${error.message}`);
    console.error(error.stack);
    await runner.cleanup();
    process.exit(1);
  }
}

main();
