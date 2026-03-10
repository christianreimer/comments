package cmd

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/spf13/cobra"

	"github.com/christianreimer/comments/disqus"
)

var disqusAPIKey string

var disqusCmd = &cobra.Command{
	Use:   "disqus",
	Short: "Disqus comment commands",
}

var disqusSitesCmd = &cobra.Command{
	Use:   "sites",
	Short: "List Disqus sites from the database",
	RunE:  runDisqusSites,
}

var (
	disqusLimit       int
	disqusUserLimit   int
	disqusThreadLimit int
)

var disqusFetchCmd = &cobra.Command{
	Use:   "fetch [shortname]",
	Short: "Fetch comments from a Disqus forum via the API",
	Long: `Fetches comments from a Disqus forum using the public API.
Requires a Disqus API key via --api-key or DISQUS_API_KEY env var.`,
	Args: cobra.ExactArgs(1),
	RunE: runDisqusFetch,
}

var disqusThreadCmd = &cobra.Command{
	Use:   "thread [thread-id]",
	Short: "Fetch all comments for a Disqus thread",
	Args:  cobra.ExactArgs(1),
	RunE:  runDisqusThread,
}

var disqusUserCmd = &cobra.Command{
	Use:   "user [username]",
	Short: "Fetch all comments by a Disqus user",
	Long: `Fetches comments by a Disqus user using the public API.
Pass the username (e.g. "disqus_FoDWRwVOLS") as shown in profile URLs.
Requires a Disqus API key via --api-key or DISQUS_API_KEY env var.`,
	Args: cobra.ExactArgs(1),
	RunE: runDisqusUser,
}

var disqusUserInfoCmd = &cobra.Command{
	Use:   "userinfo [username]",
	Short: "Show profile details for a Disqus user",
	Args:  cobra.ExactArgs(1),
	RunE:  runDisqusUserInfo,
}

func init() {
	disqusCmd.PersistentFlags().StringVar(&disqusAPIKey, "api-key", "", "Disqus API key (or set DISQUS_API_KEY)")
	disqusFetchCmd.Flags().IntVar(&disqusLimit, "limit", 25, "max number of comments to fetch (max 100)")
	disqusThreadCmd.Flags().IntVar(&disqusThreadLimit, "limit", 100, "max number of comments per page (max 100)")
	disqusUserCmd.Flags().IntVar(&disqusUserLimit, "limit", 100, "max number of comments per page (max 100)")
	disqusCmd.AddCommand(disqusSitesCmd)
	disqusCmd.AddCommand(disqusFetchCmd)
	disqusCmd.AddCommand(disqusThreadCmd)
	disqusCmd.AddCommand(disqusUserCmd)
	disqusCmd.AddCommand(disqusUserInfoCmd)
	rootCmd.AddCommand(disqusCmd)
}

func newDisqusClient() (*disqus.Client, error) {
	key := disqusAPIKey
	if key == "" {
		key = os.Getenv("DISQUS_API_KEY")
	}
	if key == "" {
		return nil, fmt.Errorf("Disqus API key required: use --api-key or set DISQUS_API_KEY")
	}
	return &disqus.Client{APIKey: key}, nil
}

type disqusSiteRow struct {
	Domain    string `json:"domain"`
	Hostname  string `json:"hostname"`
	Shortname string `json:"shortname"`
}

func runDisqusSites(cmd *cobra.Command, args []string) error {
	db, err := sql.Open("sqlite3", dbPath+"?mode=ro")
	if err != nil {
		return err
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT domain, hostname, disqus_shortname
		FROM disqus_candidates
		ORDER BY domain
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	sites := make([]disqusSiteRow, 0)
	for rows.Next() {
		var s disqusSiteRow
		if err := rows.Scan(&s.Domain, &s.Hostname, &s.Shortname); err != nil {
			return err
		}
		sites = append(sites, s)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	if jsonFlag {
		return printJSON(sites)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "DOMAIN\tHOSTNAME\tSHORTNAME")
	for _, s := range sites {
		fmt.Fprintf(w, "%s\t%s\t%s\n", s.Domain, s.Hostname, s.Shortname)
	}
	return w.Flush()
}

func printDisqusComments(comments []disqus.Comment) {
	for _, c := range comments {
		indent := ""
		if c.Parent > 0 {
			indent = "  "
		}
		fmt.Printf("%s--- Comment %s (thread %s, parent %d) ---\n", indent, c.ID, c.ThreadID, c.Parent)
		if c.ThreadTitle != "" {
			fmt.Printf("%sThread: %s\n", indent, c.ThreadTitle)
		}
		if c.ThreadLink != "" {
			fmt.Printf("%sPage: %s\n", indent, c.ThreadLink)
		}
		name := c.Author.Name
		if c.Author.Username != "" {
			name += " (@" + c.Author.Username + ")"
		}
		fmt.Printf("%sBy: %s | Date: %s\n", indent, name, c.CreatedAt.Format(time.RFC3339))
		if c.Author.ProfileURL != "" {
			fmt.Printf("%sProfile: %s\n", indent, c.Author.ProfileURL)
		}
		if c.Author.AvatarURL != "" {
			fmt.Printf("%sAvatar: %s\n", indent, c.Author.AvatarURL)
		}
		if c.Likes > 0 || c.Dislikes > 0 {
			fmt.Printf("%sLikes: %d | Dislikes: %d\n", indent, c.Likes, c.Dislikes)
		}
		fmt.Printf("%s%s\n\n", indent, c.Message)
	}
}

func runDisqusFetch(cmd *cobra.Command, args []string) error {
	client, err := newDisqusClient()
	if err != nil {
		return err
	}

	result, err := client.ForumComments(context.Background(), args[0], disqusLimit)
	if err != nil {
		return err
	}

	if jsonFlag {
		return printJSON(result)
	}

	fmt.Printf("Total: %d\n", result.Total)
	fmt.Printf("Showing: %d\n\n", len(result.Comments))
	printDisqusComments(result.Comments)
	return nil
}

func runDisqusThread(cmd *cobra.Command, args []string) error {
	client, err := newDisqusClient()
	if err != nil {
		return err
	}

	result, err := client.ThreadComments(context.Background(), args[0], disqusThreadLimit)
	if err != nil {
		return err
	}

	if jsonFlag {
		return printJSON(result)
	}

	fmt.Printf("Total comments in thread %s: %d\n\n", args[0], result.Total)
	printDisqusComments(result.Comments)
	fmt.Printf("--- Fetched %d comments ---\n", len(result.Comments))
	return nil
}

func runDisqusUser(cmd *cobra.Command, args []string) error {
	client, err := newDisqusClient()
	if err != nil {
		return err
	}

	result, err := client.UserComments(context.Background(), args[0], disqusUserLimit)
	if err != nil {
		return err
	}

	if jsonFlag {
		return printJSON(result)
	}

	fmt.Printf("Total comments by @%s: %d\n\n", args[0], result.Total)
	printDisqusComments(result.Comments)
	fmt.Printf("--- Fetched %d comments ---\n", len(result.Comments))
	return nil
}

func runDisqusUserInfo(cmd *cobra.Command, args []string) error {
	client, err := newDisqusClient()
	if err != nil {
		return err
	}

	u, err := client.UserInfo(context.Background(), args[0])
	if err != nil {
		return err
	}

	if jsonFlag {
		return printJSON(u)
	}

	fmt.Printf("Name:           %s\n", u.Name)
	fmt.Printf("Username:       @%s\n", u.Username)
	fmt.Printf("ID:             %s\n", u.ID)
	fmt.Printf("Profile:        %s\n", u.ProfileURL)
	fmt.Printf("Joined:         %s\n", u.JoinedAt)
	if u.About != "" {
		fmt.Printf("About:          %s\n", u.About)
	}
	if u.URL != "" {
		fmt.Printf("Website:        %s\n", u.URL)
	}
	if u.Location != "" {
		fmt.Printf("Location:       %s\n", u.Location)
	}
	fmt.Printf("Reputation:     %.2f (%s)\n", u.Reputation, u.ReputationLabel)
	fmt.Printf("Posts:           %d\n", u.NumPosts)
	fmt.Printf("Likes received: %d\n", u.NumLikesReceived)
	fmt.Printf("Followers:      %d\n", u.NumFollowers)
	fmt.Printf("Following:      %d\n", u.NumFollowing)
	fmt.Printf("Forums:         %d\n", u.NumForumsFollowing)
	if u.AvatarURL != "" {
		fmt.Printf("Avatar:         %s\n", u.AvatarURL)
	}
	fmt.Printf("Anonymous:      %v\n", u.IsAnonymous)
	fmt.Printf("Private:        %v\n", u.IsPrivate)
	if u.IsPowerContributor {
		fmt.Printf("Power contrib:  true\n")
	}

	return nil
}
