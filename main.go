package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/intocode/go-gin-two-sctructs/models"
)

func main() {
	ali := models.Student{
		ID:   1,
		Name: "Ali",
		Age:  33,
	}

	adi := models.Student{
		ID:   2,
		Name: "Adi",
		Age:  30,
	}
	// тут нужно описать два роута /student/ali и /student/adi
	router := gin.Default()

	router.GET("/student/ali", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"name": ali.Name,
			"id": ali.ID,
			"age": ali.Age,
		})
	})

	
	router.GET("/student/adi", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"name": adi.Name,
			"id": adi.ID,
			"age": adi.Age,
		})
	})

	router.Run(":8080")
}
