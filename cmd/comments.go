package cmd

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/spf13/cobra"

	"github.com/christianreimer/comments/wp"
)

var (
	wpPostID int
	wpLimit  int
)

var wpFetchCmd = &cobra.Command{
	Use:   "fetch [domain]",
	Short: "Fetch and display comments from a WordPress site via its REST API",
	Long: `Looks up the API root for the given domain in the commentcrawl database,
then calls the WordPress REST API to retrieve and display comments.

Use --post to filter comments for a specific post ID.`,
	Args: cobra.ExactArgs(1),
	RunE: runWPFetch,
}

func init() {
	wpFetchCmd.Flags().IntVar(&wpPostID, "post", 0, "filter comments by post ID")
	wpFetchCmd.Flags().IntVar(&wpLimit, "limit", 20, "max number of comments to fetch (max 100)")
	wpCmd.AddCommand(wpFetchCmd)
}

func runWPFetch(cmd *cobra.Command, args []string) error {
	domain := args[0]

	db, err := sql.Open("sqlite3", dbPath+"?mode=ro")
	if err != nil {
		return err
	}
	defer db.Close()

	var apiRoot string
	err = db.QueryRow(`
		SELECT api_root FROM results
		WHERE domain = ? AND wp_confirmed = 1 AND comments_endpoint = 1
	`, domain).Scan(&apiRoot)
	if err == sql.ErrNoRows {
		return fmt.Errorf("domain %q not found or has no comment endpoint", domain)
	}
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	result, err := wp.FetchComments(ctx, apiRoot, wp.FetchOptions{
		PostID: wpPostID,
		Limit:  wpLimit,
	})
	if err != nil {
		return err
	}

	if jsonFlag {
		return printJSON(result)
	}

	if result.Total > 0 {
		fmt.Printf("Total comments: %d\n", result.Total)
	}
	fmt.Printf("Showing: %d\n\n", len(result.Comments))

	for _, c := range result.Comments {
		indent := ""
		if c.Parent > 0 {
			indent = "  "
		}
		fmt.Printf("%s--- Comment #%d (post %d, parent %d) ---\n", indent, c.ID, c.Post, c.Parent)
		fmt.Printf("%sBy: %s | Date: %s (GMT: %s)\n", indent, c.Author, c.Date, c.DateGMT)
		if c.AuthorURL != "" {
			fmt.Printf("%sAuthor URL: %s\n", indent, c.AuthorURL)
		}
		if c.Link != "" {
			fmt.Printf("%sLink: %s\n", indent, c.Link)
		}
		if c.AvatarURL != "" {
			fmt.Printf("%sAvatar: %s\n", indent, c.AvatarURL)
		}
		fmt.Printf("%s%s\n\n", indent, c.Content)
	}

	return nil
}
