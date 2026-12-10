// Command northstar creates a separate, new demo database. It never opens an existing path.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"summa/internal/demo"
)

func main() {
	asOf := flag.String("as-of", time.Now().Format("2006-01-02"), "last day of demo activity (YYYY-MM-DD)")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: go run ./cmd/northstar [--as-of YYYY-MM-DD] NEW_DATABASE_PATH")
		os.Exit(2)
	}
	today, err := time.Parse("2006-01-02", *asOf)
	if err == nil {
		err = demo.Create(context.Background(), flag.Arg(0), today, os.DirFS("internal/db/migrations"))
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "demo setup:", err)
		os.Exit(1)
	}
	fmt.Printf("Created Northstar demo database %s through %s\n", flag.Arg(0), *asOf)
}
