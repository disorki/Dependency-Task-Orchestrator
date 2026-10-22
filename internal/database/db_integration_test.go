package database

import (
	"context"
	"errors"
	"os"
	"testing"

	"workflow-engine/internal/dag"

	"github.com/jmoiron/sqlx"
)

// Integration tests run against a real PostgreSQL pointed to by TEST_DB_URL
// and are skipped when it is not set. The schema comes from db/init.sql.
func setupDB(t *testing.T) *sqlx.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DB_URL")
	if dsn == "" {
		t.Skip("TEST_DB_URL is not set")
	}

	db, err := sqlx.Connect("pgx", dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	schema, err := os.ReadFile("../../db/init.sql")
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	if _, err := db.Exec("DROP TABLE IF EXISTS dependencies, tasks CASCADE"); err != nil {
		t.Fatalf("drop: %v", err)
	}
	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatalf("apply schema: %v", err)
	}
	return db
}

func statuses(t *testing.T, db *sqlx.DB) map[int]string {
	t.Helper()
	tasks, err := GetAllTasks(context.Background(), db)
	if err != nil {
		t.Fatalf("get tasks: %v", err)
	}
	m := make(map[int]string, len(tasks))
	for _, task := range tasks {
		m[task.ID] = task.Status
	}
	return m
}

func readyIDs(t *testing.T, tx sqlx.QueryerContext) []int {
	t.Helper()
	tasks, err := FetchPendingTasksReadyToRun(context.Background(), tx, 100)
	if err != nil {
		t.Fatalf("fetch ready: %v", err)
	}
	ids := make([]int, len(tasks))
	for i, task := range tasks {
		ids[i] = task.ID
	}
	return ids
}

// Seed graph from init.sql: 1,2 -> 3; 3,4 -> 5; 5 -> 6.
func TestFetchReturnsOnlyTasksWithCompletedParents(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()

	if got := readyIDs(t, db); !sameSet(got, []int{1, 2, 4}) {
		t.Fatalf("initially ready = %v, want [1 2 4]", got)
	}

	for _, id := range []int{1, 2} {
		if err := UpdateTaskStatus(ctx, db, id, "completed"); err != nil {
			t.Fatal(err)
		}
	}
	if got := readyIDs(t, db); !sameSet(got, []int{3, 4}) {
		t.Fatalf("after 1,2 completed ready = %v, want [3 4]", got)
	}
}

func TestSkipLockedHidesTasksTakenByAnotherTransaction(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()

	tx1, err := db.BeginTxx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx1.Rollback()
	first := readyIDs(t, tx1)
	if len(first) != 3 {
		t.Fatalf("first orchestrator got %v, want 3 tasks", first)
	}

	tx2, err := db.BeginTxx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx2.Rollback()
	if second := readyIDs(t, tx2); len(second) != 0 {
		t.Fatalf("second orchestrator got %v while rows are locked, want none", second)
	}

	if err := tx1.Rollback(); err != nil {
		t.Fatal(err)
	}
	if again := readyIDs(t, tx2); len(again) != 3 {
		t.Fatalf("after the lock is released got %v, want 3 tasks", again)
	}
}

func TestResetCascadesToAllDescendants(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()

	if _, err := db.Exec("UPDATE tasks SET status = 'completed'"); err != nil {
		t.Fatal(err)
	}
	if err := UpdateTaskAndDescendantsStatus(ctx, db, 3, "pending"); err != nil {
		t.Fatal(err)
	}

	want := map[int]string{1: "completed", 2: "completed", 3: "pending", 4: "completed", 5: "pending", 6: "pending"}
	got := statuses(t, db)
	for id, status := range want {
		if got[id] != status {
			t.Errorf("task %d status = %q, want %q", id, got[id], status)
		}
	}
}

func TestCreateNewDependencyRejectsCycles(t *testing.T) {
	db := setupDB(t)
	ctx := context.Background()

	if err := CreateNewDependency(ctx, db, 6, 1); !errors.Is(err, dag.ErrCycle) {
		t.Fatalf("6 -> 1 error = %v, want ErrCycle", err)
	}
	if err := CreateNewDependency(ctx, db, 4, 4); !errors.Is(err, dag.ErrSelfLoop) {
		t.Fatalf("4 -> 4 error = %v, want ErrSelfLoop", err)
	}
	if err := CreateNewDependency(ctx, db, 4, 3); err != nil {
		t.Fatalf("4 -> 3 should be accepted: %v", err)
	}

	deps, err := GetAllDependencies(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if len(deps) != 6 {
		t.Fatalf("dependencies = %d, want 6 (5 seeded + 1 accepted)", len(deps))
	}
}

func sameSet(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	seen := make(map[int]int, len(a))
	for _, x := range a {
		seen[x]++
	}
	for _, x := range b {
		seen[x]--
		if seen[x] < 0 {
			return false
		}
	}
	return true
}
