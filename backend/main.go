package main

import (
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	loadJWTSecret()
	connectDB()

	// Allowed browser origin. Defaults to the Vite dev server for local development.
	allowedOrigin := os.Getenv("CORS_ORIGIN")
	if allowedOrigin == "" {
		allowedOrigin = "http://localhost:5173"
	}

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{allowedOrigin},
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowHeaders: []string{"Content-Type", "Authorization"},
	}))

	api := r.Group("/api")
	api.POST("/register", register)
	api.POST("/login", login)

	// Everything below needs a valid token
	authed := api.Group("", authRequired)
	authed.GET("/orders/:id", getOrder)

	// Only the "user" role
	userOnly := authed.Group("", requireRole("user"))
	userOnly.POST("/orders", createOrder)
	userOnly.GET("/my-orders", myOrders)
	userOnly.PATCH("/orders/:id/cancel", cancelOrder)

	// courier role
	courierOnly := authed.Group("", requireRole("courier"))
	courierOnly.GET("/courier/orders", courierOrders)
	courierOnly.PATCH("/orders/:id/status", courierUpdateStatus)

	// admin role
	adminOnly := authed.Group("/admin", requireRole("admin"))
	adminOnly.GET("/orders", adminOrders)
	adminOnly.PATCH("/orders/:id", adminUpdateStatus)
	adminOnly.DELETE("/orders/:id", adminDeleteOrder)
	adminOnly.PATCH("/orders/:id/courier", assignCourier)
	adminOnly.GET("/couriers", listCouriers)

	log.Fatal(r.Run(":8080"))
}