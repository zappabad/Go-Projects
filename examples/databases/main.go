package main

import (
	"fmt"
	"log"
)

type Album struct {
	ID     int
	Title  string
	Artist string
	Price  float32
}

func main() {
	rows, err := QueryTable("album")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	fmt.Println("Query executed successfully")

	// Process rows (example)
	for rows.Next() {
		var album Album
		if err := rows.Scan(&album.ID, &album.Title, &album.Artist, &album.Price); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Album: %+v\n", album)
	}
	rows.Close()

}
