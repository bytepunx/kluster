package cmd

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/bytepunx/kluster-lib/cluster"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "List all kluster-managed clusters and whether each is complete",
	RunE:  runStatus,
}

func init() {
	rootCmd.AddCommand(statusCmd)
}

func runStatus(cmd *cobra.Command, _ []string) error {
	p, err := resolveProvider()
	if err != nil {
		return err
	}
	c := cluster.NewDefault(p)
	clusters, err := c.Status(cmd.Context())
	if err != nil {
		return err
	}
	if len(clusters) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "No clusters found.")
		return nil
	}
	w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NAME\tRUNNING\tAGE\tSTATE\tMISSING")
	for _, cl := range clusters {
		running := "yes"
		if !cl.Running {
			running = "no"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", cl.Name, running, cl.Age, cl.Completeness, missingText(cl))
	}
	return w.Flush()
}

// missingText lists what an incomplete cluster lacks, or "-".
func missingText(cl cluster.ClusterStatus) string {
	var parts []string
	if len(cl.MissingAddons) > 0 {
		parts = append(parts, "addons: "+strings.Join(cl.MissingAddons, ", "))
	}
	if len(cl.UnconfiguredProfiles) > 0 {
		parts = append(parts, "configure: "+strings.Join(cl.UnconfiguredProfiles, ", "))
	}
	if len(parts) == 0 {
		return "-"
	}
	return strings.Join(parts, "; ")
}
