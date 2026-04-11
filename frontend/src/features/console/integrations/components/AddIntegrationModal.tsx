import { useState } from 'react';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Textarea } from '@/components/ui/textarea';
import { useLanguage } from '@/context/LanguageContext';
import { MessageCircle, Code, Cloud, Link, Brain, Database } from 'lucide-react';

const TEXT = {
  title: { zh: '添加新集成', en: 'Add New Integration' },
  name: { zh: '集成名称', en: 'Integration Name' },
  namePlaceholder: { zh: '输入集成名称', en: 'Enter integration name' },
  type: { zh: '集成类型', en: 'Integration Type' },
  category: { zh: '分类', en: 'Category' },
  description: { zh: '描述', en: 'Description' },
  descriptionPlaceholder: { zh: '描述此集成的用途', en: 'Describe the purpose of this integration' },
  cancel: { zh: '取消', en: 'Cancel' },
  create: { zh: '创建', en: 'Create' }
};

const integrationTypes = [
  { value: 'slack', label: 'Slack', icon: MessageCircle },
  { value: 'github', label: 'GitHub', icon: Code },
  { value: 'aws_s3', label: 'AWS S3', icon: Cloud },
  { value: 'webhook', label: 'Webhook', icon: Link },
  { value: 'ai_assistant', label: 'AI Assistant', icon: Brain },
  { value: 'database', label: 'Database', icon: Database }
];

const categories = [
  { value: 'communication', label: { zh: '通讯协作', en: 'Communication' } },
  { value: 'development', label: { zh: '开发工具', en: 'Development' } },
  { value: 'cloud', label: { zh: '云服务', en: 'Cloud Services' } },
  { value: 'automation', label: { zh: '自动化', en: 'Automation' } },
  { value: 'ai', label: { zh: '人工智能', en: 'AI Services' } },
  { value: 'data', label: { zh: '数据服务', en: 'Data Services' } }
];

interface AddIntegrationModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSubmit: (data: {
    name: string;
    type: string;
    category: string;
    description: string;
  }) => void;
}

export default function AddIntegrationModal({ isOpen, onClose, onSubmit }: AddIntegrationModalProps) {
  const { isZh } = useLanguage();
  const [formData, setFormData] = useState({
    name: '',
    type: '',
    category: '',
    description: ''
  });

  const handleSubmit = () => {
    if (!formData.name || !formData.type || !formData.category) return;
    onSubmit(formData);
    setFormData({ name: '', type: '', category: '', description: '' });
  };

  return (
    <Dialog open={isOpen} onOpenChange={onClose}>
      <DialogContent className="max-w-md">
        <DialogHeader>
          <DialogTitle>{TEXT.title[isZh ? 'zh' : 'en']}</DialogTitle>
        </DialogHeader>

        <div className="space-y-4">
          <div>
            <Label htmlFor="name">{TEXT.name[isZh ? 'zh' : 'en']}</Label>
            <Input
              id="name"
              value={formData.name}
              onChange={(e) => setFormData({ ...formData, name: e.target.value })}
              placeholder={TEXT.namePlaceholder[isZh ? 'zh' : 'en']}
            />
          </div>

          <div>
            <Label htmlFor="type">{TEXT.type[isZh ? 'zh' : 'en']}</Label>
            <Select value={formData.type} onValueChange={(value) => setFormData({ ...formData, type: value })}>
              <SelectTrigger>
                <SelectValue placeholder={isZh ? '选择集成类型' : 'Select integration type'} />
              </SelectTrigger>
              <SelectContent>
                {integrationTypes.map((type) => (
                  <SelectItem key={type.value} value={type.value}>
                    <div className="flex items-center gap-2">
                      <type.icon className="w-4 h-4" />
                      {type.label}
                    </div>
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <div>
            <Label htmlFor="category">{TEXT.category[isZh ? 'zh' : 'en']}</Label>
            <Select value={formData.category} onValueChange={(value) => setFormData({ ...formData, category: value })}>
              <SelectTrigger>
                <SelectValue placeholder={isZh ? '选择分类' : 'Select category'} />
              </SelectTrigger>
              <SelectContent>
                {categories.map((cat) => (
                  <SelectItem key={cat.value} value={cat.value}>
                    {cat.label[isZh ? 'zh' : 'en']}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <div>
            <Label htmlFor="description">{TEXT.description[isZh ? 'zh' : 'en']}</Label>
            <Textarea
              id="description"
              value={formData.description}
              onChange={(e) => setFormData({ ...formData, description: e.target.value })}
              placeholder={TEXT.descriptionPlaceholder[isZh ? 'zh' : 'en']}
              rows={3}
            />
          </div>
        </div>

        <div className="flex justify-end gap-2 pt-4">
          <Button variant="outline" onClick={onClose}>
            {TEXT.cancel[isZh ? 'zh' : 'en']}
          </Button>
          <Button
            onClick={handleSubmit}
            disabled={!formData.name || !formData.type || !formData.category}
          >
            {TEXT.create[isZh ? 'zh' : 'en']}
          </Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}
