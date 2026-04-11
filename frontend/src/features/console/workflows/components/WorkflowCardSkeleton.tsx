import { Card } from '@/components/ui/card';
import { Skeleton } from '@/components/ui/skeleton';

export function WorkflowCardSkeleton() {
  return (
    <Card className="border border-gray-200 rounded-xl p-6">
      <div className="flex items-start justify-between mb-4">
        <div className="flex items-center gap-3 flex-1">
          <Skeleton className="w-12 h-12 rounded-xl" />
          <div className="flex-1 space-y-2">
            <Skeleton className="h-5 w-3/4" />
            <Skeleton className="h-4 w-full" />
          </div>
        </div>
        <Skeleton className="w-16 h-6 rounded-full" />
      </div>

      <div className="flex items-center gap-2 mb-4">
        <Skeleton className="h-6 w-16 rounded" />
        <Skeleton className="h-6 w-20 rounded" />
        <Skeleton className="h-6 w-14 rounded" />
      </div>

      <div className="grid grid-cols-3 gap-4 p-4 bg-gray-50 rounded-lg mb-4">
        <div className="text-center space-y-2">
          <Skeleton className="h-4 w-16 mx-auto" />
          <Skeleton className="h-4 w-20 mx-auto" />
        </div>
        <div className="text-center space-y-2">
          <Skeleton className="h-4 w-16 mx-auto" />
          <Skeleton className="h-4 w-12 mx-auto" />
        </div>
        <div className="text-center space-y-2">
          <Skeleton className="h-4 w-16 mx-auto" />
          <Skeleton className="h-4 w-14 mx-auto" />
        </div>
      </div>

      <div className="flex items-center gap-2">
        <Skeleton className="flex-1 h-9 rounded" />
        <Skeleton className="flex-1 h-9 rounded" />
        <Skeleton className="h-9 w-9 rounded" />
        <Skeleton className="h-9 w-9 rounded" />
      </div>
    </Card>
  );
}
