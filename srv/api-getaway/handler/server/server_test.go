package server

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
	"testing"
)

func TestTousAdd(t *testing.T) {
	url := "http://127.0.0.1:8080/tous/add"

	payload := strings.NewReader("-----011000010111000001101001\r\nContent-Disposition: form-data; name=\"title\"\r\n\r\nsfdsf\r\n-----011000010111000001101001\r\nContent-Disposition: form-data; name=\"content\"\r\n\r\nsdfsdfs\r\n-----011000010111000001101001\r\nContent-Disposition: form-data; name=\"cate_gory_id\"\r\n\r\n1\r\n-----011000010111000001101001--\r\n\r\n")

	req, _ := http.NewRequest("POST", url, payload)

	req.Header.Add("Authorization", "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VyX2lkIjoiMiIsInVzZXJfbmFtZSI6Imxpc2kiLCJleHAiOjE3NzI4NDU1MDksImlhdCI6MTc3Mjc1OTEwOX0.Qd_V0U4cD7CiksnEGz7tfbipwoFGN5P8Ca3bkgybjvE")
	req.Header.Add("content-type", "multipart/form-data; boundary=---011000010111000001101001")

	res, _ := http.DefaultClient.Do(req)

	defer res.Body.Close()
	body, _ := ioutil.ReadAll(res.Body)

	fmt.Println(res)
	fmt.Println(string(body))
}
