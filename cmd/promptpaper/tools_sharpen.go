package main

import (
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/draw"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/erenisci/promptpaper-mcp/internal/media"
	"github.com/erenisci/promptpaper-mcp/internal/vision"
)

type sharpenIn struct {
	Image string `json:"image" jsonschema:"the drawing: a file path or an http(s) URL"`
}

type sharpenOut struct {
	Image  string `json:"image,omitempty" jsonschema:"the sharpened picture; use it instead of the original"`
	Width  int    `json:"width,omitempty"`
	Height int    `json:"height,omitempty"`
	Next   string `json:"next"`
}

func registerSharpenTool(s *mcp.Server) {
	mcp.AddTool(s, &mcp.Tool{
		Name: "sharpen_drawing",
		Description: `Draw a soft, small, pixelated or badly compressed drawing again in up to 4K, with clean lines and its own colors: anime, comics, illustrations. ` +
			`Use it before analyze_picture and animate_image when the picture is smaller than the screen, or when its lines look blurred, jagged or dirty at full size (inspect_media with a small region shows that). ` +
			`Not for photos, which it would turn into paintings, and not for pixel art, whose pixels it would melt. ` +
			`The original stays as it is; it returns a new file and shows places before and after. Takes one to four minutes and runs on this computer; nothing is uploaded.`,
		Annotations: writes("Sharpen drawing", false, true, true),
	}, sharpenDrawing)
}

func sharpenDrawing(ctx context.Context, _ *mcp.CallToolRequest, in sharpenIn) (*mcp.CallToolResult, sharpenOut, error) {
	if text, missing := toolsMissing(); missing {
		return nil, sharpenOut{Next: text}, nil
	}
	path, _, cleanup, err := resolveSource(ctx, in.Image)
	if err != nil {
		return nil, sharpenOut{}, err
	}
	defer cleanup()
	src, err := media.Load(path, nil, media.ShrinkSide)
	if err != nil {
		return nil, sharpenOut{}, err
	}
	if o, ok := src.(interface{ Opaque() bool }); ok && !o.Opaque() {
		return nil, sharpenOut{}, errors.New("this picture has transparent parts; sharpen_drawing works on whole pictures")
	}
	img := image.NewRGBA(image.Rect(0, 0, src.Bounds().Dx(), src.Bounds().Dy()))
	draw.Draw(img, img.Rect, src, src.Bounds().Min, draw.Src)
	analyzing.Lock()
	defer analyzing.Unlock()
	e, err := vision.New()
	if err != nil {
		return nil, sharpenOut{}, err
	}
	defer e.Close()
	sharp, file, err := e.Sharpen(img)
	if err != nil {
		return nil, sharpenOut{}, err
	}
	out := sharpenOut{Image: file, Width: sharp.Rect.Dx(), Height: sharp.Rect.Dy(),
		Next: "The upper row is the original, the lower one the new picture. If the lines are cleaner and nothing changed its shape, use the new file as image in analyze_picture and animate_image; if not, keep the original."}
	data, _ := json.Marshal(out)
	res := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(data)}}}
	boxes := media.BusySpots(img, 4)
	for _, p := range []image.Image{img, sharp} {
		if m, err := media.Closeups(p, boxes, nil); err == nil {
			res.Content = append(res.Content, &mcp.ImageContent{Data: m, MIMEType: "image/jpeg"})
		}
	}
	return res, out, nil
}
