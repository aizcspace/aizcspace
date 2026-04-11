import React from 'react';
import {
  MapPin,
  Clock,
  DollarSign,
  Users,
  Eye,
  CheckCircle,
  AlertCircle,
  Bookmark,
  Share2,
  Briefcase
} from 'lucide-react';
import { useLanguage } from '../../../../context/LanguageContext';
import { Badge } from '../../../../components/ui/badge';
import { Button } from '../../../../components/ui/button';
import type { Job } from '../types';

interface JobCardProps {
  job: Job;
  onJobClick: (job: Job) => void;
  onApply: (jobId: string) => void;
  onSave: (jobId: string) => void;
  onShare: (job: Job) => void;
}

export function JobCard({ job, onJobClick, onApply, onSave, onShare }: JobCardProps) {
  const { isZh } = useLanguage();

  const handleApply = (e: React.MouseEvent) => {
    e.stopPropagation();
    onApply(job.id);
  };

  const handleSave = (e: React.MouseEvent) => {
    e.stopPropagation();
    onSave(job.id);
  };

  const handleShare = (e: React.MouseEvent) => {
    e.stopPropagation();
    onShare(job);
  };

  return (
    <div
      className="flex flex-col bg-slate-900/50 backdrop-blur-xl border border-white/10 rounded-2xl overflow-hidden hover:border-white/20 transition-all duration-300 cursor-pointer group"
      onClick={() => onJobClick(job)}
    >
      {/* Card Header - Fixed Height */}
      <div className="p-5 border-b border-white/5">
        <div className="flex items-start justify-between gap-3">
          <div className="flex-1 min-w-0">
            <div className="flex items-center gap-2 mb-1">
              <h3 className="text-lg font-bold text-white group-hover:text-blue-400 transition-colors truncate">
                {job.title}
              </h3>
              {job.employer.verified && (
                <CheckCircle className="w-4 h-4 text-emerald-500 flex-shrink-0" />
              )}
            </div>
            <p className="text-sm text-slate-400 truncate">{job.company}</p>
          </div>
          <div className="flex flex-col gap-1.5 flex-shrink-0">
            {job.isFeatured && (
              <Badge className="bg-gradient-to-r from-amber-500/20 to-orange-500/20 text-amber-300 border-amber-500/30 text-xs px-2 py-0.5">
                {isZh ? '推荐' : 'Featured'}
              </Badge>
            )}
            {job.isUrgent && (
              <Badge className="bg-gradient-to-r from-red-500/20 to-pink-500/20 text-red-300 border-red-500/30 text-xs px-2 py-0.5">
                {isZh ? '紧急' : 'Urgent'}
              </Badge>
            )}
          </div>
        </div>
      </div>

      {/* Card Body - Flexible with fixed sections */}
      <div className="flex-1 p-5 flex flex-col gap-3 min-h-0">
        {/* Project Info - Fixed Height */}
        <div className="flex-shrink-0">
          {job.project ? (
            <div className="flex items-center gap-3 p-2.5 bg-blue-500/10 rounded-xl border border-blue-500/20">
              <div className="p-1.5 bg-blue-500/20 rounded-lg">
                <Briefcase className="w-3.5 h-3.5 text-blue-400" />
              </div>
              <div className="min-w-0">
                <span className="text-sm font-medium text-blue-300 truncate block">{job.project.name}</span>
                <span className="text-xs text-blue-400/70">{isZh ? '关联项目' : 'Project'}</span>
              </div>
            </div>
          ) : (
            <div className="flex items-center gap-3 p-2.5 bg-slate-800/50 rounded-xl border border-white/5">
              <div className="p-1.5 bg-slate-700/50 rounded-lg">
                <Briefcase className="w-3.5 h-3.5 text-slate-500" />
              </div>
              <span className="text-sm text-slate-500">{isZh ? '暂无关联项目' : 'No project'}</span>
            </div>
          )}
        </div>

        {/* Location & Salary Grid - Fixed Height */}
        <div className="grid grid-cols-3 gap-2 flex-shrink-0">
          <div className="flex flex-col justify-center p-2.5 bg-emerald-500/10 rounded-xl border border-emerald-500/20">
            <div className="flex items-center gap-1.5 mb-1">
              <MapPin className="w-3.5 h-3.5 text-emerald-400" />
              <span className="text-xs font-medium text-emerald-300 truncate">{job.location}</span>
            </div>
            {job.isRemote && (
              <Badge variant="outline" className="w-fit text-[10px] bg-emerald-500/10 text-emerald-400 border-emerald-500/30 px-1.5 py-0">
                {isZh ? '远程' : 'Remote'}
              </Badge>
            )}
          </div>

          <div className="flex flex-col justify-center p-2.5 bg-amber-500/10 rounded-xl border border-amber-500/20">
            <div className="flex items-center gap-1.5 mb-1">
              <DollarSign className="w-3.5 h-3.5 text-amber-400" />
              <span className="text-xs font-medium text-amber-300 truncate">{job.aizcSalary || job.salary || '5000-8000'}</span>
            </div>
            <span className="text-[10px] text-amber-400/70">AIZC</span>
          </div>

          <div className="flex flex-col justify-center p-2.5 bg-purple-500/10 rounded-xl border border-purple-500/20">
            <div className="flex items-center gap-1.5 mb-1">
              <DollarSign className="w-3.5 h-3.5 text-purple-400" />
              <span className="text-xs font-medium text-purple-300 truncate">{job.projectTokenSalary || '1000-2000'}</span>
            </div>
            <span className="text-[10px] text-purple-400/70">{isZh ? '代币' : 'Token'}</span>
          </div>
        </div>

        {/* Experience & Stake Duration - Fixed Height */}
        <div className="grid grid-cols-2 gap-2 flex-shrink-0">
          <div className="flex items-center gap-2 p-2.5 bg-slate-800/50 rounded-xl border border-white/5">
            <div className="p-1.5 bg-slate-700/50 rounded-lg">
              <Clock className="w-3.5 h-3.5 text-slate-400" />
            </div>
            <div className="min-w-0">
              <span className="text-xs font-medium text-slate-300 truncate block">{job.experience}</span>
              <span className="text-[10px] text-slate-500">{isZh ? '经验要求' : 'Experience'}</span>
            </div>
          </div>

          <div className="flex items-center gap-2 p-2.5 bg-orange-500/10 rounded-xl border border-orange-500/20">
            <div className="p-1.5 bg-orange-500/20 rounded-lg">
              <Clock className="w-3.5 h-3.5 text-orange-400" />
            </div>
            <div className="min-w-0">
              <span className="text-xs font-medium text-orange-300 truncate block">
                {job.projectTokenStakeDuration || (isZh ? '项目完成释放' : 'On completion')}
              </span>
              <span className="text-[10px] text-orange-400/70">{isZh ? '释放时间' : 'Release'}</span>
            </div>
          </div>
        </div>

        {/* Skills - Fixed Height with overflow */}
        <div className="flex-shrink-0">
          <div className="flex flex-wrap gap-1.5 overflow-hidden">
            {job.skills.slice(0, 5).map((skill) => (
              <Badge
                key={skill}
                variant="secondary"
                className="text-[11px] px-2 py-0.5 bg-blue-500/10 text-blue-300 border-blue-500/20 rounded-full"
              >
                {skill}
              </Badge>
            ))}
            {job.skills.length > 5 && (
              <Badge variant="outline" className="text-[11px] px-2 py-0.5 border-slate-600 text-slate-400 rounded-full">
                +{job.skills.length - 5}
              </Badge>
            )}
          </div>
        </div>

        {/* Stats - Fixed Height */}
        <div className="flex items-center justify-between h-8 px-3 py-1.5 bg-slate-800/30 rounded-lg">
          <div className="flex items-center gap-4">
            <span className="flex items-center gap-1.5 text-xs text-slate-400">
              <Users className="w-3.5 h-3.5 text-blue-400" />
              <span>{job.applicants} {isZh ? '申请' : 'apps'}</span>
            </span>
            <span className="flex items-center gap-1.5 text-xs text-slate-400">
              <Eye className="w-3.5 h-3.5 text-emerald-400" />
              <span>{job.views} {isZh ? '浏览' : 'views'}</span>
            </span>
          </div>
          <span className="text-xs text-slate-500">{job.postedAt}</span>
        </div>

        {/* Deadline - Fixed Height Area */}
        <div className="h-14">
          {job.deadline ? (
            <div className="flex items-center gap-3 p-3 bg-gradient-to-r from-orange-500/10 to-red-500/10 border border-orange-500/20 rounded-xl">
              <AlertCircle className="w-4 h-4 text-orange-400 flex-shrink-0" />
              <div className="min-w-0">
                <div className="text-xs font-medium text-orange-300">{isZh ? '截止时间' : 'Deadline'}</div>
                <div className="text-xs text-orange-400/80 truncate">{job.deadline}</div>
              </div>
            </div>
          ) : (
            <div className="flex items-center gap-3 p-3 bg-slate-800/30 border border-white/5 rounded-xl">
              <Clock className="w-4 h-4 text-slate-500 flex-shrink-0" />
              <div className="min-w-0">
                <div className="text-xs font-medium text-slate-400">{isZh ? '截止时间' : 'Deadline'}</div>
                <div className="text-xs text-slate-500">{isZh ? '暂无截止' : 'No deadline'}</div>
              </div>
            </div>
          )}
        </div>
      </div>

      {/* Card Footer - Fixed Height */}
      <div className="p-5 border-t border-white/5 bg-slate-900/30 flex-shrink-0">
        <div className="flex items-center gap-2">
          <Button
            size="sm"
            className="flex-1 bg-gradient-to-r from-blue-600 to-cyan-600 hover:from-blue-500 hover:to-cyan-500 text-white rounded-xl font-medium transition-all duration-200"
            onClick={handleApply}
          >
            <CheckCircle className="w-4 h-4 mr-1.5" />
            {isZh ? '申请' : 'Apply'}
          </Button>
          <Button
            size="sm"
            variant="outline"
            className="px-3 rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-slate-300 transition-all duration-200"
            onClick={handleSave}
          >
            <Bookmark className="w-4 h-4" />
          </Button>
          <Button
            size="sm"
            variant="outline"
            className="px-3 rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-slate-300 transition-all duration-200"
            onClick={handleShare}
          >
            <Share2 className="w-4 h-4" />
          </Button>
        </div>
      </div>
    </div>
  );
}
