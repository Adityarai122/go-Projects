package configdb

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Global variable for DB
var DB *mongo.Database

func ConnectMongo() bool {
	mongoURI := os.Getenv("MONGO_URI")
	dbName := os.Getenv("DB_NAME")
	cxt, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(cxt, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatal("Mongo Connect Error:", err)
		return false
	}

	err = client.Ping(cxt, nil)
	if err != nil {
		log.Fatal("Mongo Ping Error:", err)
		return false
	}

	// Assign the database to global DB variable
	DB = client.Database(dbName)
	fmt.Println("MongoDB connected:", dbName)
	return true
}
