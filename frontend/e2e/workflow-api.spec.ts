import { test, expect } from '@playwright/test';

const API_BASE_URL = 'http://localhost:8085/api/v1';

test.describe('Workflow API Integration', () => {
  const userId = 'e2e-test-user';
  let workflowId: string;
  let runId: string;

  test('health check', async ({ request }) => {
    const response = await request.get(`${API_BASE_URL}/health`);
    expect(response.ok()).toBeTruthy();
    const data = await response.json();
    expect(data.status).toBe('ok');
  });

  test('create workflow', async ({ request }) => {
    const response = await request.post(`${API_BASE_URL}/workflows`, {
      headers: { 'X-User-ID': userId },
      data: {
        name: 'E2E Test Workflow',
        description: 'Created by Playwright test',
        nodes: [
          { id: 'start-1', type: 'start', name: 'Start', position: { x: 100, y: 100 } },
          { id: 'end-1', type: 'end', name: 'End', position: { x: 300, y: 100 } }
        ],
        edges: [
          { id: 'e1', source: 'start-1', target: 'end-1' }
        ]
      }
    });
    expect(response.ok()).toBeTruthy();
    const data = await response.json();
    expect(data.code).toBe(0);
    expect(data.data).toHaveProperty('id');
    workflowId = data.data.id;
  });

  test('list workflows', async ({ request }) => {
    const response = await request.get(`${API_BASE_URL}/workflows`, {
      headers: { 'X-User-ID': userId }
    });
    expect(response.ok()).toBeTruthy();
    const data = await response.json();
    expect(data.code).toBe(0);
    expect(Array.isArray(data.data)).toBeTruthy();
    expect(data.meta).toHaveProperty('total');
  });

  test('get workflow', async ({ request }) => {
    const response = await request.get(`${API_BASE_URL}/workflows/${workflowId}`, {
      headers: { 'X-User-ID': userId }
    });
    expect(response.ok()).toBeTruthy();
    const data = await response.json();
    expect(data.code).toBe(0);
    expect(data.data.id).toBe(workflowId);
  });

  test('update workflow', async ({ request }) => {
    const response = await request.put(`${API_BASE_URL}/workflows/${workflowId}`, {
      headers: {
        'X-User-ID': userId,
        'Content-Type': 'application/json'
      },
      data: {
        name: 'Updated E2E Workflow'
      }
    });
    expect(response.ok()).toBeTruthy();
    const data = await response.json();
    expect(data.code).toBe(0);
    expect(data.data.name).toBe('Updated E2E Workflow');
  });

  test('execute workflow', async ({ request }) => {
    const response = await request.post(`${API_BASE_URL}/workflows/${workflowId}/execute`, {
      headers: {
        'X-User-ID': userId,
        'Content-Type': 'application/json'
      },
      data: {
        mode: 'async',
        variables: { test: true }
      }
    });
    expect(response.ok()).toBeTruthy();
    const data = await response.json();
    expect(data.code).toBe(0);
    expect(data.data).toHaveProperty('run_id');
    runId = data.data.run_id;
  });

  test('list workflow runs', async ({ request }) => {
    const response = await request.get(`${API_BASE_URL}/workflows/${workflowId}/runs`, {
      headers: { 'X-User-ID': userId }
    });
    expect(response.ok()).toBeTruthy();
    const data = await response.json();
    expect(data.code).toBe(0);
    expect(Array.isArray(data.data)).toBeTruthy();
  });

  test('get run details', async ({ request }) => {
    const response = await request.get(`${API_BASE_URL}/runs/${runId}`, {
      headers: { 'X-User-ID': userId }
    });
    expect(response.ok()).toBeTruthy();
    const data = await response.json();
    expect(data.code).toBe(0);
    expect(data.data.id).toBe(runId);
  });

  test('get node types', async ({ request }) => {
    const response = await request.get(`${API_BASE_URL}/nodes/types`);
    expect(response.ok()).toBeTruthy();
    const data = await response.json();
    expect(data.code).toBe(0);
    expect(Array.isArray(data.data)).toBeTruthy();
    expect(data.data.length).toBeGreaterThan(0);
  });

  test('validate workflow', async ({ request }) => {
    const response = await request.post(`${API_BASE_URL}/workflows/validate`, {
      headers: { 'Content-Type': 'application/json' },
      data: {
        nodes: [{ id: 'n1', type: 'start', name: 'Start' }],
        edges: []
      }
    });
    expect(response.ok()).toBeTruthy();
    const data = await response.json();
    expect(data.code).toBe(0);
    expect(typeof data.data.valid).toBe('boolean');
  });

  test('delete workflow', async ({ request }) => {
    const response = await request.delete(`${API_BASE_URL}/workflows/${workflowId}`, {
      headers: { 'X-User-ID': userId }
    });
    expect(response.ok()).toBeTruthy();
  });
});
