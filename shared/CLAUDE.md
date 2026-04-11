# GAAS Platform - 共享模块

## 📋 参考项目

本模块参考以下开源项目实现：

### 主要参考
- **gRPC Protobuf**: `../references/grpc/`
  - 核心文件: `examples/protos/` - Protobuf 定义
  - 核心文件: `src/proto/` - 协议定义
  - 用途: 跨语言类型定义、API 规范

- **TypeScript Type Definitions**: `../references/typescript/`
  - 核心文件: `lib/` - 类型定义
  - 核心文件: `lib/lib.d.ts` - 标准库类型
  - 用途: TypeScript 类型系统、类型共享

- **OpenAPI Specification**: `../references/openapi/`
  - 核心文件: `schemas/` - API 规范
  - 核心文件: `examples/` - 示例定义
  - 用途: API 规范定义、文档生成

### 辅助参考
- **JSON Schema**: `../references/json-schema/`
  - 核心文件: `schemas/` - JSON Schema 定义
  - 用途: 数据验证、类型约束

## 架构对比

**gRPC Protobuf 架构**:
```
gRPC Protobuf:
├── Message Definitions (消息定义)
│   ├── Scalar Types (标量类型)
│   │   ├── int32, int64
│   │   ├── string, bytes
│   │   └── bool, float, double
│   ├── Complex Types (复杂类型)
│   │   ├── message (消息)
│   │   ├── enum (枚举)
│   │   ├── oneof (联合)
│   │   └── map (映射)
│   └── Repeated Fields (重复字段)
├── Service Definitions (服务定义)
│   ├── RPC Methods (RPC 方法)
│   ├── Request/Response (请求/响应)
│   └── Streaming (流式)
├── Code Generation (代码生成)
│   ├── Go
│   ├── Python
│   ├── TypeScript
│   └── Java
└── Serialization (序列化)
    ├── Binary Format (二进制格式)
    ├── JSON Format (JSON 格式)
    └── Text Format (文本格式)
```

**TypeScript Type Definitions 架构**:
```
TypeScript Types:
├── Basic Types (基本类型)
│   ├── Primitives (原始类型)
│   │   ├── string, number, boolean
│   │   ├── null, undefined
│   │   └── symbol, bigint
│   ├── Object Types (对象类型)
│   │   ├── interface
│   │   ├── type alias
│   │   └── class
│   └── Array Types (数组类型)
├── Advanced Types (高级类型)
│   ├── Union Types (联合类型)
│   ├── Intersection Types (交叉类型)
│   ├── Generic Types (泛型)
│   ├── Conditional Types (条件类型)
│   └── Mapped Types (映射类型)
├── Type Guards (类型守卫)
│   ├── typeof
│   ├── instanceof
│   └── Custom Guards (自定义守卫)
└── Type Inference (类型推断)
    ├── Contextual Typing (上下文类型)
    ├── Best Common Type (最佳通用类型)
    └── Return Type Inference (返回类型推断)
```

**OpenAPI Specification 架构**:
```
OpenAPI:
├── API Information (API 信息)
│   ├── Title, Version (标题、版本)
│   ├── Description (描述)
│   └── Contact, License (联系、许可)
├── Paths (路径)
│   ├── Operations (操作)
│   │   ├── GET, POST, PUT, DELETE
│   │   ├── Parameters (参数)
│   │   └── Responses (响应)
│   └── Path Parameters (路径参数)
├── Components (组件)
│   ├── Schemas (模式)
│   ├── Parameters (参数)
│   ├── Responses (响应)
│   ├── Request Bodies (请求体)
│   └── Security Schemes (安全方案)
└── Security (安全)
    ├── API Keys (API 密钥)
    ├── OAuth2 (OAuth2)
    └── Bearer Token (Bearer 令牌)
```

**GAAS Shared 适配**:
```
GAAS Shared:
├── Protobuf Definitions - 参考 gRPC
│   ├── Common Messages (通用消息)
│   │   ├── Timestamp (时间戳)
│   │   ├── Pagination (分页)
│   │   ├── Error (错误)
│   │   └── Metadata (元数据)
│   ├── Domain Messages (领域消息)
│   │   ├── Workspace (工作空间)
│   │   ├── Workflow (工作流)
│   │   ├── Model (模型)
│   │   ├── Miner (矿工)
│   │   └── Token (代币)
│   ├── Service Definitions (服务定义)
│   │   ├── WorkspaceService (工作空间服务)
│   │   ├── WorkflowService (工作流服务)
│   │   ├── ModelService (模型服务)
│   │   └── TokenService (代币服务)
│   └── Code Generation (代码生成)
│       ├── Go (后端)
│       ├── TypeScript (前端)
│       └── Python (AI 模块)
├── TypeScript Types - 参考 TypeScript
│   ├── API Types (API 类型)
│   │   ├── Request Types (请求类型)
│   │   ├── Response Types (响应类型)
│   │   └── Error Types (错误类型)
│   ├── Domain Types (领域类型)
│   │   ├── Workspace Types (工作空间类型)
│   │   ├── Workflow Types (工作流类型)
│   │   ├── Model Types (模型类型)
│   │   └── Token Types (代币类型)
│   ├── Utility Types (工具类型)
│   │   ├── Pagination<T> (分页)
│   │   ├── ApiResponse<T> (API 响应)
│   │   ├── AsyncState<T> (异步状态)
│   │   └── FormData<T> (表单数据)
│   └── Type Guards (类型守卫)
│       ├── isWorkspace (是否工作空间)
│       ├── isWorkflow (是否工作流)
│       └── isError (是否错误)
├── OpenAPI Specification - 参考 OpenAPI
│   ├── API Documentation (API 文档)
│   │   ├── openapi.yaml (OpenAPI 规范)
│   │   ├── Swagger UI (Swagger UI)
│   │   └── ReDoc (ReDoc)
│   ├── Schema Definitions (模式定义)
│   │   ├── Request Schemas (请求模式)
│   │   ├── Response Schemas (响应模式)
│   │   └── Error Schemas (错误模式)
│   └── Code Generation (代码生成)
│       ├── Client SDK (客户端 SDK)
│       ├── Server Stubs (服务端存根)
│       └── Documentation (文档)
└── Validation - 参考 JSON Schema
    ├── Schema Validation (模式验证)
    │   ├── Zod (TypeScript)
    │   ├── Validator (Go)
    │   └── Pydantic (Python)
    ├── Runtime Validation (运行时验证)
    │   ├── Request Validation (请求验证)
    │   ├── Response Validation (响应验证)
    │   └── Data Validation (数据验证)
    └── Error Handling (错误处理)
        ├── Validation Errors (验证错误)
        ├── Type Errors (类型错误)
        └── Custom Errors (自定义错误)
```

## 模块职责

共享模块存放前后端共用的资源：
1. Protobuf 定义
2. 共享类型定义
3. API 规范

## 代码示例

参考 `grpc/examples/protos/helloworld.proto:1-50`:
```protobuf
// Protobuf 定义示例（参考 gRPC）
// shared/proto/workspace.proto
syntax = "proto3";

package gaas.workspace;

import "google/protobuf/timestamp.proto";
import "shared/proto/common.proto";

// 工作空间消息（参考 gRPC Message）
message Workspace {
  string id = 1;
  string name = 2;
  string description = 3;
  string owner_id = 4;
  WorkspaceSettings settings = 5;
  repeated CLIConfig cli_configs = 6;
  google.protobuf.Timestamp created_at = 7;
  google.protobuf.Timestamp updated_at = 8;
}

// 工作空间设置（参考 gRPC Nested Message）
message WorkspaceSettings {
  string default_model = 1;
  bool rag_enabled = 2;
  bool mcp_enabled = 3;
  int32 max_tokens = 4;
}

// CLI 配置（参考 gRPC Message）
message CLIConfig {
  string id = 1;
  string provider = 2;  // claude, openai, gemini, etc.
  string name = 3;
  int32 priority = 4;
  int32 weight = 5;
  string auth_id = 6;
  repeated string models = 7;
  bool enabled = 8;
}

// 工作空间服务（参考 gRPC Service）
service WorkspaceService {
  // 创建工作空间
  rpc CreateWorkspace(CreateWorkspaceRequest) returns (CreateWorkspaceResponse);

  // 获取工作空间列表
  rpc ListWorkspaces(ListWorkspacesRequest) returns (ListWorkspacesResponse);

  // 获取工作空间详情
  rpc GetWorkspace(GetWorkspaceRequest) returns (GetWorkspaceResponse);

  // 更新工作空间
  rpc UpdateWorkspace(UpdateWorkspaceRequest) returns (UpdateWorkspaceResponse);

  // 删除工作空间
  rpc DeleteWorkspace(DeleteWorkspaceRequest) returns (DeleteWorkspaceResponse);
}

// 创建工作空间请求（参考 gRPC Request）
message CreateWorkspaceRequest {
  string name = 1;
  string description = 2;
  WorkspaceSettings settings = 3;
}

// 创建工作空间响应（参考 gRPC Response）
message CreateWorkspaceResponse {
  gaas.common.Error error = 1;
  Workspace workspace = 2;
}

// 列表请求（参考 gRPC Pagination）
message ListWorkspacesRequest {
  gaas.common.Pagination pagination = 1;
  string filter = 2;
  string sort = 3;
}

// 列表响应（参考 gRPC Response）
message ListWorkspacesResponse {
  gaas.common.Error error = 1;
  repeated Workspace workspaces = 2;
  gaas.common.Pagination pagination = 3;
}
```

参考 `typescript/lib/lib.es5.d.ts:1-100`:
```typescript
// TypeScript 类型定义示例（参考 TypeScript）
// shared/types/workspace.ts

// 基础类型（参考 TypeScript Interface）
export interface Workspace {
  id: string;
  name: string;
  description?: string;
  ownerId: string;
  settings: WorkspaceSettings;
  cliConfigs: CLIConfig[];
  createdAt: string;
  updatedAt: string;
}

// 嵌套类型（参考 TypeScript Nested Interface）
export interface WorkspaceSettings {
  defaultModel?: string;
  ragEnabled: boolean;
  mcpEnabled: boolean;
  maxTokens?: number;
}

// CLI 配置类型（参考 TypeScript Interface）
export interface CLIConfig {
  id: string;
  provider: CLIProvider;
  name: string;
  priority: number;
  weight: number;
  authId: string;
  models: string[];
  enabled: boolean;
}

// 枚举类型（参考 TypeScript Enum）
export enum CLIProvider {
  Claude = 'claude',
  OpenAI = 'openai',
  Gemini = 'gemini',
  Copilot = 'copilot',
  Cursor = 'cursor',
}

// API 请求类型（参考 TypeScript Generic）
export interface CreateWorkspaceRequest {
  name: string;
  description?: string;
  settings?: Partial<WorkspaceSettings>;
}

// API 响应类型（参考 TypeScript Generic）
export interface ApiResponse<T> {
  code: number;
  message: string;
  data: T | null;
  errors?: ValidationError[];
}

// 分页类型（参考 TypeScript Generic）
export interface Pagination {
  page: number;
  pageSize: number;
  total: number;
}

// 分页响应类型（参考 TypeScript Generic）
export interface PaginatedResponse<T> {
  items: T[];
  pagination: Pagination;
}

// 类型守卫（参考 TypeScript Type Guard）
export function isWorkspace(obj: any): obj is Workspace {
  return (
    typeof obj === 'object' &&
    obj !== null &&
    typeof obj.id === 'string' &&
    typeof obj.name === 'string' &&
    typeof obj.ownerId === 'string' &&
    typeof obj.settings === 'object' &&
    Array.isArray(obj.cliConfigs)
  );
}

// 工具类型（参考 TypeScript Utility Types）
export type PartialWorkspace = Partial<Workspace>;
export type RequiredWorkspace = Required<Workspace>;
export type ReadonlyWorkspace = Readonly<Workspace>;
export type WorkspaceKeys = keyof Workspace;

// 条件类型（参考 TypeScript Conditional Types）
export type AsyncState<T> =
  | { status: 'idle' }
  | { status: 'loading' }
  | { status: 'success'; data: T }
  | { status: 'error'; error: Error };

// 映射类型（参考 TypeScript Mapped Types）
export type WorkspaceFormData = {
  [K in keyof Workspace]?: Workspace[K];
};

// 联合类型（参考 TypeScript Union Types）
export type WorkspaceStatus = 'active' | 'inactive' | 'archived';

// 交叉类型（参考 TypeScript Intersection Types）
export type WorkspaceWithStatus = Workspace & {
  status: WorkspaceStatus;
};
```

## 核心创新

**相比传统共享模块的扩展**:
1. **多语言支持**: Protobuf 自动生成 Go、TypeScript、Python 代码
2. **类型安全**: TypeScript 严格类型检查，减少运行时错误
3. **API 规范**: OpenAPI 自动生成文档和客户端 SDK
4. **运行时验证**: Zod/Validator/Pydantic 运行时类型验证
5. **代码生成**: 自动生成类型定义、API 客户端、文档
6. **版本管理**: Protobuf 向后兼容，支持 API 版本演进
7. **文档同步**: 类型定义即文档，保持同步
8. **跨平台**: 统一的类型系统，前后端一致

## 目录结构

```
shared/
├── proto/              # Protobuf 定义
│   ├── common.proto   # 通用消息
│   ├── workspace.proto # 工作空间
│   ├── workflow.proto  # 工作流
│   ├── cliproxy.proto  # CLI Proxy
│   └── auth.proto      # 认证
└── types/              # 共享类型
    ├── api.ts         # API 类型
    ├── models.ts      # 模型类型
    └── errors.ts      # 错误类型
```

## Protobuf 规范

### 通用消息 - 参考 gRPC
```protobuf
// common.proto
syntax = "proto3";
package gaas.common;

message Timestamp {
  int64 seconds = 1;
  int32 nanos = 2;
}

message Pagination {
  int32 page = 1;
  int32 page_size = 2;
  int64 total = 3;
}

message Error {
  int32 code = 1;
  string message = 2;
  map<string, string> details = 3;
}
```

## 开发要点

1. **类型一致性**
   - 前后端使用相同的类型定义
   - Protobuf 自动生成代码
   - 避免手动同步类型

2. **版本管理**
   - Protobuf 字段编号不可重用
   - 使用 reserved 保留已删除字段
   - 向后兼容的 API 演进

3. **验证策略**
   - 编译时类型检查（TypeScript）
   - 运行时数据验证（Zod/Validator）
   - API 边界验证

### 工作空间消息
```protobuf
// workspace.proto
syntax = "proto3";
package gaas.workspace;

import "common.proto";

message Workspace {
  string id = 1;
  string name = 2;
  string description = 3;
  string owner_id = 4;
  WorkspaceSettings settings = 5;
  repeated CLIConfig cli_configs = 6;
  common.Timestamp created_at = 7;
  common.Timestamp updated_at = 8;
}

message WorkspaceSettings {
  string default_model = 1;
  bool rag_enabled = 2;
  bool mcp_enabled = 3;
  int32 max_tokens = 4;
}

message CLIConfig {
  string id = 1;
  string provider = 2;
  string name = 3;
  int32 priority = 4;
  int32 weight = 5;
  string auth_id = 6;
  repeated string models = 7;
  bool enabled = 8;
}
```

## 共享类型 (TypeScript)

```typescript
// types/api.ts

// 通用响应
export interface ApiResponse<T> {
  code: number;
  message: string;
  data?: T;
}

export interface PagedResponse<T> {
  code: number;
  message: string;
  data: T[];
  meta: {
    page: number;
    pageSize: number;
    total: number;
  };
}

// 错误类型
export interface ApiError {
  code: number;
  message: string;
  details?: Record<string, string>;
}

// 分页参数
export interface PaginationParams {
  page?: number;
  pageSize?: number;
  sortBy?: string;
  sortOrder?: 'asc' | 'desc';
}
```

## 使用方式

### 后端 (Go)
```bash
# 生成 Go 代码
protoc --go_out=. --go-grpc_out=. shared/proto/*.proto
```

### 前端 (TypeScript)
```bash
# 直接导入类型
import type { ApiResponse, PagedResponse } from '@/shared/types/api';
```

## 开发要点

1. **版本管理**
   - Proto 文件版本控制
   - 向后兼容性
   - 变更记录

2. **类型同步**
   - 前后端类型一致
   - 自动生成工具
   - 类型检查
