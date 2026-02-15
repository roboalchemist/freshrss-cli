# FreshRSS CLI Command Reference

## Global Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--json` | `-j` | JSON output |
| `--plaintext` | `-p` | Tab-separated output for piping |
| `--no-color` | | Disable colored output |
| `--debug` | | Verbose logging to stderr |
| `--fields` | | Comma-separated fields for JSON output |
| `--jq` | | JQ expression to filter JSON output |

## Commands

### `freshrss auth`
Configure authentication interactively or with flags.

| Flag | Description |
|------|-------------|
| `--url` | FreshRSS instance URL |
| `--user` | Username |
| `--password` | API password |

### `freshrss feeds list`
List all feed subscriptions. Output: ID, TITLE, CATEGORY, URL.

### `freshrss feeds add <url>`
Subscribe to a feed.

| Flag | Short | Description |
|------|-------|-------------|
| `--title` | `-t` | Custom title |
| `--category` | `-c` | Assign to category |

### `freshrss feeds remove <feed-id>`
Unsubscribe from a feed.

### `freshrss feeds update <feed-id>`
Edit feed metadata.

| Flag | Short | Description |
|------|-------|-------------|
| `--title` | `-t` | New title |
| `--category` | `-c` | New category |

### `freshrss articles list`
List articles (default: unread).

| Flag | Short | Description |
|------|-------|-------------|
| `--feed` | `-f` | Filter by feed ID |
| `--category` | `-c` | Filter by category |
| `--starred` | | Only starred |
| `--read` | | Include read articles |
| `--all` | | All articles |
| `--limit` | `-n` | Max results (default 20) |
| `--continuation` | | Pagination token |

### `freshrss articles search <query>`
Search articles by keyword.

| Flag | Short | Description |
|------|-------|-------------|
| `--limit` | `-n` | Max results (default 20) |

### `freshrss articles read <item-id>`
Mark article as read.

### `freshrss articles unread <item-id>`
Mark article as unread.

### `freshrss articles star <item-id>`
Star/save an article.

### `freshrss articles unstar <item-id>`
Remove star from article.

### `freshrss articles view <item-id>`
Display article content.

| Flag | Description |
|------|-------------|
| `--raw` | Show raw HTML |

### `freshrss categories list`
List all categories/labels.

### `freshrss status`
Show unread counts per feed.

### `freshrss mark-read`
Bulk mark articles as read. Requires one of: `--feed`, `--category`, or `--all`.

| Flag | Description |
|------|-------------|
| `--feed` | Mark entire feed as read |
| `--category` | Mark entire category as read |
| `--all` | Mark everything as read |
| `--before` | Only before timestamp |

### `freshrss docs`
Print embedded README.

### `freshrss skill print`
Print embedded SKILL.md.

### `freshrss skill add`
Install skill to `~/.claude/skills/freshrss-cli/`.

### `freshrss completion [bash|zsh|fish|powershell]`
Generate shell completion scripts.

## API Endpoints

| Command | Endpoint | Method |
|---------|----------|--------|
| `feeds list` | `/reader/api/0/subscription/list` | GET |
| `feeds add` | `/reader/api/0/subscription/edit` | POST |
| `feeds remove` | `/reader/api/0/subscription/edit` | POST |
| `feeds update` | `/reader/api/0/subscription/edit` | POST |
| `articles list` | `/reader/api/0/stream/contents/<stream>` | GET |
| `articles search` | `/reader/api/0/stream/contents/<reading-list>?s=<query>` | GET |
| `articles read/unread/star/unstar` | `/reader/api/0/edit-tag` | POST |
| `articles view` | `/reader/api/0/stream/items/contents` | POST |
| `categories list` | `/reader/api/0/tag/list` | GET |
| `status` | `/reader/api/0/unread-count` | GET |
| `mark-read` | `/reader/api/0/mark-all-as-read` | POST |
