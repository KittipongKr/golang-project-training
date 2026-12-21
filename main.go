package main

import (
	"log"
	"os"

	"training/configs/environments"
	ttime "training/configs/time"
	r "training/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func init() {
	// NOTE: Read TTime config
	ttime.TimeStart()

	// NOTE: Load environment variables
	if err := environments.LoadEnv(); err != nil {
		log.Fatal("Error loading .env file", err)
	}
}

func main() {
	app := fiber.New()
	app.Use(logger.New())
	r.IndexRoute(app)

	host := os.Getenv("HOST")
	port := os.Getenv("PORT")
	log.Fatal(app.Listen(host + ":" + port))
}
