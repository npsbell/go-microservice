// Order Service ทำหน้าที่: เปิด gRPC server → รอรับ request → เรียก business logic → คุยกับ store (DB)
package main

import (
	"context"
	"log"
	"net" //network (เปิด port)

	common "github.com/npsbell/commons"
	"google.golang.org/grpc" //gRPC server
)

var (
	grpcAddr = common.EnvString("GRPC_ADDR", "localhost:2000") //อ่าน env ชื่อ GRPC_ADDR ถ้าไม่มี ใช้ localhost:2000
)

func main() {
	grpcServer := grpc.NewServer() //สร้าง gRPC server เปล่า ๆ (เหมือน HTTP server แต่เป็น gRPC)

	l, err := net.Listen("tcp", grpcAddr) //เปิด port จริง ๆ ในเครื่องถ้าไม่ทำ: server จะไม่มี port → client ต่อไม่ได้
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	defer l.Close() //เปิด portแล้วจองไว้เลยว่า“ตอน main จบ → ปิด port ให้กูด้วย”

	store := NewStore()             //สร้าง store (database layer)
	svc := NewService(store)        //สร้าง service และ ฉีด store เข้าไป (Dependency Injection)
	NewGRPCHandler(grpcServer, svc) //บอก gRPC server ว่า:ถ้ามีคนเรียก OrderService → ให้ใช้ handler นี้

	svc.CreateOrder(context.Background()) //เรียก logic สร้าง order 1 ครั้งตอน server start, “เรียก function นี้แบบไม่สนใจ timeout ไม่สนใจ cancellation ไม่ส่ง meta data อะไรเลย”

	log.Println("GRPC Server Started at ", grpcAddr)

	if err := grpcServer.Serve(l); err != nil { //เริ่มฟังจริง ๆถ้าไม่เรียกบรรทัดนี้ = server ไม่ start
		log.Fatal(err.Error())
	}
}

//context.Context ระบบควบคุม flow
