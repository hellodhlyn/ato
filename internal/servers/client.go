package servers

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed client
var clientBuild embed.FS

func ClientHandler() http.Handler {
	fSys, _ := fs.Sub(clientBuild, "client")
	return http.FileServer(http.FS(fSys))
}
