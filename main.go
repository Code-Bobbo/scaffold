package main

import (
	_ "scaffold/config"
	logs "scaffold/utils"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
	logs.Info(nil, "程序启动成功")
	r.Run() // listen and serve on 0.0.0.0:8080

}
