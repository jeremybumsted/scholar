package main

import (
	"fmt"
	"os"

	"github.com/alecthomas/kong"
	"github.com/jeremybumsted/scholar/cmd/get"
	"github.com/jeremybumsted/scholar/cmd/search"
	"github.com/jeremybumsted/scholar/cmd/store"
)

type CLI struct {
	Store  store.StoreCmd  `cmd:"" help:"Store your context in the library"`
	Get    get.GetCmd      `cmd:"" help:"Get Context from the library"`
	Search search.SearchCmd `cmd:"" help:"Search for context"`
}

func main() {
	// Parse CLI with Kong
	cli := CLI{}
	ctx := kong.Parse(&cli,
		kong.Name("scholar"),
		kong.Description("useful, local, agent context."),
		kong.UsageOnError(),
	)

	// Execute the command
	err := ctx.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
