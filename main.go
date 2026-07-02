package main

import (
	"os"

	"github.com/boeing-ai-gateway/boeingbot/pkg/cli"
	"github.com/boeing-ai-gateway/boeingbot/pkg/cmd"
	"github.com/boeing-ai-gateway/boeingbot/pkg/supervise"
)

func main() {
	if len(os.Args) > 2 && os.Args[1] == "_exec" {
		if err := supervise.Daemon(); err != nil {
			os.Exit(1)
		}
		return
	}
	cmd.Main(cli.New())
}
