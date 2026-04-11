import React, { useState, useEffect } from 'react';
import {
  X,
  Plus,
  Trash2,
  Briefcase,
  Building2,
  MapPin,
  Clock,
  DollarSign,
  Coins,
  Lock,
  Users,
  Star,
  Calendar,
  CheckCircle,
  AlertCircle,
  Zap,
  Target,
  Award,
  Heart,
  Globe,
  FileText,
  Settings
} from 'lucide-react';
import { useLanguage } from '../../../../context/LanguageContext';
import { Button } from '../../../../components/ui/button';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '../../../../components/ui/dialog';
import { Input } from '../../../../components/ui/input';
import { Textarea } from '../../../../components/ui/textarea';
import { Label } from '../../../../components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../../../../components/ui/select';
import { Badge } from '../../../../components/ui/badge';
import type { Job } from '../types';

interface Project {
  id: string;
  name: string;
  description: string;
  status: string;
}

interface PostJobModalProps {
  isOpen: boolean;
  onClose: () => void;
  onSubmit: (jobData: Partial<Job>) => void;
}

export function PostJobModal({ isOpen, onClose, onSubmit }: PostJobModalProps) {
  const { isZh } = useLanguage();
  const [projects, setProjects] = useState<Project[]>([]);
  const [loading, setLoading] = useState(false);
  const [formData, setFormData] = useState({
    title: '',
    company: '',
    location: '',
    r2rSalary: '',
    projectTokenSalary: '',
    projectTokenStakeDuration: '',
    type: 'full-time' as const,
    experience: '',
    description: '',
    requirements: [''],
    benefits: [''],
    skills: [] as string[],
    isRemote: false,
    isUrgent: false,
    deadline: '',
    projectId: ''
  });

  const [newSkill, setNewSkill] = useState('');
  const [newRequirement, setNewRequirement] = useState('');
  const [newBenefit, setNewBenefit] = useState('');

  const loadProjects = async () => {
    setLoading(true);
    try {
      const response = await fetch('/api/v2/admin/launchpad/projects');
      const data = await response.json();
      setProjects(data?.projects || []);
    } catch (error) {
      console.error('加载项目失败:', error);
    } finally {
      setLoading(false);
    }
  };

  // 加载项目列表
  useEffect(() => {
    if (isOpen) {
      loadProjects();
    }
  }, [isOpen]);

  const jobTypes = [
    { value: 'full-time', label: isZh ? '全职' : 'Full-time' },
    { value: 'part-time', label: isZh ? '兼职' : 'Part-time' },
    { value: 'contract', label: isZh ? '合同工' : 'Contract' },
    { value: 'freelance', label: isZh ? '自由职业' : 'Freelance' }
  ];

  const handleInputChange = (field: string, value: any) => {
    setFormData(prev => ({ ...prev, [field]: value }));
  };

  const handleAddSkill = () => {
    if (newSkill.trim() && !formData.skills.includes(newSkill.trim())) {
      setFormData(prev => ({
        ...prev,
        skills: [...prev.skills, newSkill.trim()]
      }));
      setNewSkill('');
    }
  };

  const handleRemoveSkill = (skill: string) => {
    setFormData(prev => ({
      ...prev,
      skills: prev.skills.filter(s => s !== skill)
    }));
  };

  const handleAddRequirement = () => {
    if (newRequirement.trim()) {
      setFormData(prev => ({
        ...prev,
        requirements: [...prev.requirements, newRequirement.trim()]
      }));
      setNewRequirement('');
    }
  };

  const handleRemoveRequirement = (index: number) => {
    setFormData(prev => ({
      ...prev,
      requirements: prev.requirements.filter((_, i) => i !== index)
    }));
  };

  const handleAddBenefit = () => {
    if (newBenefit.trim()) {
      setFormData(prev => ({
        ...prev,
        benefits: [...prev.benefits, newBenefit.trim()]
      }));
      setNewBenefit('');
    }
  };

  const handleRemoveBenefit = (index: number) => {
    setFormData(prev => ({
      ...prev,
      benefits: prev.benefits.filter((_, i) => i !== index)
    }));
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    
    // 组合薪资显示
    const combinedSalary = `${formData.r2rSalary} AIZC + ${formData.projectTokenSalary} 项目代币`;
    
    const jobData = {
      ...formData,
      salary: combinedSalary
    };
    
    onSubmit(jobData);
    onClose();
  };

  const handleClose = () => {
    setFormData({
      title: '',
      company: '',
      location: '',
      r2rSalary: '',
      projectTokenSalary: '',
      projectTokenStakeDuration: '',
      type: 'full-time',
      experience: '',
      description: '',
      requirements: [''],
      benefits: [''],
      skills: [],
      isRemote: false,
      isUrgent: false,
      deadline: '',
      projectId: ''
    });
    onClose();
  };

  return (
    <Dialog open={isOpen} onOpenChange={handleClose}>
      <DialogContent className="max-w-4xl max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-3 text-2xl font-bold">
            <div className="h-10 w-10 rounded-lg bg-gradient-to-br from-blue-500 to-indigo-500 text-white flex items-center justify-center">
              <Briefcase className="w-5 h-5" />
            </div>
            <div>
              <div>{isZh ? '发布职位' : 'Post Job'}</div>
              <div className="text-sm font-normal text-gray-500">
                {isZh ? '创建新的职位招聘信息' : 'Create new job posting'}
              </div>
            </div>
          </DialogTitle>
        </DialogHeader>

        <form onSubmit={handleSubmit} className="space-y-6">
          {/* 项目选择 */}
          <div className="p-4 bg-gradient-to-r from-blue-50 to-indigo-50 rounded-lg border border-blue-200">
            <Label htmlFor="projectId" className="flex items-center gap-2 text-sm font-medium text-gray-700 mb-3">
              <Target className="w-4 h-4 text-blue-600" />
              {isZh ? '关联项目' : 'Associated Project'} *
            </Label>
            <Select 
              value={formData.projectId} 
              onValueChange={(value) => handleInputChange('projectId', value)}
              required
            >
              <SelectTrigger>
                <SelectValue placeholder={isZh ? '请选择项目' : 'Select a project'} />
              </SelectTrigger>
              <SelectContent>
                {loading ? (
                  <SelectItem value="loading" disabled>
                    <div className="flex items-center gap-2">
                      <div className="w-4 h-4 border-2 border-gray-300 border-t-blue-600 rounded-full animate-spin" />
                      <span>{isZh ? '加载中...' : 'Loading...'}</span>
                    </div>
                  </SelectItem>
                ) : (
                  projects.map((project) => (
                    <SelectItem key={project.id} value={project.id}>
                      <div className="flex items-center gap-2">
                        <Briefcase className="w-4 h-4" />
                        <div>
                          <div className="font-medium">{project.name}</div>
                          <div className="text-sm text-gray-500">{project.description}</div>
                        </div>
                      </div>
                    </SelectItem>
                  ))
                )}
              </SelectContent>
            </Select>
            {formData.projectId && (
              <div className="mt-3 p-3 bg-white border border-blue-300 rounded-lg shadow-sm">
                <div className="flex items-center gap-2 text-blue-800">
                  <Briefcase className="w-4 h-4" />
                  <span className="font-medium">
                    {projects.find(p => p.id === formData.projectId)?.name}
                  </span>
                  <CheckCircle className="w-4 h-4 text-green-600" />
                </div>
                <p className="text-sm text-blue-600 mt-1">
                  {projects.find(p => p.id === formData.projectId)?.description}
                </p>
              </div>
            )}
          </div>

          {/* 基本信息 */}
          <div className="p-4 bg-gray-50 rounded-lg">
            <h3 className="flex items-center gap-2 text-lg font-semibold text-gray-800 mb-4">
              <Users className="w-5 h-5 text-blue-600" />
              {isZh ? '基本信息' : 'Basic Information'}
            </h3>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <Label htmlFor="title" className="flex items-center gap-2 text-sm font-medium text-gray-700 mb-2">
                  <Briefcase className="w-4 h-4 text-blue-600" />
                  {isZh ? '职位标题' : 'Job Title'} *
                </Label>
                <Input
                  id="title"
                  value={formData.title}
                  onChange={(e) => handleInputChange('title', e.target.value)}
                  placeholder={isZh ? '请输入职位标题' : 'Enter job title'}
                  required
                  className="pl-10"
                />
              </div>
              <div>
                <Label htmlFor="company" className="flex items-center gap-2 text-sm font-medium text-gray-700 mb-2">
                  <Building2 className="w-4 h-4 text-green-600" />
                  {isZh ? '公司名称' : 'Company Name'} *
                </Label>
                <Input
                  id="company"
                  value={formData.company}
                  onChange={(e) => handleInputChange('company', e.target.value)}
                  placeholder={isZh ? '请输入公司名称' : 'Enter company name'}
                  required
                  className="pl-10"
                />
              </div>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 gap-4 mt-4">
              <div>
                <Label htmlFor="location" className="flex items-center gap-2 text-sm font-medium text-gray-700 mb-2">
                  <MapPin className="w-4 h-4 text-red-600" />
                  {isZh ? '工作地点' : 'Location'} *
                </Label>
                <Input
                  id="location"
                  value={formData.location}
                  onChange={(e) => handleInputChange('location', e.target.value)}
                  placeholder={isZh ? '请输入工作地点' : 'Enter location'}
                  required
                  className="pl-10"
                />
              </div>
              <div>
                <Label htmlFor="type" className="flex items-center gap-2 text-sm font-medium text-gray-700 mb-2">
                  <Clock className="w-4 h-4 text-purple-600" />
                  {isZh ? '工作类型' : 'Job Type'} *
                </Label>
                <Select value={formData.type} onValueChange={(value) => handleInputChange('type', value)}>
                  <SelectTrigger className="pl-10">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {jobTypes.map((type) => (
                      <SelectItem key={type.value} value={type.value}>
                        {type.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>
            </div>
          </div>

          {/* 薪资配置 */}
          <div className="space-y-4">
            <div className="p-4 bg-gradient-to-r from-green-50 to-emerald-50 border border-green-200 rounded-lg">
              <h3 className="flex items-center gap-2 text-lg font-semibold text-green-800 mb-3">
                <DollarSign className="w-5 h-5" />
                {isZh ? '薪资配置' : 'Salary Configuration'}
              </h3>
              <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                <div>
                  <Label htmlFor="r2rSalary" className="flex items-center gap-2 text-sm font-medium text-gray-700 mb-2">
                    <Zap className="w-4 h-4 text-yellow-600" />
                    {isZh ? 'AIZC代币薪资' : 'AIZC Token Salary'} *
                  </Label>
                  <Input
                    id="r2rSalary"
                    value={formData.r2rSalary}
                    onChange={(e) => handleInputChange('r2rSalary', e.target.value)}
                    placeholder={isZh ? '如：5000-8000' : 'e.g. 5000-8000'}
                    required
                    className="pl-10"
                  />
                  <p className="text-xs text-gray-500 mt-1 flex items-center gap-1">
                    <CheckCircle className="w-3 h-3" />
                    {isZh ? '立即发放的平台代币' : 'Platform tokens paid immediately'}
                  </p>
                </div>
                <div>
                  <Label htmlFor="projectTokenSalary" className="flex items-center gap-2 text-sm font-medium text-gray-700 mb-2">
                    <Coins className="w-4 h-4 text-blue-600" />
                    {isZh ? '项目代币薪资' : 'Project Token Salary'} *
                  </Label>
                  <Input
                    id="projectTokenSalary"
                    value={formData.projectTokenSalary}
                    onChange={(e) => handleInputChange('projectTokenSalary', e.target.value)}
                    placeholder={isZh ? '如：1000-2000' : 'e.g. 1000-2000'}
                    required
                    className="pl-10"
                  />
                  <p className="text-xs text-gray-500 mt-1 flex items-center gap-1">
                    <Lock className="w-3 h-3" />
                    {isZh ? '需要质押的项目代币' : 'Project tokens to be staked'}
                  </p>
                </div>
                <div>
                  <Label htmlFor="projectTokenStakeDuration" className="flex items-center gap-2 text-sm font-medium text-gray-700 mb-2">
                    <Clock className="w-4 h-4 text-purple-600" />
                    {isZh ? '质押释放时间' : 'Stake Release Duration'} *
                  </Label>
                  <Select 
                    value={formData.projectTokenStakeDuration} 
                    onValueChange={(value) => handleInputChange('projectTokenStakeDuration', value)}
                    required
                  >
                    <SelectTrigger className="pl-10">
                      <SelectValue placeholder={isZh ? '选择释放时间' : 'Select release duration'} />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="1-month">{isZh ? '1个月后释放' : 'Release after 1 month'}</SelectItem>
                      <SelectItem value="3-months">{isZh ? '3个月后释放' : 'Release after 3 months'}</SelectItem>
                      <SelectItem value="6-months">{isZh ? '6个月后释放' : 'Release after 6 months'}</SelectItem>
                      <SelectItem value="12-months">{isZh ? '12个月后释放' : 'Release after 12 months'}</SelectItem>
                      <SelectItem value="project-completion">{isZh ? '项目完成后释放' : 'Release after project completion'}</SelectItem>
                    </SelectContent>
                  </Select>
                  <p className="text-xs text-gray-500 mt-1 flex items-center gap-1">
                    <Calendar className="w-3 h-3" />
                    {isZh ? '项目代币的释放时间' : 'When project tokens will be released'}
                  </p>
                </div>
              </div>
            </div>
          </div>

          <div className="p-4 bg-orange-50 rounded-lg border border-orange-200">
            <Label htmlFor="experience" className="flex items-center gap-2 text-sm font-medium text-gray-700 mb-2">
              <Award className="w-4 h-4 text-orange-600" />
              {isZh ? '经验要求' : 'Experience Required'} *
            </Label>
            <Input
              id="experience"
              value={formData.experience}
              onChange={(e) => handleInputChange('experience', e.target.value)}
              placeholder={isZh ? '如：3-5年' : 'e.g. 3-5 years'}
              required
              className="pl-10"
            />
          </div>

          {/* 技能要求 */}
          <div className="p-4 bg-purple-50 rounded-lg border border-purple-200">
            <Label className="flex items-center gap-2 text-sm font-medium text-gray-700 mb-3">
              <Star className="w-4 h-4 text-purple-600" />
              {isZh ? '技能要求' : 'Required Skills'}
            </Label>
            <div className="flex gap-2 mb-3">
              <Input
                value={newSkill}
                onChange={(e) => setNewSkill(e.target.value)}
                placeholder={isZh ? '添加技能' : 'Add skill'}
                onKeyPress={(e) => e.key === 'Enter' && (e.preventDefault(), handleAddSkill())}
                className="pl-10"
              />
              <Button type="button" onClick={handleAddSkill} className="bg-purple-600 hover:bg-purple-700">
                <Plus className="w-4 h-4" />
              </Button>
            </div>
            <div className="flex flex-wrap gap-2">
              {formData.skills.map((skill) => (
                <Badge key={skill} variant="secondary" className="flex items-center gap-1 bg-purple-100 text-purple-800 border-purple-200">
                  <Star className="w-3 h-3" />
                  {skill}
                  <button
                    type="button"
                    onClick={() => handleRemoveSkill(skill)}
                    className="ml-1 hover:text-red-500 transition-colors"
                  >
                    <X className="w-3 h-3" />
                  </button>
                </Badge>
              ))}
            </div>
          </div>

          {/* 职位描述 */}
          <div className="p-4 bg-indigo-50 rounded-lg border border-indigo-200">
            <Label htmlFor="description" className="flex items-center gap-2 text-sm font-medium text-gray-700 mb-3">
              <FileText className="w-4 h-4 text-indigo-600" />
              {isZh ? '职位描述' : 'Job Description'} *
            </Label>
            <Textarea
              id="description"
              value={formData.description}
              onChange={(e) => handleInputChange('description', e.target.value)}
              placeholder={isZh ? '请详细描述职位职责和工作内容' : 'Describe job responsibilities and duties'}
              rows={4}
              required
              className="resize-none"
            />
          </div>

          {/* 职位要求 */}
          <div className="p-4 bg-red-50 rounded-lg border border-red-200">
            <Label className="flex items-center gap-2 text-sm font-medium text-gray-700 mb-3">
              <AlertCircle className="w-4 h-4 text-red-600" />
              {isZh ? '职位要求' : 'Requirements'}
            </Label>
            <div className="space-y-2">
              {formData.requirements.map((req, index) => (
                <div key={index} className="flex gap-2">
                  <Input
                    value={req}
                    onChange={(e) => {
                      const newRequirements = [...formData.requirements];
                      newRequirements[index] = e.target.value;
                      handleInputChange('requirements', newRequirements);
                    }}
                    placeholder={isZh ? '输入要求' : 'Enter requirement'}
                  />
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onClick={() => handleRemoveRequirement(index)}
                    className="text-red-600 hover:text-red-700 hover:bg-red-50"
                  >
                    <Trash2 className="w-4 h-4" />
                  </Button>
                </div>
              ))}
              <div className="flex gap-2">
                <Input
                  value={newRequirement}
                  onChange={(e) => setNewRequirement(e.target.value)}
                  placeholder={isZh ? '添加新要求' : 'Add new requirement'}
                  onKeyPress={(e) => e.key === 'Enter' && (e.preventDefault(), handleAddRequirement())}
                />
                <Button type="button" onClick={handleAddRequirement} className="bg-red-600 hover:bg-red-700">
                  <Plus className="w-4 h-4" />
                </Button>
              </div>
            </div>
          </div>

          {/* 福利待遇 */}
          <div className="p-4 bg-green-50 rounded-lg border border-green-200">
            <Label className="flex items-center gap-2 text-sm font-medium text-gray-700 mb-3">
              <Heart className="w-4 h-4 text-green-600" />
              {isZh ? '福利待遇' : 'Benefits'}
            </Label>
            <div className="space-y-2">
              {formData.benefits.map((benefit, index) => (
                <div key={index} className="flex gap-2">
                  <Input
                    value={benefit}
                    onChange={(e) => {
                      const newBenefits = [...formData.benefits];
                      newBenefits[index] = e.target.value;
                      handleInputChange('benefits', newBenefits);
                    }}
                    placeholder={isZh ? '输入福利' : 'Enter benefit'}
                  />
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onClick={() => handleRemoveBenefit(index)}
                    className="text-green-600 hover:text-green-700 hover:bg-green-50"
                  >
                    <Trash2 className="w-4 h-4" />
                  </Button>
                </div>
              ))}
              <div className="flex gap-2">
                <Input
                  value={newBenefit}
                  onChange={(e) => setNewBenefit(e.target.value)}
                  placeholder={isZh ? '添加新福利' : 'Add new benefit'}
                  onKeyPress={(e) => e.key === 'Enter' && (e.preventDefault(), handleAddBenefit())}
                />
                <Button type="button" onClick={handleAddBenefit} className="bg-green-600 hover:bg-green-700">
                  <Plus className="w-4 h-4" />
                </Button>
              </div>
            </div>
          </div>

          {/* 其他选项 */}
          <div className="p-4 bg-gray-50 rounded-lg border border-gray-200">
            <h3 className="flex items-center gap-2 text-lg font-semibold text-gray-800 mb-4">
              <Settings className="w-5 h-5 text-gray-600" />
              {isZh ? '其他选项' : 'Additional Options'}
            </h3>
            <div className="space-y-4">
              <div className="flex items-center space-x-4 p-3 bg-white rounded-lg border border-gray-200">
                <input
                  type="checkbox"
                  id="isRemote"
                  checked={formData.isRemote}
                  onChange={(e) => handleInputChange('isRemote', e.target.checked)}
                  className="accent-blue-600 rounded"
                />
                <Label htmlFor="isRemote" className="flex items-center gap-2 cursor-pointer">
                  <Globe className="w-4 h-4 text-blue-600" />
                  {isZh ? '支持远程工作' : 'Remote work allowed'}
                </Label>
              </div>
              <div className="flex items-center space-x-4 p-3 bg-white rounded-lg border border-gray-200">
                <input
                  type="checkbox"
                  id="isUrgent"
                  checked={formData.isUrgent}
                  onChange={(e) => handleInputChange('isUrgent', e.target.checked)}
                  className="accent-red-600 rounded"
                />
                <Label htmlFor="isUrgent" className="flex items-center gap-2 cursor-pointer">
                  <AlertCircle className="w-4 h-4 text-red-600" />
                  {isZh ? '紧急招聘' : 'Urgent hiring'}
                </Label>
              </div>
              <div>
                <Label htmlFor="deadline" className="flex items-center gap-2 text-sm font-medium text-gray-700 mb-2">
                  <Calendar className="w-4 h-4 text-purple-600" />
                  {isZh ? '申请截止时间' : 'Application Deadline'}
                </Label>
                <Input
                  id="deadline"
                  type="date"
                  value={formData.deadline}
                  onChange={(e) => handleInputChange('deadline', e.target.value)}
                  className="pl-10"
                />
              </div>
            </div>
          </div>

          {/* 提交按钮 */}
          <div className="flex justify-end gap-4 pt-6 border-t border-gray-200">
            <Button type="button" variant="outline" onClick={handleClose} className="px-6">
              <X className="w-4 h-4 mr-2" />
              {isZh ? '取消' : 'Cancel'}
            </Button>
            <Button type="submit" className="bg-blue-600 hover:bg-blue-700 px-6">
              <Briefcase className="w-4 h-4 mr-2" />
              {isZh ? '发布职位' : 'Post Job'}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}
