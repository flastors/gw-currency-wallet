package main

import (
	"github.com/flastors/gw-currency-wallet/internal/app"
)

func main() {
	c := app.NewContext()
	c.Run()
}
