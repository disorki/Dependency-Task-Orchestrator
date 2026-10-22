package database

import (
	"context"
	"time"

	"workflow-engine/internal/dag"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

type Task struct {
	ID         int       `db:"id" json:"id"`
	Name       string    `db:"name" json:"name"`
	Status     string    `db:"status" json:"status"`
	RetryCount int       `db:"retry_count" json:"retry_count"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
	UpdatedAt  time.Time `db:"updated_at" json:"updated_at"`
}

type Dependency struct {
	ParentTaskID int `db:"parent_task_id" json:"parent_task_id"`
	ChildTaskID  int `db:"child_task_id" json:"child_task_id"`
}

func Connect(dsn string) (*sqlx.DB, error) {
	var db *sqlx.DB
	var err error

	for i := 0; i < 15; i++ {
		db, err = sqlx.Connect("pgx", dsn)
		if err == nil {
			return db, nil
		}
		time.Sleep(2 * time.Second)
	}

	return nil, err
}

// FetchPendingTasksReadyToRun locks up to limit pending tasks whose parents are all completed.
// It must run inside the caller's transaction: the row locks taken by FOR UPDATE SKIP LOCKED
// live until that transaction ends, which is what keeps concurrent orchestrators from
// picking the same task.
func FetchPendingTasksReadyToRun(ctx context.Context, tx sqlx.QueryerContext, limit int) ([]Task, error) {
	query := `
		SELECT t.* FROM tasks t
		WHERE t.status = 'pending'
		AND NOT EXISTS (
			SELECT 1 FROM dependencies d
			JOIN tasks p ON p.id = d.parent_task_id
			WHERE d.child_task_id = t.id AND p.status != 'completed'
		)
		FOR UPDATE SKIP LOCKED
		LIMIT $1
	`
	var tasks []Task
	err := sqlx.SelectContext(ctx, tx, &tasks, query, limit)
	return tasks, err
}

func UpdateTaskAndDescendantsStatus(ctx context.Context, db sqlx.ExecerContext, taskID int, status string) error {
	query := `
		WITH RECURSIVE descendants AS (
			SELECT id FROM tasks WHERE id = $1
			UNION
			SELECT d.child_task_id FROM dependencies d
			INNER JOIN descendants cte ON cte.id = d.parent_task_id
		)
		UPDATE tasks SET status = $2, updated_at = NOW()
		WHERE id IN (SELECT id FROM descendants)
	`
	_, err := db.ExecContext(ctx, query, taskID, status)
	return err
}

func UpdateTaskStatus(ctx context.Context, db sqlx.ExecerContext, taskID int, status string) error {
	_, err := db.ExecContext(ctx, "UPDATE tasks SET status = $1, updated_at = NOW() WHERE id = $2", status, taskID)
	return err
}

func GetAllTasks(ctx context.Context, db *sqlx.DB) ([]Task, error) {
	var tasks []Task
	err := db.SelectContext(ctx, &tasks, "SELECT * FROM tasks ORDER BY id")
	return tasks, err
}

func GetAllDependencies(ctx context.Context, db *sqlx.DB) ([]Dependency, error) {
	var deps []Dependency
	err := db.SelectContext(ctx, &deps, "SELECT parent_task_id, child_task_id FROM dependencies")
	return deps, err
}

func CreateTask(ctx context.Context, tx sqlx.ExecerContext, name string) (int, error) {
	var id int
	err := tx.(*sqlx.Tx).QueryRowContext(ctx, "INSERT INTO tasks (name, status) VALUES ($1, 'pending') RETURNING id", name).Scan(&id)
	return id, err
}

func CreateDependency(ctx context.Context, tx sqlx.ExecerContext, parentID, childID int) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO dependencies (parent_task_id, child_task_id) VALUES ($1, $2)", parentID, childID)
	return err
}

func ResetAllTasks(ctx context.Context, db *sqlx.DB) error {
	_, err := db.ExecContext(ctx, "UPDATE tasks SET status = 'pending', updated_at = NOW()")
	return err
}

func DeleteTask(ctx context.Context, db *sqlx.DB, id int) error {
	_, err := db.ExecContext(ctx, "DELETE FROM dependencies WHERE parent_task_id = $1 OR child_task_id = $1", id)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, "DELETE FROM tasks WHERE id = $1", id)
	return err
}

func DeleteDependency(ctx context.Context, db *sqlx.DB, parentID, childID int) error {
	_, err := db.ExecContext(ctx, "DELETE FROM dependencies WHERE parent_task_id = $1 AND child_task_id = $2", parentID, childID)
	return err
}

func UpdateTaskName(ctx context.Context, db *sqlx.DB, id int, newName string) error {
	_, err := db.ExecContext(ctx, "UPDATE tasks SET name = $1, updated_at = NOW() WHERE id = $2", newName, id)
	return err
}

func CreateEmptyTask(ctx context.Context, db *sqlx.DB, name string) (Task, error) {
	var task Task
	err := db.QueryRowxContext(ctx, "INSERT INTO tasks (name, status) VALUES ($1, 'pending') RETURNING id, name, status, retry_count, created_at, updated_at", name).StructScan(&task)
	return task, err
}

// CreateNewDependency adds an edge only if it keeps the graph acyclic.
// The table lock serializes concurrent inserts so two requests cannot close a cycle together.
func CreateNewDependency(ctx context.Context, db *sqlx.DB, parentID, childID int) error {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, "LOCK TABLE dependencies IN SHARE ROW EXCLUSIVE MODE"); err != nil {
		return err
	}

	var deps []Dependency
	if err := tx.SelectContext(ctx, &deps, "SELECT parent_task_id, child_task_id FROM dependencies"); err != nil {
		return err
	}
	edges := make([]dag.Edge, len(deps))
	for i, d := range deps {
		edges[i] = dag.Edge{Parent: d.ParentTaskID, Child: d.ChildTaskID}
	}
	if err := dag.ValidateNewEdge(edges, dag.Edge{Parent: parentID, Child: childID}); err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, "INSERT INTO dependencies (parent_task_id, child_task_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", parentID, childID); err != nil {
		return err
	}
	return tx.Commit()
}
