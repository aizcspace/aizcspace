# 移动端虚拟手机控制页面

## 模块概述

移动端虚拟手机远程控制界面，用户通过 APP 远程操作边缘服务器上的虚拟手机。

**核心页面**:
- 虚拟手机列表
- 远程控制界面
- 任务配置
- 任务监控

## 页面组件

### 1. 远程控制界面
```typescript
interface VPhoneControlScreen {
    deviceId: string;
    screenStream: MediaStream;  // 实时屏幕流
    onTap: (x: number, y: number) => void;
    onSwipe: (x1: number, y1: number, x2: number, y2: number) => void;
}
```

### 2. 任务配置
```typescript
interface TaskConfigScreen {
    taskType: 'wechat' | 'alipay' | 'shopping';
    onSubmit: (task: AutomationTask) => void;
}

// 自动化任务示例
interface ShoppingTask {
    platform: 'taobao' | 'jd' | 'pinduoduo';
    keyword: string;
    maxPrice: number;
    autoCheckout: boolean;
}
```

## 使用场景

### 场景 1: 淘宝自动购物
```
用户在 APP 配置购物任务
→ AI 边缘服务器接收任务
→ 操作虚拟手机打开淘宝
→ 自动搜索、比价、下单
→ 虚拟手机内的支付宝支付
→ 完成后通知用户
```

### 场景 2: 远程控制
```
用户打开远程控制界面
→ 实时查看虚拟手机屏幕
→ 触摸操作
→ 虚拟手机执行操作
```

---

**最后更新**: 2026-02-12
**维护者**: GAAS Platform Team
**版本**: v1.0.0
