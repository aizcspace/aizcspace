import { useState, useEffect } from 'react';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '../../../../components/ui/dialog';
import { Button } from '../../../../components/ui/button';
import { Input } from '../../../../components/ui/input';
import { Label } from '../../../../components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '../../../../components/ui/select';
import { Textarea } from '../../../../components/ui/textarea';
import type { Agent, CreateAgentRequest, UpdateAgentRequest } from '../../../../services/agents';
import { useLanguage } from '../../../../context/LanguageContext';

interface AgentDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  agent?: Agent | null;
  projectId?: string | null;
  onSuccess: () => void;
}

export function AgentDialog({ open, onOpenChange, agent, projectId, onSuccess }: AgentDialogProps) {
  const { isZh } = useLanguage();
  const [loading, setLoading] = useState(false);
  const [formData, setFormData] = useState<CreateAgentRequest>({
    name: '',
    description: '',
    type: 'chat',
    model: 'gpt-4',
    project_id: projectId || undefined,
  });

  useEffect(() => {
    if (agent) {
      setFormData({
        name: agent.name,
        description: agent.description || '',
        type: agent.type,
        model: agent.model || 'gpt-4',
        config: agent.config,
        avatar: agent.avatar,
        color: agent.color,
        project_id: agent.project_id || projectId || undefined,
      });
    } else {
      setFormData({
        name: '',
        description: '',
        type: 'chat',
        model: 'gpt-4',
        project_id: projectId || undefined,
      });
    }
  }, [agent, projectId, open]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!formData.name || !formData.type) return;

    setLoading(true);
    try {
      const { createAgent, updateAgent } = await import('../../../../services/agents');
      
      if (agent) {
        await updateAgent(agent.id, formData as UpdateAgentRequest);
      } else {
        await createAgent(formData);
      }
      
      onSuccess();
      onOpenChange(false);
    } catch (error) {
      console.error('Failed to save agent:', error);
      alert(isZh ? '保存失败，请重试' : 'Failed to save, please try again');
    } finally {
      setLoading(false);
    }
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[500px]">
        <DialogHeader>
          <DialogTitle>
            {agent ? (isZh ? '编辑AI代理' : 'Edit AI Agent') : (isZh ? '新建AI代理' : 'New AI Agent')}
          </DialogTitle>
          <DialogDescription>
            {isZh 
              ? '配置AI代理的名称、类型、模型等属性'
              : 'Configure the name, type, model and other properties of the AI agent'}
          </DialogDescription>
        </DialogHeader>
        
        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="space-y-2">
            <Label htmlFor="name">
              {isZh ? '名称' : 'Name'} <span className="text-red-500">*</span>
            </Label>
            <Input
              id="name"
              value={formData.name}
              onChange={(e) => setFormData({ ...formData, name: e.target.value })}
              placeholder={isZh ? '输入代理名称' : 'Enter agent name'}
              required
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="description">
              {isZh ? '描述' : 'Description'}
            </Label>
            <Textarea
              id="description"
              value={formData.description}
              onChange={(e) => setFormData({ ...formData, description: e.target.value })}
              placeholder={isZh ? '输入代理描述' : 'Enter agent description'}
              rows={3}
            />
          </div>

          <div className="space-y-2">
            <Label htmlFor="type">
              {isZh ? '类型' : 'Type'} <span className="text-red-500">*</span>
            </Label>
            <Select
              value={formData.type}
              onValueChange={(value: 'chat' | 'code' | 'analysis' | 'automation') =>
                setFormData({ ...formData, type: value })
              }
            >
              <SelectTrigger id="type">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="chat">{isZh ? '对话' : 'Chat'}</SelectItem>
                <SelectItem value="code">{isZh ? '代码' : 'Code'}</SelectItem>
                <SelectItem value="analysis">{isZh ? '分析' : 'Analysis'}</SelectItem>
                <SelectItem value="automation">{isZh ? '自动化' : 'Automation'}</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <div className="space-y-2">
            <Label htmlFor="model">
              {isZh ? '模型' : 'Model'}
            </Label>
            <Input
              id="model"
              value={formData.model}
              onChange={(e) => setFormData({ ...formData, model: e.target.value })}
              placeholder="gpt-4, claude-3, etc."
            />
          </div>

          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              onClick={() => onOpenChange(false)}
              disabled={loading}
            >
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button type="submit" disabled={loading || !formData.name || !formData.type}>
              {loading 
                ? (isZh ? '保存中...' : 'Saving...')
                : (isZh ? '保存' : 'Save')
              }
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}

