package controllers

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"time"

	"golang-restaurant-management/database"
	"golang-restaurant-management/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var foodCollection *mongo.Collection = database.OpenCollection(database.Client, "food")

/*func GetFoods() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		recordPerPage, err := strconv.Atoi(c.Query("recordPerPage"))
		if err != nil || recordPerPage < 1 {
			recordPerPage = 10

		}
		page, err := strconv.Atoi(c.Query("page"))
		if err != nil || page < 1 {
			page = 1
		}

		startIndex := (page - 1) * recordPerPage
		startIndex, err = strconv.Atoi(c.Query("startIndex"))

		matchStage := bson.D{{"$match", bson.D{{}}}}
		groupStage := bson.D{{"$group", bson.D{{"_id", bson.D{{"_id", "null"}}}, {"total_count", bson.D{{"$sum", 1}}}, {"data", bson.D{{"$push", "$$ROOT"}}}}}}
		projectStage := bson.D{
			{
				"$project", bson.D{
					{"_id",0},
					{"total_count",1},
					{"food_items",bson.D{{"$slice", []interface{}{"$data", startIndex, recordPerPage}}}},
				},

			},
		}
		result ,err := foodCollection.Aggregate(ctx, mongo.Pipeline{
			matchStage, groupStage, projectStage
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error occurred while fetching food items"})
			return
		}

		// result, err := foodCollection.Find(ctx, bson.M{})
		// if err != nil {
		// 	c.JSON(http.StatusInternalServerError, gin.H{"error": "Error occurred while fetching food items"})
		// 	return
		// }
		var allFoods []bson.M
		if err = result.All(ctx, &allFoods); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error occurred while fetching food items"})
			return
		}

		c.JSON(http.StatusOK, allFoods[0])

	}

} */

func GetFoods() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		recordPerPage, err := strconv.Atoi(c.Query("recordPerPage"))
		if err != nil || recordPerPage < 1 {
			recordPerPage = 10
		}

		page, err := strconv.Atoi(c.Query("page"))
		if err != nil || page < 1 {
			page = 1
		}

		startIndex := (page - 1) * recordPerPage

		// Eğer startIndex query'den gönderildiyse onu kullan
		if value := c.Query("startIndex"); value != "" {
			if s, err := strconv.Atoi(value); err == nil {
				startIndex = s
			}
		}

		matchStage := bson.D{
			{"$match", bson.D{}},
		}

		groupStage := bson.D{
			{"$group", bson.D{
				{"_id", nil},
				{"total_count", bson.D{{"$sum", 1}}},
				{"data", bson.D{{"$push", "$$ROOT"}}},
			}},
		}

		projectStage := bson.D{
			{"$project", bson.D{
				{"_id", 0},
				{"total_count", 1},
				{"food_items", bson.D{
					{"$slice", []interface{}{"$data", startIndex, recordPerPage}},
				}},
			}},
		}

		result, err := foodCollection.Aggregate(ctx, mongo.Pipeline{
			matchStage,
			groupStage,
			projectStage,
		})

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Error occurred while fetching food items",
			})
			return
		}

		var allFoods []bson.M
		if err = result.All(ctx, &allFoods); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Error occurred while decoding food items",
			})
			return
		}

		if len(allFoods) == 0 {
			c.JSON(http.StatusOK, gin.H{
				"total_count": 0,
				"food_items":  []interface{}{},
			})
			return
		}

		c.JSON(http.StatusOK, allFoods[0])
	}
}
func GetFood() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()
		foodId := c.Param("food_id")
		var food models.Food

		err := foodCollection.FindOne(ctx, bson.M{"food_id": foodId}).Decode(&food)
		if err != nil {
			c.JSON(404, gin.H{"error": "Food not found"})
			return
		}
		c.JSON(http.StatusOK, food)
	}

}
func CreateFood() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		var menu models.Menu
		var food models.Food

		if err := c.BindJSON(&food); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := validate.Struct(food); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		err := menuCollection.FindOne(ctx, bson.M{"menu_id": food.Menu_id}).Decode(&menu)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Menu not found"})
			return
		}
		food.CreatedAt, _ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))
		food.UpdatedAt, _ = time.Parse(time.RFC3339, time.Now().Format(time.RFC3339))
		food.ID = primitive.NewObjectID()
		food.Food_id = food.ID.Hex()
		var num = toFixed(*food.Price, 2)
		food.Price = &num

		result, inserterr := foodCollection.InsertOne(ctx, food)
		if inserterr != nil {
			msg := fmt.Sprintf("Food item was not created")
			c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
			return
		}

		c.JSON(http.StatusCreated, result)

	}

}

func DeleteFood() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		foodID := c.Param("food_id")

		result, err := foodCollection.DeleteOne(ctx, bson.M{"food_id": foodID})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error occurred while deleting food item"})
			return
		}

		if result.DeletedCount == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "Food item not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Food item deleted successfully"})
	}

}

func round(num float64) int {
	return int(num + math.Copysign(0.5, num))

}

func toFixed(num float64, precision int) float64 {
	output := math.Pow(10, float64(precision))
	return math.Round(num*output) / output
}

func UpdateFood() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
		defer cancel()

		var food models.Food
		var menu models.Menu

		foodID := c.Param("food_id")

		if err := c.BindJSON(&food); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		updateFields := bson.M{}

		if food.Name != nil {
			updateFields["name"] = *food.Name
		}

		if food.Price != nil {
			updateFields["price"] = *food.Price
		}

		if food.FoodImage != nil {
			updateFields["food_image"] = *food.FoodImage
		}

		if food.Menu_id != nil {
			err := menuCollection.FindOne(
				ctx,
				bson.M{"menu_id": *food.Menu_id},
			).Decode(&menu)

			if err != nil {
				c.JSON(http.StatusNotFound, gin.H{
					"error": "Menu not found",
				})
				return
			}
			updateFields["menu_id"] = *food.Menu_id

		}

		updateFields["updated_at"] = time.Now()

		if len(updateFields) == 1 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "no fields provided for update",
			})
			return
		}

		filter := bson.M{
			"food_id": foodID,
		}

		update := bson.M{
			"$set": updateFields,
		}

		result, err := foodCollection.UpdateOne(
			ctx,
			filter,
			update,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": err.Error(),
			})
			return
		}

		if result.MatchedCount == 0 {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "food not found",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "food updated successfully",
		})
	}
}
