import { Card, CardContent, CardHeader, CardTitle } from '../../../components/ui/card';
import { Button } from '../../../components/ui/button';
import { Input } from '../../../components/ui/input';
import { Textarea } from '../../../components/ui/textarea';

export function RepoConfigPage() {
  // const { id } = useParams();
  return (
    <div className="p-6 space-y-6">
      <Card>
        <CardHeader><CardTitle>配置 GIT 仓库</CardTitle></CardHeader>
        <CardContent className="space-y-4">
          <Input placeholder="Git URL (HTTPS/SSH)" />
          <Input placeholder="分支 (默认 main)" />
          <Textarea placeholder="部署/构建说明（可选）" />
          <div className="flex gap-2">
            <Button>保存</Button>
            <Button variant="outline">测试连接</Button>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}

export function WorkflowConfigPage() {
  return (
    <div className="p-6 space-y-6">
      <Card>
        <CardHeader><CardTitle>配置固定工作流</CardTitle></CardHeader>
        <CardContent className="space-y-3">
          <Input placeholder="工作流名称" />
          <Textarea placeholder="JSON/YAML 定义或步骤描述" />
          <Button>保存</Button>
        </CardContent>
      </Card>
    </div>
  );
}

export function AgentsConfigPage() {
  return (
    <div className="p-6 space-y-6">
      <Card>
        <CardHeader><CardTitle>配置 AI 代理</CardTitle></CardHeader>
        <CardContent className="space-y-3">
          <Input placeholder="代理名称" />
          <Textarea placeholder="系统提示词 / 角色设定" />
          <Button>添加代理</Button>
        </CardContent>
      </Card>
    </div>
  );
}

export function KnowledgeGraphPage() {
  return (
    <div className="p-6 space-y-6">
      <Card>
        <CardHeader><CardTitle>构建项目知识图谱</CardTitle></CardHeader>
        <CardContent className="space-y-3">
          <Button>触发构建</Button>
        </CardContent>
      </Card>
    </div>
  );
}

export function UploadDocsPage() {
  return (
    <div className="p-6 space-y-6">
      <Card>
        <CardHeader><CardTitle>上传项目文档</CardTitle></CardHeader>
        <CardContent className="space-y-3">
          <Input type="file" multiple />
          <Button>上传</Button>
        </CardContent>
      </Card>
    </div>
  );
}

export function UploadVideoPage() {
  return (
    <div className="p-6 space-y-6">
      <Card>
        <CardHeader><CardTitle>上传项目视频</CardTitle></CardHeader>
        <CardContent className="space-y-3">
          <Input type="file" accept="video/*" />
          <Button>上传</Button>
        </CardContent>
      </Card>
    </div>
  );
}

export function ParticipationNoticePage() {
  return (
    <div className="p-6 space-y-6">
      <Card>
        <CardHeader><CardTitle>参与开发申请通知</CardTitle></CardHeader>
        <CardContent className="space-y-3">
          <Textarea placeholder="申请说明模板 / 审核规则" />
          <Button>保存</Button>
        </CardContent>
      </Card>
    </div>
  );
}

export function InvestmentNoticePage() {
  return (
    <div className="p-6 space-y-6">
      <Card>
        <CardHeader><CardTitle>投资通知</CardTitle></CardHeader>
        <CardContent className="space-y-3">
          <Textarea placeholder="投资申请/路演信息/联系渠道" />
          <Button>保存</Button>
        </CardContent>
      </Card>
    </div>
  );
}


