/**
 * 前端 Workflow API 调用测试
 * 使用 Node.js fetch 模拟前端 API 调用
 */

const API_BASE_URL = 'http://localhost:8085/api/v1';
const USER_ID = 'test-frontend-user';

// 颜色输出
const GREEN = '\x1b[32m';
const RED = '\x1b[31m';
const YELLOW = '\x1b[33m';
const NC = '\x1b[0m';

let testsPassed = 0;
let testsFailed = 0;

async function test(name, fn) {
  try {
    console.log(`\n${YELLOW}Testing: ${name}${NC}`);
    await fn();
    console.log(`${GREEN}✓ PASSED${NC}`);
    testsPassed++;
  } catch (error) {
    console.log(`${RED}✗ FAILED: ${error.message}${NC}`);
    testsFailed++;
  }
}

// 测试 1: 健康检查
async function testHealth() {
  const response = await fetch(`${API_BASE_URL}/health`);
  const data = await response.json();
  if (!data.status || data.status !== 'ok') {
    throw new Error('Health check failed');
  }
  console.log('  Status:', data.status);
}

// 测试 2: 创建工作流
let workflowId;
async function testCreateWorkflow() {
  const response = await fetch(`${API_BASE_URL}/workflows`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'X-User-ID': USER_ID
    },
    body: JSON.stringify({
      name: '前端测试工作流',
      description: '测试前端API调用',
      nodes: [
        { id: 'start-1', type: 'start', name: '开始', position: { x: 100, y: 100 } },
        { id: 'llm-1', type: 'llm', name: 'AI处理', position: { x: 300, y: 100 }, config: { model: 'gpt-4o-mini' } },
        { id: 'end-1', type: 'end', name: '结束', position: { x: 500, y: 100 } }
      ],
      edges: [
        { id: 'e1', source: 'start-1', target: 'llm-1' },
        { id: 'e2', source: 'llm-1', target: 'end-1' }
      ],
      tags: ['frontend-test']
    })
  });
  const data = await response.json();
  if (data.code !== 0) {
    throw new Error(`Create failed: ${data.message}`);
  }
  workflowId = data.data.id;
  console.log('  Workflow ID:', workflowId);
}

// 测试 3: 获取工作流列表
async function testListWorkflows() {
  const response = await fetch(`${API_BASE_URL}/workflows`, {
    headers: { 'X-User-ID': USER_ID }
  });
  const data = await response.json();
  if (data.code !== 0) {
    throw new Error(`List failed: ${data.message}`);
  }
  console.log('  Total workflows:', data.meta?.total || data.data?.length);
}

// 测试 4: 获取单个工作流
async function testGetWorkflow() {
  const response = await fetch(`${API_BASE_URL}/workflows/${workflowId}`, {
    headers: { 'X-User-ID': USER_ID }
  });
  const data = await response.json();
  if (data.code !== 0) {
    throw new Error(`Get failed: ${data.message}`);
  }
  console.log('  Workflow name:', data.data.name);
}

// 测试 5: 更新工作流
async function testUpdateWorkflow() {
  const response = await fetch(`${API_BASE_URL}/workflows/${workflowId}`, {
    method: 'PUT',
    headers: {
      'Content-Type': 'application/json',
      'X-User-ID': USER_ID
    },
    body: JSON.stringify({
      name: '已更新的工作流',
      description: 'Updated from frontend test'
    })
  });
  const data = await response.json();
  if (data.code !== 0) {
    throw new Error(`Update failed: ${data.message}`);
  }
  console.log('  Updated name:', data.data.name);
}

// 测试 6: 执行工作流
let runId;
async function testExecuteWorkflow() {
  const response = await fetch(`${API_BASE_URL}/workflows/${workflowId}/execute`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'X-User-ID': USER_ID
    },
    body: JSON.stringify({
      mode: 'async',
      variables: { input: 'test from frontend' }
    })
  });
  const data = await response.json();
  if (data.code !== 0) {
    throw new Error(`Execute failed: ${data.message}`);
  }
  runId = data.data.run_id;
  console.log('  Run ID:', runId);
  console.log('  Status:', data.data.status);
}

// 测试 7: 获取执行历史
async function testListRuns() {
  const response = await fetch(`${API_BASE_URL}/workflows/${workflowId}/runs`, {
    headers: { 'X-User-ID': USER_ID }
  });
  const data = await response.json();
  if (data.code !== 0) {
    throw new Error(`List runs failed: ${data.message}`);
  }
  console.log('  Total runs:', data.meta?.total || data.data?.length);
}

// 测试 8: 获取执行详情
async function testGetRun() {
  const response = await fetch(`${API_BASE_URL}/runs/${runId}`, {
    headers: { 'X-User-ID': USER_ID }
  });
  const data = await response.json();
  if (data.code !== 0) {
    throw new Error(`Get run failed: ${data.message}`);
  }
  console.log('  Run status:', data.data.status);
}

// 测试 9: 获取节点类型
async function testGetNodeTypes() {
  const response = await fetch(`${API_BASE_URL}/nodes/types`);
  const data = await response.json();
  if (data.code !== 0) {
    throw new Error(`Get node types failed: ${data.message}`);
  }
  console.log('  Categories:', data.data.length);
}

// 测试 10: 验证工作流
async function testValidateWorkflow() {
  const response = await fetch(`${API_BASE_URL}/workflows/validate`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      nodes: [
        { id: 'n1', type: 'start', name: 'Start' }
      ],
      edges: []
    })
  });
  const data = await response.json();
  if (data.code !== 0) {
    throw new Error(`Validate failed: ${data.message}`);
  }
  console.log('  Valid:', data.data.valid);
}

// 运行所有测试
async function runTests() {
  console.log('\n========================================');
  console.log('前端 Workflow API 调用测试');
  console.log('========================================');
  console.log(`API Base URL: ${API_BASE_URL}`);
  console.log(`User ID: ${USER_ID}`);

  await test('Health Check', testHealth);
  await test('Create Workflow', testCreateWorkflow);
  await test('List Workflows', testListWorkflows);
  await test('Get Workflow', testGetWorkflow);
  await test('Update Workflow', testUpdateWorkflow);
  await test('Execute Workflow', testExecuteWorkflow);
  await test('List Workflow Runs', testListRuns);
  await test('Get Run Details', testGetRun);
  await test('Get Node Types', testGetNodeTypes);
  await test('Validate Workflow', testValidateWorkflow);

  console.log('\n========================================');
  console.log('测试总结');
  console.log('========================================');
  console.log(`${GREEN}通过: ${testsPassed}${NC}`);
  console.log(`${RED}失败: ${testsFailed}${NC}`);

  if (testsFailed === 0) {
    console.log(`\n${GREEN}所有测试通过!${NC}`);
    process.exit(0);
  } else {
    console.log(`\n${RED}部分测试失败${NC}`);
    process.exit(1);
  }
}

runTests().catch(error => {
  console.error('Test runner error:', error);
  process.exit(1);
});
