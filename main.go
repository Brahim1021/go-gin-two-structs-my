package main

import (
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

	router := gin.Default()

	// тут нужно описать два роута /student/ali и /student/adi

	router.Run()
}
