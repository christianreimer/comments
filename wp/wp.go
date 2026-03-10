package wp

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

// Comment represents a single WordPress comment from the REST API.
type Comment struct {
	ID        int    `json:"id"`
	Post      int    `json:"post"`
	Parent    int    `json:"parent"`
	Date      string `json:"date"`
	DateGMT   string `json:"date_gmt"`
	Author    string `json:"author"`
	AuthorURL string `json:"author_url,omitempty"`
	AvatarURL string `json:"avatar_url,omitempty"`
	Link      string `json:"link,omitempty"`
	Content   string `json:"content"`
}

// FetchResult holds comments plus metadata from the API response.
type FetchResult struct {
	Comments []Comment `json:"comments"`
	Total    int       `json:"total"`
}

// FetchOptions configures a comment fetch request.
type FetchOptions struct {
	PostID int // 0 means all posts
	Limit  int // capped at 100
}

type apiComment struct {
	ID               int               `json:"id"`
	Post             int               `json:"post"`
	Parent           int               `json:"parent"`
	Date             string            `json:"date"`
	DateGMT          string            `json:"date_gmt"`
	Author           int               `json:"author"`
	AuthorName       string            `json:"author_name"`
	AuthorURL        string            `json:"author_url"`
	AuthorAvatarURLs map[string]string `json:"author_avatar_urls"`
	Link             string            `json:"link"`
	Content          struct {
		Rendered string `json:"rendered"`
	} `json:"content"`
}

var tagRe = regexp.MustCompile(`<[^>]*>`)

func stripHTML(s string) string {
	s = tagRe.ReplaceAllString(s, "")
	return strings.TrimSpace(html.UnescapeString(s))
}

func bestAvatar(urls map[string]string) string {
	for _, size := range []string{"96", "48", "24"} {
		if u, ok := urls[size]; ok && u != "" {
			return u
		}
	}
	return ""
}

// FetchComments retrieves comments from a WordPress site's REST API.
// apiRoot is the full base URL (e.g. "https://example.com/wp-json/").
func FetchComments(ctx context.Context, apiRoot string, opts FetchOptions) (*FetchResult, error) {
	limit := opts.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	endpoint := strings.TrimRight(apiRoot, "/") + "/wp/v2/comments?per_page=" + strconv.Itoa(limit)
	if opts.PostID > 0 {
		endpoint += "&post=" + strconv.Itoa(opts.PostID)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("API returned %d: %s", resp.StatusCode, string(body))
	}

	var raw []apiComment
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	total := 0
	if h := resp.Header.Get("X-WP-Total"); h != "" {
		total, _ = strconv.Atoi(h)
	}

	comments := make([]Comment, len(raw))
	for i, r := range raw {
		comments[i] = Comment{
			ID:        r.ID,
			Post:      r.Post,
			Parent:    r.Parent,
			Date:      r.Date,
			DateGMT:   r.DateGMT,
			Author:    r.AuthorName,
			AuthorURL: r.AuthorURL,
			AvatarURL: bestAvatar(r.AuthorAvatarURLs),
			Link:      r.Link,
			Content:   stripHTML(r.Content.Rendered),
		}
	}

	return &FetchResult{Comments: comments, Total: total}, nil
}
