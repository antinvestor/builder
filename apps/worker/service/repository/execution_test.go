package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/pitabwire/frame/v3"
	"github.com/pitabwire/frame/v3/config"
	"github.com/pitabwire/frame/v3/datastore"
	"github.com/pitabwire/frame/v3/frametests"
	"github.com/pitabwire/frame/v3/frametests/definition"
	"github.com/pitabwire/frame/v3/frametests/deps/testpostgres"
	"github.com/pitabwire/frame/v3/security"
	"github.com/pitabwire/util"
	"github.com/stretchr/testify/suite"

	"github.com/antinvestor/builder/apps/worker/service/repository"
)

// RepositorySuite exercises the worker repositories against a real Postgres
// wired through frame's datastore (tenancy binder included), migrated with
// the production migration files.
type RepositorySuite struct {
	frametests.FrameBaseTestSuite

	svc           *frame.Service
	executionRepo repository.ExecutionRepository
	workspaceRepo repository.WorkspaceRepository
}

func TestRepositorySuite(t *testing.T) {
	suite.Run(t, new(RepositorySuite))
}

func (s *RepositorySuite) SetupSuite() {
	s.InitResourceFunc = func(_ context.Context) []definition.TestResource {
		return []definition.TestResource{testpostgres.New()}
	}
	s.FrameBaseTestSuite.SetupSuite()

	ctx := context.Background()
	dsn := s.Resources()[0].GetDS(ctx)

	cfg := config.ConfigurationDefault{
		ServiceName:           "feature_worker_test",
		DatabasePrimaryURL:    []string{string(dsn)},
		DatabaseReplicaURL:    []string{string(dsn)},
		DatabaseMigrationPath: "../../migrations/0001",
	}

	ctx, svc := frame.NewServiceWithContext(ctx, frame.WithConfig(&cfg), frame.WithDatastore())
	s.svc = svc

	dbManager := svc.DatastoreManager()
	s.Require().NoError(repository.Migrate(ctx, dbManager, cfg.GetDatabaseMigrationPath()))

	dbPool := dbManager.GetPool(ctx, datastore.DefaultPoolName)
	s.executionRepo = repository.NewExecutionRepository(ctx, dbPool)
	s.workspaceRepo = repository.NewWorkspaceRepository(ctx, dbPool)
}

func (s *RepositorySuite) TearDownSuite() {
	if s.svc != nil {
		s.svc.Stop(context.Background())
	}
	s.FrameBaseTestSuite.TearDownSuite()
}

// contexts returns the contexts the worker runs under: queue consumers carry
// no claims, while a caller may forward tenant claims.
func (s *RepositorySuite) contexts() map[string]context.Context {
	claims := &security.AuthenticationClaims{
		TenantID:    "test-tenant",
		PartitionID: "test-partition",
	}
	claims.Subject = "test-user"

	return map[string]context.Context{
		"no claims":   context.Background(),
		"with claims": claims.ClaimsToContext(context.Background()),
	}
}

func (s *RepositorySuite) TestExecutionLifecycle() {
	for name, ctx := range s.contexts() {
		s.Run(name, func() {
			exec := &repository.Execution{
				ID:            util.IDString(),
				RepositoryURL: "https://github.com/example/repo",
				Branch:        "main",
				Title:         "Add feature",
				Status:        repository.ExecutionStatusPending,
				RequestedBy:   "tester",
				RequestedAt:   time.Now(),
			}
			s.Require().NoError(s.executionRepo.Create(ctx, exec))

			got, err := s.executionRepo.GetByID(ctx, exec.ID)
			s.Require().NoError(err)
			s.Equal(exec.Title, got.Title)

			s.Require().NoError(s.executionRepo.UpdateStatus(ctx, exec.ID, repository.ExecutionStatusRunning, ""))
			s.Require().NoError(s.executionRepo.IncrementIteration(ctx, exec.ID))
			s.Require().NoError(s.executionRepo.UpdateStatus(ctx, exec.ID, repository.ExecutionStatusFailed, "boom"))

			got, err = s.executionRepo.GetByID(ctx, exec.ID)
			s.Require().NoError(err)
			s.Equal(repository.ExecutionStatusFailed, got.Status)
			s.Equal("boom", got.ErrorMessage)
			s.Equal(1, got.IterationCount)
			s.NotNil(got.StartedAt)
			s.NotNil(got.CompletedAt)

			_, err = s.executionRepo.GetByID(ctx, util.IDString())
			s.Error(err)
		})
	}
}

func (s *RepositorySuite) TestWorkspaceLifecycle() {
	for name, ctx := range s.contexts() {
		s.Run(name, func() {
			ws := &repository.Workspace{
				ExecutionID:   util.IDString(),
				LocalPath:     "/tmp/ws",
				RepositoryURL: "https://github.com/example/repo",
				Branch:        "main",
				CommitSHA:     "abc123",
			}
			s.Require().NoError(s.workspaceRepo.Create(ctx, ws))

			got, err := s.workspaceRepo.GetByExecutionID(ctx, ws.ExecutionID)
			s.Require().NoError(err)
			s.Equal(repository.WorkspaceStatusActive, got.Status)

			s.Require().
				NoError(s.workspaceRepo.UpdateStatus(ctx, ws.ExecutionID, repository.WorkspaceStatusCleanupPending))
			s.Require().NoError(s.workspaceRepo.UpdateLastAccessed(ctx, ws.ExecutionID))

			pending, err := s.workspaceRepo.ListByStatus(ctx, repository.WorkspaceStatusCleanupPending)
			s.Require().NoError(err)
			s.Contains(executionIDs(pending), ws.ExecutionID)

			all, err := s.workspaceRepo.ListAll(ctx)
			s.Require().NoError(err)
			s.Contains(executionIDs(all), ws.ExecutionID)

			s.Require().NoError(s.workspaceRepo.Delete(ctx, ws.ExecutionID))
			_, err = s.workspaceRepo.GetByExecutionID(ctx, ws.ExecutionID)
			s.Error(err)
		})
	}
}

func executionIDs(items []*repository.Workspace) []string {
	ids := make([]string, 0, len(items))
	for _, w := range items {
		ids = append(ids, w.ExecutionID)
	}
	return ids
}
