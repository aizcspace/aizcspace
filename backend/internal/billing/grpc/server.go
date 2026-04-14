// Package grpc provides gRPC server implementation for billing service
package grpc

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	billingpb "gaas-platform/backend/api/proto/billingpb"
	"gaas-platform/backend/internal/billing/service"
	"gaas-platform/backend/internal/billing/types"
)

// Server implements the billing gRPC service
type Server struct {
	billingpb.UnimplementedBillingServiceServer
	logger          *slog.Logger
	startTime       time.Time
	billingService  service.BillingService
}

// NewServer creates a new billing gRPC server
func NewServer(logger *slog.Logger, billingService service.BillingService) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	return &Server{
		logger:         logger,
		startTime:      time.Now(),
		billingService: billingService,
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

	wallet, err := s.billingService.GetWallet(ctx, req.UserId)
	if err != nil {
		s.logger.Error("failed to get wallet", "error", err)
		return &billingpb.BalanceResponse{
			UserId:    req.UserId,
			Currency:  req.Currency,
			Balance:   0,
			UpdatedAt: timestamppb.Now(),
		}, nil
	}

	currency := req.Currency
	if currency == "" {
		currency = "AIZC"
	}

	var balance float64
	switch currency {
	case "AIZC":
		balance = wallet.AIZCBalance
	case "AIT":
		balance = wallet.AITBalance
	default:
		balance = wallet.AIZCBalance
	}

	return &billingpb.BalanceResponse{
		UserId:    req.UserId,
		Currency:  currency,
		Balance:   balance,
		UpdatedAt: timestamppb.New(wallet.UpdatedAt),
	}, nil
}

// CreateTransaction implements the create transaction endpoint
func (s *Server) CreateTransaction(ctx context.Context, req *billingpb.CreateTransactionRequest) (*billingpb.TransactionResponse, error) {
	s.logger.Info("CreateTransaction called", "user_id", req.UserId, "type", req.Type, "amount", req.Amount)

	// Map string type to TxType
	var txType types.TxType
	switch req.Type {
	case "deposit":
		txType = types.TxTypeDeposit
	case "withdraw":
		txType = types.TxTypeWithdraw
	case "charge":
		txType = types.TxTypeCharge
	case "refund":
		txType = types.TxTypeRefund
	case "reward":
		txType = types.TxTypeReward
	case "transfer":
		txType = types.TxTypeTransfer
	default:
		txType = types.TxTypeDeposit
	}

	tx, err := s.billingService.CreateTransaction(ctx, &service.CreateTransactionRequest{
		UserID:      req.UserId,
		Type:        txType,
		Amount:      req.Amount,
		Currency:    req.Currency,
		Description: req.Description,
	})
	if err != nil {
		s.logger.Error("failed to create transaction", "error", err)
		return &billingpb.TransactionResponse{
			Id:        "",
			UserId:    req.UserId,
			Type:      req.Type,
			Amount:    req.Amount,
			Status:    "failed",
			CreatedAt: timestamppb.Now(),
		}, nil
	}

	return &billingpb.TransactionResponse{
		Id:        tx.ID,
		UserId:    tx.UserID,
		Type:      req.Type,
		Amount:    tx.Amount,
		Status:    "completed",
		CreatedAt: timestamppb.New(tx.CreatedAt),
	}, nil
}

// Helper function to convert time to protobuf timestamp
func timeToProto(t time.Time) *timestamppb.Timestamp {
	return timestamppb.New(t)
}
