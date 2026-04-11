# Video Workbench Backend Module

## Overview

The Video Workbench backend module provides comprehensive video project management, AI-powered video generation, distributed rendering, and asset management capabilities for the GAAS Platform.

## Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         Video Workbench Module                               │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                      API Layer (handler/)                            │   │
│  │  - Project API: CRUD, render control, duplication                    │   │
│  │  - Asset API: Upload, manage, search media assets                    │   │
│  │  - AI API: Text-to-video, image-to-video, style transfer             │   │
│  │  - Render API: Task management, queue stats                          │   │
│  │  - Scene API: Scene management, asset linking                        │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                    ↓                                        │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                   Service Layer (service/)                           │   │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐              │   │
│  │  │   Project    │  │    Asset     │  │      AI      │              │   │
│  │  │   Service    │  │   Service    │  │   Service    │              │   │
│  │  └──────────────┘  └──────────────┘  └──────────────┘              │   │
│  │  ┌──────────────┐  ┌──────────────┐                                │   │
│  │  │    Render    │  │    Scene     │                                │   │
│  │  │   Service    │  │   Service    │                                │   │
│  │  └──────────────┘  └──────────────┘                                │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                    ↓                                        │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                  Scheduler (scheduler/)                              │   │
│  │  - NATS-based task queue                                             │   │
│  │  - Priority-based scheduling                                         │   │
│  │  - Harvester VM integration                                          │   │
│  │  - Distributed rendering                                             │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                    ↓                                        │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                 Repository Layer (repository/)                       │   │
│  │  - VideoProjectRepository: Project CRUD operations                   │   │
│  │  - RenderTaskRepository: Task queue management                       │   │
│  │  - AssetRepository: Asset management                                 │   │
│  │  - AIGenerationRepository: AI request tracking                       │   │
│  │  - VideoSceneRepository: Scene management                            │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                    ↓                                        │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                   Domain Layer (domain/)                             │   │
│  │  - VideoProject: Project entity with status management               │   │
│  │  - RenderTask: Task entity with priority and progress                │   │
│  │  - Asset: Media asset entity                                         │   │
│  │  - AIGenerationRequest: AI generation tracking                       │   │
│  │  - VideoScene: Scene entity for project composition                  │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Directory Structure

```
video/
├── domain/                     # Domain models
│   └── models.go              # Entity definitions
│
├── handler/                    # HTTP API handlers
│   └── handler.go             # Request handlers
│
├── repository/                 # Data access layer
│   └── repository.go          # Repository implementations
│
├── service/                    # Business logic
│   ├── project_service.go     # Video project management
│   ├── asset_service.go       # Asset management
│   ├── ai_service.go          # AI generation integration
│   ├── render_service.go      # Render task management
│   └── scene_service.go       # Scene management
│
├── scheduler/                  # Render task scheduler
│   └── scheduler.go           # NATS + Harvester integration
│
└── module.go                   # Module initialization
```

## Features

### 1. Video Project Management

- **CRUD Operations**: Create, read, update, delete video projects
- **Status Management**: Draft → Queued → Rendering → Completed/Failed
- **Project Types**: Text-to-video, Image-to-video, Video-to-video, Style transfer
- **Metadata Storage**: Config, resolution, duration, output URL

### 2. AI Video Generation

- **Text-to-Video**: Generate videos from text prompts
- **Image-to-Video**: Animate static images
- **Style Transfer**: Apply artistic styles to videos
- **DeerFlow Integration**: Async processing via AI Agent
- **Cost Estimation**: AIZC token estimation

### 3. Render Task Scheduling

- **NATS Queue**: Distributed task queue
- **Priority Scheduling**: 1-10 priority levels
- **Harvester VM Integration**: Dynamic VM allocation
- **Progress Tracking**: Real-time render progress
- **Queue Statistics**: Pending, running, completed counts

### 4. Asset Library Management

- **Multi-type Support**: Video, Image, Audio, Font, Effect
- **Tagging System**: Organize assets with tags
- **Search by Type**: Filter assets by type
- **Thumbnail Generation**: Auto-generate previews
- **Statistics**: Total count, size by type

### 5. Scene Management

- **Scene Composition**: Build projects from scenes
- **Ordering**: Drag-and-drop scene reordering
- **Asset Linking**: Associate assets with scenes
- **Duration Control**: Per-scene duration settings

## API Endpoints

### Projects
```
POST   /api/v1/video/projects              # Create project
GET    /api/v1/video/projects              # List projects
GET    /api/v1/video/projects/:id          # Get project
PUT    /api/v1/video/projects/:id          # Update project
DELETE /api/v1/video/projects/:id          # Delete project
POST   /api/v1/video/projects/:id/duplicate # Duplicate project
POST   /api/v1/video/projects/:id/render   # Start render
POST   /api/v1/video/projects/:id/cancel   # Cancel render
GET    /api/v1/video/projects/:id/with-assets # Get with assets
```

### Assets
```
POST   /api/v1/video/assets                # Upload asset
GET    /api/v1/video/assets                # List assets
GET    /api/v1/video/assets/by-type/:type  # List by type
GET    /api/v1/video/assets/:id            # Get asset
PUT    /api/v1/video/assets/:id            # Update asset
DELETE /api/v1/video/assets/:id            # Delete asset
POST   /api/v1/video/assets/:id/thumbnail  # Generate thumbnail
GET    /api/v1/video/assets/stats          # Get statistics
```

### AI Generation
```
POST   /api/v1/video/ai/text-to-video      # Text to video
POST   /api/v1/video/ai/image-to-video     # Image to video
POST   /api/v1/video/ai/style-transfer     # Style transfer
GET    /api/v1/video/ai/generations        # List generations
GET    /api/v1/video/ai/generations/:id    # Get generation
GET    /api/v1/video/ai/models             # Available models
POST   /api/v1/video/ai/estimate-cost      # Estimate cost
POST   /api/v1/video/ai/create-project     # Create from generation
```

### Render Tasks
```
GET    /api/v1/video/tasks                 # List tasks
GET    /api/v1/video/tasks/:id             # Get task
POST   /api/v1/video/tasks/:id/cancel      # Cancel task
GET    /api/v1/video/tasks/queue/stats     # Queue statistics
```

### Scenes
```
POST   /api/v1/video/scenes                # Create scene
GET    /api/v1/video/scenes/project/:id    # List scenes
GET    /api/v1/video/scenes/:id            # Get scene
PUT    /api/v1/video/scenes/:id            # Update scene
DELETE /api/v1/video/scenes/:id            # Delete scene
POST   /api/v1/video/scenes/:id/duplicate  # Duplicate scene
POST   /api/v1/video/scenes/:id/assets/:assetId    # Add asset
DELETE /api/v1/video/scenes/:id/assets/:assetId    # Remove asset
```

## Database Schema

### Video Projects
```sql
CREATE TABLE video_projects (
    id VARCHAR(255) PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    status VARCHAR(50) NOT NULL, -- draft, queued, rendering, completed, failed, cancelled
    type VARCHAR(50) NOT NULL,   -- text_to_video, image_to_video, etc.
    config JSON,
    output_url VARCHAR(500),
    duration INT,
    resolution VARCHAR(50),
    file_size BIGINT,
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    completed_at TIMESTAMP
);
```

### Render Tasks
```sql
CREATE TABLE render_tasks (
    id VARCHAR(255) PRIMARY KEY,
    project_id VARCHAR(255) NOT NULL,
    user_id VARCHAR(255) NOT NULL,
    status VARCHAR(50) NOT NULL, -- pending, queued, running, completed, failed, cancelled
    priority INT DEFAULT 5,
    type VARCHAR(50) NOT NULL,
    config JSON,
    progress INT DEFAULT 0,
    vm_id VARCHAR(255),
    node_name VARCHAR(255),
    error_message TEXT,
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
```

### Assets
```sql
CREATE TABLE video_assets (
    id VARCHAR(255) PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    project_id VARCHAR(255),
    name VARCHAR(255) NOT NULL,
    type VARCHAR(50) NOT NULL, -- video, image, audio, font, effect
    url VARCHAR(500) NOT NULL,
    thumbnail_url VARCHAR(500),
    duration INT,
    file_size BIGINT,
    width INT,
    height INT,
    format VARCHAR(50),
    tags TEXT[],
    metadata JSON,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
```

### AI Generation Requests
```sql
CREATE TABLE ai_generation_requests (
    id VARCHAR(255) PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    project_id VARCHAR(255),
    type VARCHAR(50) NOT NULL,
    prompt TEXT,
    negative_prompt TEXT,
    params JSON,
    status VARCHAR(50) NOT NULL,
    result_url VARCHAR(500),
    error_message TEXT,
    cost BIGINT,
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    completed_at TIMESTAMP
);
```

### Video Scenes
```sql
CREATE TABLE video_scenes (
    id VARCHAR(255) PRIMARY KEY,
    project_id VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    order_index INT NOT NULL,
    duration INT,
    config JSON,
    assets TEXT[],
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
```

## Configuration

### Environment Variables
```bash
# DeerFlow Integration
DEERFLOW_URL=http://localhost:2026

# NATS Configuration
NATS_URL=nats://localhost:4222

# Harvester/K8s
KUBECONFIG=/path/to/kubeconfig

# Storage
STORAGE_ENDPOINT=https://storage.gaas.com
```

### Scheduler Configuration
```go
type SchedulerConfig struct {
    NATSURL           string        // NATS server URL
    QueueSubject      string        // NATS subject for tasks
    ResultSubject     string        // NATS subject for results
    MaxConcurrentJobs int           // Maximum parallel renders
    VMNamespace       string        // K8s namespace for VMs
    CheckInterval     time.Duration // Queue check interval
}
```

## Testing

Run tests:
```bash
cd /home/anzhe/gaas-platform/backend/internal/video

go test ./service/... -v
go test ./repository/... -v
go test ./scheduler/... -v
```

Run with coverage:
```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## Integration

### Harvester VM Integration
The scheduler integrates with Harvester for distributed rendering:
1. Task submitted → Queued in NATS
2. Scheduler picks task → Allocates VM
3. VM renders video → Publishes result
4. Scheduler updates status → Cleanup VM

### DeerFlow Agent Integration
AI generation uses DeerFlow Agent:
1. Request submitted → Stored in DB
2. Async call to DeerFlow → Skill execution
3. Result polled → Status updated
4. Project created from result (optional)

## Future Enhancements

- [ ] Real-time progress WebSocket
- [ ] Render farm auto-scaling
- [ ] Multi-region VM deployment
- [ ] Video preview streaming
- [ ] Collaborative editing
- [ ] Template marketplace
- [ ] Batch processing API

---

**Last Updated**: 2026-03-29
**Maintainer**: GAAS Platform Team
**Version**: v1.0.0
