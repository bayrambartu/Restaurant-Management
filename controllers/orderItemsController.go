package controllers

import (
	"context"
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
	Order_id    *string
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
		// c.JSON(http.StatusOK, gin.H{
		// 	"order_items": allOrderItems,
		// 	"table_id":    Table_id,
		// })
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
		{Key: "$match", Value: bson.D{
			{Key: "order_id", Value: id},
		}},
	}

	lookupMenuStage := bson.D{
		{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: "food"},
			{Key: "localField", Value: "food_id"},
			{Key: "foreignField", Value: "food_id"},
			{Key: "as", Value: "food"},
		}},
	}

	unwindMenuStage := bson.D{
		{Key: "$unwind", Value: bson.D{
			{Key: "path", Value: "$food"},
			{Key: "preserveNullAndEmptyArrays", Value: true},
		}},
	}

	lookupOrderStage := bson.D{
		{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: "order"},
			{Key: "localField", Value: "order_id"},
			{Key: "foreignField", Value: "order_id"},
			{Key: "as", Value: "order"},
		}},
	}

	unwindOrderStage := bson.D{
		{Key: "$unwind", Value: bson.D{
			{Key: "path", Value: "$order"},
			{Key: "preserveNullAndEmptyArrays", Value: true},
		}},
	}

	lookupTableStage := bson.D{
		{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: "table"},
			{Key: "localField", Value: "order.table_id"},
			{Key: "foreignField", Value: "table_id"},
			{Key: "as", Value: "table"},
		}},
	}

	unwindTableStage := bson.D{
		{Key: "$unwind", Value: bson.D{
			{Key: "path", Value: "$table"},
			{Key: "preserveNullAndEmptyArrays", Value: true},
		}},
	}

	projectStage := bson.D{
		{Key: "$project", Value: bson.D{

			{Key: "_id", Value: 0},

			{Key: "order_id", Value: "$order.order_id"},
			{Key: "table_id", Value: "$table.table_id"},
			{Key: "table_number", Value: "$table.table_number"},

			{Key: "food_name", Value: "$food.name"},
			{Key: "food_image", Value: "$food.food_image"},
			{Key: "price", Value: "$food.price"},

			{Key: "quantity", Value: 1},

			// price * quantity
			{Key: "amount", Value: bson.D{
				{Key: "$multiply", Value: bson.A{"$food.price", "$quantity"}},
			}},
		}},
	}

	groupStage := bson.D{
		{Key: "$group", Value: bson.D{

			{Key: "_id", Value: bson.D{
				{Key: "order_id", Value: "$order_id"},
				{Key: "table_id", Value: "$table_id"},
				{Key: "table_number", Value: "$table_number"},
			}},

			{Key: "payment_due", Value: bson.D{
				{Key: "$sum", Value: "$amount"},
			}},

			{Key: "total_count", Value: bson.D{
				{Key: "$sum", Value: 1},
			}},

			{Key: "order_items", Value: bson.D{
				{Key: "$push", Value: "$$ROOT"},
			}},
		}},
	}

	projectStage2 := bson.D{
		{Key: "$project", Value: bson.D{

			{Key: "_id", Value: 0},

			{Key: "order_id", Value: "$_id.order_id"},
			{Key: "table_id", Value: "$_id.table_id"},
			{Key: "table_number", Value: "$_id.table_number"},

			{Key: "payment_due", Value: 1},
			{Key: "total_count", Value: 1},
			{Key: "order_items", Value: 1},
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

		orderItemID := c.Param("order_item_id")

		var orderItem models.OrderItem

		err := orderItemCollection.FindOne(
			ctx,
			bson.M{"orderitem_id": orderItemID},
		).Decode(&orderItem)

		if err == mongo.ErrNoDocuments {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "order item not found",
			})
			return
		}

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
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
		filter := bson.M{"orderitem_id": orderItemId}
		var updateObj primitive.D

		if err := c.BindJSON(&orderItem); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if orderItem.UnitPrice != nil {
			updateObj = append(updateObj, bson.E{Key: "unit_price", Value: *orderItem.UnitPrice})
		}

		if orderItem.Quantity != nil {
			updateObj = append(updateObj, bson.E{Key: "quantity", Value: *orderItem.Quantity})
		}

		if orderItem.Food_id != nil {
			updateObj = append(updateObj, bson.E{Key: "food_id", Value: *orderItem.Food_id})
		}

		orderItem.UpdatedAt = time.Now()
		updateObj = append(updateObj, bson.E{Key: "updated_at", Value: orderItem.UpdatedAt})

		upsert := true
		opt := options.UpdateOptions{
			Upsert: &upsert,
		}

		result, err := orderItemCollection.UpdateOne(
			ctx,
			filter,
			bson.D{
				{Key: "$set", Value: updateObj},
			},
			&opt,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "order item update failed"})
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

		order_id := ""
		if orderItemPack.Order_id != nil && *orderItemPack.Order_id != "" {
			err := orderCollection.FindOne(ctx, bson.M{"order_id": *orderItemPack.Order_id}).Decode(&order)
			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
				return
			}
			order_id = *orderItemPack.Order_id
		} else {
			order_id = OrderItemOrderCreator(order)
		}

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
