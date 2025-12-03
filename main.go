package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
)

func main() {
	db := mustConnectDB()
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
			return
		}
	}(db)

	fmt.Println("Connected!")

	rings, err := ringsByOwner(db, "Chris")
	if err != nil {
		log.Fatal(err)
	}

	output, err := json.MarshalIndent(rings, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(output))
}
