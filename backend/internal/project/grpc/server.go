// Package grpc provides gRPC server implementation for project service
package grpc

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"gaas-platform/backend/api/proto/projectpb"
)

// Server implements the project gRPC service
type Server struct {
	projectpb.UnimplementedProjectServiceServer
	logger    *slog.Logger
	startTime time.Time
}

// NewServer creates a new project gRPC server
func NewServer(logger *slog.Logger) *Server {
	return &Server{
		logger:    logger,
		startTime: time.Now(),
	}
}

// HealthCheck implements the health check endpoint
func (s *Server) HealthCheck(ctx context.Context, req *emptypb.Empty) (*projectpb.HealthResponse, error) {
	return &projectpb.HealthResponse{
		Status:  "healthy",
		Service: "project-svc",
		Version: "1.0.0",
	}, nil
}

// GetStatus implements the status endpoint
func (s *Server) GetStatus(ctx context.Context, req *emptypb.Empty) (*projectpb.StatusResponse, error) {
	return &projectpb.StatusResponse{
		Service:       "project-svc",
		Version:       "1.0.0",
		Uptime:        int64(time.Since(s.startTime).Seconds()),
		TotalProjects: 0,
	}, nil
}

// CreateProject implements create project endpoint
func (s *Server) CreateProject(ctx context.Context, req *projectpb.CreateProjectRequest) (*projectpb.ProjectResponse, error) {
	return &projectpb.ProjectResponse{
		Project: &projectpb.Project{
			Id:             "proj_" + time.Now().Format("20060102150405"),
			Name:           req.Name,
			Description:    req.Description,
			OwnerId:        req.OwnerId,
			OrganizationId: req.OrganizationId,
			Status:         "active",
			CreatedAt:      timestamppb.Now(),
			UpdatedAt:      timestamppb.Now(),
		},
	}, nil
}

// GetProject implements get project endpoint
func (s *Server) GetProject(ctx context.Context, req *projectpb.GetProjectRequest) (*projectpb.ProjectResponse, error) {
	return &projectpb.ProjectResponse{
		Project: &projectpb.Project{
			Id:        req.ProjectId,
			Status:    "active",
			CreatedAt: timestamppb.Now(),
			UpdatedAt: timestamppb.Now(),
		},
	}, nil
}

// UpdateProject implements update project endpoint
func (s *Server) UpdateProject(ctx context.Context, req *projectpb.UpdateProjectRequest) (*projectpb.ProjectResponse, error) {
	return &projectpb.ProjectResponse{
		Project: &projectpb.Project{
			Id:          req.ProjectId,
			Name:        req.Name,
			Description: req.Description,
			Status:      req.Status,
			UpdatedAt:   timestamppb.Now(),
		},
	}, nil
}

// DeleteProject implements delete project endpoint
func (s *Server) DeleteProject(ctx context.Context, req *projectpb.DeleteProjectRequest) (*projectpb.DeleteResponse, error) {
	return &projectpb.DeleteResponse{
		Success: true,
		Message: "Project deleted successfully",
	}, nil
}

// ListProjects implements list projects endpoint
func (s *Server) ListProjects(ctx context.Context, req *projectpb.ListProjectsRequest) (*projectpb.ListProjectsResponse, error) {
	return &projectpb.ListProjectsResponse{
		Projects: []*projectpb.Project{},
		Total:    0,
	}, nil
}

// AddMember implements add member endpoint
func (s *Server) AddMember(ctx context.Context, req *projectpb.AddMemberRequest) (*projectpb.MemberResponse, error) {
	return &projectpb.MemberResponse{
		Member: &projectpb.Member{
			ProjectId: req.ProjectId,
			UserId:    req.UserId,
			Role:      req.Role,
			Status:    "active",
			JoinedAt:  timestamppb.Now(),
		},
	}, nil
}

// RemoveMember implements remove member endpoint
func (s *Server) RemoveMember(ctx context.Context, req *projectpb.RemoveMemberRequest) (*projectpb.DeleteResponse, error) {
	return &projectpb.DeleteResponse{
		Success: true,
		Message: "Member removed successfully",
	}, nil
}

// ListMembers implements list members endpoint
func (s *Server) ListMembers(ctx context.Context, req *projectpb.ListMembersRequest) (*projectpb.ListMembersResponse, error) {
	return &projectpb.ListMembersResponse{
		Members: []*projectpb.Member{},
		Total:   0,
	}, nil
}

// UpdateMemberRole implements update member role endpoint
func (s *Server) UpdateMemberRole(ctx context.Context, req *projectpb.UpdateMemberRoleRequest) (*projectpb.MemberResponse, error) {
	return &projectpb.MemberResponse{
		Member: &projectpb.Member{
			ProjectId: req.ProjectId,
			UserId:    req.UserId,
			Role:      req.Role,
			JoinedAt: timestamppb.Now(),
		},
	}, nil
}
