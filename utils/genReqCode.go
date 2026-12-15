package utils

import (
	"math/rand"
	"strconv"
	"time"
)

func GenReqCode() string {
	now := time.Now()
	today := now.Format("20060102")

	rand.New(rand.NewSource(time.Now().UnixNano()))
	postfix := strconv.Itoa(rand.Intn(1000000))

	return today + postfix
}
