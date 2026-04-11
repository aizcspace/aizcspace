import React from 'react';
import {
  MapPin,
  Star,
  DollarSign,
  Clock,
  MessageCircle,
  CheckCircle,
  Heart,
  Share2,
  Briefcase,
  Award
} from 'lucide-react';
import { useLanguage } from '../../../../context/LanguageContext';
import { Badge } from '../../../../components/ui/badge';
import { Button } from '../../../../components/ui/button';
import { Avatar, AvatarFallback, AvatarImage } from '../../../../components/ui/avatar';
import type { Talent } from '../types';

interface TalentCardProps {
  talent: Talent;
  onTalentClick: (talent: Talent) => void;
  onContact: (talentId: string) => void;
  onFollow: (talentId: string) => void;
  onShare: (talent: Talent) => void;
}

export function TalentCard({ talent, onTalentClick, onContact, onFollow, onShare }: TalentCardProps) {
  const { isZh } = useLanguage();

  const handleContact = (e: React.MouseEvent) => {
    e.stopPropagation();
    onContact(talent.id);
  };

  const handleFollow = (e: React.MouseEvent) => {
    e.stopPropagation();
    onFollow(talent.id);
  };

  const handleShare = (e: React.MouseEvent) => {
    e.stopPropagation();
    onShare(talent);
  };

  return (
    <div
      className="h-full flex flex-col bg-slate-900/50 backdrop-blur-xl border border-white/10 rounded-2xl overflow-hidden hover:border-white/20 transition-all duration-300 cursor-pointer group"
      onClick={() => onTalentClick(talent)}
    >
      {/* Card Header - Fixed Height */}
      <div className="p-5 border-b border-white/5">
        <div className="flex items-start gap-4">
          <div className="relative flex-shrink-0">
            <Avatar className="w-14 h-14 ring-2 ring-white/10">
              <AvatarImage src={talent.avatar} />
              <AvatarFallback className="text-base font-bold bg-gradient-to-br from-blue-500 to-purple-600 text-white">
                {talent.name.charAt(0)}
              </AvatarFallback>
            </Avatar>
            {talent.isOnline && (
              <div className="absolute -bottom-0.5 -right-0.5 w-3.5 h-3.5 bg-emerald-500 border-2 border-slate-900 rounded-full"></div>
            )}
          </div>
          <div className="flex-1 min-w-0">
            <div className="flex items-center gap-2 mb-1">
              <h3 className="text-lg font-bold text-white group-hover:text-emerald-400 transition-colors truncate">
                {talent.name}
              </h3>
              {talent.verified && (
                <CheckCircle className="w-4 h-4 text-emerald-500 flex-shrink-0" />
              )}
            </div>
            <p className="text-sm text-slate-400 truncate">{talent.title}</p>
            <div className="flex items-center gap-1.5 mt-1">
              <MapPin className="w-3 h-3 text-slate-500" />
              <span className="text-xs text-slate-500 truncate">{talent.location}</span>
            </div>
          </div>
        </div>
      </div>

      {/* Card Body - Flexible with fixed sections */}
      <div className="flex-1 p-5 flex flex-col gap-4">
        {/* Rating & Rate Grid - Fixed Height */}
        <div className="grid grid-cols-2 gap-3 h-16">
          <div className="flex flex-col justify-center p-3 bg-amber-500/10 rounded-xl border border-amber-500/20">
            <div className="flex items-center gap-1.5 mb-1">
              <Star className="w-4 h-4 text-amber-400 fill-amber-400" />
              <span className="text-base font-bold text-amber-300">{talent.rating}</span>
            </div>
            <span className="text-[10px] text-amber-400/70">{talent.completedJobs} {isZh ? '个项目' : 'projects'}</span>
          </div>

          <div className="flex flex-col justify-center p-3 bg-emerald-500/10 rounded-xl border border-emerald-500/20">
            <div className="flex items-center gap-1.5 mb-1">
              <DollarSign className="w-4 h-4 text-emerald-400" />
              <span className="text-base font-bold text-emerald-300 truncate">{talent.hourlyRate}</span>
            </div>
            <span className="text-[10px] text-emerald-400/70">{isZh ? 'AIZC/小时' : 'AIZC/hr'}</span>
          </div>
        </div>

        {/* Availability - Fixed Height */}
        <div className="h-14">
          <div className="flex items-center gap-3 p-3 bg-purple-500/10 rounded-xl border border-purple-500/20 h-full">
            <div className="p-1.5 bg-purple-500/20 rounded-lg">
              <Clock className="w-4 h-4 text-purple-400" />
            </div>
            <div className="min-w-0">
              <span className="text-sm font-medium text-purple-300 truncate block">{talent.availability}</span>
              <span className="text-[10px] text-purple-400/70">{isZh ? '可用时间' : 'Availability'}</span>
            </div>
          </div>
        </div>

        {/* Skills - Fixed Height with overflow */}
        <div className="h-14">
          <div className="flex flex-wrap gap-1.5 overflow-hidden">
            {talent.skills.slice(0, 5).map((skill) => (
              <Badge
                key={skill}
                variant="secondary"
                className="text-[11px] px-2 py-0.5 bg-emerald-500/10 text-emerald-300 border-emerald-500/20 rounded-full"
              >
                {skill}
              </Badge>
            ))}
            {talent.skills.length > 5 && (
              <Badge variant="outline" className="text-[11px] px-2 py-0.5 border-slate-600 text-slate-400 rounded-full">
                +{talent.skills.length - 5}
              </Badge>
            )}
          </div>
        </div>

        {/* Stats - Fixed Height */}
        <div className="grid grid-cols-2 gap-3 h-12">
          <div className="flex items-center justify-center gap-2 p-2 bg-slate-800/50 rounded-xl border border-white/5">
            <Award className="w-4 h-4 text-blue-400" />
            <div className="text-center">
              <span className="text-base font-bold text-slate-300">{talent.successRate}%</span>
              <span className="text-[10px] text-slate-500 ml-1">{isZh ? '成功率' : 'Success'}</span>
            </div>
          </div>
          <div className="flex items-center justify-center gap-2 p-2 bg-slate-800/50 rounded-xl border border-white/5">
            <Briefcase className="w-4 h-4 text-purple-400" />
            <div className="text-center">
              <span className="text-base font-bold text-slate-300">{talent.experience}</span>
              <span className="text-[10px] text-slate-500 ml-1">{isZh ? '年经验' : 'Years'}</span>
            </div>
          </div>
        </div>

        {/* Bio Preview - Fixed Height */}
        <div className="h-12 flex items-center p-3 bg-slate-800/30 rounded-xl border border-white/5">
          <p className="text-xs text-slate-400 line-clamp-2 leading-relaxed">
            {talent.bio || (isZh ? '暂无个人简介' : 'No bio available')}
          </p>
        </div>
      </div>

      {/* Card Footer - Fixed Height */}
      <div className="p-5 border-t border-white/5 bg-slate-900/30">
        <div className="flex items-center gap-2">
          <Button
            size="sm"
            className="flex-1 bg-gradient-to-r from-emerald-600 to-teal-600 hover:from-emerald-500 hover:to-teal-500 text-white rounded-xl font-medium transition-all duration-200"
            onClick={handleContact}
          >
            <MessageCircle className="w-4 h-4 mr-1.5" />
            {isZh ? '联系' : 'Contact'}
          </Button>
          <Button
            size="sm"
            variant="outline"
            className="px-3 rounded-xl border-white/10 bg-white/5 hover:bg-white/10 text-slate-300 transition-all duration-200"
            onClick={handleFollow}
          >
            <Heart className="w-4 h-4" />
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
