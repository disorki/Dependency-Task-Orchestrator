package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"workflow-engine/internal/dag"
	"workflow-engine/internal/database"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = "postgres://user:password@localhost:5432/workflow"
	}

	db, err := database.Connect(dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	r := gin.Default()

	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	r.Use(cors.New(config))

	r.GET("/api/tasks", func(c *gin.Context) {
		ctx := context.Background()
		tasks, err := database.GetAllTasks(ctx, db)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, tasks)
	})

	r.DELETE("/api/tasks/:id", func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
			return
		}

		ctx := context.Background()
		err = database.DeleteTask(ctx, db, id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
	})

	r.POST("/api/tasks/:id/fail", func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
			return
		}

		ctx := context.Background()
		err = database.UpdateTaskAndDescendantsStatus(ctx, db, id, "failed")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Task failed manually"})
	})

	r.POST("/api/tasks/:id/complete", func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
			return
		}

		ctx := context.Background()
		err = database.UpdateTaskStatus(ctx, db, id, "completed")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Task completed manually"})
	})

	r.POST("/api/tasks/:id/reset", func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
			return
		}

		ctx := context.Background()
		err = database.UpdateTaskAndDescendantsStatus(ctx, db, id, "pending")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Task reset manually"})
	})

	r.PUT("/api/tasks/:id", func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
			return
		}

		var req struct {
			Name string `json:"name" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		ctx := context.Background()
		err = database.UpdateTaskName(ctx, db, id, req.Name)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Task updated successfully"})
	})

	r.POST("/api/tasks", func(c *gin.Context) {
		var req struct {
			Name string `json:"name" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		ctx := context.Background()
		task, err := database.CreateEmptyTask(ctx, db, req.Name)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, task)
	})

	r.GET("/api/dependencies", func(c *gin.Context) {
		ctx := context.Background()
		deps, err := database.GetAllDependencies(ctx, db)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, deps)
	})

	r.POST("/api/dependencies", func(c *gin.Context) {
		var req struct {
			ParentTaskID int `json:"parent_task_id" binding:"required"`
			ChildTaskID  int `json:"child_task_id" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		ctx := context.Background()
		err := database.CreateNewDependency(ctx, db, req.ParentTaskID, req.ChildTaskID)
		if errors.Is(err, dag.ErrCycle) || errors.Is(err, dag.ErrSelfLoop) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Dependency created successfully"})
	})

	r.DELETE("/api/dependencies/:parent_id/:child_id", func(c *gin.Context) {
		parentIDStr := c.Param("parent_id")
		childIDStr := c.Param("child_id")

		parentID, err1 := strconv.Atoi(parentIDStr)
		childID, err2 := strconv.Atoi(childIDStr)
		if err1 != nil || err2 != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID formats"})
			return
		}

		ctx := context.Background()
		err := database.DeleteDependency(ctx, db, parentID, childID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Dependency deleted successfully"})
	})

	r.POST("/api/workflows/reset", func(c *gin.Context) {
		ctx := context.Background()
		err := database.ResetAllTasks(ctx, db)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Graph reset successfully. All tasks are now pending."})
	})

	r.POST("/api/workflows/seed", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		tx, err := db.BeginTxx(ctx, nil)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer tx.Rollback()

		t1, _ := database.CreateTask(ctx, tx, "Boil Water")
		t2, _ := database.CreateTask(ctx, tx, "Brew Coffee")
		t3, _ := database.CreateTask(ctx, tx, "Froth Milk")
		t4, _ := database.CreateTask(ctx, tx, "Pour Milk")
		t5, _ := database.CreateTask(ctx, tx, "Serve Coffee")

		_ = database.CreateDependency(ctx, tx, t1, t2)
		_ = database.CreateDependency(ctx, tx, t2, t4)
		_ = database.CreateDependency(ctx, tx, t3, t4)
		_ = database.CreateDependency(ctx, tx, t4, t5)

		if err := tx.Commit(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Coffee Workflow created successfully!"})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("API server started on port %s", port)
	r.Run(":" + port)
}
