package main

import "github.com/gin-gonic/gin"

func main() {
	r := gin.Default()

	// Start the server
	r.Run(":8080")

}
