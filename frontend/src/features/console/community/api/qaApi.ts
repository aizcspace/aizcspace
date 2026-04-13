import { apiClient } from '@/services/api-simple';

export interface Question {
  id: string;
  title: string;
  content: string;
  author: {
    id: string;
    name: string;
    avatar?: string;
    role: 'user' | 'admin' | 'moderator' | 'expert';
    isVerified: boolean;
    reputation: number;
  };
  tags: string[];
  category: string;
  status: 'open' | 'answered' | 'closed' | 'resolved';
  priority: 'low' | 'medium' | 'high' | 'urgent';
  views: number;
  answers: number;
  likes: number;
  isAccepted: boolean;
  createdAt: string;
  updatedAt: string;
  lastActivity: string;
  acceptedAnswerId?: string;
}

export interface Answer {
  id: string;
  questionId: string;
  content: string;
  author: {
    id: string;
    name: string;
    avatar?: string;
    role: 'user' | 'admin' | 'moderator' | 'expert';
    isVerified: boolean;
    reputation: number;
  };
  likes: number;
  isAccepted: boolean;
  createdAt: string;
  updatedAt: string;
}

// 获取问题列表
export async function getQuestions(params?: {
  status?: string;
  category?: string;
  priority?: string;
  sortBy?: string;
  search?: string;
  page?: number;
  limit?: number;
}): Promise<{ questions: Question[]; total: number }> {
  const response = await apiClient.get<{ questions: Question[]; total: number }>('/v2/community/questions', params);
  return response || { questions: [], total: 0 };
}

// 创建问题
export async function createQuestion(data: {
  title: string;
  content: string;
  category: string;
  tags: string[];
  priority?: string;
}): Promise<{ id: string }> {
  const response = await apiClient.post<{ id: string }>('/v2/community/questions', data);
  return response;
}

// 获取问题详情
export async function getQuestion(id: string): Promise<Question> {
  const response = await apiClient.get<Question>(`/v2/community/questions/${id}`);
  return response;
}

// 获取问题的答案列表
export async function getAnswers(questionId: string, params?: {
  sortBy?: string;
  page?: number;
  limit?: number;
}): Promise<{ answers: Answer[]; total: number }> {
  const response = await apiClient.get<{ answers: Answer[]; total: number }>(`/v2/community/questions/${questionId}/answers`, params);
  return response || { answers: [], total: 0 };
}

// 创建答案
export async function createAnswer(questionId: string, content: string): Promise<{ id: string }> {
  const response = await apiClient.post<{ id: string }>(`/v2/community/questions/${questionId}/answers`, { content });
  return response;
}

// 点赞问题
export async function likeQuestion(id: string): Promise<void> {
  await apiClient.post(`/v2/community/questions/${id}/like`, undefined);
}

// 点赞答案
export async function likeAnswer(answerId: string): Promise<void> {
  await apiClient.post(`/v2/community/answers/${answerId}/like`, undefined);
}

// 接受答案
export async function acceptAnswer(questionId: string, answerId: string): Promise<void> {
  await apiClient.post(`/v2/community/questions/${questionId}/accept`, { answerId });
}
