package main

import (
	"fmt"
	_ "cmdb_test/logs"
	db "cmdb_test/db"
)

func main() {
	fmt.Println("hello world")
	db.InitDB()
}
