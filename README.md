# disbug

You go through a page once and click each thing that's wrong. Your coding agent takes the whole list and fixes it one by one.

This is the Disbug CLI and MCP server: what your agent uses to read your comments, with the screenshot, console errors and failed requests for each one, and to mark each comment resolved once it is fixed.

It is a single Go binary. Use the CLI from shell-capable agents, or connect its MCP server to an MCP-native agent.

## Set up with one prompt

Paste this into Claude Code, Codex or Cursor inside your project folder:

```text
I want to set up Disbug. Read https://app.disbug.io/agent-setup/ and follow its instructions.
```

The agent installs the CLI, opens Disbug in your browser so you can sign in and approve the connection, and configures itself. To do the same steps by hand, see [Install](#install) and [Quickstart](#quickstart).

## What the server can read and change

`disbug mcp` runs on your machine over stdio. It calls the Disbug API with the token that `disbug login` saved in your user config directory. It needs a Disbug account and the [Disbug Chrome extension](https://chromewebstore.google.com/detail/disbug-capture-bugs-for-y/ikogehheclkeaipcngkhdpnmfhjhpdio), which is where reports are made.

| Tools | What they do |
|---|---|
| `list_sessions`, `search_sessions`, `get_session` | Find a report and read its pins. The tools call a report a session. |
| `get_pin`, `get_pins`, `search_pins` | Read a pin's note, element and screenshot. If diagnostics were turned on for the site, also its console errors, failed requests, recent user actions and replay. The agent asks only for the fields it needs. |
| `download_attachment` | Read a file attached to a pin. |
| `set_pin_status`, `set_session_status` | Mark a pin or a report open, resolved or dismissed, with an optional note. These are the only tools that change anything, and they work only when the agent's connection allows status updates. |
| `whoami` | Show which Disbug agent and team the server is signed in as. |
| `inspect_local_report` | Read a report file that was downloaded to your disk. |

For what the extension captures and how it is stored, see the [privacy policy](https://disbug.io/privacy-policy/).

## Install

### macOS / Linux (Homebrew)

```bash
brew install disbug-io/tap/disbug
```

### Windows (Scoop)

```powershell
scoop bucket add disbug https://github.com/disbug-io/scoop-bucket
scoop install disbug
```

### Direct download

Grab a binary for your OS/arch from [Releases](https://github.com/disbug-io/disbug-cli/releases) and put it on your PATH.

## Quickstart

For the short Developer setup, identify the invoking coding agent and run, for
example, `disbug onboard --agent codex`. The CLI opens account authorization,
uses the default project, creates the default-named Disbug agent, configures the
selected coding agent, and prints the Chrome Web Store URL. It does not open the
store automatically.

Use `--api-url http://localhost:8000` for a local backend, `--no-browser` to print
browser URLs, or `--manual` to paste the redirect URL privately into the terminal
when a loopback callback cannot reach the CLI. The browser callback is correlated
with a random `state` and the CLI waits for up to five minutes. Keep the process
running while completing browser authorization.

Agents can read progress without prompts or wait for a verified milestone:

```bash
disbug onboard --status
disbug onboard --wait-for extension_installed
disbug onboard --wait-for first_report_captured --project-id 42
```

These return JSON using the saved profile (`--profile work` is supported). Waits
time out after five minutes and can be rerun. Pass the selected project ID when it
is not the default project. `agent_connected` confirms account authorization;
`disbug doctor` checks local agent configuration. `widget_configured` confirms
ingestion is enabled, not that the widget has been installed on a site.

For individual setup steps:

```bash
disbug login                 # authenticate in the browser
disbug configure             # connect detected agents and install the workflow skill
disbug doctor                # verify login, backend, MCP, and skill setup
disbug sessions --status open
disbug session https://app.disbug.io/acme/projects/2/sessions/5/
disbug pin 'https://app.disbug.io/acme/projects/2/sessions/5/?pin=1' --fields console,network
disbug attachment download 'https://app.disbug.io/acme/projects/2/sessions/5/?pin=1' 42 --output ./notes.md
disbug pin status 'https://app.disbug.io/acme/projects/2/sessions/5/?pin=1' resolved --note 'Fixed and verified checkout validation.'
disbug session status https://app.disbug.io/acme/projects/2/sessions/5/ resolved --note 'All reported pins verified.'
disbug inspect ./disbug-report-example.json
```

`disbug configure` currently supports Codex, Claude Code, and Cursor. It shows the files it will change and asks for confirmation. For non-interactive setup, select an agent explicitly, for example `disbug configure --agent codex --yes`.

The installed `using-disbug` skill teaches investigation workflow and capability selection. Command syntax remains in `disbug --help` and `disbug <command> --help`; MCP tool syntax remains in each tool's schema.

### Inspect a downloaded local report

The Chrome extension can download a self-contained local report JSON when a user does not want to save a session to cloud. Inspect it without dumping screenshots or replay bytes into the terminal:

```bash
disbug inspect ./disbug-report-example.json
disbug inspect ./disbug-report-example.json --pin 2 --fields console,network
disbug inspect ./disbug-report-example.json --pin 2 --fields screenshot,replay
```

`screenshot` and `replay` fields are decoded to local cache file paths only when requested. The default summary prints pin feedback, URLs, artifact availability, and log counts.

### Use as an MCP server

Disbug exposes read MCP tools for cloud reports: `whoami`, `list_sessions`, `get_session`, `get_pin`, `get_pins`, `download_attachment`, `search_sessions`, and `search_pins`. Session and pin results include attachment filenames and IDs; `download_attachment` returns the selected file's content directly to the agent. Explicit status writes use `set_session_status` and `set_pin_status`; both accept an optional agent note.

For downloaded local report JSON files, use `inspect_local_report` with a filesystem path. It returns the same lightweight summary as `disbug inspect`, and can inspect a single pin with selected fields without needing native host setup or a cloud upload.

Run `disbug configure` for Codex, Claude Code, or Cursor. Manual setup recipes and unsupported-client fallbacks are also available:

- [Claude Desktop](docs/integrations/claude-desktop.md)
- [Claude Code](docs/integrations/claude-code.md)
- [Codex](docs/integrations/codex.md)
- [Cursor](docs/integrations/cursor.md)
- [Hermes](docs/integrations/hermes.md)
- [OpenClaw](docs/integrations/openclaw.md)

### Use with Claude Code, Cursor, VS Code, Codex, Windsurf and Gemini CLI

The [setup prompt](#set-up-with-one-prompt) covers Claude Code, Codex and Cursor. To connect a client by hand, install the CLI and run `disbug login` first. Every client below starts the same server: the command `disbug` with the argument `mcp`, over stdio.

**Claude Code**

```bash
disbug configure --agent claude-code
# or by hand:
claude mcp add --scope user disbug -- disbug mcp
```

**Cursor**

```bash
disbug configure --agent cursor
```

Or add the server to `~/.cursor/mcp.json` (all projects) or `.cursor/mcp.json` (one project):

```json
{
  "mcpServers": {
    "disbug": {
      "command": "disbug",
      "args": ["mcp"]
    }
  }
}
```

**VS Code (GitHub Copilot)**

Add the server to `.mcp.json` at the workspace root, or to `~/.copilot/mcp-config.json` for every workspace:

```json
{
  "mcpServers": {
    "disbug": {
      "type": "stdio",
      "command": "disbug",
      "args": ["mcp"]
    }
  }
}
```

**Codex**

```bash
disbug configure --agent codex
# or by hand:
codex mcp add disbug -- disbug mcp
```

**Windsurf (now Devin Desktop)**

```bash
devin mcp add -s user disbug -- disbug mcp
```

Or add the same `mcpServers` entry as Cursor to `~/.config/devin/mcp_config.json`.

**Gemini CLI**

```bash
gemini mcp add -s user disbug disbug mcp
```

Or add the same `mcpServers` entry as Cursor to `~/.gemini/settings.json`.

After adding the server, start a new session in the client and ask it to use the Disbug `whoami` tool. If the client cannot find `disbug`, use the full path from `which disbug` as the command.

### Install as a plugin

The [`plugin/`](plugin/) folder is a plugin for agents that install from a plugin directory. It holds the MCP server entry and the `using-disbug` skill, and nothing else.

The plugin does not include the CLI. Install the CLI and sign in first, either with the [setup prompt](#set-up-with-one-prompt) or with [Install](#install) and `disbug login`. See [plugin/README.md](plugin/README.md).

### Multi-profile

```bash
disbug --profile work login
disbug --profile work configure
disbug --profile personal login
disbug --profile personal configure
```

Each configured profile points the selected agent at `disbug --profile <name> mcp`.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | OK |
| 2 | Usage error (bad ref, bad flag) |
| 4 | Auth error (no token, 401) |
| 5 | Network unreachable |
| 6 | Not found (404) |
| 7 | Forbidden (403, including free-tier locked) |
| 8 | Rate limited (429) |
| 9 | Server error (5xx) |

## Development

```bash
make install-hooks
make ci
```

The pre-commit hook runs `make fmt-check` and `make lint`.

For release and package publishing, see [docs/release.md](docs/release.md).

## License

MIT - see LICENSE.
