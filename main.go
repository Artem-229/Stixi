package main

import (
	"database/sql"
	"fmt"

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"
)

func main() {
	db, err := sql.Open("postgres", "postgres://postgres:TUOgjl100@localhost:5432/myapp?sslmode=disable")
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

	app.Post("/registration", func(c *fiber.Ctx) error {
		email := c.FormValue("email")
		password := c.FormValue("password")

		_, err := db.Exec("INSERT INTO users (email, password_hash, role) VALUES ($1, $2, $3)", email, password, "user")
		if err != nil {
			return c.JSON(fiber.Map{"success": false, "message": "Ошибка при регистрации"})
		}

		return c.JSON(fiber.Map{"success": true, "message": "Успешная регистрация"})

	})

	app.Post("/login", func(c *fiber.Ctx) error {
		login := c.FormValue("login")
		password := c.FormValue("password")

		row := db.QueryRow("SELECT role FROM users WHERE email = $1 AND password_hash = $2", login, password)

		var role string
		err := row.Scan(role)
		if err != nil {
			return c.JSON(fiber.Map{"success": false, "message": "Ошибка при запросе"})
		}

		if err == sql.ErrNoRows {
			return c.JSON(fiber.Map{"success": false, "message": "Пользователь не найден"})
		}

		return c.JSON(fiber.Map{"success": true, "message": "Пользователь найден", "role": role, "email": login})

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
