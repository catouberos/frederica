package main

import (
	"fmt"
	"time"
)

func main() {
	loc, _ := time.LoadLocation("Asia/Tokyo")
	now := time.Now().In(loc)
	fmt.Println(now)
}
