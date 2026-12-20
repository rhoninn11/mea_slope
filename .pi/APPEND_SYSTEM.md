# Pi internal documentation and better access to files source

Optimal way to access pi-coding-agent documentation files is via stable symlinks in `~/.pi/links/`, created/refreshed at every pi startup by the local extension (spawned by `pkg-link.ts` extension).

Pi packages: `@earendil-works/pi-<name>` are linked as `~/.pi/links/<name>` (without `pi-`)

- Main package dir `~/.pi/links/coding-agent`, with usefull dirs for docs and sources:
  - Docs: `~/.pi/links/coding-agent/docs` (eg. `extensions.md`, `packages.md`, `tui.md`)
  - Examples: `~/.pi/links/coding-agent/examples`
  - Dist: `~/.pi/links/coding-agent/dist`

- Other packages:
  - `~/.pi/links/coding-agent-core`
  - `~/.pi/links/ai`
  - `~/.pi/links/codemode`
  - `~/.pi/links/mcp`
  - `~/.pi/links/tui`