package db

import (
	"fmt"
	"time"
)

func InitDB() {
	fmt.Println("init DB ok")
	time.Sleep(time.Second)
	fmt.Println("init DB ok after sleep")
	fmt.Println("init DB ok after sleep again")
}
