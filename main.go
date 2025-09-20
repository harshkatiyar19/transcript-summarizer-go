package main

import (
	"example/web-service-gin/db"
	"example/web-service-gin/routes"
)

func main() {
	db.InitDatabase()
	//var version string
	r := routes.Rout()
	err := r.Run("localhost:8080")
	if err != nil {
		return
	}
	//cfg := mysql.NewConfig()

}
