// main.go
package main

import (
	"fmt"
	"log"
	"os"
	"task_manager/data"
	"task_manager/router"

	"github.com/joho/godotenv"
)

func main() {
		if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}
	
	mongoURI := os.Getenv("MONGODB_URI")
	fmt.Println("MongoDB URI:", mongoURI)

	if err := data.ConnectDB(mongoURI); err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer data.DisconnectDB()

	log.Println("Connected to MongoDB successfully!")

	r := router.SetupRouter()
	r.Run(":" + os.Getenv("PORT"))
}