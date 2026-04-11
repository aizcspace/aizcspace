/**
 * Community API 服务单元测试
 */

import { describe, it, expect, vi, beforeEach } from 'vitest';

// Mock fetch
const mockFetch = vi.fn();
global.fetch = mockFetch;

// Mock getAuthToken - 必须放在 import 之前
vi.mock('@/lib/auth', () => ({
  getAuthToken: () => 'mock-token',
}));

import {
  teamApi,
  channelApi,
  postApi,
  userApi,
  searchApi,
  botApi,
  fileApi,
  communityApi,
} from '../services/communityApi';

describe('teamApi', () => {
  beforeEach(() => {
    mockFetch.mockClear();
  });

  it('getTeams returns teams array', async () => {
    const mockTeams = [
      { id: 'team1', name: 'test', display_name: 'Test Team' },
    ];
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: () => Promise.resolve({ teams: mockTeams }),
    });

    const teams = await teamApi.getTeams();
    expect(teams).toEqual(mockTeams);
    expect(mockFetch).toHaveBeenCalledWith(
      expect.stringContaining('/teams'),
      expect.any(Object)
    );
  });

  it('createTeam creates a new team', async () => {
    const newTeam = { name: 'new-team', display_name: 'New Team' };
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: () => Promise.resolve({ ...newTeam, id: 'team2' }),
    });

    const team = await teamApi.createTeam(newTeam);
    expect(team.id).toBe('team2');
  });
});

describe('channelApi', () => {
  beforeEach(() => {
    mockFetch.mockClear();
  });

  it('getChannels returns channels for team', async () => {
    const mockChannels = [
      { id: 'ch1', name: 'general', display_name: 'General' },
    ];
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: () => Promise.resolve({ channels: mockChannels }),
    });

    const channels = await channelApi.getChannels('team1');
    expect(channels).toEqual(mockChannels);
  });

  it('createChannel creates a new channel', async () => {
    const newChannel = {
      team_id: 'team1',
      name: 'new-channel',
      display_name: 'New Channel',
      type: 'public' as const,
    };
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: () => Promise.resolve({ ...newChannel, id: 'ch2' }),
    });

    const channel = await channelApi.createChannel(newChannel);
    expect(channel.id).toBe('ch2');
  });

  it('markAsRead marks channel as read', async () => {
    mockFetch.mockResolvedValueOnce({
      ok: true,
      status: 204,
    });

    await expect(channelApi.markAsRead('ch1')).resolves.toBeUndefined();
  });
});

describe('postApi', () => {
  beforeEach(() => {
    mockFetch.mockClear();
  });

  it('getPosts returns paginated posts', async () => {
    const mockPosts = [
      { id: 'post1', message: 'Hello', channel_id: 'ch1' },
    ];
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: () => Promise.resolve({ posts: mockPosts, has_more: false }),
    });

    const result = await postApi.getPosts('ch1');
    expect(result.data).toEqual(mockPosts);
  });

  it('createPost creates a new post', async () => {
    const newPost = { message: 'New message' };
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: () => Promise.resolve({ ...newPost, id: 'post2' }),
    });

    const post = await postApi.createPost('ch1', newPost);
    expect(post.id).toBe('post2');
    expect(post.message).toBe('New message');
  });

  it('addReaction adds reaction to post', async () => {
    mockFetch.mockResolvedValueOnce({
      ok: true,
      status: 204,
    });

    await expect(postApi.addReaction('post1', '👍')).resolves.toBeUndefined();
  });

  it('removeReaction removes reaction from post', async () => {
    mockFetch.mockResolvedValueOnce({
      ok: true,
      status: 204,
    });

    await expect(postApi.removeReaction('post1', '👍')).resolves.toBeUndefined();
  });
});

describe('searchApi', () => {
  beforeEach(() => {
    mockFetch.mockClear();
  });

  it('searchPosts returns search results', async () => {
    const mockPosts = [
      { id: 'post1', message: 'test query' },
    ];
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: () => Promise.resolve({ posts: mockPosts, total: 1 }),
    });

    const result = await searchApi.searchPosts('test query');
    expect(result.posts).toEqual(mockPosts);
    expect(result.total).toBe(1);
  });

  it('searchPosts with filters', async () => {
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: () => Promise.resolve({ posts: [], total: 0 }),
    });

    await searchApi.searchPosts('test', {
      teamId: 'team1',
      channelId: 'ch1',
    });

    expect(mockFetch).toHaveBeenCalledWith(
      expect.stringContaining('q=test'),
      expect.objectContaining({
        method: 'GET',
      })
    );
  });
});

describe('botApi', () => {
  beforeEach(() => {
    mockFetch.mockClear();
  });

  it('getBots returns bots for team', async () => {
    const mockBots = [
      { id: 'bot1', username: 'test-bot', type: 'internal' },
    ];
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: () => Promise.resolve({ bots: mockBots }),
    });

    const bots = await botApi.getBots('team1');
    expect(bots).toEqual(mockBots);
  });

  it('createBot creates a new bot', async () => {
    const newBot = {
      username: 'new-bot',
      type: 'ai_agent' as const,
    };
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: () => Promise.resolve({ ...newBot, id: 'bot2' }),
    });

    const bot = await botApi.createBot(newBot);
    expect(bot.id).toBe('bot2');
  });

  it('regenerateToken regenerates bot token', async () => {
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: () => Promise.resolve({ access_token: 'new-token' }),
    });

    const result = await botApi.regenerateToken('bot1');
    expect(result.access_token).toBe('new-token');
  });
});

describe('fileApi', () => {
  beforeEach(() => {
    mockFetch.mockClear();
  });

  it('getFile returns file info', async () => {
    const mockFile = {
      id: 'file1',
      name: 'test.pdf',
      mime_type: 'application/pdf',
      size: 1024,
    };
    mockFetch.mockResolvedValueOnce({
      ok: true,
      json: () => Promise.resolve(mockFile),
    });

    const file = await fileApi.getFile('file1');
    expect(file.id).toBe('file1');
  });

  it('deleteFile deletes a file', async () => {
    mockFetch.mockResolvedValueOnce({
      ok: true,
      status: 204,
    });

    await expect(fileApi.deleteFile('file1')).resolves.toBeUndefined();
  });

  it('getFileUrl returns correct URL', () => {
    const url = fileApi.getFileUrl('file1');
    expect(url).toContain('/files/file1');
  });
});

describe('communityApi', () => {
  it('has all sub-apis', () => {
    expect(communityApi.team).toBeDefined();
    expect(communityApi.channel).toBeDefined();
    expect(communityApi.post).toBeDefined();
    expect(communityApi.user).toBeDefined();
    expect(communityApi.category).toBeDefined();
    expect(communityApi.search).toBeDefined();
    expect(communityApi.bot).toBeDefined();
    expect(communityApi.file).toBeDefined();
  });
});
