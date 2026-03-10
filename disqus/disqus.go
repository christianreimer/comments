package disqus

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Comment represents a single Disqus comment.
type Comment struct {
	ID          string    `json:"id"`
	Forum       string    `json:"forum"`
	ThreadID    string    `json:"thread_id"`
	ThreadTitle string    `json:"thread_title,omitempty"`
	ThreadLink  string    `json:"thread_link,omitempty"`
	Parent      int       `json:"parent"`
	Message     string    `json:"message"`
	CreatedAt   time.Time `json:"created_at"`
	Likes       int       `json:"likes"`
	Dislikes    int       `json:"dislikes"`
	IsEdited    bool      `json:"is_edited"`
	Author      Author    `json:"author"`
}

// Author represents a Disqus comment author.
type Author struct {
	Name        string `json:"name"`
	Username    string `json:"username,omitempty"`
	ProfileURL  string `json:"profile_url,omitempty"`
	AvatarURL   string `json:"avatar_url,omitempty"`
	IsAnonymous bool   `json:"is_anonymous"`
}

// UserDetails represents a Disqus user profile.
type UserDetails struct {
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	Username           string  `json:"username"`
	About              string  `json:"about,omitempty"`
	URL                string  `json:"url,omitempty"`
	ProfileURL         string  `json:"profile_url"`
	Location           string  `json:"location,omitempty"`
	JoinedAt           string  `json:"joined_at"`
	IsAnonymous        bool    `json:"is_anonymous"`
	IsPrivate          bool    `json:"is_private"`
	IsPowerContributor bool    `json:"is_power_contributor"`
	Reputation         float64 `json:"reputation"`
	ReputationLabel    string  `json:"reputation_label"`
	NumPosts           int     `json:"num_posts"`
	NumFollowers       int     `json:"num_followers"`
	NumFollowing       int     `json:"num_following"`
	NumForumsFollowing int     `json:"num_forums_following"`
	NumLikesReceived   int     `json:"num_likes_received"`
	AvatarURL          string  `json:"avatar_url,omitempty"`
}

// FetchResult holds a set of comments plus a total count.
type FetchResult struct {
	Comments []Comment `json:"comments"`
	Total    int       `json:"total"`
}

// Client holds configuration for Disqus API calls.
type Client struct {
	APIKey     string
	HTTPClient *http.Client // optional, defaults to http.DefaultClient
}

func (c *Client) httpClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return http.DefaultClient
}

// internal API types

type apiResponse struct {
	Code     int          `json:"code"`
	Response []apiComment `json:"response"`
	Cursor   struct {
		HasNext bool   `json:"hasNext"`
		Next    string `json:"next"`
		Total   int    `json:"total"`
	} `json:"cursor"`
}

type apiThread struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Link  string `json:"link"`
}

type apiComment struct {
	ID        string          `json:"id"`
	Forum     string          `json:"forum"`
	Thread    json.RawMessage `json:"thread"`
	Parent    int             `json:"parent"`
	Message   string          `json:"message"`
	CreatedAt string          `json:"createdAt"`
	Likes     int             `json:"likes"`
	Dislikes  int             `json:"dislikes"`
	IsEdited  bool            `json:"isEdited"`
	Author    struct {
		Name       string `json:"name"`
		Username   string `json:"username"`
		ProfileURL string `json:"profileUrl"`
		Avatar     struct {
			Small struct {
				Permalink string `json:"permalink"`
			} `json:"small"`
			Large struct {
				Permalink string `json:"permalink"`
			} `json:"large"`
		} `json:"avatar"`
		IsAnonymous bool `json:"isAnonymous"`
	} `json:"author"`
}

type apiUserDetails struct {
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	Username           string  `json:"username"`
	About              string  `json:"about"`
	URL                string  `json:"url"`
	ProfileURL         string  `json:"profileUrl"`
	Location           string  `json:"location"`
	JoinedAt           string  `json:"joinedAt"`
	IsAnonymous        bool    `json:"isAnonymous"`
	IsPrivate          bool    `json:"isPrivate"`
	IsPowerContributor bool    `json:"isPowerContributor"`
	Reputation         float64 `json:"reputation"`
	ReputationLabel    string  `json:"reputationLabel"`
	NumPosts           int     `json:"numPosts"`
	NumFollowers       int     `json:"numFollowers"`
	NumFollowing       int     `json:"numFollowing"`
	NumForumsFollowing int     `json:"numForumsFollowing"`
	NumLikesReceived   int     `json:"numLikesReceived"`
	Avatar             struct {
		Small struct {
			Permalink string `json:"permalink"`
		} `json:"small"`
		Large struct {
			Permalink string `json:"permalink"`
		} `json:"large"`
		Permalink string `json:"permalink"`
	} `json:"avatar"`
}

var tagRe = regexp.MustCompile(`<[^>]*>`)

func stripHTML(s string) string {
	s = tagRe.ReplaceAllString(s, "")
	return strings.TrimSpace(html.UnescapeString(s))
}

func parseThreadField(raw json.RawMessage) (id, title, link string) {
	if err := json.Unmarshal(raw, &id); err == nil {
		return id, "", ""
	}
	var t apiThread
	if err := json.Unmarshal(raw, &t); err == nil {
		return t.ID, t.Title, t.Link
	}
	return "", "", ""
}

func parseCreatedAt(s string) time.Time {
	t, err := time.Parse("2006-01-02T15:04:05", s)
	if err != nil {
		return time.Time{}
	}
	return t.UTC()
}

func convertComment(ac apiComment) Comment {
	threadID, threadTitle, threadLink := parseThreadField(ac.Thread)
	avatarURL := ac.Author.Avatar.Small.Permalink
	if avatarURL == "" {
		avatarURL = ac.Author.Avatar.Large.Permalink
	}
	return Comment{
		ID:          ac.ID,
		Forum:       ac.Forum,
		ThreadID:    threadID,
		ThreadTitle: threadTitle,
		ThreadLink:  threadLink,
		Parent:      ac.Parent,
		Message:     stripHTML(ac.Message),
		CreatedAt:   parseCreatedAt(ac.CreatedAt),
		Likes:       ac.Likes,
		Dislikes:    ac.Dislikes,
		IsEdited:    ac.IsEdited,
		Author: Author{
			Name:        ac.Author.Name,
			Username:    ac.Author.Username,
			ProfileURL:  ac.Author.ProfileURL,
			AvatarURL:   avatarURL,
			IsAnonymous: ac.Author.IsAnonymous,
		},
	}
}

func convertComments(raw []apiComment) []Comment {
	out := make([]Comment, len(raw))
	for i, ac := range raw {
		out[i] = convertComment(ac)
	}
	return out
}

func capLimit(limit int) int {
	if limit <= 0 {
		limit = 25
	}
	if limit > 100 {
		limit = 100
	}
	return limit
}

func (c *Client) doGet(ctx context.Context, endpoint string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	return c.httpClient().Do(req)
}

func decodeResponse(resp *http.Response) (*apiResponse, error) {
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("API returned %d: %s", resp.StatusCode, string(body))
	}
	var result apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}
	if result.Code != 0 {
		return nil, fmt.Errorf("Disqus API error code %d", result.Code)
	}
	return &result, nil
}

// ForumComments fetches a single page of comments for a forum.
func (c *Client) ForumComments(ctx context.Context, shortname string, limit int) (*FetchResult, error) {
	limit = capLimit(limit)
	params := url.Values{
		"api_key": {c.APIKey},
		"forum":   {shortname},
		"limit":   {strconv.Itoa(limit)},
		"order":   {"desc"},
		"related": {"thread"},
		"include": {"approved"},
	}
	endpoint := "https://disqus.com/api/3.0/forums/listPosts.json?" + params.Encode()

	resp, err := c.doGet(ctx, endpoint)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	result, err := decodeResponse(resp)
	if err != nil {
		return nil, err
	}

	return &FetchResult{
		Comments: convertComments(result.Response),
		Total:    result.Cursor.Total,
	}, nil
}

// ThreadComments fetches all comments for a thread, paginating automatically.
func (c *Client) ThreadComments(ctx context.Context, threadID string, pageSize int) (*FetchResult, error) {
	pageSize = capLimit(pageSize)
	var all []Comment
	cursor := ""
	total := 0

	for {
		params := url.Values{
			"api_key": {c.APIKey},
			"thread":  {threadID},
			"limit":   {strconv.Itoa(pageSize)},
			"order":   {"asc"},
			"include": {"approved"},
		}
		if cursor != "" {
			params.Set("cursor", cursor)
		}
		endpoint := "https://disqus.com/api/3.0/threads/listPosts.json?" + params.Encode()

		resp, err := c.doGet(ctx, endpoint)
		if err != nil {
			return nil, fmt.Errorf("API request failed: %w", err)
		}

		result, err := decodeResponse(resp)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}

		if total == 0 {
			total = result.Cursor.Total
		}
		all = append(all, convertComments(result.Response)...)

		if !result.Cursor.HasNext {
			break
		}
		cursor = result.Cursor.Next
	}

	return &FetchResult{Comments: all, Total: total}, nil
}

// UserComments fetches all comments by a user, paginating automatically.
func (c *Client) UserComments(ctx context.Context, username string, pageSize int) (*FetchResult, error) {
	pageSize = capLimit(pageSize)
	var all []Comment
	cursor := ""
	total := 0

	for {
		params := url.Values{
			"api_key": {c.APIKey},
			"limit":   {strconv.Itoa(pageSize)},
			"order":   {"desc"},
			"related": {"thread"},
			"include": {"approved"},
		}
		if cursor != "" {
			params.Set("cursor", cursor)
		}
		// Disqus uses "user:username" as a literal query param key for username lookups.
		// url.Values would percent-encode the colon, so we append it manually.
		endpoint := "https://disqus.com/api/3.0/users/listPosts.json?" + params.Encode() +
			"&user:username=" + url.QueryEscape(username)

		resp, err := c.doGet(ctx, endpoint)
		if err != nil {
			return nil, fmt.Errorf("API request failed: %w", err)
		}

		result, err := decodeResponse(resp)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}

		if total == 0 {
			total = result.Cursor.Total
		}
		all = append(all, convertComments(result.Response)...)

		if !result.Cursor.HasNext {
			break
		}
		cursor = result.Cursor.Next
	}

	return &FetchResult{Comments: all, Total: total}, nil
}

// UserInfo fetches profile details for a user by username.
func (c *Client) UserInfo(ctx context.Context, username string) (*UserDetails, error) {
	params := url.Values{
		"api_key": {c.APIKey},
	}
	endpoint := "https://disqus.com/api/3.0/users/details.json?" + params.Encode() +
		"&user:username=" + url.QueryEscape(username)

	resp, err := c.doGet(ctx, endpoint)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("API returned %d: %s", resp.StatusCode, string(body))
	}

	var result struct {
		Code     int            `json:"code"`
		Response apiUserDetails `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}
	if result.Code != 0 {
		return nil, fmt.Errorf("Disqus API error code %d", result.Code)
	}

	u := result.Response
	avatarURL := u.Avatar.Permalink
	if avatarURL == "" {
		avatarURL = u.Avatar.Large.Permalink
	}

	return &UserDetails{
		ID:                 u.ID,
		Name:               u.Name,
		Username:           u.Username,
		About:              stripHTML(u.About),
		URL:                u.URL,
		ProfileURL:         u.ProfileURL,
		Location:           u.Location,
		JoinedAt:           u.JoinedAt,
		IsAnonymous:        u.IsAnonymous,
		IsPrivate:          u.IsPrivate,
		IsPowerContributor: u.IsPowerContributor,
		Reputation:         u.Reputation,
		ReputationLabel:    u.ReputationLabel,
		NumPosts:           u.NumPosts,
		NumFollowers:       u.NumFollowers,
		NumFollowing:       u.NumFollowing,
		NumForumsFollowing: u.NumForumsFollowing,
		NumLikesReceived:   u.NumLikesReceived,
		AvatarURL:          avatarURL,
	}, nil
}
