-- AIZC工作空间表添加GPU和网络字段
ALTER TABLE aizc_workspaces
    ADD COLUMN IF NOT EXISTS ip VARCHAR(64),
    ADD COLUMN IF NOT EXISTS domain VARCHAR(256),
    ADD COLUMN IF NOT EXISTS gpu_enabled BOOLEAN DEFAULT false,
    ADD COLUMN IF NOT EXISTS gpu_type VARCHAR(32),
    ADD COLUMN IF NOT EXISTS gpu_count INT DEFAULT 0,
    ADD COLUMN IF NOT EXISTS gpu_memory_gb INT DEFAULT 0,
    ADD COLUMN IF NOT EXISTS runtime_mode VARCHAR(32) DEFAULT 'auto_suspend',
    ADD COLUMN IF NOT EXISTS last_active_at TIMESTAMP,
    ADD COLUMN IF NOT EXISTS hibernate_at TIMESTAMP;

-- 创建索引
CREATE INDEX IF NOT EXISTS idx_aizc_workspaces_gpu ON aizc_workspaces(gpu_enabled, gpu_type);
CREATE INDEX IF NOT EXISTS idx_aizc_workspaces_runtime ON aizc_workspaces(runtime_mode, status);
CREATE INDEX IF NOT EXISTS idx_aizc_workspaces_last_active ON aizc_workspaces(last_active_at);

-- 项目表添加工作台类型字段
ALTER TABLE projects
    ADD COLUMN IF NOT EXISTS workbench_type VARCHAR(32) DEFAULT 'dev';

CREATE INDEX IF NOT EXISTS idx_projects_workbench ON projects(workbench_type);
