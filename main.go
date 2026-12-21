package main

import (
	"fmt"
	"log"
	"os"
	"training/configs/environment"
	r "training/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	app := fiber.New()
	app.Use(logger.New())

	if err := environment.LoadEnv(); err != nil {
		fmt.Println(err)
		return
	}

	r.IndexRoute(app)

	appListen := fmt.Sprintf("%s:%s", os.Getenv("HOST"), os.Getenv("PORT"))
	log.Fatal(app.Listen(appListen))
}
