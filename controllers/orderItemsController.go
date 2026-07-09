package controllers

import (
	"context"
	"fmt"
	"golang-restaurant-management/database"
	"golang-restaurant-management/models"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type OrderItemPack struct {
	Table_id    *string
	Order_items []models.OrderItem
}

var orderItemCollection *mongo.Collection = database.OpenCollection(database.Client, "order_item")

func GetOrderItems() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		result, err := orderItemCollection.Find(context.TODO(), bson.M{})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		var allOrderItems []bson.M
		if err = result.All(ctx, &allOrderItems); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, allOrderItems)

	}

}
func GetOrderItemsByOrder() gin.HandlerFunc {
	return func(c *gin.Context) {

		order_id := c.Param("order_id")
		allOrderItems, err := ItemsByOrder(order_id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "error occured while listing order items by order ID"})
			return
		}

		c.JSON(http.StatusOK, allOrderItems)

	}

}

func ItemsByOrder(id string) ([]primitive.M, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()

	matchStage := bson.D{
		{"$match", bson.D{
			{"order_id", id},
		}},
	}

	lookupMenuStage := bson.D{
		{"$lookup", bson.D{
			{"from", "menu"},
			{"localField", "food_id"},
			{"foreignField", "food_id"},
			{"as", "food"},
		}},
	}

	unwindMenuStage := bson.D{
		{"$unwind", bson.D{
			{"path", "$food"},
			{"preserveNullAndEmptyArrays", true},
		}},
	}

	lookupOrderStage := bson.D{
		{"$lookup", bson.D{
			{"from", "order"},
			{"localField", "order_id"},
			{"foreignField", "order_id"},
			{"as", "order"},
		}},
	}

	unwindOrderStage := bson.D{
		{"$unwind", bson.D{
			{"path", "$order"},
			{"preserveNullAndEmptyArrays", true},
		}},
	}

	lookupTableStage := bson.D{
		{"$lookup", bson.D{
			{"from", "table"},
			{"localField", "order.table_id"},
			{"foreignField", "table_id"},
			{"as", "table"},
		}},
	}

	unwindTableStage := bson.D{
		{"$unwind", bson.D{
			{"path", "$table"},
			{"preserveNullAndEmptyArrays", true},
		}},
	}

	projectStage := bson.D{
		{"$project", bson.D{

			{"_id", 0},

			{"order_id", "$order.order_id"},
			{"table_id", "$table.table_id"},
			{"table_number", "$table.table_number"},

			{"food_name", "$food.name"},
			{"food_image", "$food.food_image"},
			{"price", "$food.price"},

			{"quantity", 1},

			// price * quantity
			{"amount", bson.D{
				{"$multiply", bson.A{"$food.price", "$quantity"}},
			}},
		}},
	}

	groupStage := bson.D{
		{"$group", bson.D{

			{"_id", bson.D{
				{"order_id", "$order_id"},
				{"table_id", "$table_id"},
				{"table_number", "$table_number"},
			}},

			{"payment_due", bson.D{
				{"$sum", "$amount"},
			}},

			{"total_count", bson.D{
				{"$sum", 1},
			}},

			{"order_items", bson.D{
				{"$push", "$$ROOT"},
			}},
		}},
	}

	projectStage2 := bson.D{
		{"$project", bson.D{

			{"_id", 0},

			{"order_id", "$_id.order_id"},
			{"table_id", "$_id.table_id"},
			{"table_number", "$_id.table_number"},

			{"payment_due", 1},
			{"total_count", 1},
			{"order_items", 1},
		}},
	}

	pipeline := mongo.Pipeline{
		matchStage,
		lookupMenuStage,
		unwindMenuStage,
		lookupOrderStage,
		unwindOrderStage,
		lookupTableStage,
		unwindTableStage,
		projectStage,
		groupStage,
		projectStage2,
	}

	cursor, err := orderItemCollection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var orderItems []primitive.M

	if err := cursor.All(ctx, &orderItems); err != nil {
		return nil, err
	}

	return orderItems, nil
}
func GetOrderItem() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		orderItemId := c.Param("order_item_id")
		var orderItem models.OrderItem
		err := orderItemCollection.FindOne(ctx, bson.M{"order_item_id": orderItemId}).Decode(&orderItem)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "error occured while fetching order item"})
			return
		}
		c.JSON(http.StatusOK, orderItem)

	}

}

func UpdateOrderItem() gin.HandlerFunc {
	return func(c *gin.Context) {
		var ctx, cancel = context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		var orderItem models.OrderItem
		orderItemId := c.Param("order_item_id")
		filter := bson.M{"order_item_id": orderItemId}
		var updateObj primitive.D

		if err := c.BindJSON(&orderItem); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if orderItem.UnitPrice != nil {
			updateObj = append(updateObj, bson.E{"unit_price", *orderItem.UnitPrice})
		}

		if orderItem.Quantity != nil {
			updateObj = append(updateObj, bson.E{"quantity", *orderItem.Quantity})
		}

		if orderItem.Food_id != nil {
			updateObj = append(updateObj, bson.E{"food_id", *orderItem.Food_id})
		}

		orderItem.UpdatedAt = time.Now()
		updateObj = append(updateObj, bson.E{"updated_at", orderItem.UpdatedAt})

		upsert := true
		opt := options.UpdateOptions{
			Upsert: &upsert,
		}

		result, err := orderItemCollection.UpdateOne(
			ctx,
			filter,
			bson.D{
				{"$set", updateObj},
			},
			&opt,
		)
		if err != nil {
			msg := fmt.Sprintf("order item update failed")
			c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
			return
		}
		c.JSON(http.StatusOK, result)
	}

}

func CreateOrderItem() gin.HandlerFunc {
	return func(c *gin.Context) {

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		var orderItemPack OrderItemPack
		var order models.Order

		if err := c.BindJSON(&orderItemPack); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		// order.OrderDate  := time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))
		order.OrderDate = time.Now()
		orderItemsToBeInserted := []interface{}{}
		order.Table_id = orderItemPack.Table_id
		order_id := OrderItemOrderCreator(order)

		for _, orderItem := range orderItemPack.Order_items {
			orderItem.Order_id = order_id

			validatorErr := validate.Struct(orderItem)
			if validatorErr != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": validatorErr.Error()})
				return
			}
			orderItem.ID = primitive.NewObjectID()
			orderItem.OrderItem_id = orderItem.ID.Hex()
			orderItem.CreatedAt, _ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))
			orderItem.UpdatedAt, _ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))

			var num = toFixed(*orderItem.UnitPrice, 2)
			orderItem.UnitPrice = &num
			orderItemsToBeInserted = append(orderItemsToBeInserted, orderItem)
		}

		insertOrderItems, err := orderItemCollection.InsertMany(ctx, orderItemsToBeInserted)
		if err != nil {
			log.Fatal(err)
			return
		}
		c.JSON(http.StatusCreated, insertOrderItems)

	}

}
