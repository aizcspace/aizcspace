import { useLanguage } from '@/context/LanguageContext';
import { BookOpen, Sparkles, Brain } from 'lucide-react';
import { motion } from 'framer-motion';

type View = 'knowledge' | 'ai-acquire' | 'workbench-memories';

export default function KnowledgeTabs({ active, onChange }: { active: View; onChange: (v: View)=>void }) {
  const { isZh } = useLanguage();
  const items: { key: View; label: string; icon: any; gradient: string }[] = [
    {
      key: 'knowledge',
      label: isZh ? '知识库' : 'Knowledge',
      icon: BookOpen,
      gradient: 'from-blue-500 via-purple-500 to-pink-500'
    },
    {
      key: 'ai-acquire',
      label: isZh ? 'AI知识获取' : 'AI Acquire',
      icon: Sparkles,
      gradient: 'from-amber-500 via-orange-500 to-rose-500'
    },
    {
      key: 'workbench-memories',
      label: isZh ? '工作台记忆' : 'Workbench Memories',
      icon: Brain,
      gradient: 'from-green-500 via-emerald-500 to-teal-500'
    },
  ];

  return (
    <div className="flex items-center gap-2 w-full">
      {items.map((it, index) => {
        const Icon = it.icon;
        const isActive = active === it.key;
        const gradients: Record<string, string> = {
          'from-blue-500': '#3b82f6, #a855f7, #ec4899',
          'from-amber-500': '#f59e0b, #f97316, #f43f5e',
          'from-green-500': '#22c55e, #10b981, #14b8a6',
        };
        return (
          <motion.button
            key={it.key}
            onClick={() => onChange(it.key)}
            initial={{ opacity: 0, y: 10 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.3, delay: index * 0.1 }}
            className={`flex items-center gap-2 h-12 px-5 rounded-xl transition-all duration-300 ${
              isActive
                ? 'text-white shadow-lg'
                : 'text-gray-400 hover:text-white hover:bg-white/5'
            }`}
            style={isActive ? {
              background: `linear-gradient(135deg, ${gradients[it.gradient]})`
            } : undefined}
          >
            <Icon className="w-5 h-5" />
            <span className="font-medium">{it.label}</span>
          </motion.button>
        );
      })}
    </div>
  );
}
