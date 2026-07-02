package main

import "log"

func main() {
	if err := run(); err != nil {
		log.Fatal("Erro na execução")
	}
}

func run() error {
	return nil
}