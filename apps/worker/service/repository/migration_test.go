package repository_test

import (
	"context"

	"github.com/pitabwire/frame/v3"
	"github.com/pitabwire/frame/v3/config"
	"github.com/pitabwire/frame/v3/datastore"
	"github.com/pitabwire/util"
	"gorm.io/gorm"

	"github.com/antinvestor/builder/apps/worker/service/repository"
)

// legacyMigrationsPath holds the 0001 layout as it was before the
// up.sql/down.sql rename (copied verbatim from main).
const legacyMigrationsPath = "testdata/legacy_0001"

// TestMigrateUpgradesLegacyState covers a database where the old 0001 layout
// ran: frame's migrator recorded string:up.sql and string:down.sql, and the
// stale down.sql stayed pending after it failed. Migrating with the current
// files must retire those rows, not run DROP TABLE executions.
func (s *RepositorySuite) TestMigrateUpgradesLegacyState() {
	ctx := context.Background()

	dsn, cleanup, err := s.Resources()[0].GetRandomisedDS(ctx, util.RandomAlphaNumericString(8))
	s.Require().NoError(err)
	defer cleanup(ctx)

	cfg := config.ConfigurationDefault{
		ServiceName:        "feature_worker_legacy_test",
		DatabasePrimaryURL: []string{string(dsn)},
		DatabaseReplicaURL: []string{string(dsn)},
	}
	ctx, svc := frame.NewServiceWithContext(ctx, frame.WithConfig(&cfg), frame.WithDatastore())
	defer svc.Stop(ctx)
	dbManager := svc.DatastoreManager()
	pool := dbManager.GetPool(ctx, datastore.DefaultPoolName)
	db := func() *gorm.DB { return pool.DB(ctx, false) }

	// The legacy layout fails on its own down.sql, leaving it pending.
	s.Require().Error(repository.Migrate(ctx, dbManager, legacyMigrationsPath))
	s.Require().Equal(int64(1), countMigrations(s, db().Where("name = ? AND applied_at IS NULL", "string:down.sql")))

	s.Require().NoError(repository.Migrate(ctx, dbManager, "../../migrations/0001"))

	s.Zero(countMigrations(s, db().Where("name IN ?", []string{"string:up.sql", "string:down.sql"})))
	s.Zero(countMigrations(s, db().Where("applied_at IS NULL")), "no migration may stay pending")

	var hasTable bool
	s.Require().NoError(db().Raw("SELECT to_regclass('executions') IS NOT NULL").Scan(&hasTable).Error)
	s.True(hasTable, "executions must survive the upgrade")

	// A second run is a no-op.
	s.Require().NoError(repository.Migrate(ctx, dbManager, "../../migrations/0001"))
}

func countMigrations(s *RepositorySuite, q *gorm.DB) int64 {
	var n int64
	s.Require().NoError(q.Table("migrations").Count(&n).Error)
	return n
}
