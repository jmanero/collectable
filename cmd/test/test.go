package test

import (
	"fmt"
	"strings"

	"github.com/jmanero/collectable/pkg/app"
	"github.com/jmanero/collectable/pkg/database"
	"github.com/jmanero/collectable/pkg/database/model"
	"github.com/jmanero/collectable/pkg/database/test"
	"github.com/spf13/cobra"
)

var CLI = cobra.Command{
	Use: "test",
}

var opts test.GeneratorOptions

func init() {
	CLI.PersistentFlags().Int32Var(&opts.Breadth, "breadth", 4, "Object tree breadth")
	CLI.PersistentFlags().Int32Var(&opts.Depth, "depth", 4, "Object tree depth")

	CLI.AddCommand(&cobra.Command{
		Use:  "generate",
		RunE: Generate,
	})

	CLI.AddCommand(&cobra.Command{
		Use:  "ancestors OBJECT",
		Args: cobra.ExactArgs(1),
		RunE: Ancestors,
	})

	CLI.AddCommand(&cobra.Command{
		Use:  "descendants OBJECT",
		Args: cobra.ExactArgs(1),
		RunE: Descendants,
	})
}

func Generate(cmd *cobra.Command, args []string) (err error) {
	conn, err := database.Open(cmd.Context())
	if err != nil {
		return
	}

	defer conn.Close(cmd.Context())

	_, err = test.Generate(cmd.Context(), opts)
	return
}

func Ancestors(cmd *cobra.Command, args []string) (err error) {
	object, err := app.ParseID(args[0])
	if err != nil {
		return
	}

	conn, err := database.Open(cmd.Context())
	if err != nil {
		return
	}

	defer conn.Close(cmd.Context())

	queries := model.New(conn)
	objects, err := queries.GetObjectAncestors(cmd.Context(), object.Int64())
	if err != nil {
		return
	}

	for _, object := range objects {
		id := app.NewID(object.ID)
		parent := app.NewID(object.ParentID.Int64)

		fmt.Println(id, "->", parent)
	}

	return
}

func Descendants(cmd *cobra.Command, args []string) (err error) {
	object, err := app.ParseID(args[0])
	if err != nil {
		return
	}

	conn, err := database.Open(cmd.Context())
	if err != nil {
		return
	}

	defer conn.Close(cmd.Context())

	queries := model.New(conn)
	objects, err := queries.GetObjectDescendants(cmd.Context(), object.Int64())
	if err != nil {
		return
	}

	for _, object := range objects {
		id := app.NewID(object.ID)
		parent := app.NewID(object.ParentID.Int64)

		fmt.Println(strings.Repeat("  ", int(object.Depth)), id, "->", parent)
	}

	return
}
