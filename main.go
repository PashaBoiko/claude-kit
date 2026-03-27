package main

import (
	"embed"
	"io/fs"

	"github.com/PashaBoiko/claudekit/cmd"
	"github.com/PashaBoiko/claudekit/internal/registry"
)

//go:embed all:registry
var registryFS embed.FS

func main() {
	subFS, _ := fs.Sub(registryFS, "registry")
	registry.SetFS(subFS)
	cmd.Execute()
}
