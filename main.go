package main

import (
	"fmt"
	"log"
	"os"

	r "training/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {
	app := fiber.New()

	if err := godotenv.Load(); err != nil {
		fmt.Println("Error loading .env file", err)
		return
	}

	fmt.Println(os.Getenv("PORT"))

	r.IndexRoute(app)

	log.Fatal(app.Listen("0.0.0.0:3001"))
}
