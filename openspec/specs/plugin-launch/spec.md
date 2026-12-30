# plugin-launch Specification

## Purpose

How a host such as FinFocus core starts the plugin and learns the address it
listens on.

## Requirements

### Requirement: Listen port selection

The plugin SHALL listen on the loopback address only. It SHALL use the port
given by `--port`, else the port in `FINFOCUS_PLUGIN_PORT`, else a port
assigned by the operating system.

#### Scenario: Port flag

- **WHEN** the plugin starts with `--port <n>`, with or without
  `FINFOCUS_PLUGIN_PORT` set
- **THEN** it listens on `127.0.0.1:<n>`

#### Scenario: Environment variable

- **WHEN** the plugin starts without `--port` and with
  `FINFOCUS_PLUGIN_PORT=<n>`
- **THEN** it listens on `127.0.0.1:<n>`

#### Scenario: Neither set

- **WHEN** the plugin starts with neither
- **THEN** it listens on a loopback port assigned by the operating system

### Requirement: Port announcement

After binding, the plugin SHALL write `PORT=<n>` followed by a newline to
stdout, where `<n>` is the bound port. Logs SHALL go to stderr.

#### Scenario: Host reads the handshake

- **WHEN** the plugin has bound its listener
- **THEN** stdout carries `PORT=<n>` and a connection to that port succeeds
