package common

import "syscall" //package ที่ใช้ “คุยตรงกับระบบปฏิบัติการ” เช่น: Linux macOS Windows

func EnvString(key, fallback string) string {
	if val, ok := syscall.Getenv(key); ok { //ไปถาม OS ว่ามีตัวแปรชื่อ key ไหม
		return val //ถ้ามี → ใช้ค่าจริงจาก OS
	}
	return fallback //ถ้าไม่มี → ใช้ค่า default
}
