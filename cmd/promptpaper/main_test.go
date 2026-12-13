package main

import (
	"context"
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
