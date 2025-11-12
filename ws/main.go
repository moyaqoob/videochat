package main

//creating the web server that talks

import (
	"fmt"
	"log"
	"video-chat/database"

)


func main() {
	db, err := database.ConnectDB()
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	// Use `db` as needed. For now just print confirmation.
	fmt.Println("web server")
	_ = db
}