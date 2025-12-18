package handler

import (
	"context"

	"github.com/Rezaee-Erfan/log-service/internal/service"
	pb "github.com/Rezaee-Erfan/log-service/pkg/api/v1"
)

type GrpcHandler struct {
	pb.UnimplementedLogServiceServer
	service *service.LogService
}

func NewGrpcHandler(s *service.LogService) *GrpcHandler {
	return &GrpcHandler{service: s}
}

func (h *GrpcHandler) SaveLog(ctx context.Context, req *pb.LogRequest) (*pb.LogResponse, error) {
	if req.Message == "" {
		return &pb.LogResponse{
			Success: false,
			Error:   "message cannot be empty",
		}, nil
	}

	// We use the synchronous process for gRPC to return an immediate error/success
	// Alternatively, use QueueLog if you want it to be fire-and-forget
	err := h.service.ProcessSync(ctx, req.Message)
	if err != nil {
		return &pb.LogResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	return &pb.LogResponse{Success: true}, nil
}
