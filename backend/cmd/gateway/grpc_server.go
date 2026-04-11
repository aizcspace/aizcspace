// GAAS Platform API Gateway - gRPC Server
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
)

// GRPCServer gRPC 服务器
type GRPCServer struct {
	server    *grpc.Server
	port      string
	startTime time.Time
}

// NewGRPCServer 创建新的 gRPC 服务器
func NewGRPCServer(port string) *GRPCServer {
	// 创建 gRPC 服务器，添加拦截器
	server := grpc.NewServer(
		grpc.UnaryInterceptor(unaryInterceptor),
		grpc.StreamInterceptor(streamInterceptor),
	)

	// 注册健康检查服务
	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(server, healthServer)
	healthServer.SetServingStatus("gaas-gateway", grpc_health_v1.HealthCheckResponse_SERVING)

	return &GRPCServer{
		server:    server,
		port:      port,
		startTime: time.Now(),
	}
}

// RegisterService 注册gRPC服务
func (g *GRPCServer) RegisterService(register func(*grpc.Server)) {
	register(g.server)
}

// Start 启动 gRPC 服务器
func (g *GRPCServer) Start() error {
	lis, err := net.Listen("tcp", ":"+g.port)
	if err != nil {
		return fmt.Errorf("failed to listen on port %s: %w", g.port, err)
	}

	// 注册反射服务（用于 grpcurl 等工具调试）
	reflection.Register(g.server)

	slog.Info("gRPC server starting", "port", g.port)
	go func() {
		if err := g.server.Serve(lis); err != nil {
			slog.Error("gRPC server error", "error", err)
		}
	}()

	return nil
}

// Stop 停止 gRPC 服务器
func (g *GRPCServer) Stop() {
	g.server.GracefulStop()
	slog.Info("gRPC server stopped")
}

// unaryInterceptor 一元调用拦截器
func unaryInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	// 记录请求日志
	start := time.Now()
	md, _ := metadata.FromIncomingContext(ctx)

	resp, err := handler(ctx, req)

	slog.Debug("gRPC unary call",
		"method", info.FullMethod,
		"duration", time.Since(start),
		"metadata", md,
	)

	return resp, err
}

// streamInterceptor 流式调用拦截器
func streamInterceptor(srv interface{}, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	start := time.Now()
	md, _ := metadata.FromIncomingContext(ss.Context())

	err := handler(srv, ss)

	slog.Debug("gRPC stream call",
		"method", info.FullMethod,
		"duration", time.Since(start),
		"metadata", md,
	)

	return err
}
