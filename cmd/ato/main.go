package main

import (
	"fmt"
	"os"

	"github.com/alecthomas/kong"
)

var CLI struct {
	Server ServerCmd `cmd:"" help:"Start the server"`
	DB     DBCmd     `cmd:"" help:"Database commands"`
}

func main() {
	ctx := kong.Parse(&CLI)
	if err := ctx.Run(); err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
}
