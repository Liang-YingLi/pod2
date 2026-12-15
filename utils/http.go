package utils

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"
)

func SendPost(timeout int, url string, payload map[string]interface{}) ([]byte, error) {
	bodyJSON, _ := json.Marshal(payload)
	client := http.Client{Timeout: time.Duration(timeout) * time.Second}

	postResp, err := client.Post(
		url,
		"application/json",
		strings.NewReader(string(bodyJSON)),
	)
	if err != nil {
		return nil, err
	}
	defer postResp.Body.Close()

	body, _ := io.ReadAll(postResp.Body)

	//defer postResp.Body.Close() todo (待定)
	return body, nil
}

//
//func PostRetry(attempts, timeout int, url string, payload bson.M) ([]byte, error) {
//	var rtErr error
//
//	for idx := 0; idx < attempts; idx++ {
//		res, err := SendPost(timeout, url, payload)
//		if err == nil {
//			return res, nil
//		}
//		rtErr = err
//	}
//
//	return nil, rtErr
//}
