# Skills 组件设计文档

## 目录职责

存放技能管理相关的 UI 组件，包括技能列表、技能卡片、安装对话框等。

## 文件结构

```
skills/
├── SkillList.tsx           # 技能列表
├── SkillCard.tsx           # 技能卡片
├── SkillDetailModal.tsx    # 技能详情弹窗
├── InstallSkillDialog.tsx  # 安装技能对话框
├── SkillConfigPanel.tsx    # 技能配置面板
├── SkillMarket.tsx         # 技能市场
└── index.ts                # 统一导出
```

---

## 组件设计

### 1. SkillCard - 技能卡片

**功能描述**: 展示单个技能信息。

**设计草案**:

```typescript
// SkillCard.tsx 设计草案

import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';

interface SkillCardProps {
  skill: Skill;
  onInstall?: () => void;
  onConfigure?: () => void;
  onUninstall?: () => void;
}

/**
 * 技能卡片组件
 *
 * 布局结构:
 * ┌─────────────────────────────────┐
 * │ [图标] 技能名称           [状态]│
 * │ 作者: author                    │
 * │ ⭐ 4.5  📥 1.2k                 │
 * ├─────────────────────────────────┤
 * │ 技能描述文字...                 │
 * │ [tag1] [tag2] [tag3]            │
 * ├─────────────────────────────────┤
 * │ [配置] [卸载]  或  [安装]       │
 * └─────────────────────────────────┘
 */
export function SkillCard({
  skill,
  onInstall,
  onConfigure,
  onUninstall,
}: SkillCardProps) {
  return (
    <Card className="hover:shadow-md transition-shadow">
      <CardHeader className="pb-2">
        <div className="flex items-start justify-between">
          <div className="flex items-center gap-3">
            {skill.icon ? (
              <img
                src={skill.icon}
                alt={skill.name}
                className="h-10 w-10 rounded"
              />
            ) : (
              <div className="h-10 w-10 rounded bg-gradient-to-br from-indigo-500 to-purple-600 flex items-center justify-center">
                <Puzzle className="h-5 w-5 text-white" />
              </div>
            )}
            <div>
              <h3 className="font-semibold">{skill.name}</h3>
              <p className="text-xs text-gray-500">by {skill.author}</p>
            </div>
          </div>
          <SkillInstallBadge installed={skill.installed} enabled={skill.enabled} />
        </div>

        {/* 评分和下载 */}
        <div className="flex items-center gap-4 text-sm text-gray-500 mt-2">
          <span className="flex items-center gap-1">
            <Star className="h-4 w-4 text-yellow-400" />
            4.5
          </span>
          <span className="flex items-center gap-1">
            <Download className="h-4 w-4" />
            1.2k
          </span>
          <span>v{skill.version}</span>
        </div>
      </CardHeader>

      <CardContent>
        <p className="text-sm text-gray-600 line-clamp-2 mb-3">
          {skill.description}
        </p>

        {/* 标签 */}
        <div className="flex flex-wrap gap-1 mb-4">
          {skill.tags.map((tag) => (
            <Badge key={tag} variant="outline" className="text-xs">
              {tag}
            </Badge>
          ))}
        </div>

        {/* 操作按钮 */}
        <div className="flex gap-2">
          {skill.installed ? (
            <>
              <Button variant="outline" size="sm" onClick={onConfigure}>
                <Settings className="h-4 w-4 mr-1" />
                配置
              </Button>
              <Button
                variant="outline"
                size="sm"
                onClick={onUninstall}
                className="text-red-600 hover:bg-red-50"
              >
                <Trash className="h-4 w-4 mr-1" />
                卸载
              </Button>
            </>
          ) : (
            <Button size="sm" onClick={onInstall} className="w-full">
              <Download className="h-4 w-4 mr-1" />
              安装
            </Button>
          )}
        </div>
      </CardContent>
    </Card>
  );
}

// 安装状态标签
function SkillInstallBadge({
  installed,
  enabled,
}: {
  installed: boolean;
  enabled: boolean;
}) {
  if (!installed) {
    return <Badge variant="outline">未安装</Badge>;
  }
  if (enabled) {
    return <Badge className="bg-green-500">已启用</Badge>;
  }
  return <Badge variant="secondary">已禁用</Badge>;
}
```

---

### 2. SkillList - 技能列表

**功能描述**: 网格布局展示技能列表。

**设计草案**:

```typescript
// SkillList.tsx 设计草案

interface SkillListProps {
  skills: Skill[];
  loading?: boolean;
  onInstall?: (skill: Skill) => void;
  onConfigure?: (skill: Skill) => void;
  onUninstall?: (skill: Skill) => void;
}

/**
 * 技能列表组件
 */
export function SkillList({
  skills,
  loading,
  onInstall,
  onConfigure,
  onUninstall,
}: SkillListProps) {
  if (loading) {
    return (
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
        {Array.from({ length: 6 }).map((_, i) => (
          <CardSkeleton key={i} />
        ))}
      </div>
    );
  }

  if (skills.length === 0) {
    return (
      <EmptyState
        icon={Puzzle}
        title="暂无技能"
        description="浏览技能市场安装新技能"
      />
    );
  }

  return (
    <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      {skills.map((skill) => (
        <SkillCard
          key={skill.id}
          skill={skill}
          onInstall={() => onInstall?.(skill)}
          onConfigure={() => onConfigure?.(skill)}
          onUninstall={() => onUninstall?.(skill)}
        />
      ))}
    </div>
  );
}
```

---

### 3. InstallSkillDialog - 安装技能对话框

**功能描述**: 安装新技能的对话框。

**设计草案**:

```typescript
// InstallSkillDialog.tsx 设计草案

import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog';

interface InstallSkillDialogProps {
  open: boolean;
  onClose: () => void;
  onSubmit: (source: string, version?: string) => void;
}

/**
 * 安装技能对话框
 */
export function InstallSkillDialog({
  open,
  onClose,
  onSubmit,
}: InstallSkillDialogProps) {
  const [source, setSource] = useState('');
  const [version, setVersion] = useState('');
  const [isInstalling, setIsInstalling] = useState(false);

  const handleSubmit = async () => {
    if (!source.trim()) return;

    setIsInstalling(true);
    try {
      await onSubmit(source, version || undefined);
      onClose();
    } finally {
      setIsInstalling(false);
    }
  };

  return (
    <Dialog open={open} onOpenChange={onClose}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>安装技能</DialogTitle>
        </DialogHeader>

        <div className="space-y-4 py-4">
          <div className="space-y-2">
            <Label>技能来源</Label>
            <Input
              placeholder="npm:skill-name 或 git:https://github.com/..."
              value={source}
              onChange={(e) => setSource(e.target.value)}
            />
            <p className="text-xs text-gray-500">
              支持 npm 包、git 仓库或本地路径
            </p>
          </div>

          <div className="space-y-2">
            <Label>版本 (可选)</Label>
            <Input
              placeholder="latest"
              value={version}
              onChange={(e) => setVersion(e.target.value)}
            />
          </div>
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={onClose}>
            取消
          </Button>
          <Button onClick={handleSubmit} disabled={!source || isInstalling}>
            {isInstalling ? (
              <>
                <Loader2 className="h-4 w-4 mr-2 animate-spin" />
                安装中...
              </>
            ) : (
              '安装'
            )}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
```

---

### 4. SkillConfigPanel - 技能配置面板

**功能描述**: 配置已安装技能的参数。

**设计草案**:

```typescript
// SkillConfigPanel.tsx 设计草案

import { useForm } from 'react-hook-form';

interface SkillConfigPanelProps {
  skill: SkillDetail;
  onSave: (config: SkillConfig) => void;
}

/**
 * 技能配置面板
 */
export function SkillConfigPanel({ skill, onSave }: SkillConfigPanelProps) {
  const { register, handleSubmit } = useForm({
    defaultValues: skill.default_config,
  });

  const renderConfigField = (key: string, property: ConfigProperty) => {
    switch (property.type) {
      case 'string':
        return (
          <div key={key} className="space-y-2">
            <Label>{property.title}</Label>
            <Input
              {...register(key)}
              placeholder={property.description}
            />
          </div>
        );
      case 'number':
        return (
          <div key={key} className="space-y-2">
            <Label>{property.title}</Label>
            <Input type="number" {...register(key)} />
          </div>
        );
      case 'boolean':
        return (
          <div key={key} className="flex items-center gap-2">
            <Switch {...register(key)} />
            <Label>{property.title}</Label>
          </div>
        );
      default:
        return null;
    }
  };

  return (
    <form onSubmit={handleSubmit(onSave)} className="space-y-4">
      {Object.entries(skill.config_schema.properties).map(([key, prop]) =>
        renderConfigField(key, prop)
      )}

      <div className="flex justify-end gap-2 pt-4">
        <Button type="submit">保存配置</Button>
      </div>
    </form>
  );
}
```

---

## 统一导出 (index.ts)

```typescript
// index.ts 设计草案

export { SkillList } from './SkillList';
export { SkillCard } from './SkillCard';
export { SkillDetailModal } from './SkillDetailModal';
export { InstallSkillDialog } from './InstallSkillDialog';
export { SkillConfigPanel } from './SkillConfigPanel';
export { SkillMarket } from './SkillMarket';
```

---

**维护者**: GAAS Platform Team
**最后更新**: 2026-03-20
