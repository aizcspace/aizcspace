# Storage - 存储模块

> 版本: v2.0 | 更新: 2026-03-28

## 📋 模块概述

**定位**: 文件存储，MinIO集成

**核心业务**:
1. 文件上传下载
2. 桶管理
3. 访问控制

## 📁 目录结构

```
storage/
├── api/                    # HTTP接口
│   ├── handler.go           # 处理
│   ├── middleware.go        # 权限
│   └── router.go           # 路由
│
├── service/                  # 业务层
│   ├── file.go             # 文件操作
│   ├── bucket.go           # 桶管理
│   └── presign.go         # 预签名URL
│
├── store/                    # 存储层
│   ├── minio.go           # MinIO客户端
│   └── cache.go            # 缓存
│
└── types.go                  # 类型
```

## 📡 API

```yaml
POST   /api/v1/storage/upload       # 上传文件
GET    /api/v1/storage/download/:id # 下载
GET    /api/v1/storage/files      # 文件列表
DELETE /api/v1/storage/files/:id    # 删除
GET    /api/v1/storage/presign    # 预签名URL
```

## 开发任务

- [x] 文件上传下载
- [x] 桶管理
- [x] 预签名URL
- [ ] CDN集成
- [ ] 缩略图
