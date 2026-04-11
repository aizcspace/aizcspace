import {
  MapPin,
  DollarSign,
  Clock,
  Users,
  Eye,
  Calendar,
  AlertCircle,
  CheckCircle,
  Bookmark,
  Share2,
  Briefcase
} from 'lucide-react';
import { useLanguage } from '../../../../context/LanguageContext';
import { Badge } from '../../../../components/ui/badge';
import { Button } from '../../../../components/ui/button';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '../../../../components/ui/dialog';
import type { Job } from '../types';

interface JobDetailModalProps {
  job: Job | null;
  isOpen: boolean;
  onClose: () => void;
  onApply: (jobId: string) => void;
  onSave: (jobId: string) => void;
  onShare: (job: Job) => void;
}

export function JobDetailModal({ job, isOpen, onClose, onApply, onSave, onShare }: JobDetailModalProps) {
  const { isZh } = useLanguage();

  if (!job) return null;

  const handleApply = () => {
    onApply(job.id);
  };

  const handleSave = () => {
    onSave(job.id);
  };

  const handleShare = () => {
    onShare(job);
  };

  return (
    <Dialog open={isOpen} onOpenChange={onClose}>
      <DialogContent className="max-w-4xl max-h-[90vh] overflow-y-auto">
        <DialogHeader>
          <DialogTitle className="text-2xl font-bold">
            {job.title}
          </DialogTitle>
        </DialogHeader>
        
        <div className="space-y-6">
          {/* 项目信息 */}
          {job.project && (
            <div className="bg-blue-50 border border-blue-200 rounded-lg p-4">
              <div className="flex items-center gap-2 mb-2">
                <Briefcase className="w-5 h-5 text-blue-600" />
                <span className="font-semibold text-blue-800">
                  {isZh ? '关联项目' : 'Associated Project'}
                </span>
              </div>
              <div className="text-blue-700">
                <div className="font-medium">{job.project.name}</div>
                <div className="text-sm mt-1">{job.project.description}</div>
              </div>
            </div>
          )}

          {/* 职位基本信息 */}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            <div className="space-y-2">
              <div className="flex items-center gap-2">
                <span className="font-medium">{isZh ? '公司' : 'Company'}:</span>
                <span>{job.company}</span>
                {job.employer.verified && (
                  <CheckCircle className="w-4 h-4 text-green-500" />
                )}
              </div>
              <div className="flex items-center gap-2">
                <MapPin className="w-4 h-4 text-gray-400" />
                <span>{job.location}</span>
                {job.isRemote && (
                  <Badge variant="outline" className="text-xs">
                    {isZh ? '远程' : 'Remote'}
                  </Badge>
                )}
              </div>
              <div className="space-y-3">
                <div className="flex items-center gap-2">
                  <DollarSign className="w-4 h-4 text-yellow-500" />
                  <span className="font-semibold text-gray-800">
                    {job.salary || '5000-8000'} AIZC
                  </span>
                  <Badge variant="outline" className="text-xs bg-yellow-100 text-yellow-700">
                    {isZh ? '立即发放' : 'Immediate'}
                  </Badge>
                </div>
                <div className="flex items-center gap-2">
                  <DollarSign className="w-4 h-4 text-purple-500" />
                  <span className="font-semibold text-gray-800">
                    {job.projectTokenSalary || '1000-2000'} 项目代币
                  </span>
                  <Badge variant="outline" className="text-xs bg-purple-100 text-purple-700">
                    {isZh ? `质押${job.projectTokenStakeDuration || '项目完成后释放'}` : `Staked ${job.projectTokenStakeDuration || 'until project completion'}`}
                  </Badge>
                </div>
              </div>
              <div className="flex items-center gap-2">
                <Clock className="w-4 h-4 text-gray-400" />
                <span>{job.experience}</span>
              </div>
            </div>
            <div className="space-y-2">
              <div className="flex items-center gap-2">
                <Users className="w-4 h-4 text-gray-400" />
                <span>{job.applicants} {isZh ? '人申请' : 'applications'}</span>
              </div>
              <div className="flex items-center gap-2">
                <Eye className="w-4 h-4 text-gray-400" />
                <span>{job.views} {isZh ? '次浏览' : 'views'}</span>
              </div>
              <div className="flex items-center gap-2">
                <Calendar className="w-4 h-4 text-gray-400" />
                <span>{job.postedAt}</span>
              </div>
              {job.deadline && (
                <div className="flex items-center gap-2">
                  <AlertCircle className="w-4 h-4 text-red-400" />
                  <span className="text-red-600">
                    {isZh ? '截止时间' : 'Deadline'}: {job.deadline}
                  </span>
                </div>
              )}
            </div>
          </div>

          {/* 技能标签 */}
          <div>
            <h3 className="font-semibold mb-2">{isZh ? '所需技能' : 'Required Skills'}</h3>
            <div className="flex flex-wrap gap-2">
              {job.skills.map((skill) => (
                <Badge key={skill} variant="secondary">
                  {skill}
                </Badge>
              ))}
            </div>
          </div>

          {/* 职位描述 */}
          <div>
            <h3 className="font-semibold mb-2">{isZh ? '职位描述' : 'Job Description'}</h3>
            <p className="text-gray-700 whitespace-pre-wrap">{job.description}</p>
          </div>

          {/* 职位要求 */}
          <div>
            <h3 className="font-semibold mb-2">{isZh ? '职位要求' : 'Requirements'}</h3>
            <ul className="list-disc list-inside space-y-1 text-gray-700">
              {job.requirements.map((req, index) => (
                <li key={index}>{req}</li>
              ))}
            </ul>
          </div>

          {/* 福利待遇 */}
          <div>
            <h3 className="font-semibold mb-2">{isZh ? '福利待遇' : 'Benefits'}</h3>
            <ul className="list-disc list-inside space-y-1 text-gray-700">
              {job.benefits.map((benefit, index) => (
                <li key={index}>{benefit}</li>
              ))}
            </ul>
          </div>

          {/* 雇主信息 */}
          <div className="border-t pt-4">
            <h3 className="font-semibold mb-2">{isZh ? '雇主信息' : 'Employer Information'}</h3>
            <div className="flex items-center gap-4">
              <div className="w-12 h-12 bg-gray-200 rounded-full flex items-center justify-center">
                <span className="text-lg font-semibold">{job.employer.name.charAt(0)}</span>
              </div>
              <div>
                <div className="flex items-center gap-2">
                  <span className="font-medium">{job.employer.name}</span>
                  {job.employer.verified && (
                    <CheckCircle className="w-4 h-4 text-green-500" />
                  )}
                </div>
                <div className="flex items-center gap-1 text-sm text-gray-600">
                  <div className="w-4 h-4 text-yellow-500">★</div>
                  <span>{job.employer.rating}</span>
                </div>
              </div>
            </div>
          </div>

          {/* 操作按钮 */}
          <div className="flex gap-4 pt-4 border-t">
            <Button 
              className="bg-blue-600 hover:bg-blue-700 flex-1"
              onClick={handleApply}
            >
              <CheckCircle className="w-4 h-4 mr-2" />
              {isZh ? '立即申请' : 'Apply Now'}
            </Button>
            <Button 
              variant="outline"
              onClick={handleSave}
            >
              <Bookmark className="w-4 h-4 mr-2" />
              {isZh ? '收藏' : 'Save'}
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
