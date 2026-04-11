// Package grpc provides gRPC server implementation for admin service
package grpc

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"gaas-platform/backend/api/proto/adminpb"
)

// Server implements the admin gRPC service
type Server struct {
	adminpb.UnimplementedAdminServiceServer
	logger    *slog.Logger
	startTime time.Time
}

// NewServer creates a new admin gRPC server
func NewServer(logger *slog.Logger) *Server {
	return &Server{
		logger:    logger,
		startTime: time.Now(),
	}
}

// HealthCheck implements the health check endpoint
func (s *Server) HealthCheck(ctx context.Context, req *emptypb.Empty) (*adminpb.HealthResponse, error) {
	return &adminpb.HealthResponse{
		Status:  "healthy",
		Service: "admin-svc",
		Version: "1.0.0",
	}, nil
}

// GetStatus implements the status endpoint
func (s *Server) GetStatus(ctx context.Context, req *emptypb.Empty) (*adminpb.StatusResponse, error) {
	return &adminpb.StatusResponse{
		Service:           "admin-svc",
		Version:           "1.0.0",
		Uptime:            int64(time.Since(s.startTime).Seconds()),
		ActiveConnections: 0,
	}, nil
}

// GetMetrics implements the metrics endpoint
func (s *Server) GetMetrics(ctx context.Context, req *emptypb.Empty) (*adminpb.MetricsResponse, error) {
	return &adminpb.MetricsResponse{
		RequestCount:       0,
		RequestLatencyAvg:  0,
		CpuUsage:           0,
		MemoryUsage:        0,
	}, nil
}

// Helper function to convert time to protobuf timestamp
func timeToProto(t time.Time) *timestamppb.Timestamp {
	return timestamppb.New(t)
}
