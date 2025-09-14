package handlers

import (
	"net/http"
	"spendzen/controllers"

	"github.com/gin-gonic/gin"
)

// UserSaveRequest represents the expected JSON payload
type UserSaveRequest struct {
    ID                string `json:"id" binding:"required"`
    FirstName         string `json:"firstName"`
    LastName          string `json:"lastName"`
    FullName          string `json:"fullName"`
    ImageUrl          string `json:"imageUrl"`
    Email      string `json:"primaryEmailAddress.emailAddress"`
}

func SaveUserHandler(c *gin.Context) {
    var req UserSaveRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    data := controllers.UserData{
        ID:           req.ID,
        FirstName:    req.FirstName,
        LastName:     req.LastName,
        FullName:     req.FullName,
        ImageUrl:     req.ImageUrl,
        Email: req.Email,
    }

    if err := controllers.SaveUser(data); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "User saved successfully"})
}
