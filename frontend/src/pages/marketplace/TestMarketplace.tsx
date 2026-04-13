import { useState, useEffect } from 'react';
import { marketplaceApi } from '@/services/api';
import type { Resource, SearchFilters } from '@/services/api';

export default function TestMarketplace() {
  const [resources, setResources] = useState<Resource[]>([]);
  const [categories, setCategories] = useState<string[]>([]);
  const [tags, setTags] = useState<string[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedType, setSelectedType] = useState<string>('');

  useEffect(() => {
    loadData();
  }, []);

  const loadData = async () => {
    try {
      setLoading(true);
      setError(null);

      // 并行加载所有数据
      const [resourcesRes, categoriesRes, tagsRes] = await Promise.all([
        marketplaceApi.listResources(),
        marketplaceApi.getCategories(),
        marketplaceApi.getTags(),
      ]);

      setResources((resourcesRes as any).resources || []);
      setCategories(categoriesRes || []);
      setTags(tagsRes || []);
    } catch (err) {
      setError(err instanceof Error ? err.message : '加载失败');
    } finally {
      setLoading(false);
    }
  };

  const handleSearch = async () => {
    if (!searchQuery.trim()) {
      loadData();
      return;
    }

    try {
      setLoading(true);
      const filters: SearchFilters = selectedType ? { type: selectedType as any } : {};
      const result = await marketplaceApi.searchResources(searchQuery, filters);
      setResources(result.resources || []);
    } catch (err) {
      setError(err instanceof Error ? err.message : '搜索失败');
    } finally {
      setLoading(false);
    }
  };

  const loadTrending = async () => {
    try {
      setLoading(true);
      const result = await marketplaceApi.getTrending();
      setResources((result as any).data || []);
    } catch (err) {
      setError(err instanceof Error ? err.message : '加载失败');
    } finally {
      setLoading(false);
    }
  };

  const loadNewArrivals = async () => {
    try {
      setLoading(true);
      const result = await marketplaceApi.getNewArrivals();
      setResources((result as any).data || []);
    } catch (err) {
      setError(err instanceof Error ? err.message : '加载失败');
    } finally {
      setLoading(false);
    }
  };

  const loadFeatured = async () => {
    try {
      setLoading(true);
      const result = await marketplaceApi.getFeatured();
      setResources((result as any).data || []);
    } catch (err) {
      setError(err instanceof Error ? err.message : '加载失败');
    } finally {
      setLoading(false);
    }
  };

  if (loading) {
    return (
      <div className="p-8">
        <div className="text-center">加载中...</div>
      </div>
    );
  }

  return (
    <div className="p-8 max-w-6xl mx-auto">
      <h1 className="text-3xl font-bold mb-6">Marketplace API 测试</h1>

      {error && (
        <div className="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded mb-4">
          错误: {error}
        </div>
      )}

      {/* 搜索栏 */}
      <div className="mb-6 flex gap-4">
        <input
          type="text"
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          placeholder="搜索资源..."
          className="flex-1 px-4 py-2 border rounded"
        />
        <select
          value={selectedType}
          onChange={(e) => setSelectedType(e.target.value)}
          className="px-4 py-2 border rounded"
        >
          <option value="">所有类型</option>
          <option value="ai-model">AI Model</option>
          <option value="api">API</option>
          <option value="mcp">MCP</option>
          <option value="skill">Skill</option>
          <option value="cli">CLI</option>
          <option value="talent">Talent</option>
          <option value="recipe">Recipe</option>
        </select>
        <button
          onClick={handleSearch}
          className="px-6 py-2 bg-blue-500 text-white rounded hover:bg-blue-600"
        >
          搜索
        </button>
        <button
          onClick={loadData}
          className="px-6 py-2 bg-gray-500 text-white rounded hover:bg-gray-600"
        >
          刷新
        </button>
      </div>

      {/* 快捷操作 */}
      <div className="mb-6 flex gap-4">
        <button
          onClick={loadTrending}
          className="px-4 py-2 bg-orange-500 text-white rounded hover:bg-orange-600"
        >
          热门资源
        </button>
        <button
          onClick={loadNewArrivals}
          className="px-4 py-2 bg-green-500 text-white rounded hover:bg-green-600"
        >
          新上架
        </button>
        <button
          onClick={loadFeatured}
          className="px-4 py-2 bg-purple-500 text-white rounded hover:bg-purple-600"
        >
          精选资源
        </button>
      </div>

      {/* 分类和标签 */}
      <div className="grid grid-cols-2 gap-6 mb-6">
        <div className="border rounded p-4">
          <h3 className="font-semibold mb-2">分类 ({categories.length})</h3>
          <div className="flex flex-wrap gap-2">
            {categories.map((cat) => (
              <span key={cat} className="px-3 py-1 bg-blue-100 text-blue-800 rounded-full text-sm">
                {cat}
              </span>
            ))}
          </div>
        </div>

        <div className="border rounded p-4">
          <h3 className="font-semibold mb-2">标签 ({tags.length})</h3>
          <div className="flex flex-wrap gap-2">
            {tags.map((tag) => (
              <span key={tag} className="px-3 py-1 bg-gray-100 text-gray-800 rounded-full text-sm">
                {tag}
              </span>
            ))}
          </div>
        </div>
      </div>

      {/* 资源列表 */}
      <div className="border rounded p-4">
        <h3 className="font-semibold mb-4">资源列表 ({resources.length})</h3>
        {resources.length === 0 ? (
          <div className="text-gray-500 text-center py-8">
            暂无资源
          </div>
        ) : (
          <div className="space-y-4">
            {resources.map((resource) => (
              <div key={resource.id} className="border rounded p-4 hover:shadow-md">
                <div className="flex justify-between items-start">
                  <div>
                    <h4 className="font-medium text-lg">{resource.name}</h4>
                    <p className="text-gray-600 text-sm mt-1">{resource.short_desc || resource.description}</p>
                    <div className="flex gap-2 mt-2">
                      <span className="px-2 py-1 bg-blue-100 text-blue-800 rounded text-xs">
                        {resource.type}
                      </span>
                      <span className="px-2 py-1 bg-green-100 text-green-800 rounded text-xs">
                        {resource.price_model}
                      </span>
                      {resource.price > 0 && (
                        <span className="px-2 py-1 bg-yellow-100 text-yellow-800 rounded text-xs">
                          {resource.price} AIZC
                        </span>
                      )}
                    </div>
                  </div>
                  <div className="text-right text-sm text-gray-500">
                    <div>评分: {resource.rating || 0}</div>
                    <div>下载: {resource.downloads || 0}</div>
                    <div>浏览: {resource.views || 0}</div>
                  </div>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      {/* API 信息 */}
      <div className="mt-6 p-4 bg-gray-50 rounded text-sm text-gray-600">
        <h4 className="font-semibold mb-2">API 配置信息</h4>
        <div>API Base URL: {import.meta.env.VITE_API_URL || 'http://localhost:8084/api/v1'}</div>
        <div>最后更新: {new Date().toLocaleString()}</div>
      </div>
    </div>
  );
}
