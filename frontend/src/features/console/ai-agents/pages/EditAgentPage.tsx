import { useState, useEffect } from 'react';
import { useParams } from 'react-router-dom';
import { useNavigationAdapter } from '@/packages/core/platform';
import { motion } from 'framer-motion';
import {
  ArrowLeft,
  Save,
  X,
  Check,
  Cpu,
  FileCode,
  Code2,
  Trash2,
  AlertCircle,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent } from '@/components/ui/card';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { useLanguage } from '@/context/LanguageContext';
import type { AIAgent, UpdateAgentInput } from '@/features/console/ai-agents/types';
import { mockAgents, AGENT_CAPABILITIES } from '@/features/console/ai-agents/mocks/agents';

const TEXT = {
  title: { zh: '编辑 AI 代理', en: 'Edit AI Agent' },
  subtitle: { zh: '修改您的 AI 代理配置', en: 'Modify your AI agent configuration' },
  basicInfo: { zh: '基本信息', en: 'Basic Information' },
  name: { zh: '代理名称', en: 'Agent Name' },
  namePlaceholder: { zh: '输入代理名称', en: 'Enter agent name' },
  description: { zh: '代理描述', en: 'Description' },
  descriptionPlaceholder: { zh: '描述您的代理的功能和用途...', en: 'Describe what your agent does...' },
  capabilities: { zh: '代理能力', en: 'Capabilities' },
  capabilitiesHint: { zh: '选择代理具备的能力', en: 'Select capabilities for your agent' },
  code: { zh: '代理代码', en: 'Agent Code' },
  codeHint: { zh: '编辑代理代码', en: 'Edit agent code' },
  cancel: { zh: '取消', en: 'Cancel' },
  save: { zh: '保存修改', en: 'Save Changes' },
  saving: { zh: '保存中...', en: 'Saving...' },
  delete: { zh: '删除代理', en: 'Delete Agent' },
  confirmDelete: { zh: '确认删除', en: 'Confirm Delete' },
  deleteMessage: { zh: '确定要删除此代理吗？此操作不可撤销。', en: 'Are you sure you want to delete this agent? This action cannot be undone.' },
  confirm: { zh: '确认', en: 'Confirm' },
  required: { zh: '必填', en: 'Required' },
  validation: {
    nameRequired: { zh: '请输入代理名称', en: 'Agent name is required' },
    descRequired: { zh: '请输入代理描述', en: 'Description is required' },
    minCapabilities: { zh: '请至少选择一项能力', en: 'Select at least one capability' },
  },
  notFound: { zh: '代理未找到', en: 'Agent not found' },
};

export default function EditAgentPage() {
  const { id } = useParams<{ id: string }>();
  const navigation = useNavigationAdapter();
  const { isZh } = useLanguage();
  const [agent, setAgent] = useState<AIAgent | null>(null);
  const [isSaving, setIsSaving] = useState(false);
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [formData, setFormData] = useState<UpdateAgentInput>({
    name: '',
    description: '',
    capabilities: [],
    code: '',
  });
  const [errors, setErrors] = useState<Record<string, string>>({});

  useEffect(() => {
    const foundAgent = mockAgents.find((a) => a.id === id);
    if (foundAgent) {
      setAgent(foundAgent);
      setFormData({
        name: foundAgent.name,
        description: foundAgent.description,
        capabilities: foundAgent.capabilities,
        code: foundAgent.code || '',
      });
    }
  }, [id]);

  const toggleCapability = (capability: string) => {
    setFormData((prev) => ({
      ...prev,
      capabilities: prev.capabilities?.includes(capability)
        ? prev.capabilities.filter((c) => c !== capability)
        : [...(prev.capabilities || []), capability],
    }));
  };

  const validate = (): boolean => {
    const newErrors: Record<string, string> = {};

    if (!formData.name?.trim()) {
      newErrors.name = isZh ? TEXT.validation.nameRequired.zh : TEXT.validation.nameRequired.en;
    }

    if (!formData.description?.trim()) {
      newErrors.description = isZh ? TEXT.validation.descRequired.zh : TEXT.validation.descRequired.en;
    }

    if (!formData.capabilities || formData.capabilities.length === 0) {
      newErrors.capabilities = isZh ? TEXT.validation.minCapabilities.zh : TEXT.validation.minCapabilities.en;
    }

    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = async () => {
    if (!validate()) return;

    setIsSaving(true);
    // Simulate API call
    await new Promise((resolve) => setTimeout(resolve, 1500));
    setIsSaving(false);

    navigation.replace(`/console/ai-agents/${id}`);
  };

  const handleDelete = async () => {
    // Simulate API call
    await new Promise((resolve) => setTimeout(resolve, 500));
    navigation.replace('/console/ai-agents');
  };

  if (!agent) {
    return (
      <div className="min-h-screen bg-slate-950 flex items-center justify-center">
        <div className="text-center">
          <AlertCircle className="w-16 h-16 text-gray-600 mx-auto mb-4" />
          <p className="text-gray-400">{isZh ? TEXT.notFound.zh : TEXT.notFound.en}</p>
          <Button
            variant="outline"
            onClick={() => navigation.replace('/console/ai-agents')}
            className="mt-4 bg-slate-800/50 border-white/10"
          >
            <ArrowLeft className="w-4 h-4 mr-2" />
            {isZh ? '返回列表' : 'Back to List'}
          </Button>
        </div>
      </div>
    );
  }

  return (
    <div className="min-h-screen bg-slate-950 p-6">
      {/* Header */}
      <motion.div
        initial={{ opacity: 0, y: -20 }}
        animate={{ opacity: 1, y: 0 }}
        className="mb-8"
      >
        <div className="flex items-center justify-between">
          <div className="flex items-center gap-4">
            <Button
              variant="ghost"
              size="icon"
              onClick={() => navigation.replace(`/console/ai-agents/${id}`)}
              className="text-gray-400 hover:text-white"
            >
              <ArrowLeft className="w-5 h-5" />
            </Button>
            <div>
              <h1 className="text-3xl font-bold text-white">{isZh ? TEXT.title.zh : TEXT.title.en}</h1>
              <p className="text-gray-400">{isZh ? TEXT.subtitle.zh : TEXT.subtitle.en}</p>
            </div>
          </div>
          <Button
            variant="outline"
            onClick={() => setDeleteDialogOpen(true)}
            className="bg-red-500/10 border-red-500/20 text-red-400 hover:bg-red-500/20 hover:text-red-400"
          >
            <Trash2 className="w-4 h-4 mr-2" />
            {isZh ? TEXT.delete.zh : TEXT.delete.en}
          </Button>
        </div>
      </motion.div>

      <div className="max-w-4xl mx-auto space-y-8">
        {/* Basic Information */}
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.1 }}
        >
          <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
            <CardContent className="p-6 space-y-6">
              <h2 className="text-lg font-semibold text-white flex items-center gap-2">
                <FileCode className="w-5 h-5 text-blue-400" />
                {isZh ? TEXT.basicInfo.zh : TEXT.basicInfo.en}
              </h2>

              <div className="space-y-4">
                <div>
                  <Label className="text-white">
                    {isZh ? TEXT.name.zh : TEXT.name.en}
                    <span className="text-red-400 ml-1">*</span>
                  </Label>
                  <Input
                    value={formData.name}
                    onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                    placeholder={isZh ? TEXT.namePlaceholder.zh : TEXT.namePlaceholder.en}
                    className={`mt-2 bg-slate-800/50 border-white/10 text-white placeholder:text-gray-500 ${
                      errors.name ? 'border-red-500' : ''
                    }`}
                  />
                  {errors.name && <p className="text-sm text-red-400 mt-1">{errors.name}</p>}
                </div>

                <div>
                  <Label className="text-white">
                    {isZh ? TEXT.description.zh : TEXT.description.en}
                    <span className="text-red-400 ml-1">*</span>
                  </Label>
                  <Textarea
                    value={formData.description}
                    onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                    placeholder={isZh ? TEXT.descriptionPlaceholder.zh : TEXT.descriptionPlaceholder.en}
                    rows={3}
                    className={`mt-2 bg-slate-800/50 border-white/10 text-white placeholder:text-gray-500 ${
                      errors.description ? 'border-red-500' : ''
                    }`}
                  />
                  {errors.description && <p className="text-sm text-red-400 mt-1">{errors.description}</p>}
                </div>
              </div>
            </CardContent>
          </Card>
        </motion.div>

        {/* Capabilities */}
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.2 }}
        >
          <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
            <CardContent className="p-6 space-y-4">
              <div>
                <h2 className="text-lg font-semibold text-white flex items-center gap-2">
                  <Cpu className="w-5 h-5 text-purple-400" />
                  {isZh ? TEXT.capabilities.zh : TEXT.capabilities.en}
                  <span className="text-red-400">*</span>
                </h2>
                <p className="text-sm text-gray-500 mt-1">{isZh ? TEXT.capabilitiesHint.zh : TEXT.capabilitiesHint.en}</p>
              </div>

              <div className="flex flex-wrap gap-2">
                {AGENT_CAPABILITIES.map((capability) => {
                  const isSelected = formData.capabilities?.includes(capability);
                  return (
                    <button
                      key={capability}
                      onClick={() => toggleCapability(capability)}
                      className={`px-4 py-2 rounded-lg border transition-all duration-200 ${
                        isSelected
                          ? 'bg-purple-500/20 border-purple-500/50 text-purple-400'
                          : 'bg-slate-800/50 border-white/10 text-gray-400 hover:border-white/20'
                      }`}
                    >
                      {isSelected && <Check className="w-3 h-3 inline mr-1" />}
                      {capability}
                    </button>
                  );
                })}
              </div>
              {errors.capabilities && <p className="text-sm text-red-400">{errors.capabilities}</p>}
            </CardContent>
          </Card>
        </motion.div>

        {/* Code Editor */}
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.3 }}
        >
          <Card className="bg-slate-900/50 backdrop-blur-xl border-white/10">
            <CardContent className="p-6 space-y-4">
              <div>
                <h2 className="text-lg font-semibold text-white flex items-center gap-2">
                  <Code2 className="w-5 h-5 text-emerald-400" />
                  {isZh ? TEXT.code.zh : TEXT.code.en}
                </h2>
                <p className="text-sm text-gray-500 mt-1">{isZh ? TEXT.codeHint.zh : TEXT.codeHint.en}</p>
              </div>

              <div className="rounded-lg border border-white/10 bg-slate-950 overflow-hidden">
                <div className="flex items-center gap-2 px-4 py-2 bg-slate-900/50 border-b border-white/5">
                  <FileCode className="w-4 h-4 text-gray-500" />
                  <span className="text-sm text-gray-400">agent.ts</span>
                </div>
                <textarea
                  value={formData.code}
                  onChange={(e) => setFormData({ ...formData, code: e.target.value })}
                  rows={20}
                  className="w-full p-4 bg-transparent text-gray-300 font-mono text-sm leading-6 resize-none outline-none"
                  spellCheck={false}
                  style={{ tabSize: 2 }}
                />
              </div>
            </CardContent>
          </Card>
        </motion.div>

        {/* Actions */}
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ delay: 0.4 }}
          className="flex justify-end gap-4 pb-8"
        >
          <Button
            variant="outline"
            onClick={() => navigation.replace(`/console/ai-agents/${id}`)}
            className="bg-slate-800/50 border-white/10 text-gray-300 hover:bg-white/5 hover:text-white px-6"
          >
            {isZh ? TEXT.cancel.zh : TEXT.cancel.en}
          </Button>
          <Button
            onClick={handleSubmit}
            disabled={isSaving}
            className="bg-gradient-to-r from-blue-500 via-purple-500 to-pink-500 hover:opacity-90 text-white px-8"
          >
            {isSaving ? (
              <>
                <motion.div
                  animate={{ rotate: 360 }}
                  transition={{ duration: 1, repeat: Infinity, ease: 'linear' }}
                  className="w-4 h-4 border-2 border-white/20 border-t-white rounded-full mr-2"
                />
                {isZh ? TEXT.saving.zh : TEXT.saving.en}
              </>
            ) : (
              <>
                <Save className="w-4 h-4 mr-2" />
                {isZh ? TEXT.save.zh : TEXT.save.en}
              </>
            )}
          </Button>
        </motion.div>
      </div>

      {/* Delete Dialog */}
      <Dialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <DialogContent className="bg-slate-900 border-white/10">
          <DialogHeader>
            <DialogTitle className="text-white">{isZh ? TEXT.confirmDelete.zh : TEXT.confirmDelete.en}</DialogTitle>
            <DialogDescription className="text-gray-400">
              {isZh ? TEXT.deleteMessage.zh : TEXT.deleteMessage.en}
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => setDeleteDialogOpen(false)}
              className="bg-slate-800 border-white/10 text-gray-300 hover:bg-white/5"
            >
              {isZh ? TEXT.cancel.zh : TEXT.cancel.en}
            </Button>
            <Button
              onClick={handleDelete}
              className="bg-red-500 hover:bg-red-600 text-white"
            >
              {isZh ? TEXT.confirm.zh : TEXT.confirm.en}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
