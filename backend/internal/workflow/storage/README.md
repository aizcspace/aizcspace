# Workflow Storage Layer

This package provides the data layer for the Workflow module using PostgreSQL and GORM.

## Overview

The storage layer implements:

- **Models**: GORM models for all workflow entities
- **Repositories**: Data access layer with CRUD operations
- **Migrations**: Database schema definitions
- **Seed Data**: Built-in templates and initial data

## Models

### Core Entities

1. **Workflow** - Main workflow definition
2. **WorkflowVersion** - Version history
3. **WorkflowRun** - Execution records
4. **NodeRun** - Node execution records
5. **WorkflowTemplate** - Reusable templates
6. **Schedule** - Scheduled executions
7. **Webhook** - Webhook triggers
8. **Variable** - Workflow variables

## Database Schema

### Tables

| Table | Purpose |
|-------|---------|
| `workflows` | Main workflow definitions |
| `workflow_versions` | Version history |
| `workflow_runs` | Execution records |
| `node_runs` | Node execution records |
| `workflow_templates` | Built-in and custom templates |
| `workflow_schedules` | Scheduled executions |
| `workflow_webhooks` | Webhook configurations |
| `workflow_variables` | Variable definitions |

### Indexes

- Primary keys (UUID)
- Foreign key indexes
- Status indexes
- JSONB GIN indexes
- Full-text search
- Composite indexes for common queries

## Usage

### Creating a Repository

```go
import (
    "gorm.io/gorm"
    "github.com/gaas-platform/backend/internal/workflow/storage"
)

db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
if err != nil {
    log.Fatal(err)
}

repo := storage.NewRepository(db)
```

### Basic Operations

```go
// Create a workflow
workflow := &storage.Workflow{
    Name:        "My Workflow",
    Description: "A sample workflow",
    Nodes:       storage.JSONB{...},
    Edges:       storage.JSONB{...},
}

err := repo.Workflow.Create(ctx, workflow)

// Retrieve a workflow
workflow, err := repo.Workflow.GetByID(ctx, workflowID)

// List workflows
workflows, total, err := repo.Workflow.List(ctx, storage.WorkflowFilter{
    Status:   storage.WorkflowStatusActive,
    Page:     1,
    PageSize: 20,
})

// Update a workflow
workflow.Description = "Updated description"
err := repo.Workflow.Update(ctx, workflow)

// Delete a workflow (soft delete)
err := repo.Workflow.Delete(ctx, workflowID)
```

### Transaction Support

```go
err := repo.Transaction(ctx, func(tx *gorm.DB) error {
    txRepo := repo.WithTransaction(tx)

    // Create workflow
    if err := txRepo.Workflow.Create(ctx, workflow); err != nil {
        return err
    }

    // Create initial version
    version := &storage.WorkflowVersion{
        WorkflowID: workflow.ID,
        Version:    1,
        Nodes:      workflow.Nodes,
        Edges:      workflow.Edges,
    }
    if err := txRepo.WorkflowVersion.Create(ctx, version); err != nil {
        return err
    }

    return nil
})
```

## Migrations

### Running Migrations

```bash
# Using golang-migrate
migrate -path internal/workflow/storage/migrations -database "postgres://user:pass@localhost/db?sslmode=disable" up

# Or using the application
# The application will auto-run migrations on startup
```

### Migration Files

| File | Description |
|------|-------------|
| `001_create_workflows.up.sql` | Create workflows table |
| `001_create_workflows.down.sql` | Drop workflows table |
| `002_create_workflow_versions.up.sql` | Create versions table |
| `002_create_workflow_versions.down.sql` | Drop versions table |
| ... | Additional migrations |

## Seed Data

### Seeding the Database

```go
import "github.com/gaas-platform/backend/internal/workflow/storage"

// Seed all built-in data
err := storage.SeedAll(db)

// Or seed specific data
err := storage.SeedTemplates(db)
```

### Built-in Templates

The seed data includes:

1. **AI Chat Assistant** - Simple LLM conversation
2. **Data Processing Pipeline** - ETL with conditional logic
3. **RAG Knowledge Query** - Retrieval augmented generation
4. **API Integration** - HTTP requests with error handling
5. **Email Notification** - Automated email sending
6. **Batch Processing Loop** - Parallel item processing
7. **Smart Routing** - Conditional branching
8. **MCP Tool Chain** - Multi-tool orchestration
9. **Timed Workflow** - Delays and scheduling
10. **Webhook Handler** - Webhook processing

## Configuration

### Environment Variables

```bash
# Database connection
DB_HOST=localhost
DB_PORT=5432
DB_NAME=gaas
DB_USER=postgres
DB_PASSWORD=secret
DB_SSL_MODE=disable

# Connection pool
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=5
DB_CONN_MAX_LIFETIME=3600
```

## Performance Considerations

### Optimization Strategies

1. **Connection Pooling**: Configure appropriate pool sizes
2. **Indexing**: JSONB GIN indexes for JSON queries
3. **Caching**: Redis for hot data
4. **Batch Operations**: Bulk inserts/updates
5. **Pagination**: Always use pagination for lists

### Query Optimization

```go
// Use specific columns instead of SELECT *
// (GORM does this automatically)

// For JSONB queries, use GIN indexes
// Query example with JSONB:
workflows, err := repo.Workflow.List(ctx, storage.WorkflowFilter{
    Category: "ai",
})

// The repository uses PostgreSQL JSON operators
```
