package main

import (
	apppackage "github.com/tanzor-disco/gondon/app"
	"log"
)

func main() {
	app, err := apppackage.NewApp()
	if err != nil {
		log.Fatal(err)
	}
	log.Fatal(app.Run())
}
