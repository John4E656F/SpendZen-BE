package controllers

import (
	"spendzen/models"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type GoalData struct {
    GoalName           string
    CurrentAmount      float64
    GoalAmount         float64
    Status             string
    SelectedCategories []string
    UserID             string
}

func SaveGoal(data GoalData) (primitive.ObjectID, error) {
    goal := models.Goal{
        UserID:             data.UserID,
        GoalName:           data.GoalName,
        CurrentAmount:      data.CurrentAmount,
        GoalAmount:         data.GoalAmount,
        Status:             data.Status,
        SelectedCategories: data.SelectedCategories,
    }

    return goal.Save()
}
