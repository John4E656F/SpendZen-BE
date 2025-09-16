package handlers

import (
	"net/http"
	"spendzen/controllers"

	"github.com/gin-gonic/gin"
)

type GoalSaveRequest struct {
    UserID             string   `json:"userId" binding:"required"`
    GoalName           string   `json:"goalName" binding:"required"`
    CurrentAmount      float64  `json:"currentAmount" binding:"required"`
    GoalAmount         float64  `json:"goalAmount" binding:"required"`
    Status             string   `json:"status" binding:"required,oneof=active completed abandoned"`
    SelectedCategories []string `json:"selectedCategories" binding:"required"`
}

func SaveGoalHandler(c *gin.Context) {
    var req GoalSaveRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    data := controllers.GoalData{
        UserID:             req.UserID,
        GoalName:           req.GoalName,
        CurrentAmount:      req.CurrentAmount,
        GoalAmount:         req.GoalAmount,
        Status:             req.Status,
        SelectedCategories: req.SelectedCategories,
    }

    oid, err := controllers.SaveGoal(data)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Goal saved successfully",
        "goal": gin.H{
            "_id":               oid.Hex(),
            "userId":            req.UserID,
            "goalName":          req.GoalName,
            "currentAmount":     req.CurrentAmount,
            "goalAmount":        req.GoalAmount,
            "status":            req.Status,
            "selectedCategories": req.SelectedCategories,
        },
    })
}
