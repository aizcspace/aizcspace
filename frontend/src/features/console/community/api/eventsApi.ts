import { apiClient } from '@/services/api-simple';

export interface Event {
  id: string;
  title: string;
  description: string;
  organizer: {
    id: string;
    name: string;
    avatar?: string;
    role: 'user' | 'admin' | 'moderator' | 'organizer';
    isVerified: boolean;
  };
  type: 'webinar' | 'workshop' | 'meetup' | 'conference' | 'hackathon' | 'demo';
  status: 'upcoming' | 'live' | 'ended' | 'cancelled';
  location: {
    type: 'online' | 'offline' | 'hybrid';
    address?: string;
    platform?: string;
    link?: string;
  };
  dateTime: {
    start: string;
    end: string;
    timezone: string;
  };
  capacity: {
    max: number;
    registered: number;
    waiting: number;
  };
  tags: string[];
  imageUrl?: string;
  views: number;
  likes: number;
  isBookmarked: boolean;
  isRegistered: boolean;
  createdAt: string;
  updatedAt: string;
}

// 获取活动列表
export async function getEvents(params?: {
  status?: string;
  type?: string;
  location?: string;
  sortBy?: string;
  search?: string;
  page?: number;
  limit?: number;
}): Promise<{ events: Event[]; total: number }> {
  const response = await apiClient.get<{ events: Event[]; total: number }>('/v2/community/events', params);
  return response || { events: [], total: 0 };
}

// 创建活动
export async function createEvent(data: {
  title: string;
  description: string;
  type: string;
  startTime: string;
  endTime: string;
  location: any;
  capacity?: number;
  tags?: string[];
  imageUrl?: string;
}): Promise<{ id: string }> {
  const response = await apiClient.post<{ id: string }>('/v2/community/events', data);
  return response;
}

// 获取活动详情
export async function getEvent(id: string): Promise<Event> {
  const response = await apiClient.get<Event>(`/v2/community/events/${id}`);
  return response;
}

// 报名活动
export async function registerEvent(id: string): Promise<void> {
  await apiClient.post(`/v2/community/events/${id}/register`, undefined);
}

// 取消报名
export async function unregisterEvent(id: string): Promise<void> {
  await apiClient.delete(`/v2/community/events/${id}/register`);
}

// 点赞活动
export async function likeEvent(id: string): Promise<void> {
  await apiClient.post(`/v2/community/events/${id}/like`, undefined);
}

// 收藏活动
export async function bookmarkEvent(id: string): Promise<void> {
  await apiClient.post(`/v2/community/events/${id}/bookmark`, undefined);
}
