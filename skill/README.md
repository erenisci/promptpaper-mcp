# Wallpaper Engine design skill

The folder [`wallpaper-engine-design`](wallpaper-engine-design) is a [Claude skill](https://docs.claude.com/en/docs/agents-and-tools/agent-skills/overview): Promptpaper's design guide and effect engine, for people who use Claude on claude.ai and do not run the Promptpaper server.

With it, Claude designs a wallpaper and writes the folder (`index.html`, `project.json`, the effect engine for animated pictures). You copy that folder into Wallpaper Engine yourself; the skill tells you how. With the server, Claude does all of that for you and checks the result with a screenshot, so on Windows with Claude Desktop or Claude Code the server is the better choice.

## Install

1. Download `wallpaper-engine-design-skill-<version>.zip` from the [latest release](https://github.com/erenisci/promptpaper-mcp/releases/latest).
2. In claude.ai, open Settings and upload the zip where custom skills are added (code execution must be on).
3. Ask for a wallpaper: *"Make a Wallpaper Engine wallpaper from this painting, with fog and fireflies."*

## For contributors

`SKILL.md` is written by hand. Everything in `references/` and `assets/` is generated from the server's own guide and effect engine by `go run ./tools/generate`; do not edit those files, edit the sources.
