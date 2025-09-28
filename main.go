package main

import (
	"creationapi/router"
	"log"
	"os"
)


func main() {
	r:=router.SetupRouter()


	port :=os.Getenv("PORT")

	if port ==""{
		port="8080"
	}

	log.Printf("Server running on :%s",port)

    log.Printf("Server running on :%s (JWT cookie secure=%v)", port, os.Getenv("COOKIE_SECURE") == "true")
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}

	
}

