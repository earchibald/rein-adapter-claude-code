# rein-adapter-claude-code

Bootstrap repository for the Claude Code coding-agent adapter used by rein.

## Status

- This repo exists from day one because coding-agent adapters live outside the core `rein` repository.
- RN-23 wires the adapter into rein's signed marketplace as a remote GitHub entry.
- The runtime bridge is intentionally minimal for now: the manifest and Go metadata seam exist, while managed execution stays stubbed in `rein` until the external adapter protocol lands.

## Manifest

The canonical adapter manifest lives at `.claude-plugin/plugin.json`.
