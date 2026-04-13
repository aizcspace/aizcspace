/**
 * 我的 Skills 页面
 */

import { useState, useEffect } from 'react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { Play, Package } from 'lucide-react';
import { useNavigationAdapter } from '@/packages/core/platform';
import { ExecuteDialog } from '../components/ExecuteDialog';
import { listSkills, type Skill } from '../adapters/skillApi';
import { useProjectStore } from '@/stores/projectStore';
import { useLanguage } from '@/context/LanguageContext';

export function MySkills() {
  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const { currentProject } = useProjectStore();
  const [skills, setSkills] = useState<Skill[]>([]);
  const [loading, setLoading] = useState(true);
  const [executeDialogOpen, setExecuteDialogOpen] = useState(false);
  const [selectedSkill, setSelectedSkill] = useState<Skill | null>(null);

  useEffect(() => {
    loadMySkills();
  }, []);

  const loadMySkills = async () => {
    setLoading(true);
    try {
      // 使用 projectId，如果没有则使用默认值
      const projectId = currentProject?.id || 'default-project';

      // TODO: 实现获取用户已购买的 Skills
      // 暂时显示所有已发布的 Skills 作为演示
      const data = await listSkills(projectId, {
        status: 'published',
        limit: 20,
      });
      setSkills(data);
    } catch (error) {
      console.error(isZh ? '加载 Skills 失败:' : 'Failed to load Skills:', error);
      setSkills([]); // 设置为空数组，避免一直加载
    } finally {
      setLoading(false);
    }
  };

  const handleExecute = (skill: Skill) => {
    setSelectedSkill(skill);
    setExecuteDialogOpen(true);
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center h-96">
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-primary" />
      </div>
    );
  }

  if (skills.length === 0) {
    return (
      <Card>
        <CardContent className="flex flex-col items-center justify-center py-12">
          <Package className="w-16 h-16 text-muted-foreground mb-4" />
          <h3 className="text-lg font-medium mb-2">您还没有购买任何 Skill</h3>
          <p className="text-muted-foreground mb-4">浏览市场发现有用的 Skills</p>
          <Button onClick={() => navigation.push('/console/skill-market')}>
            浏览市场
          </Button>
        </CardContent>
      </Card>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h2 className="text-2xl font-bold">我的 Skills</h2>
          <p className="text-muted-foreground">管理您已购买的 Skills</p>
        </div>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>已激活的 Skills ({skills.length})</CardTitle>
        </CardHeader>
        <CardContent>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>Skill 名称</TableHead>
                <TableHead>运行时</TableHead>
                <TableHead>评分</TableHead>
                <TableHead>状态</TableHead>
                <TableHead>操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {skills.map((skill) => (
                <TableRow key={skill.id}>
                  <TableCell>
                    <div>
                      <p className="font-medium">{skill.name}</p>
                      <p className="text-sm text-muted-foreground">{skill.brief}</p>
                    </div>
                  </TableCell>
                  <TableCell>
                    <Badge>{skill.runtime}</Badge>
                  </TableCell>
                  <TableCell>{skill.rating.toFixed(1)}</TableCell>
                  <TableCell>
                    <Badge variant="default">已激活</Badge>
                  </TableCell>
                  <TableCell>
                    <div className="flex gap-2">
                      <Button
                        size="sm"
                        variant="outline"
                        onClick={() => handleExecute(skill)}
                      >
                        <Play className="w-4 h-4 mr-1" />
                        执行
                      </Button>
                      <Button
                        size="sm"
                        variant="ghost"
                        onClick={() => navigation.push(`/console/skill-market/${skill.id}`)}
                      >
                        详情
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      <ExecuteDialog
        open={executeDialogOpen}
        onOpenChange={setExecuteDialogOpen}
        skill={selectedSkill}
      />
    </div>
  );
}
