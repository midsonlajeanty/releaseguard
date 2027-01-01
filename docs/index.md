# ReleaseGuard

Can this revision ship? ReleaseGuard runs open-source scanners on your project, adds the reviews you record, scores the result and returns a decision with its evidence: `READY`, `READY WITH CONDITIONS`, `BLOCKED` or `INCONCLUSIVE`. It works as a CLI, in CI and from coding agents.

This repository audits itself on every push to `main`:

![ReleaseGuard summary of this repository](https://raw.githubusercontent.com/midsonlajeanty/releaseguard/releaseguard-badges/card.svg)

`READY` is not a guarantee: every report lists what was not checked.

## Quick start

```sh
go install github.com/midsonlajeanty/releaseguard/cmd/releaseguard@latest
releaseguard doctor      # which scanners are missing
releaseguard audit       # every applicable audit
releaseguard fix-plan    # what to fix first
releaseguard verify      # confirm the fixes
```

Signed binaries, agent plugins (Claude Code, Codex, Cursor, Gemini, MCP), the GitHub Action with badges and a commit status: [Install](INSTALL.md).

## Safe by default

- Source code never leaves the machine. Scanners may send package names and versions to vulnerability databases; `--offline` stops that.
- Project code runs only with `--allow-exec`. Traffic to a running app needs `--target` on an address you are allowed to test.
- Files ignored by git are left out and listed in the report.

## Next steps

- [Install](INSTALL.md): binaries, signature checks, agent plugins and CI
- [Usage](USAGE.md): commands, configuration, permissions, data and network, troubleshooting
- [Audit catalog](AUDIT-CATALOG.md), [supported stacks](SUPPORT-MATRIX.md) and [tool registry](TOOL-REGISTRY.md)
- [Architecture](ARCHITECTURE.md) and [threat model](THREAT-MODEL.md)
- [Changelog](https://github.com/midsonlajeanty/releaseguard/blob/main/CHANGELOG.md), [contributing guide](https://github.com/midsonlajeanty/releaseguard/blob/main/CONTRIBUTING.md) and [security policy](https://github.com/midsonlajeanty/releaseguard/blob/main/SECURITY.md)
