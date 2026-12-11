# Disbug plugin

You go through a page once with the [Disbug Chrome extension](https://chromewebstore.google.com/detail/disbug-capture-bugs-for-y/ikogehheclkeaipcngkhdpnmfhjhpdio) and click each thing that's wrong. Your agent takes the whole list and fixes it one by one.

This plugin connects a coding agent to Disbug. It has two parts:

- An MCP server entry that starts the Disbug CLI with `disbug mcp`.
- The `using-disbug` skill, which tells the agent how to read a report and when to mark a pin resolved.

## Before you install

The plugin does not include the Disbug CLI. Install the CLI and sign in first, or the server will not start.

The quickest way is to paste this into your coding agent inside your project folder:

```text
I want to set up Disbug. Read https://app.disbug.io/agent-setup/ and follow its instructions.
```

That prompt installs the CLI, opens Disbug in your browser so you can sign in, and also adds the server and the skill to Claude Code, Codex or Cursor. If you would rather get the server and the skill from this plugin only, [install the CLI](https://github.com/disbug-io/disbug-cli#install) and run `disbug login` yourself, and skip `disbug configure`.

You need a Disbug account and the Chrome extension, which is where reports are made.

## What it runs and where data goes

The plugin runs one command on your machine, `disbug mcp`, over stdio. By default, that command sends API requests to `https://app.disbug.io` with the token that `disbug login` saved in your user config directory. A stored profile `api_url`, `DISBUG_API_URL`, or `DISBUG_TOKEN` can override that API destination or token. When the agent asks for a session replay, the command downloads it from the storage URL returned by the configured API and keeps a copy in a cache folder on your machine. Its network request boundary is therefore the configured Disbug API and, for a requested replay, the API-returned storage URL. The plugin itself has no hooks and no scripts.

## What the agent can read and change

| Tools | What they do |
|---|---|
| `list_sessions`, `search_sessions`, `get_session` | Find a report and read its pins. The tools call a report a session. |
| `get_pin`, `get_pins`, `search_pins` | Read a pin's note, element and screenshot. If diagnostics were turned on for the site, also its console errors, failed requests, recent user actions and replay. |
| `download_attachment` | Read a file attached to a pin. |
| `set_pin_status`, `set_session_status` | Mark a pin or a report open, resolved or dismissed, with an optional note. These are the only tools that change anything. |
| `whoami` | Show which Disbug agent and team the server is signed in as. |
| `inspect_local_report` | Read a report file that was downloaded to your disk. |

For what the extension captures and how it is stored, see the [privacy policy](https://disbug.io/privacy-policy/).

## Links

- Website: <https://disbug.io>
- Setup guide: <https://disbug.io/docs/connect-a-coding-agent-and-watch-for-reports-87cb32a4>
- Source and issues: <https://github.com/disbug-io/disbug-cli>
- License: MIT
