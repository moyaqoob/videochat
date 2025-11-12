package database

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Room struct {
	gorm.Model
	Code string `json:"code"`
	Name string `json:"name"`
}

type Message struct {
	ID        int       `bson:"_id,omitempty"`
	ChatID    string    `bson:"chatId"`
	SenderID  string    `bson:"senderId"`
	Text      string    `bson:"text"`
	CreatedAt time.Time `bson:"createdAt"`
	Read      bool      `bson:"read"`
}

// ConnectDB opens a connection to the database and returns the gorm DB handle.
// It returns (*gorm.DB, error).
func ConnectDB() (*gorm.DB, error) {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}
	dbUrl := os.Getenv("DATABASE_URL")
	db, err := gorm.Open(postgres.Open(dbUrl), &gorm.Config{})

	fmt.Println(dbUrl,"database")
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&Room{}, &Message{}); err != nil {
		return nil, err
	}

	log.Println("Database connected successfully")
	return db, nil
}
