package utils

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/google/uuid"
)

func GenRandomString(n int) string {
	strs := "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	bytes := []byte(strs)
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	result := []byte{}
	for i := 0; i < n; i++ {
		result = append(result, bytes[r.Intn(len(strs))])
	}
	return string(result)
}

func GenerateRandomID(length int) string {
	rand.New(rand.NewSource(time.Now().UnixNano())) // 使用当前时间作为随机数种子

	id := ""
	for i := 0; i < length; i++ {
		randomNumber := rand.Intn(10)         // 生成一个0到9之间的随机数
		id += fmt.Sprintf("%d", randomNumber) // 将随机数添加到ID中
	}

	return id
}

// GenerateID 根据当前时间生成一个唯一的ID
func GenerateID(t time.Time) string {
	// 根据时间的不同部分生成ID
	year := t.Year()
	month := t.Month()
	day := t.Day()
	hour := t.Hour()
	minute := t.Minute()
	second := t.Second()
	//millisecond := t.UnixMilli()
	randomID := GenerateRandomID(5)
	// 生成ID字符串
	id := fmt.Sprintf("%s%d%d%d%d%d%d", randomID, year, month, day, hour, minute, second)

	return id
}

// GenerateUUID  根据当前时间生成一个唯一的ID
func GenerateUUID() string {
	uuidValue := strings.ReplaceAll(uuid.New().String(), "-", "")
	return uuidValue
}
