# 边缘主机管理移动端

移动端边缘主机管理界面。

## 核心功能

### 1. 主机绑定
- 扫描二维码快速绑定
- NFC 近场绑定
- 手动输入主机 ID

### 2. 主机监控
- 实时状态显示
- 推送通知（离线告警）
- 资源使用率图表

### 3. 家庭成员管理
- 添加/删除成员
- 权限配置
- 声纹录入

### 4. API 管理
- 查看 API 列表
- 快速上架/下架
- 收益查看

### 5. 语音交互
- 语音唤醒
- 声纹识别
- 语音命令

## 技术实现

```typescript
// React Native 组件
interface EdgeHostScreen {
  navigation: NavigationProp;
  route: RouteProp;
}

// 主机卡片
const EdgeHostCard: React.FC<{host: EdgeHost}> = ({host}) => (
  <Card>
    <StatusBadge status={host.status} />
    <Text>{host.name}</Text>
    <ResourceChart data={host.hardware} />
  </Card>
);
```

## 页面路由

- `EdgeHostList` - 主机列表
- `EdgeHostDetail` - 主机详情
- `EdgeHostBind` - 绑定主机
- `MemberManage` - 成员管理
- `VoiceprintSetup` - 声纹设置
