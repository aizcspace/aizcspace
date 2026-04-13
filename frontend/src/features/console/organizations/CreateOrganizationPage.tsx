import { useState } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { ArrowLeft, Building2, Globe, Image as ImageIcon, Sparkles } from 'lucide-react';
import { useLanguage } from '../../../context/LanguageContext';
import { Button } from '../../../components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '../../../components/ui/card';
import { Input } from '../../../components/ui/input';
import { Label } from '../../../components/ui/label';
import { Textarea } from '../../../components/ui/textarea';
import { apiClient } from '../../../services/api-simple';
import { useToast } from '@/hooks/use-toast';

export function CreateOrganizationPage() {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const { toast } = useToast();
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [formData, setFormData] = useState({
    name: '',
    description: '',
    website: '',
    logo: ''
  });

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!formData.name.trim()) {
      toast({
        title: isZh ? '错误' : 'Error',
        description: isZh ? '请输入组织名称' : 'Please enter organization name',
        variant: 'destructive'
      });
      return;
    }

    setIsSubmitting(true);
    try {
      const response = await apiClient.request({
        method: 'POST',
        url: '/api/v1/organizations',
        data: formData
      });

      toast({
        title: isZh ? '成功' : 'Success',
        description: isZh ? '组织创建成功' : 'Organization created successfully'
      });

      navigation.replace(`/console/organizations/${response.data.id}`);
    } catch (err) {
      console.error('创建组织失败:', err);
      toast({
        title: isZh ? '错误' : 'Error',
        description: err instanceof Error ? err.message : (isZh ? '创建组织失败' : 'Failed to create organization'),
        variant: 'destructive'
      });
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div className="min-h-screen bg-background p-6">
      <div className="space-y-6">
        {/* 返回按钮 */}
        <Button
          variant="ghost"
          onClick={() => navigation.replace('/console/organizations')}
          className="flex items-center gap-2 text-muted-foreground hover:text-foreground"
        >
          <ArrowLeft className="w-4 h-4" />
          {isZh ? '返回组织列表' : 'Back to Organizations'}
        </Button>

        {/* 页面标题 - 玻璃态效果 */}
        <div className="relative overflow-hidden rounded-2xl bg-gradient-to-br from-primary/90 via-purple-900/90 to-pink-800/90 p-8">
          <div className="absolute inset-0 opacity-20">
            <div className="absolute top-0 left-1/4 w-96 h-96 bg-blue-500/30 rounded-full blur-3xl"></div>
            <div className="absolute bottom-0 right-1/4 w-80 h-80 bg-purple-500/30 rounded-full blur-3xl"></div>
          </div>
          <div className="relative z-10 flex items-center gap-4">
            <div className="w-16 h-16 bg-white/20 rounded-xl flex items-center justify-center shadow-lg">
              <Building2 className="w-8 h-8 text-white" />
            </div>
            <div>
              <h1 className="text-3xl font-bold text-white">
                {isZh ? '创建组织' : 'Create Organization'}
              </h1>
              <p className="text-blue-100 mt-2">
                {isZh ? '创建一个新的组织来管理您的团队和项目' : 'Create a new organization to manage your team and projects'}
              </p>
            </div>
          </div>
        </div>

        {/* 创建表单 - 玻璃态效果 */}
        <Card className="backdrop-blur-md bg-card/80 border-border/50 shadow-lg max-w-2xl">
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-foreground">
              <Sparkles className="w-5 h-5 text-primary" />
              {isZh ? '组织信息' : 'Organization Information'}
            </CardTitle>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleSubmit} className="space-y-6">
              {/* 组织名称 */}
              <div className="space-y-2">
                <Label htmlFor="name" className="text-foreground required">
                  {isZh ? '组织名称' : 'Organization Name'}
                </Label>
                <Input
                  id="name"
                  value={formData.name}
                  onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                  placeholder={isZh ? '输入组织名称' : 'Enter organization name'}
                  required
                  className="bg-background/50 border-border/50"
                />
              </div>

              {/* 组织描述 */}
              <div className="space-y-2">
                <Label htmlFor="description" className="text-foreground">
                  {isZh ? '组织描述' : 'Description'}
                </Label>
                <Textarea
                  id="description"
                  value={formData.description}
                  onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                  placeholder={isZh ? '简要描述您的组织' : 'Briefly describe your organization'}
                  rows={4}
                  className="bg-background/50 border-border/50"
                />
              </div>

              {/* 网站 */}
              <div className="space-y-2">
                <Label htmlFor="website" className="flex items-center gap-2 text-foreground">
                  <Globe className="w-4 h-4 text-muted-foreground" />
                  {isZh ? '网站' : 'Website'}
                </Label>
                <Input
                  id="website"
                  type="url"
                  value={formData.website}
                  onChange={(e) => setFormData({ ...formData, website: e.target.value })}
                  placeholder="https://example.com"
                  className="bg-background/50 border-border/50"
                />
              </div>

              {/* Logo URL */}
              <div className="space-y-2">
                <Label htmlFor="logo" className="flex items-center gap-2 text-foreground">
                  <ImageIcon className="w-4 h-4 text-muted-foreground" />
                  {isZh ? 'Logo URL' : 'Logo URL'}
                </Label>
                <Input
                  id="logo"
                  type="url"
                  value={formData.logo}
                  onChange={(e) => setFormData({ ...formData, logo: e.target.value })}
                  placeholder="https://example.com/logo.png"
                  className="bg-background/50 border-border/50"
                />
                {formData.logo && (
                  <div className="mt-2">
                    <img
                      src={formData.logo}
                      alt="Logo preview"
                      className="w-16 h-16 rounded-lg object-cover border border-border/50"
                      onError={(e) => {
                        e.currentTarget.style.display = 'none';
                      }}
                    />
                  </div>
                )}
              </div>

              {/* 提交按钮 */}
              <div className="flex gap-3 pt-4">
                <Button
                  type="submit"
                  disabled={isSubmitting}
                  className="flex-1 bg-gradient-to-r from-primary to-primary/80"
                >
                  {isSubmitting ? (isZh ? '创建中...' : 'Creating...') : (isZh ? '创建组织' : 'Create Organization')}
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => navigation.replace('/console/organizations')}
                  disabled={isSubmitting}
                  className="border-border/50"
                >
                  {isZh ? '取消' : 'Cancel'}
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}

export default CreateOrganizationPage;
