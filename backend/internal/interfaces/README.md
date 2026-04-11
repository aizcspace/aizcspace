# 模块接口隔离层

本目录定义了 GAAS Platform 各模块之间的接口契约，实现模块解耦。

## 设计原则

1. **接口定义在这里，实现在各模块**
2. **模块间通信只能通过接口**
3. **禁止直接引用其他模块的内部实现**

## 目录结构

```
interfaces/
├── events/              # 事件定义
│   ├── workspace.go    # 工作空间事件
│   ├── billing.go      # 计费事件
│   └── token.go        # 代币事件
├── services/            # 服务接口
│   ├── cliproxy.go     # CLI Proxy 服务接口
│   ├── rag.go          # RAG 服务接口
│   ├── token.go        # 代币服务接口
│   └── billing.go      # 计费服务接口
└── types/               # 共享类型
    ├── workspace.go    # 工作空间类型
    ├── token.go        # 代币类型
    └── common.go       # 通用类型
```

## 使用示例

```go
// workspace 模块使用 cliproxy 接口
package workspace

import "gaas-platform/internal/interfaces/services"

type WorkspaceService struct {
    cliproxyService services.CLIProxyService  // 通过接口依赖
}

func (s *WorkspaceService) CreateWorkspace(ctx context.Context, req CreateRequest) error {
    // 使用接口，不依赖具体实现
    if err := s.cliproxyService.ValidateProvider(ctx, req.ProviderID); err != nil {
        return err
    }
    // ...
}
```
