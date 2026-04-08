package main

import (
	"fmt"
	"net/http"
	"testproject/configs"
	"testproject/routes"
)

func main() {
	configs.InitDB()
	routes.RegisterRoutes()
	fmt.Println("Server running at http://localhost:8787/")
	http.ListenAndServe(":8787", nil)
}
