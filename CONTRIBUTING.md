# Contributing to Promptpaper

Thanks for helping. Promptpaper is small on purpose: one Go binary, no runtime dependencies, easy to read. Contributions of every size are welcome, from a typo fix to a new wallpaper type.

## Ways to help

- **Report a bug.** Something failed, crashed or did the wrong thing. Use the *Bug report* template.
- **Report a weak wallpaper.** Claude built something that looked wrong, ignored your image, or broke a rule from the guide. Use the *Wallpaper result* template and attach the screenshot. These reports improve the authoring guide, which is the part that makes wallpapers good.
- **Suggest a feature.** Use the *Feature request* template. Describe the problem first, then your idea.
- **Improve the authoring guide.** [`internal/guide/guide.md`](internal/guide/guide.md) is what Claude reads before building. Clear, tested advice here helps every user.
- **Add a bundled library.** Add an entry to [`internal/libs/libs.json`](internal/libs/libs.json) and run `go run ./tools/fetchlibs`. It must have an open source license, work offline, and be useful for wallpapers.
- **Write code.** Look for issues labelled `good first issue` or `help wanted`, or pick something from the roadmap in the README. Please open an issue before large changes so we can agree on the approach.

## Development setup

Requirements: Windows 10 or 11, [Go](https://go.dev/dl/) 1.25 or newer, and Wallpaper Engine from Steam for end-to-end tests. The unit tests run on any OS.

```powershell
git clone https://github.com/erenisci/promptpaper-mcp
cd promptpaper-mcp
go test ./...
go build -o dist/promptpaper.exe ./cmd/promptpaper
claude mcp add promptpaper -- "$PWD\dist\promptpaper.exe"   # try it in Claude Code
```

Windows locks a running `.exe`: close the Claude session that uses the server before you rebuild.

### Tests

| Command | What it covers | Needs |
| --- | --- | --- |
| `go test ./...` | Unit tests for every package | Any OS |
| `GOOS=linux go vet ./...` | The Windows-only code has working stubs | Any OS |
| `go test -tags e2e -count=1 -v ./cmd/promptpaper` | Builds the server, drives every tool over MCP against the real Wallpaper Engine, saves screenshots and a report to `out/e2e` | Windows + Wallpaper Engine |

Set `PROMPTPAPER_E2E_DESKTOP=1` to also apply a wallpaper to your desktop; the test restores your previous one. The end-to-end test deletes the projects it creates.

If you change how wallpapers render, look at the screenshots in `out/e2e` before you open the pull request.

### Project layout

| Path | Purpose |
| --- | --- |
| `cmd/promptpaper` | MCP layer: tool definitions only, no business logic |
| `internal/we` | Wallpaper Engine: locating it, project files, `-control` commands. Standard library only, tested on any OS |
| `internal/capture` | Window screenshots (Win32 in `capture_windows.go`, stub elsewhere) |
| `internal/media` | The user's files: find, inspect, preview, download |
| `internal/libs` | Bundled JavaScript libraries, embedded into the binary |
| `internal/guide` | The authoring guide Claude reads |
| `tools/fetchlibs` | Downloads and verifies the bundled libraries from npm |

## Pull requests

1. Fork the repository and create a branch from `main`.
2. Keep the change focused: one fix or feature per pull request.
3. Add or update tests. Bug fixes should come with a test that failed before the fix.
4. Run `gofmt -l .` (it must print nothing), `go vet ./...` and `go test ./...`. On Windows with Wallpaper Engine, run the end-to-end test too.
5. Update `README.md`, `manifest.json` and the guide when you add or change a tool.
6. Fill in the pull request template.

### Code style

- Code, comments and docs in English. No emojis in code.
- Comments explain why, not what.
- Error messages tell the model what to do next ("call list_wallpapers to see project names"), because Claude reads them.
- New tools: a clear action name, a description that says when to use it, `jsonschema` descriptions on every input, and annotations (`readOnly`, `writes`).
- `internal/we` stays free of external dependencies.

### Commit messages

Short imperative subject line ("Add video wallpaper support"), a blank line, then what changed and why if it is not obvious.

## Related projects

Other Wallpaper Engine MCP servers exist. You may read them to learn file formats, but do not copy their code into this repository.

## Code of conduct

This project follows the [Contributor Covenant](CODE_OF_CONDUCT.md). By taking part you agree to uphold it.

## License

By contributing you agree that your contributions are licensed under the [MIT License](LICENSE).
