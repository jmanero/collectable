package test

import (
	"context"
	"fmt"
	"math/rand"

	"github.com/jackc/pgx/v5"
	"github.com/jmanero/collectable/pkg/app"
	"github.com/jmanero/collectable/pkg/database"
	"github.com/jmanero/collectable/pkg/database/model"
)

type GeneratorOptions struct {
	Depth   int32
	Breadth int32
}

func Generate(ctx context.Context, opts GeneratorOptions) (tenant app.Identifier, err error) {
	tx, err := database.Begin(ctx, pgx.TxOptions{
		IsoLevel:       pgx.RepeatableRead,
		AccessMode:     pgx.ReadWrite,
		DeferrableMode: pgx.NotDeferrable})

	if err != nil {
		return
	}
	defer tx.Rollback(ctx)

	queries := model.New(tx)

	// Create a tenant
	tenant = app.GenerateID()
	err = queries.CreateTenant(ctx, model.CreateTenantParams{ID: tenant.Int64(), Name: "generator-test"})
	if err != nil {
		return
	}

	fmt.Println("Tenant", tenant)

	typeid := app.GenerateID()
	err = queries.CreateObjectType(ctx, model.CreateObjectTypeParams{ID: typeid.Int64(), TenantID: tenant.Int64(), Name: "generator-test", Icon: "question"})
	if err != nil {
		return
	}

	fmt.Println("ObjectType", typeid)

	// Generate root objects
	for count := int32(0); count < opts.Breadth; count++ {
		id := app.GenerateID()
		err = queries.CreateObject(ctx, model.CreateObjectParams{ID: id.Int64(), TenantID: tenant.Int64(), TypeID: typeid.Int64(), Name: "test"})
		if err != nil {
			return
		}

		fmt.Println("Object", "root <-", id)
		err = GenerateChildren(ctx, queries, tenant, id, typeid, opts)
		if err != nil {
			return
		}
	}

	return tenant, tx.Commit(ctx)
}

func GenerateChildren(ctx context.Context, queries *model.Queries, tenant, parent, typeid app.Identifier, opts GeneratorOptions) (err error) {
	if opts.Depth <= 0 {
		return
	}

	for count := rand.Int31n(opts.Breadth); count > 0; count-- {
		id := app.GenerateID()
		opts := opts

		err = queries.CreateObject(ctx, model.CreateObjectParams{ID: id.Int64(), TenantID: tenant.Int64(), ParentID: parent.Int8t(), TypeID: typeid.Int64(), Name: "test"})
		if err != nil {
			return
		}

		fmt.Println("Object", parent, "<-", id)
		opts.Depth = rand.Int31n(opts.Depth) - 1

		err = GenerateChildren(ctx, queries, tenant, id, typeid, opts)
		if err != nil {
			return
		}
	}

	return
}
