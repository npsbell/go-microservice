// แปลง Go ↔ JSON ระหว่าง client กับ server
package common

import (
	"encoding/json" //แปลง struct ↔ JSON
	"net/http"
)

func WriteJSON(w http.ResponseWriter, status int, data any) { //“เขียน response เป็น JSON”
	w.Header().Set("Content-Type", "application/json") //บอก browser / client ว่า“ของที่ส่งไปคือ JSON”
	w.WriteHeader(status)                              //ตั้งรหัสสถานะ HTTP
	json.NewEncoder(w).Encode(data)                    //สร้าง “เครื่องแปลง JSON”ที่เขียน output ลงไปใน w, แปลง data → JSON string → ส่งออก
}

func ReadJSON(r *http.Request, data any) error { //อ่าน body จาก request → แปลงเป็น struct
	return json.NewDecoder(r.Body).Decode(data) //r.Body คือ body ที่ client ส่งมา, json.NewDecoder(...), เครื่องอ่าน JSON, .Decode(data),เอา JSON → ใส่ใน struct
}

func WriteError(w http.ResponseWriter, status int, message string) { //ฟังก์ชันเขียน error response แบบมาตรฐาน
	WriteJSON(w, status, map[string]string{"error": message})
}

//map[string]string คืออะไร แปล: dictionary แบบ key = string, value = string
