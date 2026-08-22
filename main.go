package main

import (
	"fmt"
	g "cmdb_test/g"
	_ "cmdb_test/logs"
	db "cmdb_test/db"
)

func main() {
	fmt.Println("hello world")
	fmt.Println(g.LocalHostname)
	db.InitDB()
}
