package cmd

import (
	"database/sql"
	"fmt"
	"os"
	"text/tabwriter"

	_ "github.com/mattn/go-sqlite3"
	"github.com/spf13/cobra"
)

var wpSitesCmd = &cobra.Command{
	Use:   "sites",
	Short: "List WordPress sites with comment endpoints",
	RunE:  runWPSites,
}

func init() {
	wpCmd.AddCommand(wpSitesCmd)
}

type wpSiteRow struct {
	Domain   string `json:"domain"`
	APIRoot  string `json:"api_root"`
	Comments int    `json:"comments"`
}

func runWPSites(cmd *cobra.Command, args []string) error {
	db, err := sql.Open("sqlite3", dbPath+"?mode=ro")
	if err != nil {
		return err
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT r.domain, r.api_root, r.comment_count_hint
		FROM results r
		WHERE r.wp_confirmed = 1 AND r.comments_endpoint = 1
		ORDER BY r.comment_count_hint DESC
	`)
	if err != nil {
		return err
	}
	defer rows.Close()

	sites := make([]wpSiteRow, 0)
	for rows.Next() {
		var s wpSiteRow
		if err := rows.Scan(&s.Domain, &s.APIRoot, &s.Comments); err != nil {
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
	fmt.Fprintln(w, "DOMAIN\tAPI ROOT\tCOMMENTS")
	for _, s := range sites {
		fmt.Fprintf(w, "%s\t%s\t%d\n", s.Domain, s.APIRoot, s.Comments)
	}
	return w.Flush()
}
