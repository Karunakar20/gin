package main

import (
    "net/http"

    "github.com/gin-gonic/gin"

    "gin/config"

    "gin/utils"
)

func healthCheck(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "status":  "success",
        "message": "API is healthy",
    })
}

func main() {
    utils.InitLogger()
    config.ConnectDatabase()
    router := gin.Default()

    router.GET("/", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{
            "message": "Gin ais working!",
        })
    })

    router.Run(":8080")
}