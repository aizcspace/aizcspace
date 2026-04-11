import { useState, useRef } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { Card, CardHeader, CardTitle, CardContent } from '../../components/ui/card';
import { Button } from '../../components/ui/button';
import { Input } from '../../components/ui/input';
import { Tabs, TabsList, TabsTrigger, TabsContent } from '../../components/ui/tabs';
import { Badge } from '../../components/ui/badge';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '../../components/ui/dialog';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../../components/ui/select';
import { Switch } from '../../components/ui/switch';
import { Label } from '../../components/ui/label';
import { Textarea } from '../../components/ui/textarea';
import { Cpu, RefreshCw, Plus, Edit, Trash2, Database, Upload, Download, FileText, CheckCircle, XCircle, Clock, User } from 'lucide-react';
import { useLanguage } from '../../context/LanguageContext';
import { adminAIModelsApi, AIModel } from '../../services/adminApi-aimodels';
import { PageSkeleton } from '@/components/ui/skeleton-extended';
import { useToast } from '@/hooks/use-toast';

// 矿工提交类型
interface MinerSubmission {
  id: string;
  miner_id: string;
  miner_name: string;
  model_name: string;
  provider: string;
  display_name: string;
  description: string;
  category: string;
  capabilities: string[];
  context_window: number;
  price_per_token: number;
  api_endpoint: string;
  latency: number;
  throughput: number;
  max_concurrency: number;
  status: 'pending' | 'approved' | 'rejected';
  submitted_at: string;
  reviewed_at?: string;
  review_note?: string;
}

export default function AdminAIModelsPage() {
  const { isZh } = useLanguage();
  const queryClient = useQueryClient();
  const { toast } = useToast();
  const [searchQuery, setSearchQuery] = useState('');
  const [openEdit, setOpenEdit] = useState(false);
  const [editingModel, setEditingModel] = useState<AIModel | null>(null);
  const [activeTab, setActiveTab] = useState('models');

  // 批量导入相关状态
  const [openImport, setOpenImport] = useState(false);
  const [importFormat, setImportFormat] = useState<'csv' | 'json'>('csv');
  const [importText, setImportText] = useState('');
  const [importFile, setImportFile] = useState<File | null>(null);
  const fileInputRef = useRef<HTMLInputElement>(null);

  // 矿工提交审核相关状态
  const [openReview, setOpenReview] = useState(false);
  const [reviewingSubmission, setReviewingSubmission] = useState<MinerSubmission | null>(null);
  const [reviewNote, setReviewNote] = useState('');
  const [submissionFilter, setSubmissionFilter] = useState<'all' | 'pending' | 'approved' | 'rejected'>('all');

  // 获取模型列表
  const { data: modelsData, isLoading } = useQuery({
    queryKey: ['admin-ai-models-list'],
    queryFn: () => adminAIModelsApi.models.list({ limit: 1000 }),
  });

  // 获取品牌列表
  const { data: brandsData } = useQuery({
    queryKey: ['admin-ai-models-brands'],
    queryFn: () => adminAIModelsApi.brands.list(),
  });

  // 获取分类列表
  const { data: categoriesData } = useQuery({
    queryKey: ['admin-ai-models-categories'],
    queryFn: () => adminAIModelsApi.categories.list(),
  });

  // 获取矿工提交列表
  const { data: submissionsData, isLoading: isLoadingSubmissions } = useQuery({
    queryKey: ['admin-miner-submissions', submissionFilter],
    queryFn: async () => {
      // 调用后端 API 获取矿工提交列表
      const response = await fetch(`/api/v1/admin/miner-submissions?status=${submissionFilter === 'all' ? '' : submissionFilter}&page=1&page_size=100`);
      if (!response.ok) throw new Error('Failed to fetch submissions');
      return response.json();
    },
  });

  // 同步 LiteLLM 模型
  const syncMutation = useMutation({
    mutationFn: () => adminAIModelsApi.models.syncFromLiteLLM(),
    onSuccess: (data) => {
      queryClient.invalidateQueries({ queryKey: ['admin-ai-models-list'] });
      toast({
        title: isZh ? '同步成功' : 'Sync Success',
        description: data.message || `Synced ${data.synced} models`,
      });
    },
    onError: (error: any) => {
      toast({
        title: isZh ? '同步失败' : 'Sync Failed',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  // 更新模型
  const updateMutation = useMutation({
    mutationFn: ({ id, updates }: { id: string; updates: Partial<AIModel> }) =>
      adminAIModelsApi.models.update(id, updates),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-ai-models-list'] });
      setOpenEdit(false);
      setEditingModel(null);
      toast({
        title: isZh ? '更新成功' : 'Update Success',
      });
    },
    onError: (error: any) => {
      toast({
        title: isZh ? '更新失败' : 'Update Failed',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  // 删除模型
  const deleteMutation = useMutation({
    mutationFn: (id: string) => adminAIModelsApi.models.delete(id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-ai-models-list'] });
      toast({
        title: isZh ? '删除成功' : 'Delete Success',
      });
    },
  });

  // 批量导入模型
  const importMutation = useMutation({
    mutationFn: async ({ format, data }: { format: 'csv' | 'json'; data: string }) => {
      const formData = new FormData();
      if (importFile) {
        formData.append('file', importFile);
      } else {
        const blob = new Blob([data], { type: format === 'csv' ? 'text/csv' : 'application/json' });
        formData.append('file', blob, `import.${format}`);
      }

      const response = await fetch(`/api/v1/admin/models/import/${format}`, {
        method: 'POST',
        body: formData,
        credentials: 'include',
      });

      if (!response.ok) {
        const error = await response.json();
        throw new Error(error.message || 'Import failed');
      }
      return response.json();
    },
    onSuccess: (data) => {
      queryClient.invalidateQueries({ queryKey: ['admin-ai-models-list'] });
      setOpenImport(false);
      setImportText('');
      setImportFile(null);
      toast({
        title: isZh ? '导入成功' : 'Import Success',
        description: isZh
          ? `成功导入 ${data.imported || 0} 个模型`
          : `Successfully imported ${data.imported || 0} models`,
      });
    },
    onError: (error: any) => {
      toast({
        title: isZh ? '导入失败' : 'Import Failed',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  // 审核矿工提交
  const reviewMutation = useMutation({
    mutationFn: async ({ id, action, note }: { id: string; action: 'approve' | 'reject'; note?: string }) => {
      const response = await fetch(`/api/v1/admin/miner-submissions/${id}/${action}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ review_note: note }),
        credentials: 'include',
      });
      if (!response.ok) throw new Error('Review failed');
      return response.json();
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['admin-miner-submissions'] });
      queryClient.invalidateQueries({ queryKey: ['admin-ai-models-list'] });
      setOpenReview(false);
      setReviewingSubmission(null);
      setReviewNote('');
      toast({
        title: isZh ? '审核完成' : 'Review Completed',
      });
    },
    onError: (error: any) => {
      toast({
        title: isZh ? '审核失败' : 'Review Failed',
        description: error.message,
        variant: 'destructive',
      });
    },
  });

  const models = modelsData?.data || [];
  const brands = brandsData?.data || [];
  const categories = categoriesData?.data || [];
  const submissions = submissionsData?.data || [];

  const filteredModels = models.filter((m: AIModel) =>
    !searchQuery ||
    m.name?.toLowerCase().includes(searchQuery.toLowerCase()) ||
    m.name_zh?.toLowerCase().includes(searchQuery.toLowerCase()) ||
    m.model_id?.toLowerCase().includes(searchQuery.toLowerCase())
  );

  const handleEdit = (model: AIModel) => {
    setEditingModel(model);
    setOpenEdit(true);
  };

  const handleSaveEdit = () => {
    if (!editingModel) return;
    updateMutation.mutate({
      id: editingModel.id,
      updates: editingModel,
    });
  };

  const handleImport = () => {
    importMutation.mutate({ format: importFormat, data: importText });
  };

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (file) {
      setImportFile(file);
      const reader = new FileReader();
      reader.onload = (event) => {
        setImportText(event.target?.result as string);
      };
      reader.readAsText(file);
    }
  };

  const handleReview = (submission: MinerSubmission) => {
    setReviewingSubmission(submission);
    setOpenReview(true);
  };

  const handleApprove = () => {
    if (!reviewingSubmission) return;
    reviewMutation.mutate({
      id: reviewingSubmission.id,
      action: 'approve',
      note: reviewNote,
    });
  };

  const handleReject = () => {
    if (!reviewingSubmission) return;
    reviewMutation.mutate({
      id: reviewingSubmission.id,
      action: 'reject',
      note: reviewNote,
    });
  };

  const getStatusBadge = (status: string) => {
    switch (status) {
      case 'pending':
        return <Badge variant="outline" className="text-amber-600 border-amber-300"><Clock className="w-3 h-3 mr-1" />{isZh ? '待审核' : 'Pending'}</Badge>;
      case 'approved':
        return <Badge variant="default" className="bg-green-600"><CheckCircle className="w-3 h-3 mr-1" />{isZh ? '已通过' : 'Approved'}</Badge>;
      case 'rejected':
        return <Badge variant="outline" className="text-red-600 border-red-300"><XCircle className="w-3 h-3 mr-1" />{isZh ? '已拒绝' : 'Rejected'}</Badge>;
      default:
        return <Badge variant="outline">{status}</Badge>;
    }
  };

  const downloadTemplate = (format: 'csv' | 'json') => {
    let content = '';
    let filename = '';
    let mimeType = '';

    if (format === 'csv') {
      filename = 'model-import-template.csv';
      mimeType = 'text/csv';
      content = `name,provider,display_name,description,category,capabilities,context_window,price_input,price_output,icon,color,official_price,platform_price
openai/gpt-4o,openai,GPT-4o,OpenAI最强大的多模态模型,llm,"text-generation,vision,function-calling",128000,2.5,10.0,🤖,from-emerald-500 to-teal-500,$2.5/M,$2.0/M
anthropic/claude-3-5-sonnet,anthropic,Claude 3.5 Sonnet,Anthropic智能模型,llm,"text-generation,vision",200000,3.0,15.0,🧠,from-orange-500 to-amber-500,$3.0/M,$2.5/M
google/gemini-1.5-pro,google,Gemini 1.5 Pro,Google专业级模型,llm,"text-generation,vision",1000000,3.5,10.5,✨,from-blue-500 to-cyan-500,$3.5/M,$3.0/M`;
    } else {
      filename = 'model-import-template.json';
      mimeType = 'application/json';
      const template = [
        {
          name: "openai/gpt-4o",
          provider: "openai",
          display_name: "GPT-4o",
          description: "OpenAI最强大的多模态模型",
          category: "llm",
          capabilities: ["text-generation", "vision", "function-calling"],
          context_window: 128000,
          price_input: 2.5,
          price_output: 10.0,
          icon: "🤖",
          color: "from-emerald-500 to-teal-500",
          official_price: "$2.5/M",
          platform_price: "$2.0/M"
        },
        {
          name: "anthropic/claude-3-5-sonnet",
          provider: "anthropic",
          display_name: "Claude 3.5 Sonnet",
          description: "Anthropic智能模型",
          category: "llm",
          capabilities: ["text-generation", "vision"],
          context_window: 200000,
          price_input: 3.0,
          price_output: 15.0,
          icon: "🧠",
          color: "from-orange-500 to-amber-500",
          official_price: "$3.0/M",
          platform_price: "$2.5/M"
        }
      ];
      content = JSON.stringify(template, null, 2);
    }

    const blob = new Blob([content], { type: mimeType });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
  };

  if (isLoading) return <PageSkeleton />;

  return (
    <div className="min-h-screen bg-gray-50 p-6">
      <div className="w-full">
        {/* 页面标题 */}
        <div className="flex items-center justify-between mb-6">
          <div>
            <div className="flex items-center gap-2 text-2xl font-bold text-gray-900">
              <Cpu className="w-6 h-6" />
              {isZh ? 'AI 模型管理' : 'AI Models Management'}
            </div>
            <div className="text-sm text-gray-600 mt-1">
              {isZh
                ? '管理平台所有 AI 模型（官方 + 矿工），批量导入，审核矿工提交'
                : 'Manage all AI models (Official + Miner), batch import, review miner submissions'}
            </div>
          </div>
          <div className="flex gap-2">
            <Button
              variant="outline"
              onClick={() => syncMutation.mutate()}
              disabled={syncMutation.isPending}
            >
              <RefreshCw className={`w-4 h-4 mr-1 ${syncMutation.isPending ? 'animate-spin' : ''}`} />
              {isZh ? '从 LiteLLM 同步' : 'Sync from LiteLLM'}
            </Button>
            <Button
              variant="outline"
              onClick={() => setOpenImport(true)}
            >
              <Upload className="w-4 h-4 mr-1" />
              {isZh ? '批量导入' : 'Batch Import'}
            </Button>
          </div>
        </div>

        {/* 统计卡片 */}
        <div className="grid grid-cols-1 md:grid-cols-5 gap-4 mb-6">
          <Card>
            <CardContent className="p-4">
              <div className="text-sm text-gray-600">{isZh ? '总模型数' : 'Total Models'}</div>
              <div className="text-2xl font-bold">{models.length}</div>
            </CardContent>
          </Card>
          <Card>
            <CardContent className="p-4">
              <div className="text-sm text-gray-600">{isZh ? '官方模型' : 'Official'}</div>
              <div className="text-2xl font-bold">
                {models.filter((m: AIModel) => m.is_litellm_bound).length}
              </div>
            </CardContent>
          </Card>
          <Card>
            <CardContent className="p-4">
              <div className="text-sm text-gray-600">{isZh ? '矿工模型' : 'Miner'}</div>
              <div className="text-2xl font-bold">
                {models.filter((m: AIModel) => !m.is_litellm_bound).length}
              </div>
            </CardContent>
          </Card>
          <Card>
            <CardContent className="p-4">
              <div className="text-sm text-gray-600">{isZh ? '品牌数' : 'Brands'}</div>
              <div className="text-2xl font-bold">{brands.length}</div>
            </CardContent>
          </Card>
          <Card>
            <CardContent className="p-4">
              <div className="text-sm text-gray-600">{isZh ? '待审核提交' : 'Pending Reviews'}</div>
              <div className="text-2xl font-bold">
                {submissions.filter((s: MinerSubmission) => s.status === 'pending').length}
              </div>
            </CardContent>
          </Card>
        </div>

        {/* 主标签页 */}
        <Tabs value={activeTab} onValueChange={setActiveTab} className="w-full">
          <TabsList className="grid w-full grid-cols-3 mb-4">
            <TabsTrigger value="models">{isZh ? '模型列表' : 'Models'}</TabsTrigger>
            <TabsTrigger value="submissions">
              {isZh ? '矿工提交审核' : 'Miner Submissions'}
              {submissions.filter((s: MinerSubmission) => s.status === 'pending').length > 0 && (
                <Badge variant="destructive" className="ml-2">
                  {submissions.filter((s: MinerSubmission) => s.status === 'pending').length}
                </Badge>
              )}
            </TabsTrigger>
            <TabsTrigger value="import">{isZh ? '导入记录' : 'Import History'}</TabsTrigger>
          </TabsList>

          {/* 模型列表标签 */}
          <TabsContent value="models">
            {/* 搜索栏 */}
            <Card className="mb-4">
              <CardContent className="p-4">
                <Input
                  placeholder={isZh ? '搜索模型名称或 ID...' : 'Search model name or ID...'}
                  value={searchQuery}
                  onChange={(e) => setSearchQuery(e.target.value)}
                />
              </CardContent>
            </Card>

            {/* 模型列表 */}
            <Card>
              <CardContent className="p-4">
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead className="border-b">
                      <tr className="text-gray-500">
                        <th className="py-2 text-left">{isZh ? '模型 ID' : 'Model ID'}</th>
                        <th className="py-2 text-left">{isZh ? '名称' : 'Name'}</th>
                        <th className="py-2 text-left">{isZh ? '来源' : 'Source'}</th>
                        <th className="py-2 text-left">{isZh ? '分类' : 'Category'}</th>
                        <th className="py-2 text-left">{isZh ? '状态' : 'Status'}</th>
                        <th className="py-2 text-left">{isZh ? '使用量' : 'Usage'}</th>
                        <th className="py-2 text-left">{isZh ? '操作' : 'Actions'}</th>
                      </tr>
                    </thead>
                    <tbody>
                      {filteredModels.length === 0 && (
                        <tr>
                          <td className="py-6 text-center text-gray-400" colSpan={7}>
                            {isZh ? '没有找到模型' : 'No models found'}
                          </td>
                        </tr>
                      )}
                      {filteredModels.map((model: AIModel) => (
                        <tr key={model.id} className="border-b last:border-0 hover:bg-gray-50">
                          <td className="py-2 font-mono text-xs">{model.model_id}</td>
                          <td className="py-2">
                            <div>{model.name}</div>
                            {model.name_zh && (
                              <div className="text-xs text-gray-500">{model.name_zh}</div>
                            )}
                          </td>
                          <td className="py-2">
                            <Badge variant={model.is_litellm_bound ? 'default' : 'outline'}>
                              {model.is_litellm_bound
                                ? isZh
                                  ? '官方'
                                  : 'Official'
                                : isZh
                                ? '矿工'
                                : 'Miner'}
                            </Badge>
                          </td>
                          <td className="py-2">{model.category_name || '-'}</td>
                          <td className="py-2">
                            <Badge variant={model.status === 'active' ? 'default' : 'outline'}>
                              {model.status}
                            </Badge>
                          </td>
                          <td className="py-2">{model.usage_count || 0}</td>
                          <td className="py-2">
                            <div className="flex gap-1">
                              <Button
                                size="sm"
                                variant="outline"
                                onClick={() => handleEdit(model)}
                              >
                                <Edit className="w-3 h-3" />
                              </Button>
                              <Button
                                size="sm"
                                variant="outline"
                                onClick={() => {
                                  if (confirm(isZh ? '确定删除？' : 'Confirm delete?')) {
                                    deleteMutation.mutate(model.id);
                                  }
                                }}
                              >
                                <Trash2 className="w-3 h-3" />
                              </Button>
                            </div>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              </CardContent>
            </Card>
          </TabsContent>

          {/* 矿工提交审核标签 */}
          <TabsContent value="submissions">
            <Card>
              <CardHeader>
                <div className="flex items-center justify-between">
                  <CardTitle>{isZh ? '矿工模型提交审核' : 'Miner Model Submissions'}</CardTitle>
                  <Select
                    value={submissionFilter}
                    onValueChange={(v) => setSubmissionFilter(v as any)}
                  >
                    <SelectTrigger className="w-32">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="all">{isZh ? '全部' : 'All'}</SelectItem>
                      <SelectItem value="pending">{isZh ? '待审核' : 'Pending'}</SelectItem>
                      <SelectItem value="approved">{isZh ? '已通过' : 'Approved'}</SelectItem>
                      <SelectItem value="rejected">{isZh ? '已拒绝' : 'Rejected'}</SelectItem>
                    </SelectContent>
                  </Select>
                </div>
              </CardHeader>
              <CardContent>
                {isLoadingSubmissions ? (
                  <PageSkeleton />
                ) : submissions.length === 0 ? (
                  <div className="text-center py-8 text-gray-500">
                    {isZh ? '暂无矿工提交' : 'No miner submissions'}
                  </div>
                ) : (
                  <div className="space-y-4">
                    {submissions.map((submission: MinerSubmission) => (
                      <Card key={submission.id} className="border-l-4 border-l-amber-400">
                        <CardContent className="p-4">
                          <div className="flex items-start justify-between">
                            <div className="flex-1">
                              <div className="flex items-center gap-2 mb-2">
                                <h3 className="font-semibold">{submission.display_name}</h3>
                                {getStatusBadge(submission.status)}
                              </div>
                              <div className="grid grid-cols-2 md:grid-cols-4 gap-4 text-sm text-gray-600 mb-3">
                                <div>
                                  <span className="text-gray-400">{isZh ? '矿工' : 'Miner'}:</span>
                                  <div className="flex items-center gap-1">
                                    <User className="w-3 h-3" />
                                    {submission.miner_name}
                                  </div>
                                </div>
                                <div>
                                  <span className="text-gray-400">{isZh ? '模型' : 'Model'}:</span>
                                  <div>{submission.model_name}</div>
                                </div>
                                <div>
                                  <span className="text-gray-400">{isZh ? '延迟' : 'Latency'}:</span>
                                  <div>{submission.latency}ms</div>
                                </div>
                                <div>
                                  <span className="text-gray-400">{isZh ? '价格' : 'Price'}:</span>
                                  <div>${submission.price_per_token}/token</div>
                                </div>
                              </div>
                              <div className="text-sm text-gray-600 mb-2">
                                <span className="text-gray-400">{isZh ? '描述' : 'Description'}:</span>
                                <div>{submission.description}</div>
                              </div>
                              <div className="text-xs text-gray-400">
                                {isZh ? '提交时间' : 'Submitted'}: {new Date(submission.submitted_at).toLocaleString()}
                              </div>
                            </div>
                            {submission.status === 'pending' && (
                              <div className="flex gap-2 ml-4">
                                <Button
                                  size="sm"
                                  onClick={() => handleReview(submission)}
                                >
                                  {isZh ? '审核' : 'Review'}
                                </Button>
                              </div>
                            )}
                          </div>
                        </CardContent>
                      </Card>
                    ))}
                  </div>
                )}
              </CardContent>
            </Card>
          </TabsContent>

          {/* 导入记录标签 */}
          <TabsContent value="import">
            <Card>
              <CardHeader>
                <CardTitle>{isZh ? '批量导入说明' : 'Batch Import Guide'}</CardTitle>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="text-sm text-gray-600">
                  <h4 className="font-semibold mb-2">{isZh ? '支持格式' : 'Supported Formats'}</h4>
                  <ul className="list-disc list-inside space-y-1">
                    <li>CSV - 适合 Excel 编辑</li>
                    <li>JSON - 适合程序化生成</li>
                  </ul>
                </div>
                <div className="text-sm text-gray-600">
                  <h4 className="font-semibold mb-2">{isZh ? '必填字段' : 'Required Fields'}</h4>
                  <ul className="list-disc list-inside space-y-1">
                    <li>name - 模型唯一标识</li>
                    <li>provider - 提供商 (openai, anthropic, google 等)</li>
                  </ul>
                </div>
                <div className="text-sm text-gray-600">
                  <h4 className="font-semibold mb-2">{isZh ? '提供商类型' : 'Provider Types'}</h4>
                  <ul className="list-disc list-inside space-y-1">
                    <li><strong>{isZh ? '官方渠道' : 'Official'}:</strong> openai, anthropic, google, azure, bedrock ({isZh ? '高并发' : 'High concurrency'})</li>
                    <li><strong>{isZh ? '社区渠道' : 'Community'}:</strong> huggingface, ollama, groq, together ({isZh ? '可能有并发限制' : 'May have concurrency limits'})</li>
                  </ul>
                </div>
                <div className="flex gap-2">
                  <Button variant="outline" onClick={() => downloadTemplate('csv')}>
                    <Download className="w-4 h-4 mr-1" />
                    {isZh ? '下载 CSV 模板' : 'Download CSV Template'}
                  </Button>
                  <Button variant="outline" onClick={() => downloadTemplate('json')}>
                    <Download className="w-4 h-4 mr-1" />
                    {isZh ? '下载 JSON 模板' : 'Download JSON Template'}
                  </Button>
                </div>
              </CardContent>
            </Card>
          </TabsContent>
        </Tabs>
      </div>

      {/* 编辑弹窗 */}
      <Dialog open={openEdit} onOpenChange={setOpenEdit}>
        <DialogContent className="max-w-5xl max-h-[85vh] overflow-y-auto">
          <DialogHeader>
            <DialogTitle>{isZh ? '编辑模型信息' : 'Edit Model Information'}</DialogTitle>
          </DialogHeader>
          {editingModel && (
            <div className="space-y-6">
              {/* 基本信息 */}
              <div className="space-y-3">
                <h3 className="text-sm font-semibold text-gray-900 border-b pb-2">
                  {isZh ? '基本信息' : 'Basic Information'}
                </h3>
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <Label>{isZh ? '模型 ID' : 'Model ID'}</Label>
                    <Input
                      value={editingModel.model_id}
                      onChange={(e) =>
                        setEditingModel({ ...editingModel, model_id: e.target.value })
                      }
                      placeholder="gpt-4o"
                    />
                  </div>
                  <div>
                    <Label>{isZh ? '英文名称' : 'Name (EN)'}</Label>
                    <Input
                      value={editingModel.name}
                      onChange={(e) => setEditingModel({ ...editingModel, name: e.target.value })}
                      placeholder="GPT-4 Optimized"
                    />
                  </div>
                  <div>
                    <Label>{isZh ? '中文名称' : 'Name (ZH)'}</Label>
                    <Input
                      value={editingModel.name_zh || ''}
                      onChange={(e) =>
                        setEditingModel({ ...editingModel, name_zh: e.target.value })
                      }
                      placeholder="GPT-4 优化版"
                    />
                  </div>
                  <div>
                    <Label>{isZh ? '图标 Emoji' : 'Icon Emoji'}</Label>
                    <Input
                      value={editingModel.icon || ''}
                      onChange={(e) => setEditingModel({ ...editingModel, icon: e.target.value })}
                      placeholder="🤖"
                      maxLength={4}
                    />
                  </div>
                  <div className="col-span-2">
                    <Label>{isZh ? '英文描述' : 'Description (EN)'}</Label>
                    <Textarea
                      value={editingModel.description || ''}
                      onChange={(e) =>
                        setEditingModel({ ...editingModel, description: e.target.value })
                      }
                      placeholder="Advanced language model for complex tasks"
                      rows={2}
                    />
                  </div>
                  <div className="col-span-2">
                    <Label>{isZh ? '中文描述' : 'Description (ZH)'}</Label>
                    <Textarea
                      value={editingModel.description_zh || ''}
                      onChange={(e) =>
                        setEditingModel({ ...editingModel, description_zh: e.target.value })
                      }
                      placeholder="用于复杂任务的高级语言模型"
                      rows={2}
                    />
                  </div>
                </div>
              </div>

              {/* 分类和品牌 */}
              <div className="space-y-3">
                <h3 className="text-sm font-semibold text-gray-900 border-b pb-2">
                  {isZh ? '分类和品牌' : 'Category & Brand'}
                </h3>
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <Label>{isZh ? '品牌' : 'Brand'}</Label>
                    <Select
                      value={editingModel.brand_id || ''}
                      onValueChange={(value) =>
                        setEditingModel({ ...editingModel, brand_id: value })
                      }
                    >
                      <SelectTrigger>
                        <SelectValue placeholder={isZh ? '选择品牌' : 'Select brand'} />
                      </SelectTrigger>
                      <SelectContent>
                        {brands.map((brand: any) => (
                          <SelectItem key={brand.id} value={brand.id}>
                            {isZh ? brand.name_zh || brand.name : brand.name}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </div>
                  <div>
                    <Label>{isZh ? '分类' : 'Category'}</Label>
                    <Select
                      value={editingModel.category_id || ''}
                      onValueChange={(value) =>
                        setEditingModel({ ...editingModel, category_id: value })
                      }
                    >
                      <SelectTrigger>
                        <SelectValue placeholder={isZh ? '选择分类' : 'Select category'} />
                      </SelectTrigger>
                      <SelectContent>
                        {categories.map((cat: any) => (
                          <SelectItem key={cat.id} value={cat.id}>
                            {cat.icon} {isZh ? cat.name_zh || cat.name : cat.name}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  </div>
                  <div>
                    <Label>{isZh ? '颜色类 (Tailwind)' : 'Color Class (Tailwind)'}</Label>
                    <Input
                      value={editingModel.color || ''}
                      onChange={(e) => setEditingModel({ ...editingModel, color: e.target.value })}
                      placeholder="from-green-500 to-emerald-500"
                    />
                  </div>
                </div>
              </div>

              {/* LiteLLM 绑定信息 */}
              <div className="space-y-3">
                <h3 className="text-sm font-semibold text-gray-900 border-b pb-2">
                  {isZh ? 'LiteLLM 绑定' : 'LiteLLM Binding'}
                </h3>
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <Label>{isZh ? 'LiteLLM 模型 ID' : 'LiteLLM Model ID'}</Label>
                    <Input
                      value={editingModel.litellm_model_id || ''}
                      onChange={(e) =>
                        setEditingModel({ ...editingModel, litellm_model_id: e.target.value })
                      }
                      placeholder="gpt-4o"
                    />
                  </div>
                  <div>
                    <Label>{isZh ? 'LiteLLM Provider' : 'LiteLLM Provider'}</Label>
                    <Input
                      value={editingModel.litellm_provider || ''}
                      onChange={(e) =>
                        setEditingModel({ ...editingModel, litellm_provider: e.target.value })
                      }
                      placeholder="openai"
                    />
                  </div>
                  <div className="flex items-center space-x-2">
                    <Switch
                      checked={editingModel.is_litellm_bound || false}
                      onCheckedChange={(checked) =>
                        setEditingModel({ ...editingModel, is_litellm_bound: checked })
                      }
                    />
                    <Label>{isZh ? '绑定到 LiteLLM' : 'Bind to LiteLLM'}</Label>
                  </div>
                </div>
              </div>

              {/* 定价信息 */}
              <div className="space-y-3">
                <h3 className="text-sm font-semibold text-gray-900 border-b pb-2">
                  {isZh ? '定价信息' : 'Pricing Information'}
                </h3>
                <div className="grid grid-cols-3 gap-4">
                  <div>
                    <Label>{isZh ? '价格比率' : 'Price Ratio'}</Label>
                    <Input
                      value={editingModel.price_ratio || ''}
                      onChange={(e) =>
                        setEditingModel({ ...editingModel, price_ratio: e.target.value })
                      }
                      placeholder="1:500"
                    />
                  </div>
                  <div>
                    <Label>{isZh ? '折扣百分比 (%)' : 'Discount Percent (%)'}</Label>
                    <Input
                      type="number"
                      value={editingModel.discount_percent || ''}
                      onChange={(e) =>
                        setEditingModel({
                          ...editingModel,
                          discount_percent: parseInt(e.target.value) || 0,
                        })
                      }
                      placeholder="50"
                      min="0"
                      max="100"
                    />
                  </div>
                </div>
              </div>

              {/* 性能指标 */}
              <div className="space-y-3">
                <h3 className="text-sm font-semibold text-gray-900 border-b pb-2">
                  {isZh ? '性能指标' : 'Performance Metrics'}
                </h3>
                <div className="grid grid-cols-3 gap-4">
                  <div>
                    <Label>{isZh ? '平均延迟 (ms)' : 'Avg Latency (ms)'}</Label>
                    <Input
                      type="number"
                      value={editingModel.avg_latency || ''}
                      onChange={(e) =>
                        setEditingModel({
                          ...editingModel,
                          avg_latency: parseInt(e.target.value) || 0,
                        })
                      }
                      placeholder="120"
                      min="0"
                    />
                  </div>
                  <div>
                    <Label>{isZh ? '准确率 (%)' : 'Accuracy Rate (%)'}</Label>
                    <Input
                      type="number"
                      value={editingModel.accuracy_rate || ''}
                      onChange={(e) =>
                        setEditingModel({
                          ...editingModel,
                          accuracy_rate: parseFloat(e.target.value) || 0,
                        })
                      }
                      placeholder="95.5"
                      min="0"
                      max="100"
                      step="0.1"
                    />
                  </div>
                </div>
              </div>

              {/* 提供商数量 */}
              <div className="space-y-3">
                <h3 className="text-sm font-semibold text-gray-900 border-b pb-2">
                  {isZh ? '提供商数量' : 'Provider Count'}
                </h3>
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <Label>{isZh ? '官方提供商数量' : 'Official Provider Count'}</Label>
                    <Input
                      type="number"
                      value={editingModel.official_provider_count || ''}
                      onChange={(e) =>
                        setEditingModel({
                          ...editingModel,
                          official_provider_count: parseInt(e.target.value) || 0,
                        })
                      }
                      placeholder="0"
                      min="0"
                    />
                  </div>
                  <div>
                    <Label>{isZh ? '社区提供商数量' : 'Community Provider Count'}</Label>
                    <Input
                      type="number"
                      value={editingModel.community_provider_count || ''}
                      onChange={(e) =>
                        setEditingModel({
                          ...editingModel,
                          community_provider_count: parseInt(e.target.value) || 0,
                        })
                      }
                      placeholder="0"
                      min="0"
                    />
                  </div>
                </div>
              </div>

              {/* 状态和可见性 */}
              <div className="space-y-3">
                <h3 className="text-sm font-semibold text-gray-900 border-b pb-2">
                  {isZh ? '状态和可见性' : 'Status & Visibility'}
                </h3>
                <div className="grid grid-cols-3 gap-4">
                  <div>
                    <Label>{isZh ? '状态' : 'Status'}</Label>
                    <Select
                      value={editingModel.status || 'active'}
                      onValueChange={(value) =>
                        setEditingModel({ ...editingModel, status: value })
                      }
                    >
                      <SelectTrigger>
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="active">
                          {isZh ? '活跃' : 'Active'}
                        </SelectItem>
                        <SelectItem value="inactive">
                          {isZh ? '不活跃' : 'Inactive'}
                        </SelectItem>
                        <SelectItem value="maintenance">
                          {isZh ? '维护中' : 'Maintenance'}
                        </SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                  <div>
                    <Label>{isZh ? '可见性' : 'Visibility'}</Label>
                    <Select
                      value={editingModel.visibility || 'public'}
                      onValueChange={(value) =>
                        setEditingModel({ ...editingModel, visibility: value })
                      }
                    >
                      <SelectTrigger>
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="public">{isZh ? '公开' : 'Public'}</SelectItem>
                        <SelectItem value="private">{isZh ? '私有' : 'Private'}</SelectItem>
                        <SelectItem value="hidden">{isZh ? '隐藏' : 'Hidden'}</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                  <div>
                    <Label>{isZh ? '排序权重' : 'Sort Order'}</Label>
                    <Input
                      type="number"
                      value={editingModel.sort_order || ''}
                      onChange={(e) =>
                        setEditingModel({
                          ...editingModel,
                          sort_order: parseInt(e.target.value) || 0,
                        })
                      }
                      placeholder="0"
                    />
                  </div>
                </div>
                <div className="flex items-center space-x-2 pt-2">
                  <Switch
                    checked={editingModel.is_featured || false}
                    onCheckedChange={(checked) =>
                      setEditingModel({ ...editingModel, is_featured: checked })
                    }
                  />
                  <Label>{isZh ? '设为推荐模型' : 'Set as Featured Model'}</Label>
                </div>
              </div>
            </div>
          )}
          <div className="flex justify-end gap-2 pt-4 border-t">
            <Button variant="outline" onClick={() => setOpenEdit(false)}>
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button onClick={handleSaveEdit} disabled={updateMutation.isPending}>
              {updateMutation.isPending ? (isZh ? '保存中...' : 'Saving...') : (isZh ? '保存' : 'Save')}
            </Button>
          </div>
        </DialogContent>
      </Dialog>

      {/* 批量导入弹窗 */}
      <Dialog open={openImport} onOpenChange={setOpenImport}>
        <DialogContent className="max-w-3xl max-h-[85vh] overflow-y-auto">
          <DialogHeader>
            <DialogTitle>{isZh ? '批量导入模型' : 'Batch Import Models'}</DialogTitle>
          </DialogHeader>
          <div className="space-y-4">
            {/* 格式选择 */}
            <div className="flex gap-4">
              <Button
                variant={importFormat === 'csv' ? 'default' : 'outline'}
                onClick={() => setImportFormat('csv')}
              >
                <FileText className="w-4 h-4 mr-1" />
                CSV
              </Button>
              <Button
                variant={importFormat === 'json' ? 'default' : 'outline'}
                onClick={() => setImportFormat('json')}
              >
                <Database className="w-4 h-4 mr-1" />
                JSON
              </Button>
            </div>

            {/* 文件上传 */}
            <div className="border-2 border-dashed border-gray-300 rounded-lg p-6 text-center">
              <input
                type="file"
                ref={fileInputRef}
                onChange={handleFileChange}
                accept={importFormat === 'csv' ? '.csv' : '.json'}
                className="hidden"
              />
              <Upload className="w-8 h-8 mx-auto text-gray-400 mb-2" />
              <p className="text-sm text-gray-600 mb-2">
                {isZh ? '点击或拖拽文件到此处上传' : 'Click or drag file here to upload'}
              </p>
              <Button
                variant="outline"
                onClick={() => fileInputRef.current?.click()}
              >
                {isZh ? '选择文件' : 'Select File'}
              </Button>
              {importFile && (
                <p className="text-sm text-green-600 mt-2">
                  {isZh ? '已选择' : 'Selected'}: {importFile.name}
                </p>
              )}
            </div>

            {/* 文本输入 */}
            <div>
              <Label>{isZh ? '或直接粘贴内容' : 'Or paste content directly'}</Label>
              <Textarea
                value={importText}
                onChange={(e) => setImportText(e.target.value)}
                placeholder={importFormat === 'csv'
                  ? 'name,provider,display_name,description,category,...'
                  : '[\n  {\n    "name": "gpt-4o",\n    "provider": "openai",\n    ...\n  }\n]'
                }
                rows={10}
                className="font-mono text-xs"
              />
            </div>

            {/* 模板下载 */}
            <div className="flex gap-2">
              <Button variant="outline" size="sm" onClick={() => downloadTemplate('csv')}>
                <Download className="w-4 h-4 mr-1" />
                {isZh ? 'CSV 模板' : 'CSV Template'}
              </Button>
              <Button variant="outline" size="sm" onClick={() => downloadTemplate('json')}>
                <Download className="w-4 h-4 mr-1" />
                {isZh ? 'JSON 模板' : 'JSON Template'}
              </Button>
            </div>
          </div>
          <div className="flex justify-end gap-2 pt-4 border-t">
            <Button variant="outline" onClick={() => setOpenImport(false)}>
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button
              onClick={handleImport}
              disabled={importMutation.isPending || (!importText && !importFile)}
            >
              {importMutation.isPending
                ? (isZh ? '导入中...' : 'Importing...')
                : (isZh ? '导入' : 'Import')}
            </Button>
          </div>
        </DialogContent>
      </Dialog>

      {/* 审核弹窗 */}
      <Dialog open={openReview} onOpenChange={setOpenReview}>
        <DialogContent className="max-w-2xl">
          <DialogHeader>
            <DialogTitle>{isZh ? '审核矿工提交' : 'Review Miner Submission'}</DialogTitle>
          </DialogHeader>
          {reviewingSubmission && (
            <div className="space-y-4">
              <div className="bg-gray-50 p-4 rounded-lg">
                <div className="grid grid-cols-2 gap-4 text-sm">
                  <div>
                    <span className="text-gray-500">{isZh ? '矿工' : 'Miner'}:</span>
                    <div className="font-medium">{reviewingSubmission.miner_name}</div>
                  </div>
                  <div>
                    <span className="text-gray-500">{isZh ? '模型' : 'Model'}:</span>
                    <div className="font-medium">{reviewingSubmission.model_name}</div>
                  </div>
                  <div>
                    <span className="text-gray-500">{isZh ? '显示名称' : 'Display Name'}:</span>
                    <div className="font-medium">{reviewingSubmission.display_name}</div>
                  </div>
                  <div>
                    <span className="text-gray-500">{isZh ? '提供商' : 'Provider'}:</span>
                    <div className="font-medium">{reviewingSubmission.provider}</div>
                  </div>
                  <div>
                    <span className="text-gray-500">{isZh ? '延迟' : 'Latency'}:</span>
                    <div className="font-medium">{reviewingSubmission.latency}ms</div>
                  </div>
                  <div>
                    <span className="text-gray-500">{isZh ? '吞吐量' : 'Throughput'}:</span>
                    <div className="font-medium">{reviewingSubmission.throughput} req/s</div>
                  </div>
                  <div>
                    <span className="text-gray-500">{isZh ? '最大并发' : 'Max Concurrency'}:</span>
                    <div className="font-medium">{reviewingSubmission.max_concurrency}</div>
                  </div>
                  <div>
                    <span className="text-gray-500">{isZh ? '价格' : 'Price'}:</span>
                    <div className="font-medium">${reviewingSubmission.price_per_token}/token</div>
                  </div>
                </div>
                <div className="mt-4">
                  <span className="text-gray-500">{isZh ? '描述' : 'Description'}:</span>
                  <div className="mt-1">{reviewingSubmission.description}</div>
                </div>
                <div className="mt-4">
                  <span className="text-gray-500">{isZh ? 'API 端点' : 'API Endpoint'}:</span>
                  <div className="font-mono text-xs mt-1">{reviewingSubmission.api_endpoint}</div>
                </div>
              </div>

              <div>
                <Label>{isZh ? '审核备注' : 'Review Note'}</Label>
                <Textarea
                  value={reviewNote}
                  onChange={(e) => setReviewNote(e.target.value)}
                  placeholder={isZh ? '输入审核备注（可选）...' : 'Enter review note (optional)...'}
                  rows={3}
                />
              </div>
            </div>
          )}
          <div className="flex justify-end gap-2 pt-4 border-t">
            <Button variant="outline" onClick={() => setOpenReview(false)}>
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button
              variant="destructive"
              onClick={handleReject}
              disabled={reviewMutation.isPending}
            >
              <XCircle className="w-4 h-4 mr-1" />
              {isZh ? '拒绝' : 'Reject'}
            </Button>
            <Button
              onClick={handleApprove}
              disabled={reviewMutation.isPending}
            >
              <CheckCircle className="w-4 h-4 mr-1" />
              {isZh ? '批准' : 'Approve'}
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </div>
  );
}
