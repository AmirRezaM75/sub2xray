# sub2xray

A CLI tool for managing [Xray-core](https://github.com/XTLS/Xray-core) VLESS proxy subscriptions. Fetch nodes from a subscription URL, benchmark their latency, and launch the fastest one — all from the terminal.

## Features

- Fetch and parse VLESS nodes from subscription URLs (plain text or base64-encoded)
- Generate Xray-compatible JSON configs for each node
- Benchmark all nodes concurrently and rank by TLS handshake latency
- Interactively pick a node with `fzf`
- Auto-launch the fastest node

## Prerequisites

- [Go](https://golang.org/) 1.24+ (to build from source)
- [`xray`](https://github.com/XTLS/Xray-core/releases) binary in `PATH`
- [`fzf`](https://github.com/junegunn/fzf) (optional — required for interactive node selection)

## Installation

```bash
git clone https://github.com/youruser/sub2xray.git
cd sub2xray
go build -o sub2xray
```

## Usage

### 1. Generate configs from a subscription URL

```bash
./sub2xray generate <subscription-url>
```

Fetches all VLESS nodes from the URL, generates individual Xray configs, and saves node metadata to `configs/nodes.json`.

### 2. List nodes

```bash
./sub2xray list
```

Displays a table of all saved nodes with their address, port, security, network type, host, and measured latency.

### 3. Benchmark nodes

```bash
./sub2xray test
```

Measures TLS handshake latency for all nodes concurrently (up to 10 at a time), ranks them fastest-first, and updates `configs/nodes.json`.

### 4. Run the fastest node

```bash
./sub2xray fastest
```

Identifies the lowest-latency node and saves its config to `configs/fastest.json`.

Use `-r` / `--run` to automatically launch Xray with it:

```bash
./sub2xray fastest --run
```

### 5. Run a specific node

```bash
# Interactive picker (requires fzf)
./sub2xray run

# Run by name
./sub2xray run <node-name>
```

## Generated proxy endpoints

Each launched Xray config exposes:

| Protocol | Address          | Port  |
|----------|-----------------|-------|
| SOCKS5   | 127.0.0.1       | 1080  |
| HTTP     | 127.0.0.1       | 10809 |

## Project structure

```
sub2xray/
├── main.go
├── cmd/
│   ├── root.go       # CLI entry point (Cobra)
│   ├── generate.go   # Fetch & parse subscription
│   ├── list.go       # Display nodes table
│   ├── test.go       # Benchmark latency
│   ├── run.go        # Launch a specific node
│   └── fastest.go    # Find & launch fastest node
└── internal/
    ├── subscription/ # Fetch & decode subscription URLs
    ├── node/         # Parse VLESS URLs
    ├── config/       # Generate Xray JSON configs
    ├── storage/      # Read/write configs/ directory
    └── latency/      # TLS handshake latency measurement
```

## Typical workflow

```bash
# One-time setup: fetch nodes and benchmark them
./sub2xray generate "https://your-subscription-url"
./sub2xray test

# Connect using the fastest node
./sub2xray fastest --run
```

## License

MIT
