package main

/*
	net/http: names for HTTP status code
	os: read enivroment variables
	time: used to set the token expiry
	gin: web framework
	jwt: create login tokens
	bson: MonogoDb data types .M for fileters, .ObjectID for ids
	bcrypt: hashes passwords
*/

import (
	"net/http"
	
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
)

type registerInput struct {
	Name     string `json:"name" binding:"required,min=2"`
	Email    string `json:"email" binding:"required,email"`
	Phone    string `json:"phone" binding:"required,min=10,max=15"`
	Password string `json:"password" binding:"required,min=6"`
}

func register(currentRequest *gin.Context) {
	var input registerInput

	// read the json body and copies into input and run the binding and &input passes the address
	if err := currentRequest.ShouldBindJSON(&input); err != nil {
		currentRequest.JSON(http.StatusBadRequest, gin.H{"error": "invalid data: " + err.Error()})
		return
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))
	users := DB.Collection("users")

	//context tied to this HTTP request, if the broswer disconnect
	// database calls that receive it are cancelled
	ctx := currentRequest.Request.Context()

	// Is the email already used?
	count, err := users.CountDocuments(ctx, bson.M{"email": email})
	// database conenction failed
	if err != nil {
		currentRequest.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	// there is already exitsing user with that same email
	if count > 0 {
		currentRequest.JSON(http.StatusConflict, gin.H{"error": "email already registered"})
		return
	}

	// []byte() convert text to byte
	// bcrypt adds a random salt so two users withe same password get different hashes
	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		currentRequest.JSON(http.StatusInternalServerError, gin.H{"error": "could not hash password"})
		return
	}

	// struct literal to build the user
	// ID is empty, driver generates it on insert
	user := User{
		Name:     strings.TrimSpace(input.Name),
		Email:    email,
		Phone:    input.Phone,
		Password: string(hash),
		Role:     "user", // always "user": never trust a role sent by the client
	}

	// save the user to users collection
	insertResult, err := users.InsertOne(ctx, user)
	if err != nil {
		currentRequest.JSON(http.StatusInternalServerError, gin.H{"error": "could not create user"})
		return
	}

	// copy the insertedResult back into the user.ID
	// InsetedID is generic value, .bson.objectID asserts its real type
	user.ID = insertResult.InsertedID.(bson.ObjectID)
	currentRequest.JSON(http.StatusCreated, gin.H{"user": user})
}

func login(currentRequest *gin.Context) { 

	var input struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	// read the json body and copies into input and run the binding and &input passes the address so gin fill orginal not copy
	if err := currentRequest.ShouldBindJSON(&input); err != nil {
		currentRequest.JSON(http.StatusBadRequest, gin.H{"error": "email and password are required"})
		return
	}

	var user User
	ctx := currentRequest.Request.Context()

	// fine user that email matches
	// findOne return the first match and it return restult Object
	// decode it to turn raw data to user struct
	err := DB.Collection("users").
		FindOne(ctx, bson.M{"email": strings.ToLower(strings.TrimSpace(input.Email))}).
		Decode(&user)

	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)) != nil {
		currentRequest.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email or password"})
		return
	}

	// login token, claims are the data stored inside it 
	// sub is subject: user id as text and the Hex turn the objectID into 24 chars
	// role read by the middlware to allow or refuse each endpoint
	// exp is expiry time 24 from now as a unix timestamp
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  user.ID.Hex(),
		"role": user.Role,
		"exp":  time.Now().Add(24 * time.Hour).Unix(),
	})

	// sign in with jwt_secret from .env, result long strong: header.payload.signature
	// if payload is edited, signature no longer matches and the middlware rejects it 
	signed, err := token.SignedString(jwtSecret)
	if err != nil {
		currentRequest.JSON(http.StatusInternalServerError, gin.H{"error": "could not create token"})
		return
	}

	currentRequest.JSON(http.StatusOK, gin.H{"token": signed, "user": user})
}