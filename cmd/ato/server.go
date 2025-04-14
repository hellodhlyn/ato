package main

import (
	"github.com/hellodhlyn/ato/internal/servers"
)

// ServerCmd is the command to start the server
// example: ato server --port 8080
type ServerCmd struct {
	Port int `help:"Port to listen on" default:"8080"`
}

func (c *ServerCmd) Run() error {
	server, err := servers.NewServer(c.Port)
	if err != nil {
		return err
	}
	return server.Listen()
}
