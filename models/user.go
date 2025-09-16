package models

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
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
     ID        primitive.ObjectID `bson:"_id"`
    ClerkID   string `bson:"clerkId"`
    FirstName string `bson:"firstName,omitempty"`
    LastName  string `bson:"lastName,omitempty"`
    FullName  string `bson:"fullName,omitempty"`
    ImageURL  string `bson:"imageUrl,omitempty"`
    Email     string `bson:"email,omitempty"`
}

// Save inserts or updates the user into MongoDB and returns the MongoDB _id
func (u *User) Save() (primitive.ObjectID, error) {
    if client == nil {
        return primitive.NilObjectID, mongo.ErrClientDisconnected
    }

    collection := client.Database("spendzen").Collection("users")

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    filter := bson.M{"clerkId": u.ClerkID}
    update := bson.M{"$set": u}
    opts := options.Update().SetUpsert(true)

    result, err := collection.UpdateOne(ctx, filter, update, opts)
    if err != nil {
        return primitive.NilObjectID, err
    }

    // If newly inserted, UpsertedID is set
    if result.UpsertedID != nil {
        if oid, ok := result.UpsertedID.(primitive.ObjectID); ok {
            return oid, nil
        }
    }

    // Otherwise (update case), fetch existing _id
    var doc struct {
        ID primitive.ObjectID `bson:"_id"`
    }
    err = collection.FindOne(ctx, filter).Decode(&doc)
    if err != nil {
        return primitive.NilObjectID, err
    }

    return doc.ID, nil
}

func GetAllUsers() ([]User, error) {
    if client == nil {
        return nil, mongo.ErrClientDisconnected
    }

    collection := client.Database("spendzen").Collection("users")
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    cursor, err := collection.Find(ctx, bson.M{})
    if err != nil {
        return nil, err
    }
    defer cursor.Close(ctx)

    var users []User
    if err := cursor.All(ctx, &users); err != nil {
        return nil, err
    }

    return users, nil
}

func UserExists(clerkId string) (bool, error) {
    if client == nil {
        return false, mongo.ErrClientDisconnected
    }

    collection := client.Database("spendzen").Collection("users")
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    count, err := collection.CountDocuments(ctx, bson.M{"clerkId": clerkId})
    if err != nil {
        return false, err
    }

    return count > 0, nil
}

func GetUserByClerkId(clerkId string) (User, error) {
    var user User

    if client == nil {
        return user, mongo.ErrClientDisconnected
    }

    collection := client.Database("spendzen").Collection("users")
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    err := collection.FindOne(ctx, bson.M{"clerkId": clerkId}).Decode(&user)
    return user, err
}