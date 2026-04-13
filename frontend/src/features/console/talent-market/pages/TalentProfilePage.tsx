import { useQuery } from '@tanstack/react-query';
import { apiClient } from '@/services/api';
import { useToast } from '@/components/ui/use-toast';
import { Skeleton } from "@/components/ui/skeleton";
import { useState } from 'react';
import { useNavigationAdapter } from '@/packages/core/platform';
import {
  ArrowLeft,
  Edit,
  Save,
  X,
  Plus,
  Trash2,
  MapPin,
  DollarSign,
  Clock,
  ExternalLink,
  Camera
} from 'lucide-react';
import { useLanguage } from '../../../../context/LanguageContext';
import { Button } from '../../../../components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '../../../../components/ui/card';
import { Input } from '../../../../components/ui/input';
import { Textarea } from '../../../../components/ui/textarea';
import { Label } from '../../../../components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '../../../../components/ui/select';
import { Badge } from '../../../../components/ui/badge';
import { Avatar, AvatarFallback, AvatarImage } from '../../../../components/ui/avatar';
import { useTalentMarket } from '../hooks/useTalentMarket';
import type { Talent } from '../types';

export function TalentProfilePage() {
  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ['talentprofiles'],
    queryFn: async () => {
      const response = await apiClient.get('/v2/talentprofiles');
      return response.data;
    }
  });

  const { isZh } = useLanguage();
  const navigation = useNavigationAdapter();
  const { updateTalentProfile } = useTalentMarket();
  
  const [isEditing, setIsEditing] = useState(false);
  const [loading, setLoading] = useState(false);
  const [profile, setProfile] = useState<Talent>({
    id: 'current-user',
    name: '张AI',
    title: '高级AI工程师',
    avatar: '/avatars/talent1.jpg',
    location: '北京',
    experience: 5,
    skills: ['Python', 'TensorFlow', 'PyTorch', 'NLP', 'Computer Vision'],
    hourlyRate: '$80-120',
    availability: '2周内',
    rating: 4.9,
    completedJobs: 23,
    successRate: 96,
    bio: '专注于AI和机器学习领域，有丰富的项目经验，擅长自然语言处理和计算机视觉。',
    portfolio: [
      'https://github.com/zhangai/project1',
      'https://zhangai.dev/portfolio'
    ],
    verified: true,
    isOnline: true,
    participatedProjects: []
  });

  const [editData, setEditData] = useState(profile);
  const [newSkill, setNewSkill] = useState('');
  const [newPortfolio, setNewPortfolio] = useState('');


  const availabilityOptions = [
    { value: 'immediately', label: isZh ? '可立即开始' : 'Available immediately' },
    { value: '1week', label: isZh ? '1周内' : 'Within 1 week' },
    { value: '2weeks', label: isZh ? '2周内' : 'Within 2 weeks' },
    { value: '1month', label: isZh ? '1个月内' : 'Within 1 month' },
    { value: 'flexible', label: isZh ? '时间灵活' : 'Flexible timing' }
  ];

  const handleEdit = () => {
    setEditData(profile);
    setIsEditing(true);
  };

  const handleCancel = () => {
    setEditData(profile);
    setIsEditing(false);
  };

  const handleSave = async () => {
    setLoading(true);
    try {
      await updateTalentProfile(profile.id, editData);
      setProfile(editData);
      setIsEditing(false);
    } catch (error) {
      console.error('更新档案失败:', error);
    } finally {
      setLoading(false);
    }
  };

  const handleInputChange = (field: string, value: any) => {
    setEditData(prev => ({ ...prev, [field]: value }));
  };

  const handleAddSkill = () => {
    if (newSkill.trim() && !editData.skills.includes(newSkill.trim())) {
      setEditData(prev => ({
        ...prev,
        skills: [...prev.skills, newSkill.trim()]
      }));
      setNewSkill('');
    }
  };

  const handleRemoveSkill = (skill: string) => {
    setEditData(prev => ({
      ...prev,
      skills: prev.skills.filter(s => s !== skill)
    }));
  };

  const handleAddPortfolio = () => {
    if (newPortfolio.trim() && !editData.portfolio.includes(newPortfolio.trim())) {
      setEditData(prev => ({
        ...prev,
        portfolio: [...prev.portfolio, newPortfolio.trim()]
      }));
      setNewPortfolio('');
    }
  };

  const handleRemovePortfolio = (item: string) => {
    setEditData(prev => ({
      ...prev,
      portfolio: prev.portfolio.filter(p => p !== item)
    }));
  };

  return (
    <div className="min-h-screen bg-gray-50">
      <div className="container mx-auto px-6 py-8">
        {/* 头部 */}
        <div className="flex items-center gap-4 mb-8">
          <Button
            variant="outline"
            onClick={() => navigation.back()}
          >
            <ArrowLeft className="w-4 h-4 mr-2" />
            {isZh ? '返回' : 'Back'}
          </Button>
          <h1 className="text-3xl font-bold text-gray-900">
            {isZh ? '人才档案' : 'Talent Profile'}
          </h1>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
          {/* 左侧：基本信息 */}
          <div className="lg:col-span-1">
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center justify-between">
                  {isZh ? '基本信息' : 'Basic Information'}
                  {!isEditing && (
                    <Button size="sm" variant="outline" onClick={handleEdit}>
                      <Edit className="w-4 h-4 mr-1" />
                      {isZh ? '编辑' : 'Edit'}
                    </Button>
                  )}
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-6">
                {/* 头像 */}
                <div className="text-center">
                  <div className="relative inline-block">
                    <Avatar className="w-24 h-24 mx-auto">
                      <AvatarImage src={isEditing ? editData.avatar : profile.avatar} />
                      <AvatarFallback className="text-2xl">
                        {(isEditing ? editData.name : profile.name).charAt(0)}
                      </AvatarFallback>
                    </Avatar>
                    {isEditing && (
                      <Button
                        size="sm"
                        className="absolute -bottom-2 -right-2 rounded-full"
                        onClick={() => {/* 实现头像上传 */}}
                      >
                        <Camera className="w-4 h-4" />
                      </Button>
                    )}
                  </div>
                  {isEditing ? (
                    <Input
                      value={editData.avatar}
                      onChange={(e) => handleInputChange('avatar', e.target.value)}
                      placeholder={isZh ? '头像URL' : 'Avatar URL'}
                      className="mt-2"
                    />
                  ) : (
                    <div className="mt-2">
                      <h3 className="text-xl font-semibold">{profile.name}</h3>
                      <p className="text-gray-600">{profile.title}</p>
                      {profile.verified && (
                        <Badge className="mt-1 bg-green-100 text-green-800">
                          {isZh ? '已认证' : 'Verified'}
                        </Badge>
                      )}
                    </div>
                  )}
                </div>

                {/* 基本信息表单 */}
                <div className="space-y-4">
                  <div>
                    <Label className="text-sm font-medium text-gray-700">
                      {isZh ? '姓名' : 'Name'}
                    </Label>
                    {isEditing ? (
                      <Input
                        value={editData.name}
                        onChange={(e) => handleInputChange('name', e.target.value)}
                      />
                    ) : (
                      <p className="text-gray-900">{profile.name}</p>
                    )}
                  </div>

                  <div>
                    <Label className="text-sm font-medium text-gray-700">
                      {isZh ? '职位' : 'Title'}
                    </Label>
                    {isEditing ? (
                      <Input
                        value={editData.title}
                        onChange={(e) => handleInputChange('title', e.target.value)}
                      />
                    ) : (
                      <p className="text-gray-900">{profile.title}</p>
                    )}
                  </div>

                  <div>
                    <Label className="text-sm font-medium text-gray-700">
                      {isZh ? '所在地' : 'Location'}
                    </Label>
                    {isEditing ? (
                      <Input
                        value={editData.location}
                        onChange={(e) => handleInputChange('location', e.target.value)}
                      />
                    ) : (
                      <div className="flex items-center gap-1">
                        <MapPin className="w-4 h-4 text-gray-400" />
                        <span>{profile.location}</span>
                      </div>
                    )}
                  </div>

                  <div>
                    <Label className="text-sm font-medium text-gray-700">
                      {isZh ? '时薪' : 'Hourly Rate'}
                    </Label>
                    {isEditing ? (
                      <Input
                        value={editData.hourlyRate}
                        onChange={(e) => handleInputChange('hourlyRate', e.target.value)}
                        placeholder={isZh ? '如：$80-120' : 'e.g. $80-120'}
                      />
                    ) : (
                      <div className="flex items-center gap-1">
                        <DollarSign className="w-4 h-4 text-gray-400" />
                        <span>{profile.hourlyRate}/小时</span>
                      </div>
                    )}
                  </div>

                  <div>
                    <Label className="text-sm font-medium text-gray-700">
                      {isZh ? '可用时间' : 'Availability'}
                    </Label>
                    {isEditing ? (
                      <Select value={editData.availability} onValueChange={(value) => handleInputChange('availability', value)}>
                        <SelectTrigger>
                          <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                          {availabilityOptions.map((option) => (
                            <SelectItem key={option.value} value={option.value}>
                              {option.label}
                            </SelectItem>
                          ))}
                        </SelectContent>
                      </Select>
                    ) : (
                      <div className="flex items-center gap-1">
                        <Clock className="w-4 h-4 text-gray-400" />
                        <span>{profile.availability}</span>
                      </div>
                    )}
                  </div>

                  <div>
                    <Label className="text-sm font-medium text-gray-700">
                      {isZh ? '工作经验' : 'Experience'}
                    </Label>
                    {isEditing ? (
                      <Input
                        type="number"
                        value={editData.experience}
                        onChange={(e) => handleInputChange('experience', parseInt(e.target.value))}
                        min="0"
                        max="50"
                      />
                    ) : (
                      <p className="text-gray-900">{profile.experience} {isZh ? '年' : 'years'}</p>
                    )}
                  </div>
                </div>

                {/* 个人简介 */}
                <div>
                  <Label className="text-sm font-medium text-gray-700">
                    {isZh ? '个人简介' : 'Bio'}
                  </Label>
                  {isEditing ? (
                    <Textarea
                      value={editData.bio}
                      onChange={(e) => handleInputChange('bio', e.target.value)}
                      rows={4}
                      placeholder={isZh ? '介绍一下自己的专业背景和经验' : 'Introduce your professional background and experience'}
                    />
                  ) : (
                    <p className="text-gray-700 whitespace-pre-wrap">{profile.bio}</p>
                  )}
                </div>

                {/* 操作按钮 */}
                {isEditing && (
                  <div className="flex gap-2">
                    <Button onClick={handleSave} disabled={loading} className="flex-1">
                      <Save className="w-4 h-4 mr-1" />
                      {isZh ? '保存' : 'Save'}
                    </Button>
                    <Button variant="outline" onClick={handleCancel}>
                      <X className="w-4 h-4 mr-1" />
                      {isZh ? '取消' : 'Cancel'}
                    </Button>
                  </div>
                )}
              </CardContent>
            </Card>
          </div>

          {/* 右侧：技能和作品集 */}
          <div className="lg:col-span-2 space-y-6">
            {/* 技能 */}
            <Card>
              <CardHeader>
                <CardTitle>{isZh ? '技能专长' : 'Skills'}</CardTitle>
              </CardHeader>
              <CardContent>
                {isEditing ? (
                  <div className="space-y-4">
                    <div className="flex gap-2">
                      <Input
                        value={newSkill}
                        onChange={(e) => setNewSkill(e.target.value)}
                        placeholder={isZh ? '添加技能' : 'Add skill'}
                        onKeyPress={(e) => e.key === 'Enter' && (e.preventDefault(), handleAddSkill())}
                      />
                      <Button onClick={handleAddSkill}>
                        <Plus className="w-4 h-4" />
                      </Button>
                    </div>
                    <div className="flex flex-wrap gap-2">
                      {editData.skills.map((skill) => (
                        <Badge key={skill} variant="secondary" className="flex items-center gap-1">
                          {skill}
                          <button
                            onClick={() => handleRemoveSkill(skill)}
                            className="ml-1 hover:text-red-500"
                          >
                            <X className="w-3 h-3" />
                          </button>
                        </Badge>
                      ))}
                    </div>
                  </div>
                ) : (
                  <div className="flex flex-wrap gap-2">
                    {profile.skills.map((skill) => (
                      <Badge key={skill} variant="secondary">
                        {skill}
                      </Badge>
                    ))}
                  </div>
                )}
              </CardContent>
            </Card>

            {/* 作品集 */}
            <Card>
              <CardHeader>
                <CardTitle>{isZh ? '作品集' : 'Portfolio'}</CardTitle>
              </CardHeader>
              <CardContent>
                {isEditing ? (
                  <div className="space-y-4">
                    <div className="flex gap-2">
                      <Input
                        value={newPortfolio}
                        onChange={(e) => setNewPortfolio(e.target.value)}
                        placeholder={isZh ? '添加作品链接' : 'Add portfolio link'}
                        onKeyPress={(e) => e.key === 'Enter' && (e.preventDefault(), handleAddPortfolio())}
                      />
                      <Button onClick={handleAddPortfolio}>
                        <Plus className="w-4 h-4" />
                      </Button>
                    </div>
                    <div className="space-y-2">
                      {editData.portfolio.map((item, index) => (
                        <div key={index} className="flex items-center gap-2 p-2 border rounded">
                          <ExternalLink className="w-4 h-4 text-gray-400" />
                          <span className="flex-1 truncate">{item}</span>
                          <Button
                            size="sm"
                            variant="outline"
                            onClick={() => handleRemovePortfolio(item)}
                          >
                            <Trash2 className="w-4 h-4" />
                          </Button>
                        </div>
                      ))}
                    </div>
                  </div>
                ) : (
                  <div className="space-y-2">
                    {profile.portfolio.map((item, index) => (
                      <div key={index} className="flex items-center gap-2 p-2 border rounded hover:bg-gray-50">
                        <ExternalLink className="w-4 h-4 text-gray-400" />
                        <a
                          href={item}
                          target="_blank"
                          rel="noopener noreferrer"
                          className="flex-1 text-blue-600 hover:text-blue-800 truncate"
                        >
                          {item}
                        </a>
                      </div>
                    ))}
                  </div>
                )}
              </CardContent>
            </Card>

            {/* 统计数据 */}
            <Card>
              <CardHeader>
                <CardTitle>{isZh ? '工作统计' : 'Work Statistics'}</CardTitle>
              </CardHeader>
              <CardContent>
                <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                  <div className="text-center p-4 bg-blue-50 rounded-lg">
                    <div className="text-2xl font-bold text-blue-600">{profile.completedJobs}</div>
                    <div className="text-sm text-gray-600">{isZh ? '完成项目' : 'Completed Projects'}</div>
                  </div>
                  <div className="text-center p-4 bg-green-50 rounded-lg">
                    <div className="text-2xl font-bold text-green-600">{profile.successRate}%</div>
                    <div className="text-sm text-gray-600">{isZh ? '成功率' : 'Success Rate'}</div>
                  </div>
                  <div className="text-center p-4 bg-purple-50 rounded-lg">
                    <div className="text-2xl font-bold text-purple-600">{profile.rating}</div>
                    <div className="text-sm text-gray-600">{isZh ? '评分' : 'Rating'}</div>
                  </div>
                </div>
              </CardContent>
            </Card>
          </div>
        </div>
      </div>
    </div>
  );
}
