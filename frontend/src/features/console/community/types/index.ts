/**
 * Community 模块类型定义
 * 与后端 Go 模型保持一致，参考 Mattermost 架构设计
 */

// 基础类型
export type Timestamp = number;
export type ID = string;

// ==================== Team (团队/项目) ====================

/**
 * Team - 团队/工作区
 * 对应后端: model.Team
 * 对应 GAAS 的项目概念
 */
export interface Team {
  id: ID;
  name: string;           // URL 友好的名称 (slug)
  display_name: string;   // 显示名称
  displayName?: string;   // camelCase alias
  description?: string;
  type: 'open' | 'invite';
  icon?: string;

  // GAAS Platform 特有
  project_id?: string;
  organization_id: string;

  // 统计
  member_count: number;
  channel_count: number;

  // 关联 (前端用)
  channels?: Channel[];

  // 时间戳 (后端: time.Time -> 前端: number)
  created_at: Timestamp;
  updated_at: Timestamp;
}

/**
 * TeamMember - 团队成员
 * 对应后端: model.TeamMember
 */
export interface TeamMember {
  id: number;
  team_id: ID;
  user_id: ID;
  role: 'admin' | 'moderator' | 'member';
  notify_props: NotifyProps;
  created_at: Timestamp;
  updated_at: Timestamp;
}

/**
 * TeamStats - 团队统计
 * 对应后端: model.TeamStats
 */
export interface TeamStats {
  team_id: ID;
  member_count: number;
  channel_count: number;
  total_posts: number;
  active_users_today: number;
  last_activity_at: Timestamp;
}

// ==================== Channel (频道) ====================

/**
 * Channel - 频道
 * 对应后端: model.Channel
 */
export interface Channel {
  id: ID;
  team_id: ID;
  name: string;           // URL 友好的名称
  display_name: string;   // 显示名称
  displayName?: string;   // camelCase alias
  description?: string;
  type: 'public' | 'private' | 'direct' | 'group';
  purpose?: string;       // general/dev/announcements/ai-workflow

  // 分类
  category_id?: ID;

  // 统计
  member_count: number;
  total_msg_count: number;
  last_post_at?: Timestamp;

  // 未读状态 (前端计算)
  unread_count: number;
  mention_count: number;
  is_favorite: boolean;
  isFavorite?: boolean;   // camelCase alias

  // 时间戳
  created_at: Timestamp;
  updated_at: Timestamp;
}

/**
 * ChannelMember - 频道成员
 * 对应后端: model.ChannelMember
 */
export interface ChannelMember {
  id: number;
  channel_id: ID;
  user_id: ID;
  role: 'admin' | 'moderator' | 'member';
  notify_props: NotifyProps;
  last_viewed_at: Timestamp;
  msg_count: number;      // 上次查看时的消息数
  mention_count: number;
  created_at: Timestamp;
  updated_at: Timestamp;
}

/**
 * ChannelCategory - 频道分类
 * 对应后端: model.ChannelCategory
 */
export interface ChannelCategory {
  id: ID;
  team_id: ID;
  user_id: ID;            // 用户特定的分类
  name: string;
  display_name: string;
  displayName?: string;   // camelCase alias
  type: 'favorites' | 'channels' | 'direct_messages' | 'custom';
  sort_order: number;
  channel_ids: string[];  // 排序后的频道 ID 列表
  channelIds?: string[];  // camelCase alias
  collapsed: boolean;
  muted: boolean;
  created_at: Timestamp;
  updated_at: Timestamp;
}

/**
 * ChannelStats - 频道统计
 * 对应后端: model.ChannelStats
 */
export interface ChannelStats {
  channel_id: ID;
  member_count: number;
  total_messages: number;
  today_messages: number;
  last_post_at: Timestamp;
}

// ==================== Post (消息) ====================

/**
 * Post - 消息/帖子
 * 对应后端: model.Post
 */
export interface Post {
  id: ID;
  channel_id: ID;
  team_id: ID;

  // 内容
  message: string;
  type: 'default' | 'system' | 'bot' | 'command';

  // 线程关系
  root_id?: ID;           // 线程根消息
  rootId?: ID;            // camelCase alias
  parent_id?: ID;         // 直接父消息
  parentId?: ID;          // camelCase alias

  // 作者
  user_id: ID;
  userId?: ID;            // camelCase alias
  author?: User;          // 前端填充，不存储

  // Bot 特有
  bot_id?: ID;

  // 扩展属性
  props?: Record<string, unknown>;

  // 统计
  reply_count: number;
  is_pinned?: boolean;
  last_reply_at?: Timestamp;

  // 关联
  reactions?: Reaction[];
  files?: FileInfo[];

  // 时间戳 (后端: int64 -> 前端: number)
  create_at: Timestamp;
  createAt?: Timestamp;   // camelCase alias
  update_at: Timestamp;
  updateAt?: Timestamp;   // camelCase alias
  edit_at: Timestamp;
  editAt?: Timestamp;     // camelCase alias
}

/**
 * Reaction - 表情反应
 * 对应后端: model.Reaction
 */
export interface Reaction {
  id?: number;
  post_id: ID;
  user_id: ID;
  emoji_name: string;     // :thumbsup: :heart:
  create_at: Timestamp;
}

/**
 * FileInfo - 文件信息
 * 对应后端: model.File
 */
export interface FileInfo {
  id: ID;
  post_id?: ID;
  user_id: ID;

  // 文件信息
  name: string;
  extension: string;
  size: number;
  mime_type: string;

  // 存储
  path: string;
  url: string;

  // 图片特有
  width?: number;
  height?: number;
  has_preview_image: boolean;
  mini_preview?: string;  // Base64 缩略图

  create_at: Timestamp;
}

/**
 * Thread - 线程
 * 对应后端: model.Thread
 */
export interface Thread {
  id: ID;                 // 与 root post id 相同
  channel_id: ID;

  // 统计
  reply_count: number;
  last_reply_at: Timestamp;
  participants: string[]; // 用户 ID 列表

  // 关注状态
  is_following: boolean;
  unread_replies: number;
  last_viewed_at?: Timestamp;

  // 消息列表 (前端用)
  posts?: Post[];
}

// ==================== User (用户) ====================

/**
 * User - 用户
 * 对应后端: model.User
 */
export interface User {
  id: ID;
  username: string;
  email: string;

  // 资料
  nickname?: string;
  first_name?: string;
  firstName?: string;     // camelCase alias
  last_name?: string;
  lastName?: string;      // camelCase alias
  display_name?: string;
  displayName?: string;   // camelCase alias
  avatar?: string;
  bio?: string;
  location?: string;
  website?: string;

  // 社交链接
  social_links?: {
    github?: string;
    twitter?: string;
    linkedin?: string;
  };

  // 状态
  status: 'online' | 'away' | 'dnd' | 'offline';

  // 角色
  role?: 'user' | 'admin' | 'system';

  // Bot 标识
  is_bot: boolean;

  // 统计 (后端计算)
  stats?: {
    posts: number;
    threads: number;
    reactions: number;
    files: number;
  };

  // 时间戳
  create_at: Timestamp;
  createAt?: Timestamp;   // camelCase alias
  update_at: Timestamp;
  updateAt?: Timestamp;   // camelCase alias
  last_activity_at?: Timestamp;
}

/**
 * NotifyProps - 通知设置
 * 对应后端: model.NotifyProps
 */
export interface NotifyProps {
  channel?: 'default' | 'all' | 'mention' | 'none';
  comments?: 'never' | 'root' | 'any';
  desktop?: 'default' | 'all' | 'mention' | 'none';
  email?: 'true' | 'false';
  push?: 'default' | 'all' | 'mention' | 'none';
  mention_keys?: string;
}

// ==================== Bot (机器人) ====================

/**
 * Bot - 机器人账户
 * 对应后端: model.Bot
 */
export interface Bot {
  id: ID;
  owner_id: ID;

  // 基本信息
  username: string;
  display_name?: string;
  description?: string;
  icon_url?: string;

  // 团队
  team_id?: ID;
  default_channel_id?: ID;

  // 类型
  type: 'internal' | 'webhook' | 'slash_command' | 'ai_agent';

  // AI Agent 特有
  ai_agent_id?: ID;
  skills?: string[];

  // Token (仅创建时返回)
  access_token?: string;

  // 权限
  permissions?: string[];

  // 统计
  post_count: number;
  last_post_at?: Timestamp;

  // 状态
  is_active: boolean;

  // 时间戳
  create_at: Timestamp;
  update_at: Timestamp;
}

/**
 * BotStats - Bot 统计
 * 对应后端: model.BotStats
 */
export interface BotStats {
  bot_id: ID;
  post_count: number;
  last_post_at: Timestamp;
  mention_count: number;
}

// ==================== Slash Command (斜杠命令) ====================

/**
 * SlashCommand - 斜杠命令
 * 对应后端: model.SlashCommand
 */
export interface SlashCommand {
  id: ID;
  team_id: ID;
  channel_id?: ID;        // 可选：特定频道

  // 命令配置
  trigger: string;        // /command
  description: string;
  hint?: string;          // 使用提示

  // 回调
  callback_url: string;

  // 权限
  creator_id: ID;
  permissions?: string[];

  // 设置
  auto_complete: boolean;
  auto_complete_hint?: string;

  created_at: Timestamp;
  updated_at: Timestamp;
}

/**
 * SlashCommandRequest - 斜杠命令请求
 * 对应后端: model.SlashCommandRequest
 */
export interface SlashCommandRequest {
  channel_id: ID;
  team_id: ID;
  user_id: ID;
  command: string;
  text: string;
  response_url: string;
  trigger_id: string;
}

/**
 * SlashCommandResponse - 斜杠命令响应
 * 对应后端: model.SlashCommandResponse
 */
export interface SlashCommandResponse {
  response_type: 'ephemeral' | 'in_channel' | 'delayed';
  text: string;
  attachments?: unknown[];
  props?: Record<string, unknown>;
}

// ==================== Webhook ====================

/**
 * IncomingWebhook - 入站 Webhook
 * 对应后端: model.IncomingWebhook
 */
export interface IncomingWebhook {
  id: ID;
  team_id: ID;
  channel_id: ID;
  token: string;
  display_name?: string;
  description?: string;
  creator_id: ID;
  created_at: Timestamp;
  updated_at: Timestamp;
}

/**
 * IncomingWebhookPayload - 入站 Webhook 负载
 * 对应后端: model.IncomingWebhookPayload
 */
export interface IncomingWebhookPayload {
  text: string;
  username?: string;
  icon_url?: string;
  props?: Record<string, unknown>;
  attachments?: unknown[];
}

/**
 * OutgoingWebhook - 出站 Webhook
 * 对应后端: model.OutgoingWebhook
 */
export interface OutgoingWebhook {
  id: ID;
  team_id: ID;
  channel_id: ID;
  trigger_words: string[];
  callback_url: string;
  display_name?: string;
  creator_id: ID;
  created_at: Timestamp;
  updated_at: Timestamp;
}

/**
 * OutgoingWebhookPayload - 出站 Webhook 负载
 * 对应后端: model.OutgoingWebhookPayload
 */
export interface OutgoingWebhookPayload {
  token: string;
  team_id: ID;
  team_domain: string;
  channel_id: ID;
  channel_name: string;
  timestamp: Timestamp;
  user_id: ID;
  user_name: string;
  post_id: ID;
  text: string;
  trigger_word: string;
  file_urls?: string[];
}

// ==================== WebSocket 事件 ====================

export type WebSocketEventType =
  | 'posted'              // 新消息
  | 'post_edited'         // 消息编辑
  | 'post_deleted'        // 消息删除
  | 'channel_viewed'      // 频道已读
  | 'channel_updated'     // 频道更新
  | 'channel_deleted'     // 频道删除
  | 'direct_added'        // 私信添加
  | 'new_user'            // 新用户
  | 'user_added'          // 用户加入
  | 'user_removed'        // 用户离开
  | 'user_updated'        // 用户更新
  | 'status_change'       // 状态变化
  | 'typing'              // 正在输入
  | 'reaction_added'      // 表情添加
  | 'reaction_removed'    // 表情移除
  | 'thread_updated'      // 线程更新
  | 'thread_follow_changed' // 关注状态变化
  | 'preferences_changed' // 偏好设置变化
  | 'hello'               // 连接成功
  | 'disconnect'          // 断开连接
  | 'pong';               // 心跳响应

export interface WebSocketEvent {
  event: WebSocketEventType;
  data: Record<string, unknown>;
  broadcast: {
    omit_users?: Record<string, boolean>;
    user_id?: string;
    channel_id?: string;
    team_id?: string;
  };
  seq: number;
  timestamp: Timestamp;
}

// ==================== 分页和响应类型 ====================

export interface PaginationParams {
  page?: number;
  per_page?: number;
  cursor?: string;
  since?: Timestamp;
  before?: string;        // Post ID
  after?: string;         // Post ID
  [key: string]: unknown;
}

export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  per_page: number;
  has_more: boolean;
  next_cursor?: string;
  prev_cursor?: string;
}

// ==================== 搜索类型 ====================

export interface SearchParams {
  terms: string;
  team_id?: string;
  channel_id?: string;
  is_or_search?: boolean;
  include_deleted_channels?: boolean;
  time_zone_offset?: number;
  page?: number;
  per_page?: number;
}

export interface SearchResult {
  order: string[];        // Post IDs in order
  posts: Record<string, Post>;
  files?: FileInfo[];
  channels?: Record<string, Channel>;
  users?: Record<string, User>;
}

// ==================== 偏好设置 ====================

export interface Preference {
  user_id: ID;
  category: string;
  name: string;
  value: string;
}

export type PreferenceType =
  | 'direct_channel_show'
  | 'group_channel_show'
  | 'favorite_channel'
  | 'sidebar_settings'
  | 'display_settings'
  | 'theme';

// ==================== API 请求/响应类型 ====================

// Team API
export interface CreateTeamRequest {
  name: string;
  display_name: string;
  description?: string;
  type: 'open' | 'invite';
  project_id?: string;
  organization_id: string;
}

export interface UpdateTeamRequest {
  display_name?: string;
  description?: string;
  type?: 'open' | 'invite';
}

// Channel API
export interface CreateChannelRequest {
  team_id: ID;
  name: string;
  display_name: string;
  description?: string;
  type: 'public' | 'private' | 'direct' | 'group';
  purpose?: string;
  category_id?: ID;
}

export interface UpdateChannelRequest {
  display_name?: string;
  description?: string;
  purpose?: string;
}

// Post API
export interface CreatePostRequest {
  channel_id: ID;
  message: string;
  root_id?: ID;
  parent_id?: ID;
  props?: Record<string, unknown>;
}

export interface UpdatePostRequest {
  message: string;
  props?: Record<string, unknown>;
}

export interface PostListResponse {
  posts: Post[];
  total: number;
  has_more: boolean;
  next_cursor?: string;
  prev_cursor?: string;
}

// Bot API
export interface CreateBotRequest {
  team_id?: ID;
  username: string;
  display_name?: string;
  description?: string;
  type: 'internal' | 'webhook' | 'slash_command' | 'ai_agent';
  ai_agent_id?: ID;
  skills?: string[];
  permissions?: string[];
  icon_url?: string;
  default_channel_id?: ID;
}

export interface UpdateBotRequest {
  display_name?: string;
  description?: string;
  skills?: string[];
  permissions?: string[];
  is_active?: boolean;
  icon_url?: string;
  default_channel_id?: ID;
}

// ==================== 类型工具 ====================

/** Partial but required fields */
export type PartialExcept<T, K extends keyof T> = Partial<T> & Required<Pick<T, K>>;

/** Make some fields required */
export type RequireFields<T, K extends keyof T> = T & Required<Pick<T, K>>;

/** Extract array element type */
export type ArrayElement<T> = T extends readonly (infer U)[] ? U : never;
