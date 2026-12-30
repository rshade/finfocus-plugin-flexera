## Why

FinFocus core starts a plugin with `--port <n>` and `FINFOCUS_PLUGIN_PORT`. The
binary rejected the flag and always listened on port 50051, so core could not
launch it (issue #35).

## What Changes

- Accept `--port <n>`, falling back to `FINFOCUS_PLUGIN_PORT`
  (`pluginsdk.GetPort()`), then to an OS-assigned port.
- Print `PORT=<n>` on stdout once bound, as `pluginsdk.Serve` does.
- **BREAKING**: without a flag or environment variable, the plugin no longer
  listens on 50051.

`pluginsdk.Serve` is not used: it serves through its own wrapper around a
different plugin interface, which would change RPC behavior. Its listen and
announce helpers are unexported.

## Capabilities

### New Capabilities

- `plugin-launch`: how a host starts the plugin and learns its address.

### Modified Capabilities

None.

## Impact

`cmd/finfocus-plugin-flexera`, README.md, CLAUDE.md. The loopback bind, logging,
reflection and version flags are unchanged. No dependency changes.
