import React from 'react';
import { Card, CardContent } from '@/components/ui/card';

const ScrollTest: React.FC = () => {
  return (
    <div className="max-h-[300px] overflow-y-auto hide-scrollbar space-y-2 p-4 border border-gray-200 rounded-lg">
      <h3 className="text-lg font-semibold mb-4">滚动测试区域</h3>
      {Array.from({ length: 20 }, (_, i) => (
        <Card key={i} className="p-4">
          <CardContent className="p-2">
            <div className="flex items-center justify-between">
              <div>
                <h4 className="font-medium">测试项目 {i + 1}</h4>
                <p className="text-sm text-gray-600">这是第 {i + 1} 个测试项目，用于验证滚动效果</p>
              </div>
              <div className="text-right">
                <div className="text-sm font-medium">状态: 正常</div>
                <div className="text-xs text-gray-500">ID: {i + 1}</div>
              </div>
            </div>
          </CardContent>
        </Card>
      ))}
    </div>
  );
};

export default ScrollTest;
