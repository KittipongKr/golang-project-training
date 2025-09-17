package controllers

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	m "training/models"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

func FactorailEndpoint(c *fiber.Ctx) error {

	param := c.Params("num")
	if param == "" {
		return c.Status(fiber.StatusBadRequest).SendString("Param is required")
	}

	num, err := strconv.Atoi(param)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Param is not a number")
	}

	if num < 0 {
		return c.Status(fiber.StatusBadRequest).SendString("Param is not a positive number")
	}

	if num == 0 {
		return c.Status(fiber.StatusOK).SendString("Result -:" + strconv.Itoa(num))
	}

	factorial := 1
	for i := num; i >= 1; i-- {
		factorial *= i
	}

	return c.Status(fiber.StatusOK).SendString("Result -:" + strconv.Itoa(factorial))
}

func AsciiEndpoint(c *fiber.Ctx) error {
	param := c.Query("tax_id")
	if param == "" {
		return c.Status(fiber.StatusBadRequest).SendString("Param is required")
	}

	ascii := ""
	for i := range param {
		ascii += fmt.Sprintf("%d ", param[i])
	}

	return c.Status(fiber.StatusOK).SendString("Result -:" + ascii)
}

func RegisterEndpoint(c *fiber.Ctx) error {
	var request m.RegisterRequest
	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid request")
	}

	validate := validator.New()

	reUsername := regexp.MustCompile(`^[A-Za-z0-9_-]{3,20}$`)
	reLineID := regexp.MustCompile(`^[A-Za-z0-9._-]{4,20}$`)
	reSubdomain := regexp.MustCompile(`^[a-z0-9.]{2,30}$`)

	validate.RegisterValidation("username", func(fl validator.FieldLevel) bool {
		return reUsername.MatchString(fl.Field().String())
	})

	validate.RegisterValidation("lineid", func(fl validator.FieldLevel) bool {
		return reLineID.MatchString(fl.Field().String())
	})

	validate.RegisterValidation("business_allowed", func(fl validator.FieldLevel) bool {
		val := fl.Field().String()
		allowedBusinessTypes := map[string]bool{
			"retail":  true,
			"service": true,
			"it":      true,
			"finance": true,
			"other":   true,
		}
		return allowedBusinessTypes[val]
	})

	validate.RegisterValidation("subdomain", func(fl validator.FieldLevel) bool {
		value := fl.Field().String()

		if !reSubdomain.MatchString(fl.Field().String()) {
			return false
		}

		allowedSuffixes := []string{
			".sogodweb.com",
			".sogodweb.co.th",
			".sogodweb.in.th",
		}

		for _, suffix := range allowedSuffixes {
			if strings.HasSuffix(value, suffix) {
				return true
			}
		}

		return false

	})

	if err := validate.Struct(request); err != nil {
		for _, e := range err.(validator.ValidationErrors) {
			errTxt := fmt.Sprintf("Field '%s' failed on '%s' condition\n", e.Field(), e.Tag())
			return c.Status(fiber.StatusBadRequest).SendString(
				errors.New(errTxt).Error())
		}
	}

	return c.Status(fiber.StatusOK).JSON(request)
}
