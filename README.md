# Twitter/X MCP

A Model Context Protocol (MCP) server for Twitter/X automation.

## Features

| Tool | Description |
|------|-------------|
| `open_login_browser` | Open browser for manual login |
| `check_login_status` | Check if logged in to Twitter/X |
| `get_timeline` | Get home timeline tweets |
| `search_tweets` | Search tweets by keyword |
| `set_cookies` | Import cookies from browser (recommended for login) |

## Requirements

- Go 1.23+
- Chrome or Chromium browser

## Installation

```bash
git clone https://github.com/ICEMAN-CN/x_mcp.git
cd x_mcp
go mod tidy
go build .
```

## Usage

### Start Server

```bash
# Default mode (non-headless, port :18060)
go run .

# Headless mode
go run . -headless=true

# Custom port
go run . -port=:8080

# Custom browser path
go run . -bin=/path/to/chrome
```

### Connect with MCP Inspector

```bash
npx @modelcontextprotocol/inspector
```

Enter URL: `http://localhost:18060/mcp`

## Login Method

Due to Twitter/X's strict automation detection, automatic browser login may fail. The recommended approach:

### Method: Import Cookies

1. Install [Cookie Editor](https://chromewebstore.google.com/detail/cookie-editor/hlkenndednhfkekhgcdicdfddnkalmdm) extension in your browser
2. Login to `x.com` in your regular browser
3. Click Cookie Editor → Export
4. Save the JSON to `twitter_cookies.json` in this directory, OR use `set_cookies` tool in MCP Inspector

## Project Structure

```
├── main.go           # Entry point
├── app_server.go     # HTTP server
├── mcp_server.go     # MCP tools registration
├── service.go        # Business logic
├── routes.go         # Route configuration
├── middleware.go     # CORS middleware
├── types.go          # Common types
├── twitter/
│   ├── types.go      # Twitter data structures
│   ├── login.go      # Login operations
│   ├── timeline.go   # Timeline fetching
│   └── search.go     # Search operations
├── browser/
│   └── browser.go    # Browser instance management
├── cookies/
│   └── cookies.go    # Cookie persistence
├── configs/
│   └── browser.go    # Browser configuration
└── errors/
    └── errors.go     # Error definitions
```

## Environment Variables

| Variable | Description |
|----------|-------------|
| `TX_PROXY` | Proxy URL (e.g., `http://127.0.0.1:7890`) |
| `TX_USER_DATA_DIR` | Custom browser profile directory |
| `TX_COOKIES_PATH` | Custom cookies file path |
| `ROD_BROWSER_BIN` | Browser binary path |

## Known Issues

1. **Login Detection**: Twitter/X detects automated browsers and blocks login. Use the cookies import method instead.

2. **Rate Limiting**: Frequent requests may trigger Twitter/X rate limits. Add delays between operations.

## License

MIT

## Acknowledgments

Based on [xiaohongshu-mcp](https://github.com/xpzouying/xiaohongshu-mcp) architecture.