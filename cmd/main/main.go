package main

import (
	"log"

	v1 "github.com/badprinter/radagameserver/internal/api/v1"
)

func main() {
	server := v1.NewServer()
	log.Fatalln(server.Start())
}
