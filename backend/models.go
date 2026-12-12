package main

import "go.mongodb.org/mongo-driver/v2/bson"

type User struct {
	ID       bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Name     string        `bson:"name" json:"name"`
	Email    string        `bson:"email" json:"email"`
	Phone    string        `bson:"phone" json:"phone"`
	Password string        `bson:"password" json:"-"` // json:"-" = never sent to the frontend
	Role     string        `bson:"role" json:"role"`  // "user", "courier", "admin"
}