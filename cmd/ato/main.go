package main

import (
	"fmt"
	"os"

	"github.com/alecthomas/kong"
)

var CLI struct {
	Credentials CredentialsCmd `cmd:"" help:"Handle credentials"`
	DB          DBCmd          `cmd:"" help:"Handle database"`
	Server      ServerCmd      `cmd:"" help:"Start the server"`
}

func main() {
	ctx := kong.Parse(&CLI)
	if err := ctx.Run(); err != nil {
		fmt.Println(err.Error())
		os.Exit(1)
	}
}
