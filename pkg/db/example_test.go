package db_test

import (
	"context"
	"fmt"
	"log"

	"github.com/axonops/cqlai/pkg/db"
)

// Connect to a node and read the first page of a table.
func ExampleSession_QueryPage() {
	sess, err := db.NewSessionWithOptions(db.SessionOptions{
		Host:      "127.0.0.1",
		Port:      9042,
		Username:  "cassandra",
		Password:  "cassandra",
		BatchMode: true, // skip building the schema cache
	})
	if err != nil {
		log.Fatal(err)
	}
	defer sess.Close()

	page, err := sess.QueryPage(context.Background(), db.PageRequest{
		Statement: "SELECT release_version FROM system.local",
		PageSize:  100,
	})
	if err != nil {
		log.Print(err)
		return
	}
	for _, row := range page.Rows {
		fmt.Println(row["release_version"])
	}
	// A non-nil page.PageState means more rows: pass it back in
	// PageRequest.PageState to fetch the next page.
}
