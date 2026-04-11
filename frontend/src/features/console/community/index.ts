/**
 * Community 模块入口
 * GAAS Platform 社区系统
 * 参考: Mattermost 架构设计
 */

// 类型定义
export * from './types';

// 状态管理
export { useCommunityStore } from './store/communityStore';

// Hooks
export { useWebSocket } from './hooks/useWebSocket';

// 服务
export { communityApi } from './services/communityApi';

// 页面
export { CommunityPage } from './pages/CommunityPage';
export { UserProfilePage } from './pages/UserProfilePage';

// Mattermost 风格组件
export {
  TeamSidebar,
  ChannelSidebar,
  ChannelView,
  Post,
  PostList,
  ReactionBar,
  EmojiPicker,
  ThreadView,
  BotList,
  BotCreateForm,
  FileUpload,
  FilePreview,
  FilePreviewList,
  SearchModal,
  SearchResults,
} from './components';

// 版本信息
export const VERSION = '2.1.0';
export const BUILD_DATE = '2026-03-29';
