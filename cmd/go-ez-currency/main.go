// Command go-ez-currency is a small CLI that converts an amount between two
// currencies using live European Central Bank rates.
package main

import (
	"os"

	"github.com/kaayran/go-ez-currency/internal/cli"
)

func main() {
	os.Exit(cli.Execute())
}
