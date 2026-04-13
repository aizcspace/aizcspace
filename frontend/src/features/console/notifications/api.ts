/**
 * Notification Center API Service
 * Communicates with /api/v1/notifications backend endpoints
 */

import { apiClient } from '../../../services/api/client';

// ---- Types ----

export type NotificationType =
  | 'info'
  | 'warning'
  | 'success'
  | 'error'
  | 'system'
  | 'billing'
  | 'project'
  | 'security';

export type NotificationPriority = 'low' | 'normal' | 'high' | 'urgent';

export interface Notification {
  id: string;
  user_id: string;
  type: NotificationType;
  title: string;
  content: string;
  read: boolean;
  priority: NotificationPriority;
  category: string;
  action_url?: string | null;
  data: Record<string, unknown>;
  created_at: string;
  read_at?: string | null;
}

export interface NotificationStats {
  total_count: number;
  unread_count: number;
  today_count: number;
  urgent_count: number;
}

export interface ListNotificationsParams {
  page?: number;
  page_size?: number;
  read?: boolean;
  type?: string;
  category?: string;
  priority?: string;
}

export interface ListNotificationsResponse {
  data: Notification[];
  meta: {
    page: number;
    page_size: number;
    total: number;
  };
}

// ---- API Functions ----

const BASE = '/v1/notifications';

/**
 * Fetch a paginated list of notifications for the current user.
 */
export async function fetchNotifications(
  params: ListNotificationsParams = {}
): Promise<ListNotificationsResponse> {
  const res = await apiClient.get<any>(BASE, { params });
  return {
    data: res.data?.data ?? [],
    meta: res.data?.meta ?? { page: 1, page_size: 20, total: 0 },
  };
}

/**
 * Get unread notification count for the current user.
 */
export async function fetchUnreadCount(): Promise<number> {
  const res = await apiClient.get<any>(`${BASE}/unread-count`);
  return res.data?.data?.unread_count ?? 0;
}

/**
 * Get notification statistics (total, unread, today, urgent).
 */
export async function fetchNotificationStats(): Promise<NotificationStats> {
  const res = await apiClient.get<any>(`${BASE}/stats`);
  return (
    res.data?.data ?? {
      total_count: 0,
      unread_count: 0,
      today_count: 0,
      urgent_count: 0,
    }
  );
}

/**
 * Mark a single notification as read.
 */
export async function markNotificationRead(id: string): Promise<void> {
  await apiClient.put(`${BASE}/${id}/read`, {});
}

/**
 * Mark all notifications for the current user as read.
 */
export async function markAllNotificationsRead(): Promise<void> {
  await apiClient.put(`${BASE}/read-all`, {});
}

/**
 * Delete a notification.
 */
export async function deleteNotification(id: string): Promise<void> {
  await apiClient.delete(`${BASE}/${id}`);
}
