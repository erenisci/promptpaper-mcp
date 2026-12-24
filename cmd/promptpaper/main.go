// Command promptpaper is an MCP server that lets Claude build Wallpaper Engine
// wallpapers and apply them on the local Windows machine. It speaks MCP over stdio.
//
// Tools are split by topic: tools_project.go (create, edit, apply, capture),
// tools_media.go (the user's own files, URLs and bundled libraries),
// tools_vision.go (finding what can move in a picture), tools_fx.go and
// tools_scene.go (building wallpapers from pictures).
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/erenisci/promptpaper-mcp/internal/we"
)

var version = "1.1.2"

func main() {
	// stdout carries the MCP protocol, so logs must go to stderr
	log.SetOutput(os.Stderr)

	if err := newServer().Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}

func newServer() *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{Name: "promptpaper", Version: version}, nil)
	registerProjectTools(server)
	registerMediaTools(server)
	registerFXTools(server)
	registerVisionTools(server)
	registerSharpenTool(server)
	registerSharpenTool(server)
	registerSceneTools(server)
	return server
}

// install is located lazily so the server still starts (and can explain the
// problem through we_status) when Wallpaper Engine is not found.
func install() (*we.Install, error) {
	return we.Locate()
}

func projectDir(name string) (string, *we.Install, error) {
	inst, err := install()
	if err != nil {
		return "", nil, err
	}
	dir, err := we.Resolve(inst.MyProjects, name)
	if errors.Is(err, we.ErrNotFound) {
		return "", nil, fmt.Errorf("%w; call list_wallpapers to see project names", err)
	}
	return dir, inst, err
}

type empty struct{}

// Tool annotation presets, see the MCP spec's ToolAnnotations.
func readOnly(title string) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{Title: title, ReadOnlyHint: true, DestructiveHint: ptr(false), OpenWorldHint: ptr(false)}
}

func writes(title string, destructive, idempotent, openWorld bool) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{Title: title, DestructiveHint: ptr(destructive), IdempotentHint: idempotent, OpenWorldHint: ptr(openWorld)}
}

func ptr[T any](v T) *T { return &v }

func orDefault(v, def int) int {
	if v > 0 {
		return v
	}
	return def
}

func baseName(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' || p[i] == '\\' {
			return p[i+1:]
		}
	}
	return p
}
