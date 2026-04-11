import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import React from 'react';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import { Button } from '@/components/ui/button';
import { FileText, AlertCircle, Mail, Download } from 'lucide-react';

/**
 * 服务条款页面
 */
export default function TermsOfServicePage() {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ['termsofservices'],
    queryFn: async () => {
      const response = await apiClient.get('/v2/termsofservices');
      return response.data;
    }
  });

  const lastUpdated = '2025-12-30';

  const handleDownloadPDF = () => {
    alert('PDF下载功能即将推出');
  };

  
  if (isLoading)  {
    return (
      <div className="space-y-4 p-6">
        <Skeleton className="h-8 w-[250px]" />
        <Skeleton className="h-4 w-full" />
        <Skeleton className="h-4 w-full" />
        <Skeleton className="h-4 w-3/4" />
      </div>
    );
  }


  return (
    <div className="container mx-auto py-8 px-4 max-w-5xl">
      {/* 页眉 */}
      <div className="mb-8">
        <h1 className="text-4xl font-bold mb-2">服务条款</h1>
        <p className="text-muted-foreground">
          最后更新: {lastUpdated} | 生效日期: {lastUpdated}
        </p>
        <div className="flex gap-2 mt-4">
          <Button variant="outline" size="sm" onClick={handleDownloadPDF}>
            <Download className="w-4 h-4 mr-2" />
            下载PDF
          </Button>
        </div>
      </div>

      {/* 重要提示 */}
      <Card className="mb-6 border-amber-200 bg-amber-50">
        <CardContent className="pt-6">
          <div className="flex gap-3">
            <AlertCircle className="w-5 h-5 text-amber-600 flex-shrink-0 mt-0.5" />
            <div>
              <h3 className="font-semibold text-amber-900 mb-2">重要提示</h3>
              <p className="text-sm text-amber-800">
                请您仔细阅读本服务条款。使用我们的服务即表示您同意遵守本条款。
                如您不同意本条款的任何内容,请勿使用我们的服务。
              </p>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* 内容 */}
      <Card className="mb-6">
        <CardHeader>
          <CardTitle>1. 服务说明</CardTitle>
        </CardHeader>
        <CardContent>
          <p className="text-muted-foreground">
            AI Innovation Hub提供基于AI的工作流自动化、知识库管理、模型集成等服务。
            我们保留随时修改或中断服务的权利。
          </p>
        </CardContent>
      </Card>

      <Card className="mb-6">
        <CardHeader>
          <CardTitle>2. 用户责任</CardTitle>
        </CardHeader>
        <CardContent>
          <ul className="list-disc list-inside space-y-2 text-muted-foreground">
            <li>您需提供真实、准确的注册信息</li>
            <li>您需妥善保管账户凭证</li>
            <li>您对账户下的所有活动负责</li>
            <li>您不得违反任何适用法律法规</li>
            <li>您不得滥用或破坏服务</li>
          </ul>
        </CardContent>
      </Card>

      <Card className="mb-6">
        <CardHeader>
          <CardTitle>3. 知识产权</CardTitle>
        </CardHeader>
        <CardContent>
          <p className="text-muted-foreground mb-3">
            本平台的所有内容(包括但不限于文本、图形、标识、软件)均受知识产权法保护。
          </p>
          <ul className="list-disc list-inside space-y-2 text-muted-foreground">
            <li>您保留对您上传内容的所有权</li>
            <li>您授予我们使用您内容提供服务的许可</li>
            <li>您不得侵犯他人的知识产权</li>
          </ul>
        </CardContent>
      </Card>

      <Card className="mb-6">
        <CardHeader>
          <CardTitle>4. 隐私保护</CardTitle>
        </CardHeader>
        <CardContent>
          <p className="text-muted-foreground">
            我们重视您的隐私保护。请参阅我们的
            <a href="/privacy" className="text-primary hover:underline mx-1">
              隐私政策
            </a>
            了解我们如何收集、使用和保护您的个人信息。
          </p>
        </CardContent>
      </Card>

      <Card className="mb-6">
        <CardHeader>
          <CardTitle>5. 免责声明</CardTitle>
        </CardHeader>
        <CardContent>
          <ul className="list-disc list-inside space-y-2 text-muted-foreground">
            <li>服务按"现状"提供,不提供任何明示或暗示的保证</li>
            <li>我们不保证服务不中断或无错误</li>
            <li>我们不对因使用服务造成的任何损失负责</li>
            <li>第三方服务由第三方提供,我们不承担责任</li>
          </ul>
        </CardContent>
      </Card>

      {/* 页脚 */}
      <Card className="mt-8">
        <CardContent className="pt-6">
          <div className="text-center">
            <p className="text-sm text-muted-foreground mb-4">
              如您对本服务条款有任何疑问,请联系我们。
            </p>
            <Button variant="outline" asChild>
              <a href="mailto:legal@aiinnovationhub.com">
                <Mail className="w-4 h-4 mr-2" />
                联系我们
              </a>
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
