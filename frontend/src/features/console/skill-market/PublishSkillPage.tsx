/**
 * 发布 Skill 页面
 */

import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import { useState } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Loader2, CheckCircle } from 'lucide-react';
import { createSkill } from './adapters/skillApi';

export function PublishSkillPage() {
  const navigation = useNavigationAdapter();
  const [loading, setLoading] = useState(false);
  const [success, setSuccess] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // 基本信息
  const [name, setName] = useState('');
  const [brief, setBrief] = useState('');
  const [description, setDescription] = useState('');
  const [category, setCategory] = useState('');
  const [tags, setTags] = useState('');
  const [logoUrl, setLogoUrl] = useState('');
  const [pricingType, setPricingType] = useState('free');

  // Manifest
  const [skillCode, setSkillCode] = useState('');
  const [version, setVersion] = useState('1.0.0');
  const [entryPoint, setEntryPoint] = useState('');
  const [runtime, setRuntime] = useState('python');
  const [permissions, setPermissions] = useState('');
  const [dependencies, setDependencies] = useState('{}');

  const handleSubmit = async () => {
    setLoading(true);
    setError(null);

    try {
      // 验证必填字段
      if (!name || !brief || !skillCode || !entryPoint) {
        throw new Error('请填写所有必填字段');
      }

      // 解析 dependencies
      let deps = {};
      try {
        deps = JSON.parse(dependencies);
      } catch {
        throw new Error('依赖格式必须是有效的 JSON');
      }

      await createSkill({
        name,
        category: category || '其他',
        tags: tags.split(',').map(t => t.trim()).filter(Boolean),
        brief,
        description,
        logoUrl: logoUrl || undefined,
        pricingType,
        skillManifest: {
          skillCode,
          version,
          entryPoint,
          runtime,
          dependencies: deps,
          permissions: permissions.split(',').map(p => p.trim()).filter(Boolean),
        },
      });

      setSuccess(true);
      setTimeout(() => {
        navigation.replace('/console/skill-market');
      }, 2000);
    } catch (err: any) {
      setError(err.message || '发布失败');
    } finally {
      setLoading(false);
    }
  };

  if (success) {  return (
      <Card>
        <CardContent className="flex flex-col items-center justify-center py-12">
          <CheckCircle className="w-16 h-16 text-green-500 mb-4" />
          <h3 className="text-lg font-medium mb-2">Skill 已提交审核</h3>
          <p className="text-muted-foreground mb-4">审核通过后将在市场中显示</p>
          <Button onClick={() => navigation.replace('/console/skill-market')}>
            返回市场
          </Button>
        </CardContent>
      </Card>
    );
  }

  return (
    <div className="space-y-6">
      <div>
        <h2 className="text-2xl font-bold">发布 Skill</h2>
        <p className="text-muted-foreground">创建并发布您的 Skill 到市场</p>
      </div>

      <Tabs defaultValue="basic" className="w-full">
        <TabsList>
          <TabsTrigger value="basic">基本信息</TabsTrigger>
          <TabsTrigger value="manifest">Manifest</TabsTrigger>
          <TabsTrigger value="pricing">定价</TabsTrigger>
        </TabsList>

        <TabsContent value="basic">
          <Card>
            <CardHeader>
              <CardTitle>基本信息</CardTitle>
              <CardDescription>填写 Skill 的基本信息</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div>
                <Label htmlFor="name">Skill 名称 *</Label>
                <Input
                  id="name"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder="输入 Skill 名称"
                />
              </div>

              <div>
                <Label htmlFor="brief">简介 *</Label>
                <Textarea
                  id="brief"
                  value={brief}
                  onChange={(e) => setBrief(e.target.value)}
                  placeholder="简短描述 Skill 的功能"
                  rows={2}
                />
              </div>

              <div>
                <Label htmlFor="description">详细描述</Label>
                <Textarea
                  id="description"
                  value={description}
                  onChange={(e) => setDescription(e.target.value)}
                  placeholder="Markdown 格式，详细介绍 Skill"
                  rows={6}
                />
              </div>

              <div>
                <Label htmlFor="category">分类</Label>
                <Select value={category} onValueChange={setCategory}>
                  <SelectTrigger>
                    <SelectValue placeholder="选择分类" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="数据处理">数据处理</SelectItem>
                    <SelectItem value="文件操作">文件操作</SelectItem>
                    <SelectItem value="网络工具">网络工具</SelectItem>
                    <SelectItem value="AI助手">AI助手</SelectItem>
                    <SelectItem value="自动化">自动化</SelectItem>
                    <SelectItem value="其他">其他</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div>
                <Label htmlFor="tags">标签</Label>
                <Input
                  id="tags"
                  value={tags}
                  onChange={(e) => setTags(e.target.value)}
                  placeholder="用逗号分隔，如: python, automation, api"
                />
              </div>

              <div>
                <Label htmlFor="logoUrl">Logo URL</Label>
                <Input
                  id="logoUrl"
                  value={logoUrl}
                  onChange={(e) => setLogoUrl(e.target.value)}
                  placeholder="https://example.com/logo.png"
                />
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="manifest">
          <Card>
            <CardHeader>
              <CardTitle>Manifest 配置</CardTitle>
              <CardDescription>配置 Skill 的运行信息</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div>
                <Label htmlFor="skillCode">Skill 代码 *</Label>
                <Input
                  id="skillCode"
                  value={skillCode}
                  onChange={(e) => setSkillCode(e.target.value)}
                  placeholder="唯一标识，如: my-awesome-skill"
                />
              </div>

              <div>
                <Label htmlFor="version">版本 *</Label>
                <Input
                  id="version"
                  value={version}
                  onChange={(e) => setVersion(e.target.value)}
                  placeholder="如: 1.0.0"
                />
              </div>

              <div>
                <Label htmlFor="entryPoint">入口文件 *</Label>
                <Input
                  id="entryPoint"
                  value={entryPoint}
                  onChange={(e) => setEntryPoint(e.target.value)}
                  placeholder="如: main.py 或 index.js"
                />
              </div>

              <div>
                <Label htmlFor="runtime">运行时 *</Label>
                <Select value={runtime} onValueChange={setRuntime}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="python">Python</SelectItem>
                    <SelectItem value="node">Node.js</SelectItem>
                    <SelectItem value="bash">Bash</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <div>
                <Label htmlFor="permissions">所需权限</Label>
                <Input
                  id="permissions"
                  value={permissions}
                  onChange={(e) => setPermissions(e.target.value)}
                  placeholder="用逗号分隔，如: file:read, network:fetch"
                />
              </div>

              <div>
                <Label htmlFor="dependencies">依赖 (JSON 格式)</Label>
                <Textarea
                  id="dependencies"
                  value={dependencies}
                  onChange={(e) => setDependencies(e.target.value)}
                  placeholder='{"requests": "^2.28.0", "pandas": "^1.5.0"}'
                  rows={4}
                  className="font-mono text-sm"
                />
              </div>
            </CardContent>
          </Card>
        </TabsContent>

        <TabsContent value="pricing">
          <Card>
            <CardHeader>
              <CardTitle>定价设置</CardTitle>
              <CardDescription>选择 Skill 的定价类型</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div>
                <Label htmlFor="pricingType">定价类型</Label>
                <Select value={pricingType} onValueChange={setPricingType}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="free">免费</SelectItem>
                    <SelectItem value="payg">按使用付费</SelectItem>
                    <SelectItem value="subscription">订阅</SelectItem>
                    <SelectItem value="one_time">一次性付费</SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <Alert>
                <AlertDescription>
                  详细的定价计划将在审核通过后配置
                </AlertDescription>
              </Alert>
            </CardContent>
          </Card>
        </TabsContent>
      </Tabs>

      {error && (
        <Alert variant="destructive">
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}

      <div className="flex justify-end gap-4">
        <Button
          variant="outline"
          onClick={() => navigation.replace('/console/skill-market')}
          disabled={loading}
        >
          取消
        </Button>
        <Button onClick={handleSubmit} disabled={loading}>
          {loading && <Loader2 className="w-4 h-4 mr-2 animate-spin" />}
          提交审核
        </Button>
      </div>
    </div>
  );
}
