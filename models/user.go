// models/user.go

package models

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var client *mongo.Client

// Initialize MongoDB client once
func InitMongoDB(uri string) {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    var err error
    client, err = mongo.Connect(ctx, options.Client().ApplyURI(uri))
    if err != nil {
        log.Fatal("MongoDB connect error: ", err)
    }

    err = client.Ping(ctx, nil)
    if err != nil {
        log.Fatal("MongoDB ping error: ", err)
    }

    log.Println("MongoDB successfully connected")
}

type User struct {
    ClerkID   string `bson:"clerkId"`
    FirstName string `bson:"firstName,omitempty"`
    LastName  string `bson:"lastName,omitempty"`
    FullName  string `bson:"fullName,omitempty"`
    ImageURL  string `bson:"imageUrl,omitempty"`
    Email     string `bson:"email,omitempty"`
}

// Save inserts or updates the user into MongoDB
func (u *User) Save() error {
    if client == nil {
        return mongo.ErrClientDisconnected
    }

    collection := client.Database("spendzen").Collection("users")

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    filter := bson.M{"clerkId": u.ClerkID}
    update := bson.M{
        "$set": u,
    }
    opts := options.Update().SetUpsert(true)

    _, err := collection.UpdateOne(ctx, filter, update, opts)
    if err != nil {
        return err
    }

    return nil
}
