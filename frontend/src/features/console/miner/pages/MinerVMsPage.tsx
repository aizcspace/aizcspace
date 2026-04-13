import React from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { Server, ArrowRight, AlertTriangle, Container } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle, CardDescription } from '@/components/ui/card';
import { MinerLayout } from '../components/MinerLayout';

export default function MinerVMsPage() {
  const navigation = useNavigationAdapter();

  return (
    <MinerLayout>
      <div className="w-full p-6">
        <Card className="max-w-2xl mx-auto mt-12 border-yellow-500/30">
          <CardHeader className="text-center">
            <div className="mx-auto w-16 h-16 rounded-full bg-yellow-500/10 flex items-center justify-center mb-4">
              <AlertTriangle className="w-8 h-8 text-yellow-500" />
            </div>
            <CardTitle className="text-2xl">VM 管理已下线</CardTitle>
            <CardDescription className="text-base">
              我们已将 GPU 模型部署功能迁移到全新的 POD 管理系统
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-6">
            <div className="bg-muted/50 rounded-lg p-4 space-y-3">
              <div className="flex items-start gap-3">
                <Container className="w-5 h-5 text-primary mt-0.5" />
                <div>
                  <p className="font-medium">POD 管理更灵活</p>
                  <p className="text-sm text-muted-foreground">
                    支持自定义 CPU/内存资源配置，按需计费
                  </p>
                </div>
              </div>
              <div className="flex items-start gap-3">
                <Server className="w-5 h-5 text-primary mt-0.5" />
                <div>
                  <p className="font-medium">流量套餐一体化</p>
                  <p className="text-sm text-muted-foreground">
                    订阅流量套餐后即可创建 POD，简化使用流程
                  </p>
                </div>
              </div>
            </div>

            <div className="flex flex-col sm:flex-row gap-3 justify-center">
              <Button onClick={() => navigation.push('/console/miner/pods')}>
                <Container className="w-4 h-4 mr-2" />
                前往 POD 管理
                <ArrowRight className="w-4 h-4 ml-2" />
              </Button>
              <Button variant="outline" onClick={() => navigation.push('/console/miner/create-pod')}>
                创建新 POD
              </Button>
            </div>

            <p className="text-center text-xs text-muted-foreground">
              如果您之前创建的 VM 数据需要迁移，请联系平台客服
            </p>
          </CardContent>
        </Card>
      </div>
    </MinerLayout>
  );
}
