# GAAS Projects 模块 - 项目管理

> 版本: v2.0 | 更新: 2026-03-29

## 模块概述

Projects 模块是 GAAS Platform 的项目管理系统，支持项目创建、团队协作、进度跟踪，并与 Forum 社区系统深度集成，为每个项目提供专属讨论空间。

**核心特性**:
- 🏢 **项目管理** - 创建、编辑、管理项目
- 👥 **团队协作** - 成员管理、权限控制
- 📊 **进度跟踪** - 里程碑、任务、甘特图
- 💰 **资金管理** - 预算、支出、收入跟踪
- 💬 **项目论坛** - 与 Forum 模块集成
- 🔗 **社区集成** - 话题关联、动态同步

---

## 架构设计

### 整体架构

```
┌─────────────────────────────────────────────────────────────┐
│                      Projects Module                         │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐       │
│  │ Project  │ │ Team     │ │ Finance  │ │ Forum    │       │
│  │ Service  │ │ Service  │ │ Service  │ │ Integration│      │
│  └──────────┘ └──────────┘ └──────────┘ └──────────┘       │
├─────────────────────────────────────────────────────────────┤
│                        Data Layer                            │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐                    │
│  │ Project  │ │ Member   │ │ Balance  │                    │
│  │ Repository│ │Repository│ │Repository│                    │
│  └──────────┘ └──────────┘ └──────────┘                    │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                    External Services                         │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐       │
│  │ Forum    │ │ Launchpad│ │ Talent   │ │ Notification│    │
│  │ Module     │ │ Module   │ │ Module   │ │ Service    │    │
│  └──────────┘ └──────────┘ └──────────┘ └──────────┘       │
└─────────────────────────────────────────────────────────────┘
```

### 目录结构

```
backend/internal/projects/
├── api/                      # HTTP API 层
│   ├── handler.go           # API 处理器
│   └── dto.go               # DTOs
├── service/                  # 业务逻辑层
│   └── service.go           # 项目服务
├── domain/                   # 领域层 (DDD)
│   ├── project.go           # 项目实体
│   └── member.go            # 成员实体
├── models/                   # 数据模型
│   ├── project.go           # 项目模型
│   ├── member.go            # 成员模型
│   └── balance.go           # 资金模型
├── repository/               # 仓储层
│   ├── repository.go        # 仓储接口
│   └── gorm.go              # GORM 实现
├── integration/              # 集成层
│   └── forum.go             # Forum 模块集成
└── module.go                # 模块初始化
```

---

## 数据模型

### 项目表 (projects)

```sql
CREATE TABLE projects (
    id VARCHAR(26) PRIMARY KEY,
    organization_id VARCHAR(26) NOT NULL,

    -- 基本信息
    name VARCHAR(256) NOT NULL,
    slug VARCHAR(256) NOT NULL UNIQUE,
    description TEXT,
    short_description VARCHAR(500),

    -- 类型和状态
    type VARCHAR(32),                        -- product/service/research/community
    status VARCHAR(32) DEFAULT 'draft',      -- draft/active/paused/completed/archived
    visibility VARCHAR(16) DEFAULT 'public', -- public/private/internal

    -- 负责人
    owner_id VARCHAR(26) NOT NULL,
    owner_name VARCHAR(64),

    -- 项目配置
    config JSONB,                            -- 项目配置
    settings JSONB,                          -- 项目设置

    -- 时间线
    start_date DATE,
    end_date DATE,
    actual_end_date DATE,

    -- 统计数据
    member_count INTEGER DEFAULT 0,
    task_count INTEGER DEFAULT 0,
    completed_task_count INTEGER DEFAULT 0,

    -- 论坛关联
    forum_category_id VARCHAR(26),           -- 关联的论坛分类ID

    -- 审计
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    deleted_at BIGINT DEFAULT 0,

    FOREIGN KEY (organization_id) REFERENCES organizations(id),
    FOREIGN KEY (owner_id) REFERENCES users(id)
);

CREATE INDEX idx_projects_org ON projects(organization_id, deleted_at);
CREATE INDEX idx_projects_owner ON projects(owner_id, deleted_at);
CREATE INDEX idx_projects_status ON projects(status, visibility);
CREATE INDEX idx_projects_forum ON projects(forum_category_id);
```

### 项目成员表 (project_members)

```sql
CREATE TABLE project_members (
    id VARCHAR(26) PRIMARY KEY,
    project_id VARCHAR(26) NOT NULL,
    user_id VARCHAR(26) NOT NULL,

    -- 角色和权限
    role VARCHAR(32) DEFAULT 'member',       -- owner/admin/member/viewer
    permissions JSONB,                       -- 具体权限

    -- 状态
    status VARCHAR(16) DEFAULT 'active',     -- active/inactive/pending

    -- 加入信息
    joined_at BIGINT NOT NULL,
    invited_by VARCHAR(26),

    -- 审计
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,

    UNIQUE(project_id, user_id),
    FOREIGN KEY (project_id) REFERENCES projects(id),
    FOREIGN KEY (user_id) REFERENCES users(id)
);

CREATE INDEX idx_members_project ON project_members(project_id, status);
CREATE INDEX idx_members_user ON project_members(user_id, status);
```

### 项目资金表 (project_balances)

```sql
CREATE TABLE project_balances (
    id VARCHAR(26) PRIMARY KEY,
    project_id VARCHAR(26) NOT NULL UNIQUE,

    -- 预算
    budget_total DECIMAL(20, 8) DEFAULT 0,
    budget_currency VARCHAR(8) DEFAULT 'AIZC',

    -- 支出
    spent_total DECIMAL(20, 8) DEFAULT 0,

    -- 收入
    received_total DECIMAL(20, 8) DEFAULT 0,

    -- 当前余额
    balance DECIMAL(20, 8) DEFAULT 0,

    -- 审计
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,

    FOREIGN KEY (project_id) REFERENCES projects(id)
);
```

---

## API 接口

### 项目管理

```
GET    /api/v1/projects                          # 项目列表
POST   /api/v1/projects                          # 创建项目
GET    /api/v1/projects/:id                      # 项目详情
PUT    /api/v1/projects/:id                      # 更新项目
DELETE /api/v1/projects/:id                      # 删除项目
GET    /api/v1/projects/:id/stats                # 项目统计
POST   /api/v1/projects/:id/archive              # 归档项目
POST   /api/v1/projects/:id/restore              # 恢复项目
```

### 成员管理

```
GET    /api/v1/projects/:id/members              # 成员列表
POST   /api/v1/projects/:id/members              # 添加成员
PUT    /api/v1/projects/:id/members/:userId      # 更新成员
DELETE /api/v1/projects/:id/members/:userId      # 移除成员
POST   /api/v1/projects/:id/members/:userId/role # 修改角色
```

### 项目论坛集成

```
GET    /api/v1/projects/:id/forum                # 获取项目论坛
POST   /api/v1/projects/:id/forum                # 创建项目论坛
PUT    /api/v1/projects/:id/forum                # 更新论坛配置
GET    /api/v1/projects/:id/forum/topics         # 项目相关话题
POST   /api/v1/projects/:id/forum/topics         # 在项目论坛发帖
```

---

## Forum 模块集成

### 集成设计

每个项目可以拥有一个专属的论坛分类，用于项目相关的讨论。

```
项目创建
    ↓
自动创建项目论坛分类 (forum_categories)
    ↓
项目页面展示论坛入口
    ↓
用户可以在项目内发帖
    ↓
帖子自动关联项目
```

### 集成服务

```go
// integration/forum.go
package integration

import (
    "context"
    "fmt"

    "gaas-platform/backend/internal/forum/model"
    "gaas-platform/backend/internal/forum/service"
)

// ForumIntegrationService 论坛集成服务
type ForumIntegrationService struct {
    forumCategorySvc *forum.CategoryService
    forumTopicSvc    *forum.TopicService
    projectRepo      repository.ProjectRepository
}

// CreateProjectForum 为项目创建论坛
func (s *ForumIntegrationService) CreateProjectForum(ctx context.Context, projectID string) (*forum.Category, error) {
    // 1. 获取项目信息
    project, err := s.projectRepo.GetByID(ctx, projectID)
    if err != nil {
        return nil, fmt.Errorf("get project failed: %w", err)
    }

    // 2. 检查是否已创建
    if project.ForumCategoryID != "" {
        return nil, fmt.Errorf("project forum already exists")
    }

    // 3. 创建分类
    category := &forum.Category{
        OrganizationID: project.OrganizationID,
        Name:           fmt.Sprintf("Project: %s", project.Name),
        DisplayName:    project.Name,
        Slug:           fmt.Sprintf("project-%s", project.Slug),
        Description:    project.ShortDescription,
        Type:           "project",
        ProjectID:      projectID,
        Icon:           "folder-git",  // Lucide 图标
        Color:          "#3B82F6",    // 蓝色主题
    }

    if err := s.forumCategorySvc.Create(ctx, category); err != nil {
        return nil, fmt.Errorf("create category failed: %w", err)
    }

    // 4. 更新项目的论坛分类ID
    project.ForumCategoryID = category.ID
    if err := s.projectRepo.Update(ctx, project); err != nil {
        return nil, fmt.Errorf("update project failed: %w", err)
    }

    return category, nil
}

// GetProjectForum 获取项目论坛
func (s *ForumIntegrationService) GetProjectForum(ctx context.Context, projectID string) (*forum.Category, error) {
    project, err := s.projectRepo.GetByID(ctx, projectID)
    if err != nil {
        return nil, err
    }

    if project.ForumCategoryID == "" {
        return nil, fmt.Errorf("project forum not created")
    }

    return s.forumCategorySvc.GetByID(ctx, project.ForumCategoryID)
}

// GetProjectTopics 获取项目相关话题
func (s *ForumIntegrationService) GetProjectTopics(ctx context.Context, projectID string, opts forum.ListOptions) ([]*forum.Topic, error) {
    return s.forumTopicSvc.GetByProjectID(ctx, projectID, opts)
}

// CreateProjectTopic 在项目论坛发帖
func (s *ForumIntegrationService) CreateProjectTopic(ctx context.Context, projectID string, userID string, req *forum.CreateTopicRequest) (*forum.Topic, error) {
    project, err := s.projectRepo.GetByID(ctx, projectID)
    if err != nil {
        return nil, err
    }

    if project.ForumCategoryID == "" {
        return nil, fmt.Errorf("project forum not created")
    }

    // 强制使用项目论坛分类
    req.CategoryID = project.ForumCategoryID
    req.ProjectID = projectID

    return s.forumTopicSvc.Create(ctx, userID, req)
}

// DeleteProjectForum 删除项目论坛
func (s *ForumIntegrationService) DeleteProjectForum(ctx context.Context, projectID string) error {
    project, err := s.projectRepo.GetByID(ctx, projectID)
    if err != nil {
        return err
    }

    if project.ForumCategoryID == "" {
        return nil  // 没有论坛，直接返回
    }

    // 删除分类 (软删除)
    if err := s.forumCategorySvc.Delete(ctx, project.ForumCategoryID); err != nil {
        return err
    }

    // 清空项目的论坛分类ID
    project.ForumCategoryID = ""
    return s.projectRepo.Update(ctx, project)
}
```

### 项目服务集成

```go
// service/service.go
package service

type ProjectService struct {
    projectRepo      repository.ProjectRepository
    memberRepo       repository.MemberRepository
    forumIntegration *integration.ForumIntegrationService
    notificationSvc  *notification.Service
}

// Create 创建项目
func (s *ProjectService) Create(ctx context.Context, userID string, req *dto.CreateProjectRequest) (*models.Project, error) {
    // 1. 创建项目
    project := &models.Project{
        Name:        req.Name,
        Slug:        slugify(req.Name),
        Description: req.Description,
        OwnerID:     userID,
        Status:      "active",
    }

    if err := s.projectRepo.Create(ctx, project); err != nil {
        return nil, err
    }

    // 2. 创建者自动成为管理员
    member := &models.Member{
        ProjectID: project.ID,
        UserID:    userID,
        Role:      "owner",
        Status:    "active",
    }
    if err := s.memberRepo.Create(ctx, member); err != nil {
        return nil, err
    }

    // 3. 自动创建项目论坛
    if _, err := s.forumIntegration.CreateProjectForum(ctx, project.ID); err != nil {
        // 记录错误但不中断项目创建
        log.Printf("Failed to create project forum: %v", err)
    }

    // 4. 发送通知
    s.notificationSvc.NotifyProjectCreated(ctx, userID, project)

    return project, nil
}

// Delete 删除项目
func (s *ProjectService) Delete(ctx context.Context, projectID string) error {
    // 1. 删除项目论坛
    if err := s.forumIntegration.DeleteProjectForum(ctx, projectID); err != nil {
        log.Printf("Failed to delete project forum: %v", err)
    }

    // 2. 删除项目
    return s.projectRepo.Delete(ctx, projectID)
}
```

---

## 前端集成

### 项目论坛组件

```typescript
// frontend/src/features/console/projects/components/ProjectForumCard.tsx
import { useProjectForum } from '../hooks/useProjectForum';
import { TopicListItem } from '../../forum/components/TopicListItem';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';

interface ProjectForumCardProps {
  projectId: string;
}

export function ProjectForumCard({ projectId }: ProjectForumCardProps) {
  const { forum, topics, isLoading, createTopic } = useProjectForum(projectId);
  const [isCreateModalOpen, setIsCreateModalOpen] = useState(false);

  if (isLoading) {
    return <CardSkeleton />;
  }

  if (!forum) {
    return (
      <Card>
        <CardContent className="py-8 text-center">
          <p className="text-muted-foreground mb-4">项目论坛未创建</p>
          <Button onClick={() => createForum()}>创建论坛</Button>
        </CardContent>
      </Card>
    );
  }

  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between">
        <CardTitle>项目讨论</CardTitle>
        <Button onClick={() => setIsCreateModalOpen(true)}>
          发起讨论
        </Button>
      </CardHeader>
      <CardContent>
        <div className="space-y-4">
          {topics?.map((topic) => (
            <TopicListItem key={topic.id} topic={topic} compact />
          ))}
          {topics?.length === 0 && (
            <p className="text-center text-muted-foreground py-8">
              还没有讨论，快来发起第一个话题吧！
            </p>
          )}
        </div>
      </CardContent>

      <CreateTopicModal
        projectId={projectId}
        categoryId={forum.categoryId}
        isOpen={isCreateModalOpen}
        onClose={() => setIsCreateModalOpen(false)}
      />
    </Card>
  );
}
```

### Hook 实现

```typescript
// frontend/src/features/console/projects/hooks/useProjectForum.ts
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { projectsApi } from '../api/projectsApi';
import { forumApi } from '../../forum/api/forumApi';

export function useProjectForum(projectId: string) {
  const queryClient = useQueryClient();

  // 获取项目论坛
  const { data: forum, isLoading: isForumLoading } = useQuery({
    queryKey: ['project-forum', projectId],
    queryFn: () => projectsApi.getProjectForum(projectId),
  });

  // 获取项目话题
  const { data: topics, isLoading: isTopicsLoading } = useQuery({
    queryKey: ['project-topics', projectId],
    queryFn: () => projectsApi.getProjectTopics(projectId),
    enabled: !!forum,
  });

  // 创建项目论坛
  const createForumMutation = useMutation({
    mutationFn: () => projectsApi.createProjectForum(projectId),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['project-forum', projectId] });
    },
  });

  // 创建话题
  const createTopicMutation = useMutation({
    mutationFn: (data: CreateTopicRequest) =>
      projectsApi.createProjectTopic(projectId, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['project-topics', projectId] });
    },
  });

  return {
    forum,
    topics,
    isLoading: isForumLoading || isTopicsLoading,
    createForum: createForumMutation.mutate,
    createTopic: createTopicMutation.mutate,
  };
}
```

### API 客户端

```typescript
// frontend/src/features/console/projects/api/projectsApi.ts
import { apiClient } from '@/lib/api-client';

export const projectsApi = {
  // 项目论坛
  getProjectForum: (projectId: string) =>
    apiClient.get<ProjectForum>(`/projects/${projectId}/forum`),

  createProjectForum: (projectId: string) =>
    apiClient.post<ProjectForum>(`/projects/${projectId}/forum`),

  updateProjectForum: (projectId: string, data: UpdateForumRequest) =>
    apiClient.put<ProjectForum>(`/projects/${projectId}/forum`, data),

  getProjectTopics: (projectId: string, params?: PaginationParams) =>
    apiClient.get<PaginatedResponse<Topic>>(
      `/projects/${projectId}/forum/topics`,
      { params }
    ),

  createProjectTopic: (projectId: string, data: CreateTopicRequest) =>
    apiClient.post<Topic>(`/projects/${projectId}/forum/topics`, data),
};
```

---

## 项目详情页集成

```typescript
// frontend/src/features/console/projects/ProjectDetailPage.tsx
import { ProjectIntroCard } from './components/ProjectIntroCard';
import { ProjectProgressCard } from './components/ProjectProgressCard';
import { ProjectForumCard } from './components/ProjectForumCard';
import { ProjectInvestorsCard } from './components/ProjectInvestorsCard';
import { ProjectContributorsCard } from './components/ProjectContributorsCard';

export function ProjectDetailPage() {
  const { projectId } = useParams<{ projectId: string }>();

  return (
    <div className="container mx-auto py-6">
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* 左侧主内容 */}
        <div className="lg:col-span-2 space-y-6">
          <ProjectIntroCard projectId={projectId} />
          <ProjectProgressCard projectId={projectId} />
          {/* 项目论坛 */}
          <ProjectForumCard projectId={projectId} />
        </div>

        {/* 右侧侧边栏 */}
        <div className="space-y-6">
          <ProjectInvestorsCard projectId={projectId} />
          <ProjectContributorsCard projectId={projectId} />
        </div>
      </div>
    </div>
  );
}
```

---

## 事件通知

### 项目论坛事件

```go
// 当项目论坛有新帖子时，通知项目成员
func (s *ProjectService) notifyNewTopic(ctx context.Context, projectID string, topic *forum.Topic) {
    // 1. 获取项目成员
    members, err := s.memberRepo.GetByProjectID(ctx, projectID)
    if err != nil {
        return
    }

    // 2. 发送通知 (排除发帖人)
    for _, member := range members {
        if member.UserID != topic.UserID {
            s.notificationSvc.Send(ctx, &notification.Message{
                UserID:    member.UserID,
                Type:      "project_new_topic",
                Title:     "项目有新讨论",
                Content:   fmt.Sprintf("%s 在 %s 发起了新话题", topic.UserName, topic.Title),
                TargetID:  topic.ID,
                TargetType: "topic",
            })
        }
    }
}
```

---

## 相关文档

- [Forum CLAUDE.md](../../../backend/internal/forum/CLAUDE.md)
- [Community CLAUDE.md](../../../frontend/src/features/console/community/CLAUDE.md)
- [Launchpad CLAUDE.md](../../../backend/internal/launchpad/CLAUDE.md)

---

**最后更新**: 2026-03-29
**维护者**: GAAS Platform Team
**版本**: v2.0.0
