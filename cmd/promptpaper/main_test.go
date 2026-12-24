package main

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Every tool states all its hints, so clients and directories never have to
// guess whether it writes, deletes or reaches the internet.
func TestToolAnnotations(t *testing.T) {
	ctx := context.Background()
	serverSide, clientSide := mcp.NewInMemoryTransports()
	if _, err := newServer().Connect(ctx, serverSide, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(ctx, clientSide, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(tools.Tools) == 0 {
		t.Fatal("no tools")
	}
	// the bundle announces exactly the tools the server has
	var manifest struct {
		Tools []struct{ Name string }
	}
	data, err := os.ReadFile("../../manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	announced := map[string]bool{}
	for _, tool := range manifest.Tools {
		announced[tool.Name] = true
	}
	for _, tool := range tools.Tools {
		if !announced[tool.Name] {
			t.Errorf("%s is missing in manifest.json", tool.Name)
		}
		delete(announced, tool.Name)
	}
	for name := range announced {
		t.Errorf("manifest.json announces %s, which the server does not have", name)
	}
	for _, tool := range tools.Tools {
		a := tool.Annotations
		switch {
		case a == nil || a.Title == "":
			t.Errorf("%s has no title", tool.Name)
		case a.DestructiveHint == nil || a.OpenWorldHint == nil:
			t.Errorf("%s leaves destructiveHint or openWorldHint unset", tool.Name)
		case a.ReadOnlyHint && *a.DestructiveHint:
			t.Errorf("%s is read-only and destructive", tool.Name)
		}
	}
}
