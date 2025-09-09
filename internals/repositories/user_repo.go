package repositories

import (
	"context"
	"fmt"
	"strings"
	"time"

	"pratice/internals/configdb"
	"pratice/internals/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

type MongoUserRepo struct{}

func NewMongoUserRepo() models.UserRepository {
	return &MongoUserRepo{}
}

// Find user by email
// Authenticate function
func (r *MongoUserRepo) Authenticate(email, password string) (*models.User, error) {
    collection := configdb.DB.Collection("users")
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    email = strings.TrimSpace(strings.ToLower(email)) // normalize email

    var user models.User
    err := collection.FindOne(ctx, bson.M{"email": email}).Decode(&user)
    if err != nil {
        if err == mongo.ErrNoDocuments {
            return nil, fmt.Errorf("invalid email or password")
        }
        return nil, err
    }

    password = strings.TrimSpace(password)

    if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
        return nil, fmt.Errorf("invalid email or password")
    }

    return &user, nil
}



// Create user
func (r *MongoUserRepo) Create(user *models.User) (*models.User, error) {
	collection := configdb.DB.Collection("users")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 🔹 Check if email already exists
	var existingUser models.User
	err := collection.FindOne(ctx, bson.M{"email": user.Email}).Decode(&existingUser)
	if err == nil {
		// Agar user mil gaya → error return
		return nil, fmt.Errorf("user with email %s already exists", user.Email)
	}
	if err != mongo.ErrNoDocuments {
		// Agar koi aur DB error → return
		return nil, err
	}

	// 🔹 Email unique → insert user
	result, err := collection.InsertOne(ctx, user)
	if err != nil {
		return nil, err
	}
	user.ID = result.InsertedID.(primitive.ObjectID)
	return user, nil
}

