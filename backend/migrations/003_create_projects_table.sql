-- 项目表
CREATE TABLE IF NOT EXISTS projects (
    id              VARCHAR(64) PRIMARY KEY,
    name            VARCHAR(256) NOT NULL,
    description     TEXT,
    owner_id        VARCHAR(64) NOT NULL,
    status          VARCHAR(32) DEFAULT 'draft',
    visibility      VARCHAR(32) DEFAULT 'private',
    gitlab_repo_id  VARCHAR(64),
    gitlab_url      VARCHAR(512),
    aizc_workspace_id VARCHAR(64),
    staked_amount   DECIMAL(36, 18) DEFAULT 0,
    metadata        JSONB DEFAULT '{}',
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_projects_owner ON projects(owner_id);
CREATE INDEX idx_projects_status ON projects(status);
CREATE INDEX idx_projects_visibility ON projects(visibility);

-- 项目成员表
CREATE TABLE IF NOT EXISTS project_members (
    id          VARCHAR(64) PRIMARY KEY,
    project_id  VARCHAR(64) NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    user_id     VARCHAR(64) NOT NULL,
    role        VARCHAR(32) NOT NULL,
    permissions TEXT[],
    joined_at   TIMESTAMP DEFAULT NOW(),
    updated_at  TIMESTAMP DEFAULT NOW(),
    UNIQUE(project_id, user_id)
);

CREATE INDEX idx_project_members_project ON project_members(project_id);
CREATE INDEX idx_project_members_user ON project_members(user_id);

-- GitLab仓库表
CREATE TABLE IF NOT EXISTS gitlab_repositories (
    id              BIGSERIAL PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    gitlab_id       BIGINT NOT NULL,
    name            VARCHAR(256) NOT NULL,
    full_path       VARCHAR(512) NOT NULL,
    url             VARCHAR(512),
    ssh_url         VARCHAR(512),
    default_branch  VARCHAR(128) DEFAULT 'main',
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_gitlab_repositories_project ON gitlab_repositories(project_id);

-- GitLab MR表
CREATE TABLE IF NOT EXISTS gitlab_mrs (
    id              BIGSERIAL PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    gitlab_iid      BIGINT NOT NULL,
    title           VARCHAR(512),
    description     TEXT,
    author          VARCHAR(256),
    source_branch   VARCHAR(256),
    target_branch   VARCHAR(256),
    status          VARCHAR(64),
    url             VARCHAR(512),
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_gitlab_mrs_project ON gitlab_mrs(project_id);

-- GitLab流水线表
CREATE TABLE IF NOT EXISTS gitlab_pipelines (
    id          BIGSERIAL PRIMARY KEY,
    project_id  VARCHAR(64) NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    gitlab_id   BIGINT NOT NULL,
    sha         VARCHAR(64),
    ref         VARCHAR(256),
    status      VARCHAR(64),
    url         VARCHAR(512),
    created_at  TIMESTAMP DEFAULT NOW(),
    updated_at  TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_gitlab_pipelines_project ON gitlab_pipelines(project_id);

-- AIZC工作空间表
CREATE TABLE IF NOT EXISTS aizc_workspaces (
    id              VARCHAR(64) PRIMARY KEY,
    project_id      VARCHAR(64) NOT NULL UNIQUE REFERENCES projects(id) ON DELETE CASCADE,
    workspace_id    VARCHAR(64),
    status          VARCHAR(32) DEFAULT 'creating',
    config          JSONB DEFAULT '{}',
    bill_amount     DECIMAL(36, 18) DEFAULT 0,
    created_at      TIMESTAMP DEFAULT NOW(),
    updated_at      TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_aizc_workspaces_project ON aizc_workspaces(project_id);

-- 项目质押表
CREATE TABLE IF NOT EXISTS project_stakes (
    id          VARCHAR(64) PRIMARY KEY,
    project_id  VARCHAR(64) NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    user_id     VARCHAR(64) NOT NULL,
    amount      DECIMAL(36, 18) NOT NULL,
    lock_period INT NOT NULL,
    unlock_at   TIMESTAMP,
    status      VARCHAR(32) DEFAULT 'locked',
    tx_hash     VARCHAR(128),
    created_at  TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_project_stakes_project ON project_stakes(project_id);
CREATE INDEX idx_project_stakes_user ON project_stakes(user_id);
