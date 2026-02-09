package main

import (
	"github.com/bgdar/myBakery/bootstrap"
)

func main() {
	app := bootstrap.Boot()

	app.Start()
}
