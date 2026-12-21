package environments

import (
	"fmt"

	"github.com/joho/godotenv"
)

func LoadEnv() error {
	if err := godotenv.Load(); err != nil {
		fmt.Println("Error loading .env file", err)
		return err
	}
	return nil
}
