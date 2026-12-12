package main

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Order struct {
	ID             bson.ObjectID  `bson:"_id,omitempty" json:"id"`
	UserID         bson.ObjectID  `bson:"userId" json:"userId"`
	CourierID      *bson.ObjectID `bson:"courierId" json:"courierId"` 
	Pickup         string         `bson:"pickup" json:"pickup"`
	Dropoff        string         `bson:"dropoff" json:"dropoff"`
	PackageDetails string         `bson:"packageDetails" json:"packageDetails"`
	DeliveryTime   string         `bson:"deliveryTime" json:"deliveryTime"`
	CustomerName   string         `bson:"customerName" json:"customerName"`
	CustomerPhone  string         `bson:"customerPhone" json:"customerPhone"`
	DeliveryFee    float64        `bson:"deliveryFee" json:"deliveryFee"`
	Status         string         `bson:"status" json:"status"`
	CreatedAt      time.Time      `bson:"createdAt" json:"createdAt"`
	History        []StatusChange `bson:"history,omitempty" json:"history"`
}

type PersonInfo struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
}

// What we send to the frontend: the order plus the seller's and courier's name/phone.
type OrderView struct {
	Order
	Seller  *PersonInfo `json:"seller"`
	Courier *PersonInfo `json:"courier"`
}

func lookupPerson(ctx context.Context, id bson.ObjectID) *PersonInfo {
	var u User
	if err := DB.Collection("users").FindOne(ctx, bson.M{"_id": id}).Decode(&u); err != nil {
		return nil
	}
	return &PersonInfo{Name: u.Name, Phone: u.Phone}
}

func toView(ctx context.Context, o Order) OrderView {
	v := OrderView{Order: o, Seller: lookupPerson(ctx, o.UserID)}
	if o.CourierID != nil {
		v.Courier = lookupPerson(ctx, *o.CourierID)
	}
	return v
}

// Can the logged-in person see this order?
func canView(c *gin.Context, o Order) bool {
	uid := currentUserID(c)
	switch c.GetString("role") {
	case "admin":
		return true
	case "courier":
		return o.CourierID != nil && *o.CourierID == uid
	default:
		return o.UserID == uid
	}
}

type orderInput struct {
	Pickup         string  `json:"pickup" binding:"required"`
	Dropoff        string  `json:"dropoff" binding:"required"`
	PackageDetails string  `json:"packageDetails" binding:"required"`
	DeliveryTime   string  `json:"deliveryTime" binding:"required,oneof='Same day' 'Next day' 'Within 3 days'"`
	CustomerName   string  `json:"customerName" binding:"required"`
	CustomerPhone  string  `json:"customerPhone" binding:"required"`
	DeliveryFee    float64 `json:"deliveryFee" binding:"gte=0"`
}

// Feature #4: create an order
func createOrder(c *gin.Context) {
	var in orderInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order data: " + err.Error()})
		return
	}

	order := Order{
		UserID:         currentUserID(c),
		CourierID:      nil,
		Pickup:         in.Pickup,
		Dropoff:        in.Dropoff,
		PackageDetails: in.PackageDetails,
		DeliveryTime:   in.DeliveryTime,
		CustomerName:   in.CustomerName,
		CustomerPhone:  in.CustomerPhone,
		DeliveryFee:    in.DeliveryFee,
		Status:         "Pending", // the server decides this, never the client
		CreatedAt:      time.Now(),
		History:        []StatusChange{{Status: "Pending", At: time.Now(), By: currentUserID(c)}},
	}

	res, err := DB.Collection("orders").InsertOne(c.Request.Context(), order)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save order"})
		return
	}

	order.ID = res.InsertedID.(bson.ObjectID)
	c.JSON(http.StatusCreated, toView(c.Request.Context(), order))
}

// Feature #5: the logged-in user's orders
func myOrders(c *gin.Context) {
	ctx := c.Request.Context()
	cursor, err := DB.Collection("orders").Find(ctx,
		bson.M{"userId": currentUserID(c)},
		options.Find().SetSort(bson.M{"createdAt": -1}))

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	var orders []Order
	if err := cursor.All(ctx, &orders); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	
	views := make([]OrderView, 0, len(orders))
	for _, o := range orders {
		views = append(views, toView(ctx, o))
	}
	c.JSON(http.StatusOK, views)
}

// Loads the order from the :id in the URL. Returns false (and replies) on failure.
func loadOrder(c *gin.Context) (Order, bool) {
	var o Order
	id, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return o, false
	}
	err = DB.Collection("orders").FindOne(c.Request.Context(), bson.M{"_id": id}).Decode(&o)
	// Same reply for "doesn't exist" and "not yours", so ids can't be probed
	if err != nil || !canView(c, o) {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return o, false
	}
	return o, true
}

// Feature #6: one order's details
func getOrder(c *gin.Context) {
	o, ok := loadOrder(c)
	if !ok {
		return
	}
	c.JSON(http.StatusOK, toView(c.Request.Context(), o))
}

// Feature #6: cancel a pending order
func cancelOrder(c *gin.Context) {
	o, ok := loadOrder(c)
	if !ok {
		return
	}
	if o.UserID != currentUserID(c) || o.Status != "Pending" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "only pending orders can be cancelled"})
		return
	}
	applyStatus(c, bson.M{"_id": o.ID, "userId": currentUserID(c), "status": "Pending"}, o, "Cancelled", nil)
}