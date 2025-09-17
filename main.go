package main

import (
	r "training/routes"

	"github.com/gofiber/fiber/v2"
)

// i am number one!

func main() {
	app := fiber.New()

	r.IndexRoute(app)

	app.Listen("127.0.0.1:3000")
}
