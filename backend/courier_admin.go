package main

import (
	"net/http"
	"slices"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var allStatuses = []string{"Pending", "Accepted", "Declined", "Picked Up", "In Transit", "Delivered", "Cancelled"}

// What a courier may change a status to, from each current status
// key [string] value []string slice
var courierNext = map[string][]string{
	"Pending":    {"Accepted", "Declined"},
	"Accepted":   {"Picked Up"},
	"Picked Up":  {"In Transit"},
	"In Transit": {"Delivered"},
}

// One entry of the status log stored inside each order (feature #8)
type StatusChange struct {
	Status string        `bson:"status" json:"status"`
	At     time.Time     `bson:"at" json:"at"`
	By     bson.ObjectID `bson:"by" json:"by"`
}

// Updates the order status (and any extra fields like courier ID).
// Appends a new entry to the order's history tracking who changed it and when.
// Checks MatchedCount to prevent race conditions (returns 409 if modified concurrently).
// Re-reads the updated order from the database and returns it as a JSON response.
func applyStatus(currentRequest *gin.Context, filter bson.M, order Order, newStatus string, extraFields bson.M) {
	ctx := currentRequest.Request.Context()

	set := bson.M{"status": newStatus}
	for key, val := range extraFields {
		set[key] = val
	}
	
	//UpdateOne change the firest document that matches the filter
	//$set changes only the listed fields and leave the rest alone
	//$push appends to history array and creates it if order has none yet
	updateResult, err := DB.Collection("orders").UpdateOne(ctx, filter, bson.M{
		"$set":  set,
		"$push": bson.M{"history": StatusChange{Status: newStatus, At: time.Now(), By: currentUserID(currentRequest)}},
	})

	if err != nil {
		currentRequest.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	// if no document match the filter
	if updateResult.MatchedCount == 0 {
		currentRequest.JSON(http.StatusConflict, gin.H{"error": "the order was changed, please reload"})
		return
	}

	var updated Order
	if err := DB.Collection("orders").FindOne(ctx, bson.M{"_id": order.ID}).Decode(&updated); err != nil {
		currentRequest.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	currentRequest.JSON(http.StatusOK, toView(ctx, updated))
}

func listOrders(currentRequest *gin.Context, filter bson.M) {
	ctx := currentRequest.Request.Context()

	// get all orders from new to old
	cursor, err := DB.Collection("orders").Find(ctx, filter,
		options.Find().SetSort(bson.M{"createdAt": -1}))

	if err != nil {
		currentRequest.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	var orders []Order

	if err := cursor.All(ctx, &orders); err != nil {
		currentRequest.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	views := make([]OrderView, 0, len(orders))

	for _, order := range orders {
		views = append(views, toView(ctx, order))
	}

	currentRequest.JSON(http.StatusOK, views)
}

// ---------- Courier ----------

// Feature #7: orders assigned to the logged-in courier
func courierOrders(currentRequest *gin.Context) {
	listOrders(currentRequest, bson.M{"courierId": currentUserID(currentRequest)})
}

// Features #7 + #8: accept/decline, then Picked Up -> In Transit -> Delivered
func courierUpdateStatus(currentRequest *gin.Context) {
	var input struct {
		Status string `json:"status" binding:"required"`
	}

	if err := currentRequest.ShouldBindJSON(&input); err != nil {
		currentRequest.JSON(http.StatusBadRequest, gin.H{"error": "status is required"})
		return
	}

	order, found := loadOrder(currentRequest) // for a courier this only finds orders assigned to them

	if !found {
		return
	}

	if !slices.Contains(courierNext[order.Status], input.Status) {
		currentRequest.JSON(http.StatusBadRequest, gin.H{"error": "cannot change status from " + order.Status + " to " + input.Status})
		return
	}

	applyStatus(currentRequest, bson.M{"_id": order.ID, "courierId": currentUserID(currentRequest), "status": order.Status}, order, input.Status, nil)
}

// ---------- Admin ----------

// Feature #9: all orders
func adminOrders(currentRequest *gin.Context) {
	listOrders(currentRequest, bson.M{})
}

// Feature #9: admin sets any status
func adminUpdateStatus(currentRequest *gin.Context) {
	var input struct {
		Status string `json:"status" binding:"required"`
	}

	if err := currentRequest.ShouldBindJSON(&input); err != nil || !slices.Contains(allStatuses, input.Status) {
		currentRequest.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}
	
	order, ok := loadOrder(currentRequest)
	if !ok {
		return
	}
	applyStatus(currentRequest, bson.M{"_id": order.ID}, order, input.Status, nil)
}

// Feature #9: delete an order
func adminDeleteOrder(currentRequest *gin.Context) {
	id, err := bson.ObjectIDFromHex(currentRequest.Param("id"))
	if err != nil {
		currentRequest.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	deleteResult, err := DB.Collection("orders").DeleteOne(currentRequest.Request.Context(), bson.M{"_id": id})
	if err != nil {
		currentRequest.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	if deleteResult.DeletedCount == 0 {
		currentRequest.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}
	currentRequest.JSON(http.StatusOK, gin.H{"deleted": true})
}

// Feature #10: list couriers (for the assignment dropdown)
func listCouriers(currentRequest *gin.Context) {
	ctx := currentRequest.Request.Context()
	cursor, err := DB.Collection("users").Find(ctx, bson.M{"role": "courier"})
	if err != nil {
		currentRequest.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	var couriers []User
	if err := cursor.All(ctx, &couriers); err != nil {
		currentRequest.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	if couriers == nil {
		couriers = []User{}
	}
	currentRequest.JSON(http.StatusOK, couriers)
}

// Feature #10: assign or reassign an order to a courier (resets it to Pending)
func assignCourier(currentRequest *gin.Context) {
	var input struct {
		CourierID string `json:"courierId" binding:"required"`
	}

	if err := currentRequest.ShouldBindJSON(&input); err != nil {
		currentRequest.JSON(http.StatusBadRequest, gin.H{"error": "courierId is required"})
		return
	}

	courierID, err := bson.ObjectIDFromHex(input.CourierID)

	if err != nil {
		currentRequest.JSON(http.StatusBadRequest, gin.H{"error": "invalid courier id"})
		return
	}

	courierExists, err := DB.Collection("users").CountDocuments(currentRequest.Request.Context(), bson.M{"_id": courierID, "role": "courier"})
	if err != nil {
		currentRequest.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	if courierExists == 0 {
		currentRequest.JSON(http.StatusBadRequest, gin.H{"error": "that user is not a courier"})
		return
	}

	order, ok := loadOrder(currentRequest)

	if !ok {
		return
	}

	if order.Status == "Delivered" || order.Status == "Cancelled" {
		currentRequest.JSON(http.StatusBadRequest, gin.H{"error": "a finished order cannot be reassigned"})
		return
	}
	applyStatus(currentRequest, bson.M{"_id": order.ID}, order, "Pending", bson.M{"courierId": courierID})
}