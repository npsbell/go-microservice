// “ประตูรับ request”
package main

import (
	"context"
	"log"

	pb "github.com/npsbell/commons/api"
	"google.golang.org/grpc"
)

type grpcHandler struct { //struct นี้คือ gRPC handler มี service อยู่ข้างใน
	pb.UnimplementedOrderServiceServer //เหมือน:router.post("/order", handler)

	service OrdersService
}

func NewGRPCHandler(grpcServer *grpc.Server, service OrdersService) {
	handler := &grpcHandler{
		service: service,
	}
	pb.RegisterOrderServiceServer(grpcServer, handler)
}

func (h *grpcHandler) CreateOrder(ctx context.Context, p *pb.CreateOrderRequest) (*pb.Order, error) {
	log.Printf("New order received! Order %v", p)
	o := &pb.Order{
		ID: "42",
	}
	return o, nil
}
