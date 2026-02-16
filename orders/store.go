// “Database layer”
package main

import "context"

type store struct { //ตัวแทน database
	//add mongodb
}

func NewStore() *store {
	return &store{}
}

func (s *store) Create(context.Context) error { //store ตัวนี้ implement OrdersStore
	return nil
}
