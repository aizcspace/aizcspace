import { apiClient } from './api';

export interface RuntimeSession {
  id: string;
  user_id: string;
  project_id: string;
  runtime_id: string;
  session_id: string;
  url?: string;
  session_api_key?: string;
  status: 'starting' | 'running' | 'stopped' | 'error' | 'expired';
  ttl_minutes: number;
  expires_at?: string;
  created_at: string;
  updated_at: string;
  stopped_at?: string;
}

export interface CreateRuntimeSessionRequest {
  project_id: string;
  template?: {
    image?: string;
    command?: string[];
    args?: string[];
    working_dir?: string;
    environment?: Record<string, string>;
    resource_factor?: number;
    runtime_class?: string;
  };
  ttl_minutes?: number;
}

export interface ExecuteActionRequest {
  action: {
    action: string;
    [key: string]: any;
  };
}

/**
 * 创建运行时会话
 */
export async function createRuntimeSession(
  request: CreateRuntimeSessionRequest,
): Promise<RuntimeSession> {
  const { data } = await apiClient.post<{ session: RuntimeSession }>('/v2/runtime/sessions', request);
  return data.session;
}

/**
 * 获取运行时会话列表
 */
export async function listRuntimeSessions(projectId?: string): Promise<RuntimeSession[]> {
  const params = projectId ? { project_id: projectId } : undefined;
  const { data } = await apiClient.get<{ sessions: RuntimeSession[] }>(
    '/v2/runtime/sessions',
    params,
  );
  return data.sessions || [];
}

/**
 * 获取运行时会话详情
 */
export async function getRuntimeSession(id: string): Promise<RuntimeSession> {
  const { data } = await apiClient.get<{ session: RuntimeSession }>(
    `/v2/runtime/sessions/${id}`,
  );
  return data.session;
}

/**
 * 停止运行时会话
 */
export async function stopRuntimeSession(id: string): Promise<void> {
  await apiClient.post(`/v2/runtime/sessions/${id}/stop`);
}

/**
 * 删除运行时会话
 */
export async function deleteRuntimeSession(id: string): Promise<void> {
  await apiClient.delete(`/v2/runtime/sessions/${id}`);
}

/**
 * 获取 VSCode 连接 token
 */
export async function getVSCodeToken(
  id: string,
): Promise<{ url: string; token: string; expiresAt: string }> {
  const { data } = await apiClient.get<{ url: string; token: string; expiresAt: string }>(
    `/v2/runtime/sessions/${id}/vscode-token`,
  );
  return data;
}

/**
 * 执行动作
 */
export async function executeAction(id: string, action: ExecuteActionRequest): Promise<any> {
  const { data } = await apiClient.post(`/v2/runtime/sessions/${id}/actions`, action);
  return data;
}

/**
 * 延长会话 TTL
 */
export async function extendRuntimeSession(
  id: string,
  ttlMinutes: number,
): Promise<RuntimeSession> {
  const { data } = await apiClient.post<{ session: RuntimeSession }>(
    `/v2/runtime/sessions/${id}/extend`,
    { ttl_minutes: ttlMinutes },
  );
  return data.session;
}

// ========== 文件操作 ==========

export interface FileReadResult {
  type: 'FileReadObservation';
  path: string;
  content: string;
}

export interface FileWriteResult {
  type: 'FileWriteObservation';
  path: string;
  content: string;
}

export interface FileEditResult {
  type: 'FileEditObservation';
  path: string;
  content: string;
  diff?: string;
}

export interface FileListResult {
  files: Array<{
    name: string;
    path: string;
    is_directory: boolean;
    size?: number;
  }>;
}

export async function readFile(
  sessionId: string,
  path: string,
  start?: number,
  end?: number,
): Promise<FileReadResult> {
  const { data } = await apiClient.post<FileReadResult>(
    `/v2/runtime/sessions/${sessionId}/files/read`,
    { path, ...(start !== undefined && { start }), ...(end !== undefined && { end }) },
  );
  return data;
}

export async function writeFile(
  sessionId: string,
  path: string,
  content: string,
  start?: number,
  end?: number,
): Promise<FileWriteResult> {
  const { data } = await apiClient.post<FileWriteResult>(
    `/v2/runtime/sessions/${sessionId}/files/write`,
    { path, content, ...(start !== undefined && { start }), ...(end !== undefined && { end }) },
  );
  return data;
}

export async function editFile(
  sessionId: string,
  path: string,
  oldStr: string,
  newStr: string,
  insertLine?: number,
): Promise<FileEditResult> {
  const { data } = await apiClient.post<FileEditResult>(
    `/v2/runtime/sessions/${sessionId}/files/edit`,
    { path, old_str: oldStr, new_str: newStr, ...(insertLine !== undefined && { insert_line: insertLine }) },
  );
  return data;
}

export async function listFiles(
  sessionId: string,
  path: string = '/',
): Promise<FileListResult> {
  const { data } = await apiClient.post<FileListResult>(
    `/v2/runtime/sessions/${sessionId}/files/list`,
    { path },
  );
  return data;
}

export async function uploadFileToRuntime(
  sessionId: string,
  file: File,
  destination: string,
  recursive: boolean = false,
): Promise<{ filename: string; destination: string; recursive: boolean }> {
  const formData = new FormData();
  formData.append('file', file);

  const { data } = await apiClient.request<{
    filename: string;
    destination: string;
    recursive: boolean;
  }>({
    method: 'POST',
    url: `/v2/runtime/sessions/${sessionId}/files/upload`,
    data: formData,
    params: { destination, recursive },
    headers: {
      'Content-Type': 'multipart/form-data',
    },
  });
  return data;
}

export async function downloadFilesFromRuntime(
  sessionId: string,
  path: string,
): Promise<Blob> {
  const baseURL = (apiClient as any).baseURL || '/api';
  const url = `${baseURL}/v2/runtime/sessions/${sessionId}/files/download?path=${encodeURIComponent(
    path,
  )}`;

  const response = await fetch(url, {
    headers: (apiClient as any).getHeaders?.() || {},
  });

  if (!response.ok) {
    throw new Error(`Failed to download files: ${response.statusText}`);
  }

  return await response.blob();
}

export async function runCommand(
  sessionId: string,
  command: string,
  cwd?: string,
  isStatic: boolean = false,
  hardTimeout?: number,
): Promise<any> {
  const action = {
    action: 'run',
    command,
    ...(cwd && { cwd }),
    ...(isStatic && { is_static: isStatic }),
    ...(hardTimeout && { hard_timeout: hardTimeout }),
  };
  return await executeAction(sessionId, { action });
}

