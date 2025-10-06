package main

import (
	"context"
	"log"
	"time"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"net/http"
)


// Struktur GeoJSON sederhana
type GeoJSON struct {
	ID          primitive.ObjectID     `json:"_id,omitempty" bson:"_id,omitempty"`
	Type        string                 `json:"type" bson:"type"`
	Coordinates interface{}            `json:"coordinates" bson:"coordinates"`
	Properties  map[string]interface{} `json:"properties" bson:"properties"`
}

func main() {
	// Koneksi MongoDB Atlas
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb+srv://hadimysuff:NVu4aWLTy4tC2BFx@myproject.bbdub4s.mongodb.net/gisdata?retryWrites=true&w=majority"))
	if err != nil {
		log.Fatal("MongoDB connection error:", err)
	}
	db := client.Database("gisdata")
	geoCol := db.Collection("geo_data")

	r := gin.Default()

	// Middleware CORS agar frontend bisa akses backend
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Endpoint GET semua data GeoJSON
	r.GET("/geojson", func(c *gin.Context) {
		var results []GeoJSON
		cur, err := geoCol.Find(context.Background(), bson.D{})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer cur.Close(context.Background())
		for cur.Next(context.Background()) {
			var geo GeoJSON
			if err := cur.Decode(&geo); err == nil {
				results = append(results, geo)
			}
		}
		c.JSON(http.StatusOK, results)
	})

	// Endpoint POST (insert data GeoJSON)
	r.POST("/geojson", func(c *gin.Context) {
		var geo GeoJSON
		if err := c.ShouldBindJSON(&geo); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		_, err := geoCol.InsertOne(context.Background(), geo)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"message": "Data inserted"})
	})

	// Endpoint PUT (update data GeoJSON berdasarkan _id)
	r.PUT("/geojson/:id", func(c *gin.Context) {
		id := c.Param("id")
		objID, err := primitive.ObjectIDFromHex(id)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
			return
		}
		var geo GeoJSON
		if err := c.ShouldBindJSON(&geo); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		filter := bson.D{{"_id", objID}}
		update := bson.D{{"$set", geo}}
		res, err := geoCol.UpdateOne(context.Background(), filter, update)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if res.MatchedCount == 0 {
			c.JSON(http.StatusNotFound, gin.H{"message": "Data not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Data updated"})
	})

	// Endpoint DELETE (hapus data GeoJSON berdasarkan _id)
	r.DELETE("/geojson/:id", func(c *gin.Context) {
		id := c.Param("id")
		objID, err := primitive.ObjectIDFromHex(id)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
			return
		}
		filter := bson.D{{"_id", objID}}
		res, err := geoCol.DeleteOne(context.Background(), filter)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if res.DeletedCount == 0 {
			c.JSON(http.StatusNotFound, gin.H{"message": "Data not found"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Data deleted"})
	})

	r.Run(":8080") // Jalankan server di localhost:8080
}
