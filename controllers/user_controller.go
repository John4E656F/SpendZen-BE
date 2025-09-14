package controllers

import (
	"errors"
	"spendzen/models"
)

type UserData struct {
    ID           string
    FirstName    string
    LastName     string
    FullName     string
    ImageUrl     string
    Email string
}

// SaveUser handles business logic of saving user
func SaveUser(data UserData) error {
    if data.ID == "" {
        return errors.New("user ID is required")
    }

    user := models.User{
        ClerkID:   data.ID,
        FirstName: data.FirstName,
        LastName:  data.LastName,
        FullName:  data.FullName,
        ImageURL:  data.ImageUrl,
        Email:     data.Email,
    }

    return user.Save()
}
