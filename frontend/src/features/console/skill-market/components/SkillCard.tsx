/**
 * Skill 卡片组件
 */
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Star, Download, Play, Eye } from 'lucide-react';
import { useNavigationAdapter } from '@/packages/core/platform';
import type { Skill } from '../adapters/skillApi';

interface SkillCardProps {
  skill: Skill;
  onExecute?: (skill: Skill) => void;
}

export function SkillCard({ skill, onExecute }: SkillCardProps) {
  const navigation = useNavigationAdapter();

  const handleViewDetails = () => {
    navigation.push(`/console/skill-market/${skill.id}`);
  };

  const handleExecute = (e: React.MouseEvent) => {
    e.stopPropagation();
    onExecute?.(skill);
  };

  // 获取运行时颜色
  const getRuntimeColor = (runtime: string) => {
    switch (runtime) {
      case 'python':
        return 'bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200';
      case 'node':
        return 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200';
      case 'bash':
        return 'bg-gray-100 text-gray-800 dark:bg-gray-800 dark:text-gray-200';
      default:
        return 'bg-gray-100 text-gray-800';
    }
  };

  // 获取定价显示
  const getPricingDisplay = () => {
    if (skill.pricingType === 'free') {
      return <span className="text-sm font-medium text-green-600">免费</span>;
    }
    if (skill.pricingSummary) {
      return <span className="text-sm font-medium">{skill.pricingSummary}</span>;
    }
    return <span className="text-sm font-medium">查看定价</span>;
  };

  return (
    <Card
      className="hover:shadow-lg transition-shadow cursor-pointer group"
      onClick={handleViewDetails}
    >
      <CardHeader>
        <div className="flex items-start justify-between">
          <div className="flex-1">
            <CardTitle className="text-lg group-hover:text-primary transition-colors">
              {skill.name}
            </CardTitle>
            <CardDescription className="mt-1">
              {skill.brief}
            </CardDescription>
          </div>
          {skill.logoUrl && (
            <img
              src={skill.logoUrl}
              alt={skill.name}
              className="w-12 h-12 rounded-lg object-cover ml-4"
            />
          )}
        </div>

        {/* 标签 */}
        <div className="flex flex-wrap gap-2 mt-3">
          <Badge className={getRuntimeColor(skill.runtime)}>
            {skill.runtime}
          </Badge>
          {skill.tags.slice(0, 3).map((tag, idx) => (
            <Badge key={idx} variant="outline">
              {tag}
            </Badge>
          ))}
          {skill.tags.length > 3 && (
            <Badge variant="outline">+{skill.tags.length - 3}</Badge>
          )}
        </div>
      </CardHeader>

      <CardContent>
        {/* 统计信息 */}
        <div className="flex items-center gap-4 text-sm text-muted-foreground">
          <div className="flex items-center gap-1">
            <Star className="w-4 h-4 fill-yellow-400 text-yellow-400" />
            <span>{skill.rating.toFixed(1)}</span>
          </div>
          <div className="flex items-center gap-1">
            <Download className="w-4 h-4" />
            <span>{skill.downloadCount}</span>
          </div>
        </div>

        {/* 权限 */}
        {skill.permissions.length > 0 && (
          <div className="mt-3">
            <p className="text-xs text-muted-foreground mb-1">所需权限:</p>
            <div className="flex flex-wrap gap-1">
              {skill.permissions.slice(0, 2).map((perm, idx) => (
                <Badge key={idx} variant="secondary" className="text-xs">
                  {perm}
                </Badge>
              ))}
              {skill.permissions.length > 2 && (
                <Badge variant="secondary" className="text-xs">
                  +{skill.permissions.length - 2}
                </Badge>
              )}
            </div>
          </div>
        )}
      </CardContent>

      <CardFooter className="flex items-center justify-between">
        {getPricingDisplay()}

        <div className="flex gap-2">
          <Button
            variant="outline"
            size="sm"
            onClick={handleExecute}
            disabled={!onExecute}
          >
            <Play className="w-4 h-4 mr-1" />
            执行
          </Button>
          <Button
            variant="default"
            size="sm"
            onClick={handleViewDetails}
          >
            <Eye className="w-4 h-4 mr-1" />
            查看
          </Button>
        </div>
      </CardFooter>
    </Card>
  );
}
