package controllers

import (
	"errors"
	"spendzen/models"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserData struct {
    ClerkID    string
    FirstName  string
    LastName   string
    FullName   string
    ImageUrl   string
    Email      string
}

func SaveUser(data UserData) (primitive.ObjectID, error) {
    if data.ClerkID    == "" {
        return primitive.NilObjectID, errors.New("user ID is required")
    }

    user := models.User{
        ClerkID:   data.ClerkID,
        FirstName: data.FirstName,
        LastName:  data.LastName,
        FullName:  data.FullName,
        ImageURL:  data.ImageUrl,
        Email:     data.Email,
    }

    return user.Save()
}

func FetchAllUsers() ([]models.User, error) {
    return models.GetAllUsers()
}


func GetUserAndGoalStatusWithUser(clerkId string) (userExists, hasGoals bool, user models.User, err error) {
    userExists, err = models.UserExists(clerkId)
    if err != nil || !userExists {
        return
    }

    user, err = models.GetUserByClerkId(clerkId)
    if err != nil {
        return
    }

    hasGoals, err = models.HasGoals(user.ID.Hex()) // or user.ClerkID if goals use clerkId
    return
}