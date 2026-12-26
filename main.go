package main

import (
	"fmt"
	"log"
)

func main() {
	token, err := loadToken()

	if err != nil {
		log.Fatal(err)
	}

	name, err := fetchDisplayname(token)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(name)

	dc := createIcon(name)
	if err := dc.SavePNG("icon.png"); err != nil {
		log.Fatal(err)
	}
}
