package handler

import (
	"net/http"

	"github.com/YarleyVini22/godeed.git/schemas"
	"github.com/gin-gonic/gin"
)

// func CreateOpeningHandler(c *gin.Context) {
// 	// Implement the logic for creating an opening

// 	c.JSON(http.StatusOK, gin.H{
// 		"message": "POST Opening",
// 	})
// }

func CreateOpeningHandler(c *gin.Context) {
	request := CreateOpeningRequest{}

	c.BindJSON(&request)

	if err := request.Validate(); err != nil {
		logger.Errorf("Validation error: %v", err.Error())
		sendErrorResponse(c, http.StatusBadRequest, err.Error())

		return
	}

	opening := schemas.Opening{
		Title:        request.Title,
		Company:      request.Company,
		Location:     request.Location,
		Link:         request.Link,
		Remote:       *request.Remote,
		Salary:       request.Salary,
		Requirements: request.Requirements,
	}

	// logger.Infof("request recived: %+v", request)
	if err := db.Create(&opening).Error; err != nil {
		logger.Errorf("Error Create opening: %v", err.Error())
		sendErrorResponse(c, http.StatusInternalServerError, "Failed to create opening on database")

		return
	}

	sendSuccessResponse(c, "Create-Opening", opening)

}
