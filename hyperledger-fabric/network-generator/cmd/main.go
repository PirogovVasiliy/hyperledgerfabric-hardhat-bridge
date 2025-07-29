package main

import (
	"fmt"
	"generator/internal/createnetwork"
	"log"
)

func main() {
	networkname := "test-generator"
	networkPath, err := createnetwork.CreateArea(networkname)
	if err != nil {
		log.Panic(err)
	}
	fmt.Println(networkPath)
}
