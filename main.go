package main

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New(fiber.Config{
		IdleTimeout:  time.Second * 5,
		WriteTimeout: time.Second * 5,
		ReadTimeout:  time.Second * 5,
		Prefork:      true,
	})
	app.Use("/api", func(ctx *fiber.Ctx) error {
		fmt.Println("im middleware before processing request")
		err := ctx.Next()
		fmt.Println("im middleware after processing request")

		return err
	})
	app.Get("/", func(ctx *fiber.Ctx) error {
		return ctx.SendString("Hello Word")
	})
	app.Get("/api/hello", func(ctx *fiber.Ctx) error {
		return ctx.SendString("Hello Word")
	})
	if fiber.IsChild() {
		fmt.Println("im child process")
	} else {
		fmt.Println("parent process")
	}
	err := app.Listen("localhost:3000")
	if err != nil {
		panic(err)
	}
}
