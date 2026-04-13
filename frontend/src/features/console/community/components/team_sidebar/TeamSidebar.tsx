/**
 * TeamSidebar - 团队/项目侧边栏
 * 参考 Mattermost 的团队切换侧边栏
 * 显示用户参与的所有团队/项目
 */

import React from 'react';
import { cn } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import { Plus, Settings } from 'lucide-react';
import type { Team } from '../../types';

interface TeamSidebarProps {
  teams: Team[];
  currentTeamId?: string;
  onSelectTeam: (teamId: string) => void;
  onCreateTeam?: () => void;
  isLoading?: boolean;
  className?: string;
}

export function TeamSidebar({
  teams,
  currentTeamId,
  onSelectTeam,
  onCreateTeam,
  isLoading,
  className,
}: TeamSidebarProps) {
  return (
    <div className={cn(
      'w-16 flex flex-col items-center py-4 bg-slate-900/80 border-r border-white/5',
      className
    )}>
      {/* Logo */}
      <div className="mb-4">
        <div className="w-10 h-10 rounded-lg bg-gradient-to-br from-blue-500 to-indigo-500 flex items-center justify-center">
          <span className="text-white font-bold text-lg">G</span>
        </div>
      </div>

      {/* Team List */}
      <div className="flex-1 flex flex-col items-center gap-2 overflow-y-auto w-full">
        {teams.map((team) => (
          <TeamButton
            key={team.id}
            team={team}
            isActive={team.id === currentTeamId}
            onClick={() => onSelectTeam(team.id)}
          />
        ))}
      </div>

      {/* Bottom Actions */}
      <div className="mt-auto flex flex-col items-center gap-2 pt-4 border-t border-white/5 w-full">
        <Button
          variant="ghost"
          size="icon"
          className="w-10 h-10 rounded-lg text-gray-400 hover:text-white hover:bg-white/10"
          onClick={onCreateTeam}
        >
          <Plus className="w-5 h-5" />
        </Button>

        <Button
          variant="ghost"
          size="icon"
          className="w-10 h-10 rounded-lg text-gray-400 hover:text-white hover:bg-white/10"
        >
          <Settings className="w-5 h-5" />
        </Button>
      </div>
    </div>
  );
}

// ==================== Team Button ====================

interface TeamButtonProps {
  team: Team;
  isActive: boolean;
  onClick: () => void;
}

function TeamButton({ team, isActive, onClick }: TeamButtonProps) {
  // 生成团队首字母或图标
  const initials = team.displayName
    .split(' ')
    .map((n) => n[0])
    .join('')
    .slice(0, 2)
    .toUpperCase();

  return (
    <button
      onClick={onClick}
      className={cn(
        'relative w-10 h-10 rounded-lg flex items-center justify-center transition-all',
        'font-semibold text-sm',
        isActive
          ? 'bg-gradient-to-br from-blue-500 to-indigo-500 text-white shadow-lg shadow-blue-500/20'
          : 'bg-white/5 text-gray-400 hover:bg-white/10 hover:text-white'
      )}
    >
      {team.icon ? (
        <img src={team.icon} alt={team.displayName} className="w-full h-full rounded-lg object-cover" />
      ) : (
        initials
      )}

      {/* Active Indicator */}
      {isActive && (
        <div className="absolute -left-2 top-1/2 -translate-y-1/2 w-1 h-6 bg-blue-500 rounded-r-full" />
      )}
    </button>
  );
}
