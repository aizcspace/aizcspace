/**
 * Knowledge API 测试脚本
 * 测试知识库管理、文档上传、搜索等功能
 */

const API_BASE_URL = "http://localhost:8085/api/v1";
const USER_ID = 'test-knowledge-user';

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

// 测试 2: 创建知识库
let knowledgeBaseId;
async function testCreateKnowledgeBase() {
  const response = await fetch(`${API_BASE_URL}/knowledge-bases`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'X-User-ID': USER_ID
    },
    body: JSON.stringify({
      name: '测试知识库',
      description: '这是一个用于测试的知识库',
      config: {
        embedding_model: 'text-embedding-3-large',
        chunk_size: 1000,
        chunk_overlap: 200,
        retrieval_top_k: 10,
        similarity_threshold: 0.7,
        rerank_enabled: true,
        vector_db: 'weaviate'
      }
    })
  });
  const data = await response.json();
  if (data.code !== 0) {
    throw new Error(`Create failed: ${data.message}`);
  }
  knowledgeBaseId = data.data.id;
  console.log('  Knowledge Base ID:', knowledgeBaseId);
  console.log('  Name:', data.data.name);
}

// 测试 3: 获取知识库列表
async function testListKnowledgeBases() {
  const response = await fetch(`${API_BASE_URL}/knowledge-bases`, {
    headers: { 'X-User-ID': USER_ID }
  });
  const data = await response.json();
  if (data.code !== 0) {
    throw new Error(`List failed: ${data.message}`);
  }
  console.log('  Total KBs:', data.meta.total);
  console.log('  Page:', data.meta.page);
}

// 测试 4: 获取单个知识库
async function testGetKnowledgeBase() {
  const response = await fetch(`${API_BASE_URL}/knowledge-bases/${knowledgeBaseId}`, {
    headers: { 'X-User-ID': USER_ID }
  });
  const data = await response.json();
  if (data.code !== 0) {
    throw new Error(`Get failed: ${data.message}`);
  }
  console.log('  KB Name:', data.data.name);
  console.log('  Status:', data.data.status);
  console.log('  Config:', JSON.stringify(data.data.config, null, 2));
}

// 测试 5: 更新知识库
async function testUpdateKnowledgeBase() {
  const response = await fetch(`${API_BASE_URL}/knowledge-bases/${knowledgeBaseId}`, {
    method: 'PUT',
    headers: {
      'Content-Type': 'application/json',
      'X-User-ID': USER_ID
    },
    body: JSON.stringify({
      name: '已更新的知识库',
      description: 'Updated description'
    })
  });
  const data = await response.json();
  if (data.code !== 0) {
    throw new Error(`Update failed: ${data.message}`);
  }
  console.log('  Updated Name:', data.data.name);
  console.log('  Updated Description:', data.data.description);
}

// 测试 6: 上传文档
let documentId;
async function testUploadDocument() {
  // 创建一个测试文本文件
  const content = '这是一个测试文档。\n\nGAAS Platform 是一个去中心化 AI 生态平台。\n\n它提供了多种功能，包括：\n1. AI 模型市场\n2. 工作流编排\n3. 知识库管理\n4. 矿工中心\n\n这些功能可以帮助用户更好地使用 AI 技术。';
  const blob = new Blob([content], { type: 'text/plain' });
  const formData = new FormData();
  formData.append('file', blob, 'test-document.txt');

  const response = await fetch(`${API_BASE_URL}/knowledge-bases/${knowledgeBaseId}/documents`, {
    method: 'POST',
    headers: {
      'X-User-ID': USER_ID
    },
    body: formData
  });
  const data = await response.json();
  if (data.code !== 0) {
    throw new Error(`Upload failed: ${data.message}`);
  }
  documentId = data.data.id;
  console.log('  Document ID:', documentId);
  console.log('  Document Name:', data.data.name);
  console.log('  Document Type:', data.data.type);
  console.log('  Document Size:', data.data.size);
}

// 测试 7: 获取文档列表
async function testListDocuments() {
  const response = await fetch(`${API_BASE_URL}/knowledge-bases/${knowledgeBaseId}/documents`, {
    headers: { 'X-User-ID': USER_ID }
  });
  const data = await response.json();
  if (data.code !== 0) {
    throw new Error(`List documents failed: ${data.message}`);
  }
  console.log('  Total Documents:', data.meta.total);
  console.log('  Documents:', data.data.map(d => d.name).join(', '));
}

// 测试 8: 获取单个文档
async function testGetDocument() {
  const response = await fetch(`${API_BASE_URL}/documents/${documentId}`, {
    headers: { 'X-User-ID': USER_ID }
  });
  const data = await response.json();
  if (data.code !== 0) {
    throw new Error(`Get document failed: ${data.message}`);
  }
  console.log('  Document Name:', data.data.name);
  console.log('  Document Status:', data.data.status);
}

// 测试 9: 搜索知识库
async function testSearchKnowledgeBase() {
  const response = await fetch(`${API_BASE_URL}/search`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'X-User-ID': USER_ID
    },
    body: JSON.stringify({
      knowledge_base_id: knowledgeBaseId,
      query: 'GAAS Platform 功能',
      top_k: 5,
      similarity_threshold: 0.5
    })
  });
  const data = await response.json();
  if (data.code !== 0) {
    throw new Error(`Search failed: ${data.message}`);
  }
  console.log('  Query:', data.data.query);
  console.log('  Total Results:', data.data.total);
  console.log('  Latency:', data.data.latency_ms, 'ms');
  console.log('  Results:', data.data.results.length);
}

// 测试 10: 删除文档
async function testDeleteDocument() {
  const response = await fetch(`${API_BASE_URL}/documents/${documentId}`, {
    method: 'DELETE',
    headers: { 'X-User-ID': USER_ID }
  });
  if (!response.ok) {
    const data = await response.json();
    throw new Error(`Delete document failed: ${data.message}`);
  }
  console.log('  Document deleted successfully');
}

// 测试 11: 删除知识库
async function testDeleteKnowledgeBase() {
  const response = await fetch(`${API_BASE_URL}/knowledge-bases/${knowledgeBaseId}`, {
    method: 'DELETE',
    headers: { 'X-User-ID': USER_ID }
  });
  if (!response.ok) {
    const data = await response.json();
    throw new Error(`Delete KB failed: ${data.message}`);
  }
  console.log('  Knowledge Base deleted successfully');
}

// 运行所有测试
async function runTests() {
  console.log('\n========================================');
  console.log('Knowledge API 测试');
  console.log('========================================');
  console.log(`API Base URL: ${API_BASE_URL}`);
  console.log(`User ID: ${USER_ID}`);

  await test('Health Check', testHealth);
  await test('Create Knowledge Base', testCreateKnowledgeBase);
  await test('List Knowledge Bases', testListKnowledgeBases);
  await test('Get Knowledge Base', testGetKnowledgeBase);
  await test('Update Knowledge Base', testUpdateKnowledgeBase);
  await test('Upload Document', testUploadDocument);
  await test('List Documents', testListDocuments);
  await test('Get Document', testGetDocument);
  await test('Search Knowledge Base', testSearchKnowledgeBase);
  await test('Delete Document', testDeleteDocument);
  await test('Delete Knowledge Base', testDeleteKnowledgeBase);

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
