/**
 * SKILL 节点库组件
 * 从 SKILL 市场加载用户已购买的 Skills 并显示为可拖拽的节点
 */

import React, { useEffect, useState } from 'react';
import { Puzzle, Loader2 } from 'lucide-react';
import { listSkills, type Skill } from '../../skill-market/adapters/skillApi';
import { useProjectStore } from '@/stores/projectStore';

interface SkillNodeLibraryProps {
  onNodeDragStart: (e: React.DragEvent, type: string, label: string) => void;
}

const SkillNodeLibrary: React.FC<SkillNodeLibraryProps> = ({ onNodeDragStart }) => {
  const { currentProject } = useProjectStore();
  const [skills, setSkills] = useState<Skill[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    loadSkills();
  }, []);

  const loadSkills = async () => {
    setLoading(true);
    try {
      const projectId = currentProject?.id || 'default-project';

      // 加载用户已购买的 Skills
      const data = await listSkills(projectId, {
        status: 'published',
        limit: 50,
      });
      setSkills(data);
    } catch (error) {
      console.error('加载 Skills 失败:', error);
      setSkills([]);
    } finally {
      setLoading(false);
    }
  };

  if (loading) {
    return (
      <div className="p-4 text-center text-gray-500">
        <Loader2 className="w-8 h-8 mx-auto mb-2 text-purple-600 animate-spin" />
        <p className="text-sm">加载 Skills 中...</p>
      </div>
    );
  }

  if (skills.length === 0) {
    return (
      <div className="p-4 text-center text-gray-500">
        <Puzzle className="w-12 h-12 mx-auto mb-2 text-gray-400" />
        <p className="text-sm">没有可用的 Skill</p>
        <p className="text-xs mt-1">
          去{' '}
          <a
            href="/console/skill-market"
            className="text-purple-600 hover:underline"
            target="_blank"
            rel="noopener noreferrer"
          >
            SKILL 市场
          </a>{' '}
          购买
        </p>
      </div>
    );
  }

  return (
    <div className="p-4 space-y-2">
      <h3 className="text-sm font-semibold mb-3 flex items-center gap-2">
        <Puzzle className="w-4 h-4 text-purple-600" />
        可用 Skills ({skills.length})
      </h3>

      <div className="space-y-2">
        {skills.map((skill) => (
          <div
            key={skill.id}
            draggable
            onDragStart={(e) =>
              onNodeDragStart(e, `skill.${skill.id}`, skill.name)
            }
            className="flex items-center gap-2 p-2 bg-white border border-gray-200 rounded-lg cursor-move hover:border-purple-400 hover:shadow-sm transition-all"
          >
            <div className="w-8 h-8 bg-purple-100 rounded flex items-center justify-center flex-shrink-0">
              <Puzzle className="w-4 h-4 text-purple-600" />
            </div>
            <div className="flex-1 min-w-0">
              <p className="text-sm font-medium truncate">{skill.name}</p>
              <p className="text-xs text-gray-500 truncate">{skill.brief}</p>
            </div>
            <span className="text-xs bg-purple-100 text-purple-700 px-2 py-0.5 rounded flex-shrink-0">
              {skill.runtime}
            </span>
          </div>
        ))}
      </div>
    </div>
  );
};

export default SkillNodeLibrary;
