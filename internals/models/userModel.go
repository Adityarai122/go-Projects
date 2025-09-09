package models

import (

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID       primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Email    string             `bson:"email" json:"email"`
	Password string             `json:"password,omitempty" bson:"password"` // hide password in response
	// Name     string             `bson:"name" json:"name"`
}

type UserRepository interface {
	Authenticate(email,password string) (*User, error)
	Create(user *User) (*User, error) 
}