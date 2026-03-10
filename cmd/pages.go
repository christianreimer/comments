package cmd

import (
	"database/sql"
	"fmt"
	"os"
	"text/tabwriter"

	_ "github.com/mattn/go-sqlite3"
	"github.com/spf13/cobra"
)

var wpPagesCmd = &cobra.Command{
	Use:   "pages [domain]",
	Short: "List known pages with comments for a domain",
	Args:  cobra.ExactArgs(1),
	RunE:  runWPPages,
}

func init() {
	wpCmd.AddCommand(wpPagesCmd)
}

type wpPageRow struct {
	PostID   int    `json:"post_id"`
	URL      string `json:"url"`
	Title    string `json:"title"`
	Comments int    `json:"comments"`
}

func runWPPages(cmd *cobra.Command, args []string) error {
	domain := args[0]

	db, err := sql.Open("sqlite3", dbPath+"?mode=ro")
	if err != nil {
		return err
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT post_id, url, title, comment_count_in_sample
		FROM pages
		WHERE domain = ?
		ORDER BY comment_count_in_sample DESC
	`, domain)
	if err != nil {
		return err
	}
	defer rows.Close()

	pages := make([]wpPageRow, 0)
	for rows.Next() {
		var p wpPageRow
		if err := rows.Scan(&p.PostID, &p.URL, &p.Title, &p.Comments); err != nil {
			return err
		}
		pages = append(pages, p)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	if jsonFlag {
		return printJSON(pages)
	}

	if len(pages) == 0 {
		fmt.Fprintf(os.Stderr, "no pages found for domain %q\n", domain)
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "POST ID\tTITLE\tCOMMENTS\tURL")
	for _, p := range pages {
		fmt.Fprintf(w, "%d\t%s\t%d\t%s\n", p.PostID, p.Title, p.Comments, p.URL)
	}
	return w.Flush()
}
