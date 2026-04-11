import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { Skeleton } from "@/components/ui/skeleton";

export function TestPage() {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ['tests'],
    queryFn: async () => {
      const response = await apiClient.get('/v2/tests');
      return response.data;
    }
  });

  console.log('TestPage rendering...');

  if (isLoading) {
    return (
      <div className="space-y-4 p-6">
        <Skeleton className="h-8 w-[250px]" />
        <Skeleton className="h-4 w-full" />
        <Skeleton className="h-4 w-full" />
        <Skeleton className="h-4 w-3/4" />
      </div>
    );
  }

  if (error) {
    return (
      <div className="flex items-center justify-center min-h-screen">
        <div className="text-center">
          <p className="text-red-500 text-lg mb-4">加载失败</p>
          <p className="text-gray-600">{error.message}</p>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-gray-50 flex items-center justify-center">
      <div className="text-center">
        <h1 className="text-4xl font-bold text-gray-900 mb-4">
          测试页面
        </h1>
        <p className="text-gray-600 mb-8">
          如果你看到这个页面，说明React渲染正常
        </p>
        <div className="bg-white p-6 rounded-lg shadow-md">
          <h2 className="text-xl font-semibold mb-4">
            当前时间
          </h2>
          <p className="text-lg">
            {new Date().toLocaleString('zh-CN')}
          </p>
        </div>
      </div>
    </div>
  );
}
