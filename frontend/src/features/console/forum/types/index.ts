// Forum types

export interface Post {
  id: string;
  title: string;
  content: string;
  summary: string;
  authorId: string;
  authorName: string;
  authorAvatar: string;
  categoryId: string;
  categoryName: string;
  tags: Tag[];
  status: PostStatus;
  type: PostType;
  isPinned: boolean;
  isEssence: boolean;
  isLocked: boolean;
  viewCount: number;
  likeCount: number;
  commentCount: number;
  favoriteCount: number;
  isLiked: boolean;
  isFavorited: boolean;
  lastCommentAt: string | null;
  publishedAt: string | null;
  createdAt: string;
  updatedAt: string;
}

export type PostStatus = 'draft' | 'published' | 'pending' | 'rejected' | 'deleted';
export type PostType = 'normal' | 'question' | 'share' | 'tutorial' | 'news';

export interface Tag {
  id: string;
  name: string;
  color: string;
  postCount: number;
  createdAt: string;
}

export interface Category {
  id: string;
  name: string;
  description: string;
  icon: string;
  color: string;
  sortOrder: number;
  postCount: number;
  parentId: string | null;
  isVisible: boolean;
  createdAt: string;
}

export interface Comment {
  id: string;
  postId: string;
  parentId: string | null;
  authorId: string;
  authorName: string;
  authorAvatar: string;
  content: string;
  status: CommentStatus;
  likeCount: number;
  dislikeCount: number;
  replyCount: number;
  isAccepted: boolean;
  isLiked: boolean;
  isDisliked: boolean;
  replies?: Comment[];
  mentions: Mention[];
  createdAt: string;
  updatedAt: string;
}

export type CommentStatus = 'normal' | 'pending' | 'approved' | 'rejected' | 'deleted';

export interface Mention {
  id: number;
  commentId: string;
  userId: string;
  userName: string;
  createdAt: string;
}

export interface UserStats {
  userId: string;
  postCount: number;
  commentCount: number;
  likeReceived: number;
  followerCount: number;
  followingCount: number;
  reputationPoints: number;
}

export interface PrivateMessage {
  id: string;
  senderId: string;
  senderName: string;
  receiverId: string;
  content: string;
  isRead: boolean;
  readAt: string | null;
  createdAt: string;
}

export interface Notification {
  id: string;
  type: 'like' | 'comment' | 'follow' | 'mention' | 'system' | 'message';
  title: string;
  content: string;
  targetId: string;
  targetType: string;
  isRead: boolean;
  readAt: string | null;
  createdAt: string;
}

export interface Report {
  id: string;
  reporterId: string;
  targetId: string;
  targetType: 'post' | 'comment' | 'user';
  reason: string;
  description: string;
  status: 'pending' | 'processing' | 'resolved' | 'rejected';
  handlerId: string | null;
  handlerNote: string;
  resolvedAt: string | null;
  createdAt: string;
}

// Request types
export interface CreatePostRequest {
  title: string;
  content: string;
  summary?: string;
  categoryId?: string;
  tags?: string[];
  type?: PostType;
}

export interface UpdatePostRequest {
  title?: string;
  content?: string;
  summary?: string;
  categoryId?: string;
  tags?: string[];
}

export interface CreateCommentRequest {
  postId: string;
  parentId?: string;
  content: string;
}

export interface UpdateCommentRequest {
  content: string;
}

export interface ListPostsRequest {
  page?: number;
  pageSize?: number;
  categoryId?: string;
  tag?: string;
  authorId?: string;
  type?: PostType;
  sortBy?: 'latest' | 'popular' | 'comments';
  keyword?: string;
}

export interface ListCommentsRequest {
  page?: number;
  pageSize?: number;
  postId: string;
  sortBy?: 'latest' | 'oldest' | 'popular';
}

export interface ListPostsResponse {
  posts: Post[];
  total: number;
  page: number;
  pageSize: number;
  totalPages: number;
}

export interface ListCommentsResponse {
  comments: Comment[];
  total: number;
  page: number;
  pageSize: number;
  totalPages: number;
}

// Search
export interface SearchRequest {
  keyword: string;
  type?: 'post' | 'comment' | 'all';
  page?: number;
  pageSize?: number;
}

export interface SearchResponse {
  posts?: Post[];
  comments?: Comment[];
  total: number;
  page: number;
  pageSize: number;
}
