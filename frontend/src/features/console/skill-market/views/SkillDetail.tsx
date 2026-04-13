/**
 * Skill 详情页
 */

import { useState, useEffect } from 'react';
import { useParams } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Star, Download, Play, ArrowLeft, ShoppingCart } from 'lucide-react';
import { ExecuteDialog } from '../components/ExecuteDialog';
import { getSkillDetail, listReviews, type SkillDetail, type SkillReview } from '../adapters/skillApi';
import ReactMarkdown from 'react-markdown';

export function SkillDetailView() {
  const { skillId } = useParams<{ skillId: string }>();
  const navigation = useNavigationAdapter();
  const [skill, setSkill] = useState<SkillDetail | null>(null);
  const [reviews, setReviews] = useState<SkillReview[]>([]);
  const [loading, setLoading] = useState(true);
  const [executeDialogOpen, setExecuteDialogOpen] = useState(false);

  useEffect(() => {
    if (skillId) {
      loadSkillDetail();
      loadReviews();
    }
  }, [skillId]);

  const loadSkillDetail = async () => {
    if (!skillId) return;

    try {
      const data = await getSkillDetail(skillId);
      setSkill(data);
    } catch (error) {
      console.error('加载 Skill 详情失败:', error);
    } finally {
      setLoading(false);
    }
  };

  const loadReviews = async () => {
    if (!skillId) return;

    try {
      const data = await listReviews(skillId, { limit: 10 });
      setReviews(data);
    } catch (error) {
      console.error('加载评论失败:', error);
    }
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center h-96">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-primary" />
      </div>
    );
  }

  if (!skill) {
    return (
      <div className="text-center py-12">
        <p className="text-muted-foreground">Skill 不存在</p>
        <Button className="mt-4" onClick={() => navigation.back()}>
          返回市场
        </Button>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* 返回按钮 */}
      <Button variant="ghost" onClick={() => navigation.back()}>
        <ArrowLeft className="w-4 h-4 mr-2" />
        返回市场
      </Button>

      {/* 头部 */}
      <div className="bg-card rounded-lg border p-6">
        <div className="flex items-start gap-6">
          {skill.logoUrl && (
            <img
              src={skill.logoUrl}
              alt={skill.name}
              className="w-24 h-24 rounded-lg object-cover"
            />
          )}

          <div className="flex-1">
            <h1 className="text-3xl font-bold">{skill.name}</h1>
            <p className="text-muted-foreground mt-2">{skill.brief}</p>

            {/* 标签 */}
            <div className="flex flex-wrap gap-2 mt-4">
              <Badge>{skill.runtime}</Badge>
              {skill.tags.map((tag, idx) => (
                <Badge key={idx} variant="outline">
                  {tag}
                </Badge>
              ))}
            </div>

            {/* 统计 */}
            <div className="flex items-center gap-6 mt-4 text-sm text-muted-foreground">
              <div className="flex items-center gap-1">
                <Star className="w-4 h-4 fill-yellow-400 text-yellow-400" />
                <span className="font-medium">{skill.rating.toFixed(1)}</span>
                <span>({skill.reviewCount} 评论)</span>
              </div>
              <div className="flex items-center gap-1">
                <Download className="w-4 h-4" />
                <span>{skill.downloadCount} 下载</span>
              </div>
            </div>
          </div>

          {/* 操作按钮 */}
          <div className="flex flex-col gap-2">
            <Button size="lg" onClick={() => setExecuteDialogOpen(true)}>
              <Play className="w-4 h-4 mr-2" />
              执行 Skill
            </Button>
            {skill.pricingType !== 'free' && (
              <Button size="lg" variant="outline">
                <ShoppingCart className="w-4 h-4 mr-2" />
                购买
              </Button>
            )}
          </div>
        </div>
      </div>

      {/* 详情标签页 */}
      <Tabs defaultValue="overview" className="w-full">
        <TabsList>
          <TabsTrigger value="overview">概览</TabsTrigger>
          <TabsTrigger value="manifest">Manifest</TabsTrigger>
          {skill.plans && skill.plans.length > 0 && (
            <TabsTrigger value="pricing">定价</TabsTrigger>
          )}
          <TabsTrigger value="reviews">评论 ({reviews.length})</TabsTrigger>
        </TabsList>

        {/* 概览 */}
        <TabsContent value="overview" className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>描述</CardTitle>
            </CardHeader>
            <CardContent>
              {skill.description ? (
                <div className="prose dark:prose-invert max-w-none">
                  <ReactMarkdown>{skill.description}</ReactMarkdown>
                </div>
              ) : (
                <p className="text-muted-foreground">暂无详细描述</p>
              )}
            </CardContent>
          </Card>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            {/* 基本信息 */}
            <Card>
              <CardHeader>
                <CardTitle>基本信息</CardTitle>
              </CardHeader>
              <CardContent className="space-y-3">
                <div>
                  <span className="text-sm font-medium">分类:</span>
                  <span className="text-sm text-muted-foreground ml-2">
                    {skill.category.join(', ')}
                  </span>
                </div>
                <div>
                  <span className="text-sm font-medium">运行时:</span>
                  <span className="text-sm text-muted-foreground ml-2">{skill.runtime}</span>
                </div>
                <div>
                  <span className="text-sm font-medium">版本:</span>
                  <span className="text-sm text-muted-foreground ml-2">
                    {skill.version || 'N/A'}
                  </span>
                </div>
                <div>
                  <span className="text-sm font-medium">提供者:</span>
                  <span className="text-sm text-muted-foreground ml-2">{skill.provider}</span>
                </div>
              </CardContent>
            </Card>

            {/* 权限 */}
            <Card>
              <CardHeader>
                <CardTitle>所需权限</CardTitle>
              </CardHeader>
              <CardContent>
                {skill.permissions.length > 0 ? (
                  <div className="flex flex-wrap gap-2">
                    {skill.permissions.map((perm, idx) => (
                      <Badge key={idx} variant="secondary">
                        {perm}
                      </Badge>
                    ))}
                  </div>
                ) : (
                  <p className="text-sm text-muted-foreground">无特殊权限要求</p>
                )}
              </CardContent>
            </Card>
          </div>
        </TabsContent>

        {/* Manifest */}
        <TabsContent value="manifest">
          {skill.latestManifest ? (
            <Card>
              <CardHeader>
                <CardTitle>Manifest 配置</CardTitle>
                <CardDescription>版本 {skill.latestManifest.version}</CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                <div>
                  <span className="text-sm font-medium">Skill 代码:</span>
                  <code className="ml-2 text-sm bg-muted px-2 py-1 rounded">
                    {skill.latestManifest.skillCode}
                  </code>
                </div>
                <div>
                  <span className="text-sm font-medium">入口文件:</span>
                  <code className="ml-2 text-sm bg-muted px-2 py-1 rounded">
                    {skill.latestManifest.entryPoint}
                  </code>
                </div>
                {skill.latestManifest.dependencies && (
                  <div>
                    <span className="text-sm font-medium block mb-2">依赖:</span>
                    <pre className="text-xs bg-muted p-4 rounded overflow-x-auto">
                      {JSON.stringify(skill.latestManifest.dependencies, null, 2)}
                    </pre>
                  </div>
                )}
                {skill.latestManifest.configSchema && (
                  <div>
                    <span className="text-sm font-medium block mb-2">配置 Schema:</span>
                    <pre className="text-xs bg-muted p-4 rounded overflow-x-auto">
                      {JSON.stringify(skill.latestManifest.configSchema, null, 2)}
                    </pre>
                  </div>
                )}
              </CardContent>
            </Card>
          ) : (
            <Card>
              <CardContent className="py-12 text-center text-muted-foreground">
                暂无 Manifest 信息
              </CardContent>
            </Card>
          )}
        </TabsContent>

        {/* 定价 */}
        {skill.plans && skill.plans.length > 0 && (
          <TabsContent value="pricing">
            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
              {skill.plans.map((plan) => (
                <Card key={plan.id} className="relative">
                  {plan.isTrial && (
                    <Badge className="absolute top-4 right-4">试用</Badge>
                  )}
                  <CardHeader>
                    <CardTitle>{plan.name}</CardTitle>
                    <CardDescription>
                      <span className="text-2xl font-bold">
                        {plan.priceR2R} {plan.currency}
                      </span>
                      <span className="text-sm text-muted-foreground">
                        /{plan.period === 'monthly' ? '月' : plan.period === 'yearly' ? '年' : '次'}
                      </span>
                    </CardDescription>
                  </CardHeader>
                  <CardContent>
                    {plan.quota && (
                      <div className="space-y-2 mb-4">
                        {plan.quota.executions && (
                          <p className="text-sm">✓ {plan.quota.executions} 次执行</p>
                        )}
                        {plan.quota.concurrent && (
                          <p className="text-sm">✓ {plan.quota.concurrent} 并发</p>
                        )}
                      </div>
                    )}
                    {plan.features.length > 0 && (
                      <div className="space-y-2">
                        {plan.features.map((feature, idx) => (
                          <p key={idx} className="text-sm">
                            ✓ {feature}
                          </p>
                        ))}
                      </div>
                    )}
                    <Button className="w-full mt-4">选择计划</Button>
                  </CardContent>
                </Card>
              ))}
            </div>
          </TabsContent>
        )}

        {/* 评论 */}
        <TabsContent value="reviews">
          {reviews.length > 0 ? (
            <div className="space-y-4">
              {reviews.map((review) => (
                <Card key={review.id}>
                  <CardHeader>
                    <div className="flex items-center justify-between">
                      <div className="flex items-center gap-3">
                        {review.avatarUrl && (
                          <img
                            src={review.avatarUrl}
                            alt={review.username}
                            className="w-10 h-10 rounded-full"
                          />
                        )}
                        <div>
                          <p className="font-medium">{review.username}</p>
                          <div className="flex items-center gap-2 mt-1">
                            <div className="flex">
                              {[1, 2, 3, 4, 5].map((star) => (
                                <Star
                                  key={star}
                                  className={`w-4 h-4 ${
                                    star <= review.rating
                                      ? 'fill-yellow-400 text-yellow-400'
                                      : 'text-gray-300'
                                  }`}
                                />
                              ))}
                            </div>
                            {review.isVerifiedPurchase && (
                              <Badge variant="secondary" className="text-xs">
                                已验证购买
                              </Badge>
                            )}
                          </div>
                        </div>
                      </div>
                      <span className="text-sm text-muted-foreground">
                        {new Date(review.createdAt).toLocaleDateString()}
                      </span>
                    </div>
                  </CardHeader>
                  <CardContent>
                    <p className="text-sm">{review.comment}</p>
                  </CardContent>
                </Card>
              ))}
            </div>
          ) : (
            <Card>
              <CardContent className="py-12 text-center text-muted-foreground">
                暂无评论
              </CardContent>
            </Card>
          )}
        </TabsContent>
      </Tabs>

      {/* 执行对话框 */}
      <ExecuteDialog
        open={executeDialogOpen}
        onOpenChange={setExecuteDialogOpen}
        skill={skill}
      />
    </div>
  );
}
