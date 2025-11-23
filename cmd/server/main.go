package main

import (
	"github.com/LastNyx/go-basic/internal/app"
)

func main() {
	// db, err := sql.Open("mysql", "root:root@tcp(localhost:3306)/test")
	// if err != nil {
	// 	log.Fatal(err)
	// }

	// uRepo := user.NewUserRepo(db)
	// uService := user.NewUserService(uRepo)
	// uHandler := user.NewUserHandler(uService)

	srv := app.NewApp()

	srv.Get("/health", func(ctx *app.Context) error {
		return ctx.JSON(200, map[string]string{"status": "ok"})
	})

	srv.Listen(":3000")
}
