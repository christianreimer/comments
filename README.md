# comments

A CLI tool and Go library for fetching comments from WordPress and Disqus sites discovered by [commentcrawl](https://github.com/christianreimer/commentcrawl).

## Install

```
go install github.com/christianreimer/comments@latest
```

Or build from source:

```
git clone https://github.com/christianreimer/comments.git
cd comments
go build -o comments .
```

## CLI Usage

All commands accept the following global flags:

- `--db <path>` — path to the commentcrawl database (defaults to `commentcrawl.db`)
- `--json` — output in JSON format

### WordPress

```bash
# List sites with comment endpoints
comments wp sites

# List known pages for a domain
comments wp pages turnulsfatului.ro

# Fetch comments from a site
comments wp fetch turnulsfatului.ro

# Fetch comments for a specific post
comments wp fetch --post 440891 --limit 50 turnulsfatului.ro
```

### Disqus

Disqus commands require an API key, provided via `--api-key` or the `DISQUS_API_KEY` environment variable.

```bash
# List Disqus sites from the database
comments disqus sites

# Fetch recent comments from a forum
comments disqus fetch --limit 25 royalcaribbeanblog

# Fetch all comments in a thread
comments disqus thread 10933006902

# Fetch all comments by a user
comments disqus user disqus_FoDWRwVOLS

# Show user profile details
comments disqus userinfo disqus_FoDWRwVOLS
```

## Library Usage

The `wp` and `disqus` packages can be imported independently. They have no dependency on SQLite or cobra.

### WordPress

```go
import "github.com/christianreimer/comments/wp"

result, err := wp.FetchComments(ctx, "https://example.com/wp-json/", wp.FetchOptions{
    PostID: 123, // 0 for all posts
    Limit:  50,  // max 100
})
for _, c := range result.Comments {
    fmt.Printf("%s: %s\n", c.Author, c.Content)
}
```

### Disqus

```go
import "github.com/christianreimer/comments/disqus"

client := &disqus.Client{APIKey: "your-api-key"}

// Forum comments (single page)
result, err := client.ForumComments(ctx, "shortname", 25)

// All comments in a thread (auto-paginates)
result, err := client.ThreadComments(ctx, "10933006902", 100)

// All comments by a user (auto-paginates)
result, err := client.UserComments(ctx, "username", 100)

// User profile details
user, err := client.UserInfo(ctx, "username")
```

## Building

```bash
make build    # build the binary
make test     # run tests
make vet      # run go vet
make fmt      # format code
make clean    # remove binary
```

## Database

This tool reads from a SQLite database produced by [commentcrawl](https://github.com/christianreimer/commentcrawl). The database contains discovered WordPress and Disqus sites along with sample page metadata. The CLI uses this to look up API endpoints; the library packages work independently with just a URL or shortname.
