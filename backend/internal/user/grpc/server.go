// Package grpc provides gRPC server implementation for user service
package grpc

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"gaas-platform/backend/api/proto/userpb"
)

// Server implements the user gRPC service
type Server struct {
	userpb.UnimplementedUserServiceServer
	logger    *slog.Logger
	startTime time.Time
}

// NewServer creates a new user gRPC server
func NewServer(logger *slog.Logger) *Server {
	return &Server{
		logger:    logger,
		startTime: time.Now(),
	}
}

// HealthCheck implements the health check endpoint
func (s *Server) HealthCheck(ctx context.Context, req *emptypb.Empty) (*userpb.HealthResponse, error) {
	return &userpb.HealthResponse{
		Status:  "healthy",
		Service: "user-svc",
		Version: "1.0.0",
	}, nil
}

// GetStatus implements the status endpoint
func (s *Server) GetStatus(ctx context.Context, req *emptypb.Empty) (*userpb.StatusResponse, error) {
	return &userpb.StatusResponse{
		Service:      "user-svc",
		Version:      "1.0.0",
		Uptime:       int64(time.Since(s.startTime).Seconds()),
		TotalUsers:   0,
		ActiveUsers:  0,
	}, nil
}

// CreateUser implements create user endpoint
func (s *Server) CreateUser(ctx context.Context, req *userpb.CreateUserRequest) (*userpb.UserResponse, error) {
	return &userpb.UserResponse{
		User: &userpb.User{
			Id:          "user_" + time.Now().Format("20060102150405"),
			Email:       req.Email,
			Username:    req.Username,
			DisplayName: req.DisplayName,
			Phone:       req.Phone,
			Status:      "active",
			CreatedAt:   timestamppb.Now(),
			UpdatedAt:   timestamppb.Now(),
		},
	}, nil
}

// GetUser implements get user endpoint
func (s *Server) GetUser(ctx context.Context, req *userpb.GetUserRequest) (*userpb.UserResponse, error) {
	return &userpb.UserResponse{
		User: &userpb.User{
			Id:        req.UserId,
			Status:    "active",
			CreatedAt: timestamppb.Now(),
			UpdatedAt: timestamppb.Now(),
		},
	}, nil
}

// GetUserByEmail implements get user by email endpoint
func (s *Server) GetUserByEmail(ctx context.Context, req *userpb.GetUserByEmailRequest) (*userpb.UserResponse, error) {
	return &userpb.UserResponse{
		User: &userpb.User{
			Email:     req.Email,
			Status:    "active",
			CreatedAt: timestamppb.Now(),
			UpdatedAt: timestamppb.Now(),
		},
	}, nil
}

// UpdateUser implements update user endpoint
func (s *Server) UpdateUser(ctx context.Context, req *userpb.UpdateUserRequest) (*userpb.UserResponse, error) {
	return &userpb.UserResponse{
		User: &userpb.User{
			Id:          req.UserId,
			Username:    req.Username,
			DisplayName: req.DisplayName,
			Phone:       req.Phone,
			Status:      req.Status,
			Roles:       req.Roles,
			UpdatedAt:   timestamppb.Now(),
		},
	}, nil
}

// DeleteUser implements delete user endpoint
func (s *Server) DeleteUser(ctx context.Context, req *userpb.DeleteUserRequest) (*userpb.DeleteResponse, error) {
	return &userpb.DeleteResponse{
		Success: true,
		Message: "User deleted successfully",
	}, nil
}

// ListUsers implements list users endpoint
func (s *Server) ListUsers(ctx context.Context, req *userpb.ListUsersRequest) (*userpb.ListUsersResponse, error) {
	return &userpb.ListUsersResponse{
		Users: []*userpb.User{},
		Total: 0,
	}, nil
}

// ChangePassword implements change password endpoint
func (s *Server) ChangePassword(ctx context.Context, req *userpb.ChangePasswordRequest) (*userpb.PasswordResponse, error) {
	return &userpb.PasswordResponse{
		Success: true,
		Message: "Password changed successfully",
	}, nil
}

// ResetPassword implements reset password endpoint
func (s *Server) ResetPassword(ctx context.Context, req *userpb.ResetPasswordRequest) (*userpb.PasswordResponse, error) {
	return &userpb.PasswordResponse{
		Success: true,
		Message: "Password reset successfully",
	}, nil
}

// GetUserProfile implements get user profile endpoint
func (s *Server) GetUserProfile(ctx context.Context, req *userpb.GetUserProfileRequest) (*userpb.ProfileResponse, error) {
	return &userpb.ProfileResponse{
		Profile: &userpb.UserProfile{
			UserId: req.UserId,
		},
	}, nil
}

// UpdateUserProfile implements update user profile endpoint
func (s *Server) UpdateUserProfile(ctx context.Context, req *userpb.UpdateUserProfileRequest) (*userpb.ProfileResponse, error) {
	return &userpb.ProfileResponse{
		Profile: &userpb.UserProfile{
			UserId:      req.UserId,
			Bio:         req.Bio,
			Location:    req.Location,
			Website:     req.Website,
			Github:      req.Github,
			Twitter:     req.Twitter,
			Preferences: req.Preferences,
			UpdatedAt:   timestamppb.Now(),
		},
	}, nil
}

// LinkWallet implements link wallet endpoint
func (s *Server) LinkWallet(ctx context.Context, req *userpb.LinkWalletRequest) (*userpb.WalletResponse, error) {
	return &userpb.WalletResponse{
		Wallet: &userpb.Wallet{
			UserId:    req.UserId,
			Address:   req.WalletAddress,
			ChainType: req.ChainType,
			IsPrimary: false,
			LinkedAt:  timestamppb.Now(),
		},
	}, nil
}

// UnlinkWallet implements unlink wallet endpoint
func (s *Server) UnlinkWallet(ctx context.Context, req *userpb.UnlinkWalletRequest) (*userpb.DeleteResponse, error) {
	return &userpb.DeleteResponse{
		Success: true,
		Message: "Wallet unlinked successfully",
	}, nil
}

// ListWallets implements list wallets endpoint
func (s *Server) ListWallets(ctx context.Context, req *userpb.ListWalletsRequest) (*userpb.ListWalletsResponse, error) {
	return &userpb.ListWalletsResponse{
		Wallets: []*userpb.Wallet{},
	}, nil
}
