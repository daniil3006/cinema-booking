package main

import (
	"cinema-booking/internal/app"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	app.Start()
}
