package main

import (
	"log"
	"os"
)

func SetupLogger(filename string) {
	file, err := os.OpenFile("{filename}.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("failed to open log file: %v", err)
	}
	log.SetOutput(file)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds | log.Lshortfile)
}
