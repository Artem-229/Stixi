package main

import (
	"database/sql"
	"fmt"

	"github.com/gofiber/fiber/v2"
	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "./data/app.db")
	if err != nil {
		panic(err)
	}

	if err := db.Ping(); err != nil {
		panic(err)
	}

	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
	})

	/* app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Fuck you niger")
	})
	*/
	app.Static("/", "./static")

	app.Post("/login", func(c *fiber.Ctx) error {
		login := c.FormValue("login")
		password := c.FormValue("password")

		row := db.QueryRow("SELECT COUNT(*) FROM users WHERE email = ? AND password_hash = ?", login, password)

		var count int
		err := row.Scan(&count)
		if err != nil {
			return c.JSON(fiber.Map{"success": false, "message": "Ошибка при запросе"})
		}

		if count > 0 {
			return c.JSON(fiber.Map{"success": true, "message": "Успешная авторизация!"})
		}

		return c.JSON(fiber.Map{"success": false, "message": "Пользователь не найден"})

	})

	var count int

	err = db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		panic(err)
	}

	fmt.Println("Сервер запущен на localhost://9090")

	if err := app.Listen(":9090"); err != nil {
		panic(err)
	}

	fmt.Println("Users count: ", count)

}
