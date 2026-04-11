import {
  MapPin,
  Star,
  DollarSign,
  MessageCircle,
  CheckCircle,
  Heart,
  Share2,
  Calendar
} from 'lucide-react';
import { useLanguage } from '../../../../context/LanguageContext';
import { Badge } from '../../../../components/ui/badge';
import { Button } from '../../../../components/ui/button';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '../../../../components/ui/dialog';
import { Avatar, AvatarFallback, AvatarImage } from '../../../../components/ui/avatar';
import type { Talent } from '../types';

interface TalentDetailModalProps {
  talent: Talent | null;
  isOpen: boolean;
  onClose: () => void;
  onContact: (talentId: string) => void;
  onFollow: (talentId: string) => void;
  onShare: (talent: Talent) => void;
}

export function TalentDetailModal({ talent, isOpen, onClose, onContact, onFollow, onShare }: TalentDetailModalProps) {
  const { isZh } = useLanguage();

  if (!talent) return null;

  const handleContact = () => {
    onContact(talent.id);
  };

  const handleFollow = () => {
    onFollow(talent.id);
  };

  const handleShare = () => {
    onShare(talent);
  };

  return (
    <Dialog open={isOpen} onOpenChange={onClose}>
      <DialogContent className="max-w-4xl max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle className="text-2xl font-bold">
            {talent.name}
          </DialogTitle>
        </DialogHeader>
        
        <div className="space-y-6">
          {/* 人才基本信息 */}
          <div className="flex items-start gap-6">
            <div className="relative">
              <Avatar className="w-20 h-20">
                <AvatarImage src={talent.avatar} />
                <AvatarFallback className="text-2xl">{talent.name.charAt(0)}</AvatarFallback>
              </Avatar>
              {talent.isOnline && (
                <div className="absolute -bottom-1 -right-1 w-6 h-6 bg-green-500 border-2 border-white rounded-full"></div>
              )}
            </div>
            <div className="flex-1">
              <div className="flex items-center gap-2 mb-2">
                <h2 className="text-2xl font-bold">{talent.name}</h2>
                {talent.verified && (
                  <CheckCircle className="w-6 h-6 text-green-500" />
                )}
              </div>
              <p className="text-lg text-gray-600 mb-2">{talent.title}</p>
              <div className="flex items-center gap-4 text-gray-600">
                <div className="flex items-center gap-1">
                  <MapPin className="w-4 h-4" />
                  <span>{talent.location}</span>
                </div>
                <div className="flex items-center gap-1">
                  <Star className="w-4 h-4 text-yellow-500" />
                  <span>{talent.rating}</span>
                </div>
                <div className="flex items-center gap-1">
                  <DollarSign className="w-4 h-4" />
                  <span>{talent.hourlyRate}/小时</span>
                </div>
              </div>
            </div>
          </div>

          {/* 个人简介 */}
          <div>
            <h3 className="font-semibold mb-2">{isZh ? '个人简介' : 'Bio'}</h3>
            <p className="text-gray-700 whitespace-pre-wrap">{talent.bio}</p>
          </div>

          {/* 技能标签 */}
          <div>
            <h3 className="font-semibold mb-2">{isZh ? '技能专长' : 'Skills'}</h3>
            <div className="flex flex-wrap gap-2">
              {talent.skills.map((skill) => (
                <Badge key={skill} variant="secondary">
                  {skill}
                </Badge>
              ))}
            </div>
          </div>

          {/* 参与项目 */}
          {talent.participatedProjects && talent.participatedProjects.length > 0 && (
            <div>
              <h3 className="font-semibold mb-4">{isZh ? '参与项目' : 'Participated Projects'}</h3>
              <div className="space-y-4">
                {talent.participatedProjects.map((project) => (
                  <div key={project.id} className="border rounded-lg p-4 hover:bg-gray-50 transition-colors">
                    <div className="flex items-start justify-between mb-3">
                      <div className="flex-1">
                        <h4 className="text-lg font-semibold text-gray-900 mb-1">{project.name}</h4>
                        <p className="text-gray-600 text-sm mb-2">{project.description}</p>
                        <div className="flex items-center gap-4 text-sm text-gray-500">
                          <span className="flex items-center gap-1">
                            <span className="font-medium">{isZh ? '角色' : 'Role'}:</span>
                            {project.role}
                          </span>
                          <span className="flex items-center gap-1">
                            <span className="font-medium">{isZh ? '时间' : 'Duration'}:</span>
                            {project.duration}
                          </span>
                        </div>
                      </div>
                      <div className="ml-4">
                        <Badge 
                          variant={project.status === 'completed' ? 'default' : project.status === 'ongoing' ? 'secondary' : 'destructive'}
                          className={
                            project.status === 'completed' 
                              ? 'bg-green-100 text-green-800' 
                              : project.status === 'ongoing'
                              ? 'bg-blue-100 text-blue-800'
                              : 'bg-red-100 text-red-800'
                          }
                        >
                          {project.status === 'completed' 
                            ? (isZh ? '已完成' : 'Completed')
                            : project.status === 'ongoing'
                            ? (isZh ? '进行中' : 'Ongoing')
                            : (isZh ? '已取消' : 'Cancelled')
                          }
                        </Badge>
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}

          {/* 统计数据 */}
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div className="text-center p-4 bg-gray-50 rounded-lg">
              <div className="text-2xl font-bold text-blue-600">{talent.completedJobs}</div>
              <div className="text-sm text-gray-600">{isZh ? '完成项目' : 'Completed Projects'}</div>
            </div>
            <div className="text-center p-4 bg-gray-50 rounded-lg">
              <div className="text-2xl font-bold text-green-600">{talent.successRate}%</div>
              <div className="text-sm text-gray-600">{isZh ? '成功率' : 'Success Rate'}</div>
            </div>
            <div className="text-center p-4 bg-gray-50 rounded-lg">
              <div className="text-2xl font-bold text-purple-600">{talent.experience}</div>
              <div className="text-sm text-gray-600">{isZh ? '年经验' : 'Years Experience'}</div>
            </div>
          </div>

          {/* 可用性信息 */}
          <div className="bg-blue-50 border border-blue-200 rounded-lg p-4">
            <div className="flex items-center gap-2 mb-2">
              <Calendar className="w-5 h-5 text-blue-600" />
              <span className="font-semibold text-blue-800">
                {isZh ? '可用性' : 'Availability'}
              </span>
            </div>
            <p className="text-blue-700">{talent.availability}</p>
          </div>

          {/* 操作按钮 */}
          <div className="flex gap-4 pt-4 border-t">
            <Button 
              className="bg-blue-600 hover:bg-blue-700 flex-1"
              onClick={handleContact}
            >
              <MessageCircle className="w-4 h-4 mr-2" />
              {isZh ? '联系合作' : 'Contact for Collaboration'}
            </Button>
            <Button variant="outline" onClick={handleFollow}>
              <Heart className="w-4 h-4 mr-2" />
              {isZh ? '关注' : 'Follow'}
            </Button>
            <Button variant="outline" onClick={handleShare}>
              <Share2 className="w-4 h-4 mr-2" />
              {isZh ? '分享' : 'Share'}
            </Button>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  );
}
