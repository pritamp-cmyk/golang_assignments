package main

import (
	
"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	r.Run(":8080") // listen and serve on
}


func user_api(c *gin.Context) string {
	userName := c.Param("userName")
	c.JSON(200, gin.H{
		"userName": userName,
	})
	return "user_api"
}


func calculate_api(c *gin.Context) float64 {
	a := c.Query()
	b := c.Query()
	// Perform calculation (for example, addition)
	switch
}