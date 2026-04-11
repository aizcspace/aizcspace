/**
 * AIZC 节点配置面板
 *
 * 为 AIZC 节点提供增强的配置界面
 * - 动态加载已安装的 MCP Servers
 * - 动态加载已安装的 Skills
 * - 变量引用自动补全
 */

import { useEffect, useState } from 'react';
import { Card } from '../../../components/ui/card';
import { Input } from '../../../components/ui/input';
import { Label } from '../../../components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../../../components/ui/select';
import { Textarea } from '../../../components/ui/textarea';
import { Button } from '../../../components/ui/button';
import { Badge } from '../../../components/ui/badge';
import { getAizcInstalledItems } from '../../../services/unified-market';
import { useToast } from '../../../hooks/use-toast';
import { RefreshCw, HelpCircle } from 'lucide-react';

interface AizcNodeConfigPanelProps {
  nodeType: 'aizc.mcp.call' | 'aizc.skill.execute' | 'aizc.llm.chat';
  config: any;
  onChange: (config: any) => void;
  projectId?: string;
}

export function AizcNodeConfigPanel({ nodeType, config, onChange, projectId }: AizcNodeConfigPanelProps) {
  const [mcpServers, setMcpServers] = useState<Array<{ serverId: string; serverName: string }>>([]);
  const [skills, setSkills] = useState<Array<{ skillId: string; skillName: string }>>([]);
  const [loading, setLoading] = useState(false);
  const { toast } = useToast();

  // 加载已安装项目
  const loadInstalledItems = async () => {
    if (!projectId) return;

    setLoading(true);
    try {
      const data = await getAizcInstalledItems(projectId);
      setMcpServers(data.mcp.map(m => ({ serverId: m.serverId, serverName: m.serverName })));
      setSkills(data.skills.map(s => ({ skillId: s.skillId, skillName: s.skillName })));
    } catch (error: any) {
      toast({
        title: '加载失败',
        description: error.message || '无法加载已安装项目',
        variant: 'destructive'
      });
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (projectId && (nodeType === 'aizc.mcp.call' || nodeType === 'aizc.skill.execute')) {
      loadInstalledItems();
    }
  }, [projectId, nodeType]);

  // MCP 调用配置
  if (nodeType === 'aizc.mcp.call') {
    return (
      <Card className="p-4 space-y-4">
        <div className="flex items-center justify-between">
          <h3 className="text-lg font-semibold">AIZC · MCP 调用配置</h3>
          <Button
            variant="ghost"
            size="sm"
            onClick={loadInstalledItems}
            disabled={loading || !projectId}
          >
            <RefreshCw className={`w-4 h-4 ${loading ? 'animate-spin' : ''}`} />
          </Button>
        </div>

        <div className="space-y-2">
          <Label>MCP Server</Label>
          {mcpServers.length > 0 ? (
            <Select
              value={config.serverId || ''}
              onValueChange={(value) => onChange({ ...config, serverId: value })}
            >
              <SelectTrigger>
                <SelectValue placeholder="选择 MCP Server" />
              </SelectTrigger>
              <SelectContent>
                {mcpServers.map(server => (
                  <SelectItem key={server.serverId} value={server.serverId}>
                    {server.serverName} ({server.serverId})
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          ) : (
            <div className="text-sm text-muted-foreground">
              {loading ? '加载中...' : '未安装任何 MCP Server'}
            </div>
          )}
        </div>

        <div className="space-y-2">
          <Label>Tool Name</Label>
          <Input
            value={config.toolName || ''}
            onChange={(e) => onChange({ ...config, toolName: e.target.value })}
            placeholder="search_notes"
          />
          <p className="text-xs text-muted-foreground">
            MCP 工具名称，如 search_notes, list_files 等
          </p>
        </div>

        <div className="space-y-2">
          <Label>Input Parameters (JSON)</Label>
          <Textarea
            value={typeof config.input === 'string' ? config.input : JSON.stringify(config.input || {}, null, 2)}
            onChange={(e) => {
              try {
                const parsed = JSON.parse(e.target.value);
                onChange({ ...config, input: parsed });
              } catch {
                onChange({ ...config, input: e.target.value });
              }
            }}
            placeholder='{ "query": "${workflow.input.keyword}" }'
            rows={6}
            className="font-mono text-sm"
          />
          <VariableHints />
        </div>

        <div className="space-y-2">
          <Label>Timeout (秒)</Label>
          <Input
            type="number"
            value={config.timeout || 300}
            onChange={(e) => onChange({ ...config, timeout: parseInt(e.target.value) })}
            min={1}
            max={600}
          />
        </div>
      </Card>
    );
  }

  // Skill 执行配置
  if (nodeType === 'aizc.skill.execute') {
    return (
      <Card className="p-4 space-y-4">
        <div className="flex items-center justify-between">
          <h3 className="text-lg font-semibold">AIZC · Skill 执行配置</h3>
          <Button
            variant="ghost"
            size="sm"
            onClick={loadInstalledItems}
            disabled={loading || !projectId}
          >
            <RefreshCw className={`w-4 h-4 ${loading ? 'animate-spin' : ''}`} />
          </Button>
        </div>

        <div className="space-y-2">
          <Label>Skill</Label>
          {skills.length > 0 ? (
            <Select
              value={config.skillCode || ''}
              onValueChange={(value) => onChange({ ...config, skillCode: value })}
            >
              <SelectTrigger>
                <SelectValue placeholder="选择 Skill" />
              </SelectTrigger>
              <SelectContent>
                {skills.map(skill => (
                  <SelectItem key={skill.skillId} value={skill.skillId}>
                    {skill.skillName} ({skill.skillId})
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          ) : (
            <div className="text-sm text-muted-foreground">
              {loading ? '加载中...' : '未安装任何 Skill'}
            </div>
          )}
        </div>

        <div className="space-y-2">
          <Label>Input</Label>
          <Textarea
            value={config.input || ''}
            onChange={(e) => onChange({ ...config, input: e.target.value })}
            placeholder='${nodes.fetch_article.output.content}'
            rows={4}
            className="font-mono text-sm"
          />
          <VariableHints />
        </div>

        <div className="space-y-2">
          <Label>Timeout (秒)</Label>
          <Input
            type="number"
            value={config.timeout || 300}
            onChange={(e) => onChange({ ...config, timeout: parseInt(e.target.value) })}
            min={1}
            max={600}
          />
        </div>
      </Card>
    );
  }

  // LLM 对话配置
  if (nodeType === 'aizc.llm.chat') {
    return (
      <Card className="p-4 space-y-4">
        <h3 className="text-lg font-semibold">AIZC · LLM 对话配置</h3>

        <div className="space-y-2">
          <Label>Model</Label>
          <Select
            value={config.model || 'auto'}
            onValueChange={(value) => onChange({ ...config, model: value })}
          >
            <SelectTrigger>
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="auto">Auto (智能路由)</SelectItem>
              <SelectItem value="gpt-4">GPT-4</SelectItem>
              <SelectItem value="claude-3-sonnet">Claude 3 Sonnet</SelectItem>
              <SelectItem value="deepseek-v3">DeepSeek V3</SelectItem>
            </SelectContent>
          </Select>
          <p className="text-xs text-muted-foreground">
            选择 Auto 将根据成本和性能自动选择最优模型
          </p>
        </div>

        <div className="space-y-2">
          <Label>Messages (JSON Array)</Label>
          <Textarea
            value={typeof config.messages === 'string' ? config.messages : JSON.stringify(config.messages || [], null, 2)}
            onChange={(e) => {
              try {
                const parsed = JSON.parse(e.target.value);
                onChange({ ...config, messages: parsed });
              } catch {
                onChange({ ...config, messages: e.target.value });
              }
            }}
            placeholder={`[
  {
    "role": "system",
    "content": "You are a helpful assistant."
  },
  {
    "role": "user",
    "content": "\${workflow.input.question}"
  }
]`}
            rows={12}
            className="font-mono text-sm"
          />
          <VariableHints />
        </div>

        <div className="grid grid-cols-2 gap-4">
          <div className="space-y-2">
            <Label>Temperature</Label>
            <Input
              type="number"
              value={config.temperature || 0.7}
              onChange={(e) => onChange({ ...config, temperature: parseFloat(e.target.value) })}
              min={0}
              max={2}
              step={0.1}
            />
          </div>

          <div className="space-y-2">
            <Label>Max Tokens</Label>
            <Input
              type="number"
              value={config.maxTokens || 2000}
              onChange={(e) => onChange({ ...config, maxTokens: parseInt(e.target.value) })}
              min={1}
              max={100000}
            />
          </div>
        </div>

        <div className="space-y-2">
          <Label>Timeout (秒)</Label>
          <Input
            type="number"
            value={config.timeout || 300}
            onChange={(e) => onChange({ ...config, timeout: parseInt(e.target.value) })}
            min={1}
            max={600}
          />
        </div>
      </Card>
    );
  }

  return null;
}

/**
 * 变量引用提示
 */
function VariableHints() {
  const [expanded, setExpanded] = useState(false);

  return (
    <div className="text-xs space-y-2">
      <Button
        variant="ghost"
        size="sm"
        onClick={() => setExpanded(!expanded)}
        className="h-auto p-0 text-xs text-muted-foreground hover:text-foreground"
      >
        <HelpCircle className="w-3 h-3 mr-1" />
        变量引用语法
      </Button>

      {expanded && (
        <div className="p-3 bg-muted/50 rounded-md space-y-2">
          <p className="font-semibold">支持的变量格式:</p>
          <ul className="space-y-1 list-disc list-inside">
            <li>
              <code className="px-1 py-0.5 bg-background rounded">
                {'${workflow.input.keyword}'}
              </code>
              <span className="ml-2 text-muted-foreground">工作流输入</span>
            </li>
            <li>
              <code className="px-1 py-0.5 bg-background rounded">
                {'${nodes.node_id.output}'}
              </code>
              <span className="ml-2 text-muted-foreground">前序节点输出</span>
            </li>
            <li>
              <code className="px-1 py-0.5 bg-background rounded">
                {'${context.projectId}'}
              </code>
              <span className="ml-2 text-muted-foreground">上下文变量</span>
            </li>
          </ul>
          <p className="pt-2 border-t">
            示例: <code className="px-1 py-0.5 bg-background rounded">"query": "{'${workflow.input.keyword}'}"</code>
          </p>
        </div>
      )}
    </div>
  );
}
