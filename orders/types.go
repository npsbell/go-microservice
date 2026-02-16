// “สัญญา (Interface)”
// ทำไมต้องมี interface? เพราะ:เปลี่ยน DB ง่าย, เขียน unit test ได้, mock ได้
package main

import (
	"context"

	pb "github.com/npsbell/commons/api"
)

type OrdersService interface { //ใครก็ตามที่บอกว่าเป็น OrdersServiceต้องมีฟังก์ชันพวกนี้
	CreateOrder(context.Context) error
	ValidateOrder(context.Context, *pb.CreateOrderRequest) error
}

type OrdersStore interface { //store ต้องมี Create
	Create(context.Context) error
}
