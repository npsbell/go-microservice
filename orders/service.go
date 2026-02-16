// “Business Logic”
package main

import (
	"context"
	"log"

	common "github.com/npsbell/commons"
	pb "github.com/npsbell/commons/api"
)

type service struct { //service มี store อยู่ข้างใน
	store OrdersStore
}

func NewService(store OrdersStore) *service { //สร้าง service พร้อมเสียบ store เข้าไป
	return &service{store}
}

func (s *service) CreateOrder(context.Context) error {
	return nil
}

func (s *service) ValidateOrder(ctx context.Context, p *pb.CreateOrderRequest) error { //รับ protobuf request มา validate
	if len(p.Items) == 0 { //ถ้าไม่มี item → error
		return common.ErrNoItems
	}

	mergedItems := mergeItemsQuantities(p.Items) //รวม item ซ้ำ ๆ
	log.Print(mergedItems)

	//validate with the stock service

	return nil
}

func mergeItemsQuantities(items []*pb.ItemsWithQuantity) []*pb.ItemsWithQuantity {
	merge := make([]*pb.ItemsWithQuantity, 0)

	for _, item := range items {
		found := false
		for _, finalItem := range merge {
			if finalItem.ID == item.ID {
				finalItem.Quantity += item.Quantity
				found = true
				break
			}
		}
		if !found {
			merge = append(merge, item)
		}
	}
	return merge
}
