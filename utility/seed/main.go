// Command seed fills a local database with one [MOCK] family.
//
//	go run ./utility/seed -db screenmeter.db
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/tonynv/screenmeter/api/mock"
	"github.com/tonynv/screenmeter/api/store"
)

func main() {
	dbPath := flag.String("db", "screenmeter.db", "SQLite database file")
	flag.Parse()
	st, err := store.Open(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()
	res, err := mock.Seed(context.Background(), st, time.Now())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("[MOCK] family id %d\n", res.FamilyID)
	for name, id := range res.Members {
		fmt.Printf("  %-18s member id %d\n", name, id)
	}
}
