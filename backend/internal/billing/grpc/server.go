// Package grpc provides gRPC server implementation for billing service
package grpc

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	billingpb "gaas-platform/backend/api/proto/billingpb"
)

// Server implements the billing gRPC service
type Server struct {
	billingpb.UnimplementedBillingServiceServer
	logger    *slog.Logger
	startTime time.Time
}

// NewServer creates a new billing gRPC server
func NewServer(logger *slog.Logger) *Server {
	return &Server{
		logger:    logger,
		startTime: time.Now(),
	}
}

// HealthCheck implements the health check endpoint
func (s *Server) HealthCheck(ctx context.Context, req *emptypb.Empty) (*billingpb.HealthResponse, error) {
	return &billingpb.HealthResponse{
		Status:  "healthy",
		Service: "billing-svc",
		Version: "1.0.0",
	}, nil
}

// GetStatus implements the status endpoint
func (s *Server) GetStatus(ctx context.Context, req *emptypb.Empty) (*billingpb.StatusResponse, error) {
	return &billingpb.StatusResponse{
		Service: "billing-svc",
		Version: "1.0.0",
		Uptime:  int64(time.Since(s.startTime).Seconds()),
	}, nil
}

// GetBalance implements the get balance endpoint
func (s *Server) GetBalance(ctx context.Context, req *billingpb.GetBalanceRequest) (*billingpb.BalanceResponse, error) {
	s.logger.Info("GetBalance called", "user_id", req.UserId, "currency", req.Currency)

	// TODO: Implement actual balance retrieval from service
	return &billingpb.BalanceResponse{
		UserId:    req.UserId,
		Currency:  req.Currency,
		Balance:   0,
		UpdatedAt: timestamppb.Now(),
	}, nil
}

// CreateTransaction implements the create transaction endpoint
func (s *Server) CreateTransaction(ctx context.Context, req *billingpb.CreateTransactionRequest) (*billingpb.TransactionResponse, error) {
	s.logger.Info("CreateTransaction called", "user_id", req.UserId, "type", req.Type, "amount", req.Amount)

	// TODO: Implement actual transaction creation from service
	return &billingpb.TransactionResponse{
		Id:        "txn_" + time.Now().Format("20060102150405"),
		UserId:    req.UserId,
		Type:      req.Type,
		Amount:    req.Amount,
		Status:    "pending",
		CreatedAt: timestamppb.Now(),
	}, nil
}

// Helper function to convert time to protobuf timestamp
func timeToProto(t time.Time) *timestamppb.Timestamp {
	return timestamppb.New(t)
}
