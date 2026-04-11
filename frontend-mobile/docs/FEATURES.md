# GAAS Platform Mobile - 新功能文档

本文档介绍了 GAAS Platform 移动端新增的四大核心功能：推送通知、离线支持、生物识别认证和深度链接。

## 目录

1. [推送通知 (FCM)](#推送通知-fcm)
2. [离线支持](#离线支持)
3. [生物识别认证](#生物识别认证)
4. [深度链接](#深度链接)

---

## 推送通知 (FCM)

### 功能概述

集成 Firebase Cloud Messaging，支持本地通知和远程推送，包括前台、后台和关闭状态下的通知处理。

### 主要功能

- **FCM Token 管理**: 自动获取和管理 FCM Token
- **通知分类**: 支持交易、消息、系统、营销、安全等多种类型
- **通知动作**: 支持查看、回复、批准、拒绝等交互动作
- **角标管理**: 自动更新应用角标
- **深度链接**: 点击通知自动跳转到对应页面

### 使用方法

```tsx
import { useNotifications } from '@hooks';

function MyComponent() {
  const {
    isInitialized,
    hasPermission,
    fcmToken,
    requestPermission,
    scheduleNotification,
    clearAllNotifications,
  } = useNotifications();

  // 请求权限
  const handleRequestPermission = async () => {
    const granted = await requestPermission();
    console.log('Permission granted:', granted);
  };

  // 发送本地通知
  const handleSendNotification = async () => {
    await scheduleNotification(
      '交易成功',
      '您的转账已成功完成',
      { type: 'transaction', screen: 'wallet' },
      null,
      'transaction'
    );
  };

  return (
    // ...
  );
}
```

### 服务 API

```typescript
// 初始化
await notificationService.initialize();

// 请求权限
const granted = await notificationService.requestPermissions();

// 获取 FCM Token
const token = await notificationService.registerForPushNotifications();

// 发送本地通知
const id = await notificationService.scheduleLocalNotification(
  'Title',
  'Body',
  { type: 'transaction', screen: 'wallet' },
  trigger, // 可选，定时触发
  'transaction' // 分类
);

// 取消通知
await notificationService.cancelNotification(id);

// 清除所有通知
await notificationService.clearAllNotifications();

// 设置角标
await notificationService.setBadgeCount(5);
```

---

## 离线支持

### 功能概述

完整的离线支持系统，包括网络状态监听、离线队列、数据缓存和自动同步机制。

### 主要功能

- **网络状态监听**: 实时监控网络连接状态和质量
- **离线队列**: 自动排队离线操作，网络恢复后自动同步
- **数据缓存**: 支持 TTL 和 LRU 策略的持久化缓存
- **冲突解决**: 自动处理数据同步冲突
- **队列管理**: 支持优先级、重试、批量处理

### 使用方法

```tsx
import { useNetwork, useOfflineQueue } from '@hooks';
import { QueueItemType, QueueItemPriority } from '@services';

function MyComponent() {
  // 网络状态
  const { isOnline, quality, waitForOnline } = useNetwork();

  // 离线队列
  const {
    pendingCount,
    isProcessing,
    enqueue,
    processQueue,
    registerProcessor,
  } = useOfflineQueue();

  // 注册处理器
  useEffect(() => {
    registerProcessor(QueueItemType.TRANSACTION, async (item) => {
      // 处理交易
      const result = await submitTransaction(item.data);
      return result;
    });
  }, [registerProcessor]);

  // 添加离线操作
  const handleTransaction = async () => {
    if (!isOnline) {
      // 离线时加入队列
      await enqueue(
        QueueItemType.TRANSACTION,
        { to: '0x...', amount: '100', token: 'APT' },
        QueueItemPriority.HIGH
      );
      Alert.alert('已加入队列', '网络恢复后将自动处理');
    } else {
      // 在线时直接处理
      await submitTransaction(data);
    }
  };

  return (
    // ...
  );
}
```

### 网络服务 API

```typescript
// 初始化
await networkService.initialize();

// 获取网络状态
const state = networkService.getState();
console.log(state.isConnected, state.quality);

// 监听网络变化
const unsubscribe = networkService.addListener((state) => {
  console.log('Network changed:', state);
});

// 等待网络恢复
const online = await networkService.waitForOnline(30000);
```

### 离线队列 API

```typescript
// 初始化
await offlineQueueService.initialize({
  autoSync: true,
  syncOnWifiOnly: false,
  maxRetries: 3,
});

// 注册处理器
offlineQueueService.registerProcessor(
  QueueItemType.TRANSACTION,
  async (item) => {
    // 处理逻辑
    return result;
  }
);

// 添加队列项
const item = await offlineQueueService.enqueue(
  QueueItemType.TRANSACTION,
  { /* data */ },
  QueueItemPriority.HIGH,
  5 // maxRetries
);

// 获取队列项
const items = await offlineQueueService.getItems();
const pendingCount = await offlineQueueService.getPendingCount();

// 处理队列
await offlineQueueService.processQueue();

// 重试失败项
await offlineQueueService.retryItem(itemId);

// 清理队列
await offlineQueueService.clearCompleted();
await offlineQueueService.clearAll();
```

### 缓存服务 API

```typescript
// 初始化
await cacheService.initialize({
  maxSize: 50 * 1024 * 1024, // 50MB
  defaultTTL: 24 * 60 * 60 * 1000, // 24小时
  maxEntries: 1000,
});

// 存储数据
await cacheService.set('user:123', userData, 60 * 60 * 1000); // 1小时TTL

// 获取数据
const data = await cacheService.get('user:123');

// 检查存在
const exists = await cacheService.has('user:123');

// 删除数据
await cacheService.delete('user:123');

// 清除过期数据
const cleared = await cacheService.clearExpired();

// 清除所有
await cacheService.clear();

// 获取统计
const stats = cacheService.getStats();
```

---

## 生物识别认证

### 功能概述

支持 Face ID、Touch ID 和指纹识别，用于保护钱包访问和交易确认。

### 主要功能

- **多生物识别支持**: Face ID (iOS)、Touch ID (iOS)、指纹识别 (Android)
- **场景化认证**: 支持交易确认、钱包访问、应用启动等多种场景
- **灵活配置**: 可独立配置各场景的认证需求
- **备用方案**: 支持密码/设备 PIN 作为备用认证方式

### 使用方法

```tsx
import { useBiometric } from '@hooks';

function MyComponent() {
  const {
    isAvailable,
    isEnrolled,
    isEnabled,
    typeDisplayName,
    enable,
    disable,
    authenticateForTransaction,
    authenticateForWalletAccess,
  } = useBiometric();

  // 启用生物识别
  const handleEnable = async () => {
    const result = await enable({
      requiredForTransactions: true,
      requiredForWalletAccess: true,
    });

    if (result.success) {
      Alert.alert('成功', '生物识别已启用');
    } else {
      Alert.alert('失败', result.error);
    }
  };

  // 交易确认
  const handleConfirmTransaction = async () => {
    const result = await authenticateForTransaction('100', 'APT');

    if (result.success) {
      // 执行交易
      await executeTransaction();
    } else {
      Alert.alert('取消', '交易已取消');
    }
  };

  return (
    // ...
  );
}
```

### 服务 API

```typescript
// 初始化
await biometricService.initialize();

// 检查可用性
const available = await biometricService.isAvailable();
const enrolled = await biometricService.isEnrolled();

// 获取支持的类型
const types = biometricService.getAvailableTypes();
const primaryType = biometricService.getPrimaryType();

// 启用生物识别
const result = await biometricService.enable({
  requiredForTransactions: true,
  requiredForWalletAccess: true,
  requiredForAppLaunch: false,
  fallbackToPasscode: true,
});

// 禁用生物识别
await biometricService.disable();

// 认证
const result = await biometricService.authenticate({
  promptMessage: '确认交易',
  cancelLabel: '取消',
});

// 场景化认证
const result = await biometricService.authenticateForTransaction('100', 'APT');
const result = await biometricService.authenticateForWalletAccess();
const result = await biometricService.authenticateForAppLaunch();

// 获取/更新配置
const config = biometricService.getConfig();
await biometricService.updateConfig({ requiredForTransactions: false });
```

---

## 深度链接

### 功能概述

支持 URL Scheme、iOS Universal Links 和 Android App Links，实现从外部应用或网页跳转到应用内指定页面。

### 主要功能

- **URL Scheme**: `gaas://wallet/send?to=0x...&amount=100`
- **Universal Links**: `https://aizcspace.com/wallet/send?to=0x...`
- **App Links**: Android 原生深度链接支持
- **支付请求**: 生成收款链接分享给他人
- **钱包连接**: 支持 WalletConnect 等协议

### 使用方法

```tsx
import { useDeepLink } from '@hooks';
import { DeepLinkRoute } from '@services';

function MyComponent() {
  const {
    lastDeepLink,
    generateUrl,
    generateWebUrl,
    parseUrl,
    createPaymentRequest,
    openExternalUrl,
  } = useDeepLink();

  // 监听深度链接
  useEffect(() => {
    if (lastDeepLink) {
      console.log('Deep link received:', lastDeepLink);

      // 根据路由导航
      switch (lastDeepLink.route) {
        case DeepLinkRoute.SEND:
          navigation.navigate('Send', lastDeepLink.query);
          break;
        case DeepLinkRoute.WALLET:
          navigation.navigate('Wallet');
          break;
      }
    }
  }, [lastDeepLink]);

  // 生成深度链接
  const handleSharePayment = () => {
    const url = createPaymentRequest(
      '0x123...',
      '100',
      'APT',
      'Payment for services'
    );
    // 分享链接
    Share.share({ url });
  };

  return (
    // ...
  );
}
```

### 服务 API

```typescript
// 初始化
await deepLinkService.initialize();

// 添加监听器
const unsubscribe = deepLinkService.addListener((data) => {
  console.log('Deep link:', data.route, data.params, data.query);
});

// 解析 URL
const parsed = deepLinkService.parseUrl('gaas://wallet/send?to=0x...&amount=100');

// 生成 URL
const url = deepLinkService.generateUrl(
  DeepLinkRoute.SEND,
  {}, // path params
  { to: '0x...', amount: '100', token: 'APT' } // query params
);

// 生成 Web URL (Universal Link)
const webUrl = deepLinkService.generateWebUrl(
  DeepLinkRoute.SEND,
  {},
  { to: '0x...', amount: '100' }
);
// Result: https://aizcspace.com/wallet/send?to=0x...&amount=100

// 创建支付请求
const paymentUrl = deepLinkService.createPaymentRequest(
  '0x123...',
  '100',
  'APT',
  'Payment for services'
);

// 打开外部 URL
const opened = await deepLinkService.openExternalUrl('https://example.com');

// 打开应用设置
await deepLinkService.openAppSettings();
```

### 支持的深度链接格式

```
// URL Scheme
gaas://
gaas://wallet
gaas://wallet/send?to=0x...&amount=100&token=APT
gaas://wallet/receive
gaas://chat?id=123
gaas://settings?section=security

// Universal Links (iOS) / App Links (Android)
https://aizcspace.com/wallet
https://aizcspace.com/wallet/send?to=0x...&amount=100
https://aizcspace.com/chat?id=123
```

---

## 快速开始

### 1. 安装依赖

```bash
cd /home/anzhe/gaas-platform/frontend-mobile
npm install
```

### 2. 配置 ServiceProvider

在应用的根组件中包裹 ServiceProvider：

```tsx
import { ServiceProvider } from '@providers/ServiceProvider';

export default function App() {
  return (
    <ServiceProvider
      config={{
        enableNotifications: true,
        enableBiometric: true,
        cacheConfig: {
          maxSize: 50 * 1024 * 1024,
          defaultTTL: 24 * 60 * 60 * 1000,
        },
        offlineQueueConfig: {
          autoSync: true,
          syncOnWifiOnly: false,
          maxRetries: 3,
        },
      }}
    >
      <NavigationContainer>
        {/* 你的应用内容 */}
      </NavigationContainer>
    </ServiceProvider>
  );
}
```

### 3. 使用 Hooks

```tsx
import {
  useNotifications,
  useNetwork,
  useOfflineQueue,
  useBiometric,
  useDeepLink,
} from '@hooks';

function MyScreen() {
  const { isOnline } = useNetwork();
  const { enqueue } = useOfflineQueue();
  const { authenticateForTransaction } = useBiometric();
  const { scheduleNotification } = useNotifications();

  // 你的业务逻辑
}
```

---

## 配置说明

### iOS 配置 (app.json)

```json
{
  "ios": {
    "infoPlist": {
      "NSFaceIDUsageDescription": "Use Face ID to secure your wallet",
      "NSUserNotificationUsageDescription": "Receive notifications about transactions",
      "UIBackgroundModes": ["remote-notification", "fetch"],
      "CFBundleURLTypes": [
        {
          "CFBundleURLSchemes": ["gaas"]
        }
      ]
    },
    "associatedDomains": ["applinks:aizcspace.com"]
  }
}
```

### Android 配置 (app.json)

```json
{
  "android": {
    "permissions": [
      "USE_BIOMETRIC",
      "USE_FINGERPRINT",
      "POST_NOTIFICATIONS"
    ],
    "intentFilters": [
      {
        "action": "VIEW",
        "data": [
          {
            "scheme": "https",
            "host": "aizcspace.com"
          }
        ],
        "category": ["BROWSABLE", "DEFAULT"]
      },
      {
        "action": "VIEW",
        "data": [{ "scheme": "gaas" }],
        "category": ["BROWSABLE", "DEFAULT"]
      }
    ]
  }
}
```

---

## 注意事项

1. **推送通知**: 需要在 Firebase Console 创建项目并下载配置文件
2. **生物识别**: iOS 需要在真机上测试，模拟器不支持 Face ID/Touch ID
3. **深度链接**: Universal Links 需要在服务器配置 apple-app-site-association 文件
4. **离线队列**: 队列数据存储在 SQLite 中，应用卸载后会丢失
5. **缓存**: 缓存数据有 TTL，过期后自动清理

---

## 故障排除

### 推送通知不工作

- 检查是否在真机上测试
- 确认已请求通知权限
- 检查 Firebase 配置是否正确

### 生物识别不可用

- 确认设备支持生物识别
- 检查是否在系统设置中录入了指纹/面容
- iOS 需要在真机上测试

### 深度链接不跳转

- 检查 URL Scheme 是否正确配置
- 确认 Universal Links/App Links 域名验证通过
- 检查应用是否已安装

### 离线队列不同步

- 检查网络状态
- 确认已注册对应的处理器
- 查看队列项状态是否为 FAILED

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Mobile Team
