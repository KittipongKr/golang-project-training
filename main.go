package main

import (
	"log"
	r "training/routes"

	"github.com/gofiber/fiber/v2"
)

func main() {

	app := fiber.New()

	r.IndexRoute(app)

	log.Fatal(app.Listen("0.0.0.0:3001"))
}
