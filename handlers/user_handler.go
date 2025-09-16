package handlers

import (
	"log"
	"net/http"
	"spendzen/controllers"

	"github.com/gin-gonic/gin"
)

type UserSaveRequest struct {
    ClerkID  string `json:"clerkId" binding:"required"`
    FirstName string `json:"firstName"`
    LastName  string `json:"lastName"`
    FullName  string `json:"fullName"`
    ImageUrl  string `json:"imageUrl"`
    Email     string `json:"email"`
}

func SaveUserHandler(c *gin.Context) {
    var req UserSaveRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    data := controllers.UserData{
        ClerkID:  req.ClerkID,
        FirstName: req.FirstName,
        LastName:  req.LastName,
        FullName:  req.FullName,
        ImageUrl:  req.ImageUrl,
        Email:     req.Email,
    }

    oid, err := controllers.SaveUser(data)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "User saved successfully",
        "user": gin.H{
            "_id":     oid.Hex(),  // Return _id here instead of mongo_id
            "clerkID": data.ClerkID,
            "firstName": data.FirstName,
            "lastName":  data.LastName,
            "fullName":  data.FullName,
            "imageUrl":  data.ImageUrl,
            "email":     data.Email,
        },
    })
}

func GetAllUsersHandler(c *gin.Context) {
    users, err := controllers.FetchAllUsers()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"users": users})
}


func CheckUserStatusHandler(c *gin.Context) {
    clerkId := c.Query("clerkId")
    log.Println("CheckUserStatusHandler called with clerkId:", clerkId)
    if clerkId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "clerkId query param is required"})
        return
    }

    userExists, hasGoals, user, err := controllers.GetUserAndGoalStatusWithUser(clerkId)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "userExists": userExists,
        "hasGoal":    hasGoals,
        "user": gin.H{
            "_id":        user.ID.Hex(),
            "clerkId":   user.ClerkID,
            "firstName": user.FirstName,
            "lastName":  user.LastName,
            "fullName":  user.FullName,
            "imageUrl":  user.ImageURL,
            "email":     user.Email,
        },
    })
}
