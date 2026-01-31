package migrate

import (
	"strconv"

	"github.com/jmanero/collectable/pkg/database/migrations"
	"github.com/spf13/cobra"
)

// CLI root for migrate sub-commands
var CLI = cobra.Command{
	Use: "migrate",
}

var force bool

func init() {
	CLI.PersistentFlags().BoolVar(&force, "force", false, "Force migration operation")

	CLI.AddCommand(&cobra.Command{
		Use:  "to VERSION [--force]",
		Args: cobra.ExactArgs(1),
		RunE: To,
	})

	CLI.AddCommand(&cobra.Command{
		Use:  "up",
		Args: cobra.NoArgs,
		RunE: Up,
	})

	CLI.AddCommand(&cobra.Command{
		Use:  "down",
		Args: cobra.NoArgs,
		RunE: Down,
	})

	CLI.AddCommand(&cobra.Command{
		Use:  "drop",
		Args: cobra.NoArgs,
		RunE: Drop,
	})
}

// To migrates to a specific schema version
func To(cmd *cobra.Command, args []string) error {
	version, err := strconv.ParseUint(args[0], 10, 64)
	if err != nil {
		return err
	}

	return migrations.To(cmd.Context(), uint(version), force)
}

// Up migrates to the latest schema version included in the build
func Up(cmd *cobra.Command, args []string) error {
	return migrations.Up(cmd.Context())
}

// Down runs each down migration from the current schema version
func Down(cmd *cobra.Command, args []string) error {
	return migrations.Down(cmd.Context())
}

// Drop removes all tables in the target database (and schema for postgres)
func Drop(cmd *cobra.Command, args []string) error {
	return migrations.Drop(cmd.Context())
}
