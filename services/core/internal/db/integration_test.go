//go:build integration

package db

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestMigrationsAndRideCRUD(t *testing.T) {
	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("velotrack_test"),
		postgres.WithUsername("velotrack"),
		postgres.WithPassword("velotrack"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(30*time.Second),
		),
	)
	if err != nil {
		t.Fatalf("start postgres container: %v", err)
	}
	t.Cleanup(func() { _ = pgContainer.Terminate(ctx) })

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("connection string: %v", err)
	}

	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := RunMigrations(ctx, pool); err != nil {
		t.Fatalf("RunMigrations() first run: %v", err)
	}
	// Running migrations a second time must be idempotent.
	if err := RunMigrations(ctx, pool); err != nil {
		t.Fatalf("RunMigrations() second run: %v", err)
	}

	q := New(pool)
	id := uuid.New()
	created, err := q.CreateRide(ctx, CreateRideParams{
		ID:              id,
		Title:           "Integration Test Loop",
		ActivityType:    "cycling",
		DeviceName:      "OnePlus Watch 2",
		StartedAt:       time.Now().UTC().Truncate(time.Second),
		GpxObjectKey:    "rides/" + id.String() + ".gpx",
		DistanceKm:      24.8,
		MovingTimeSec:   3100,
		ElapsedTimeSec:  3250,
		ElevationGainM:  215.0,
		ElevationLossM:  210.0,
		AvgSpeedKmh:     28.8,
		MaxSpeedKmh:     44.2,
		KmSplits:        []byte("[]"),
		SimplifiedRoute: []byte("[]"),
		Climbs:          []byte("[]"),
		SensorSummary:   []byte("{}"),
	})
	if err != nil {
		t.Fatalf("CreateRide(): %v", err)
	}

	fetched, err := q.GetRide(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetRide(): %v", err)
	}
	if fetched.Title != "Integration Test Loop" || fetched.DistanceKm != 24.8 {
		t.Fatalf("unexpected ride row: %+v", fetched)
	}
}
