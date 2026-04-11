# 代码生成工具

本工具用于从统一的 Schema 定义生成多语言代码，确保合约、后端、前端模型的一致性。

## 支持的生成目标

- **Move**: Aptos 智能合约
- **Go**: 后端模型和 DTO
- **TypeScript**: 前端类型定义
- **Protobuf**: 服务间通信

## 目录结构

```
codegen/
├── schemas/           # Schema 定义
│   ├── token.yaml
│   ├── market.yaml
│   └── ...
├── templates/         # 代码模板
│   ├── move/
│   ├── go/
│   ├── typescript/
│   └── proto/
├── generators/        # 生成器实现
│   ├── move.go
│   ├── go.go
│   ├── typescript.go
│   └── proto.go
├── main.go           # 入口
└── README.md
```

## 使用方法

```bash
# 生成所有代码
cd scripts/codegen
go run main.go --all

# 生成特定目标
go run main.go --target=move
go run main.go --target=go
go run main.go --target=typescript

# 生成特定模块
go run main.go --module=token
go run main.go --module=market
```

## Schema 定义格式

```yaml
# schemas/token.yaml
module: token
description: 代币模块

entities:
  - name: TokenInfo
    description: 代币信息
    fields:
      - name: name
        type: string
        description: 代币名称
      - name: symbol
        type: string
        description: 代币符号
      - name: decimals
        type: u8
        description: 小数位数
      - name: total_supply
        type: u64
        description: 总供应量

  - name: TransferEvent
    description: 转账事件
    fields:
      - name: from
        type: address
      - name: to
        type: address
      - name: amount
        type: u64
```
