package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yourname/task-api-go/internal/models"
)

type TaskHandler struct {
	db *gorm.DB
}

func NewTaskHandler(db *gorm.DB) *TaskHandler {
	return &TaskHandler{db: db}
}

// ===== DTOs =====

type createTaskDTO struct {
	Title       string    `json:"title" binding:"required"`
	Description string    `json:"description"`
	Status      string    `json:"status"`                      // optional; defaults to pending
	DueDate     time.Time `json:"due_date" binding:"required"` // must be future
}

type updateTaskDTO struct {
	Title       *string    `json:"title"`
	Description *string    `json:"description"`
	Status      *string    `json:"status"`   // pending|completed
	DueDate     *time.Time `json:"due_date"` // must be future if provided
}

func isValidStatus(s string) bool {
	return s == "pending" || s == "completed"
}

func parsePagination(c *gin.Context) (page, pageSize int) {
	page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ = strconv.Atoi(c.DefaultQuery("page_size", "10"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	return
}

// ===== Handlers =====

func (h *TaskHandler) CreateTask(c *gin.Context) {
	var in createTaskDTO
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload: " + err.Error()})
		return
	}

	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = "pending"
	}
	if !isValidStatus(status) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "status must be 'pending' or 'completed'"})
		return
	}
	if !in.DueDate.After(time.Now().UTC()) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "due_date must be in the future"})
		return
	}

	task := models.Task{
		Title:       strings.TrimSpace(in.Title),
		Description: in.Description,
		Status:      status,
		DueDate:     in.DueDate.UTC(),
	}

	if err := h.db.Create(&task).Error; err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "title must be unique"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create task"})
		return
	}

	c.JSON(http.StatusCreated, task)
}

func (h *TaskHandler) ListTasks(c *gin.Context) {
	page, size := parsePagination(c)
	offset := (page - 1) * size

	var tasks []models.Task
	q := h.db.Model(&models.Task{})

	// Filter by status if provided
	if s := strings.TrimSpace(c.Query("status")); s != "" {
		if !isValidStatus(s) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "status must be 'pending' or 'completed'"})
			return
		}
		q = q.Where("status = ?", s)
	}

	// due_before filter
	if dueBefore := c.Query("due_before"); dueBefore != "" {
		t, err := time.Parse(time.RFC3339, dueBefore)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "due_before must be RFC3339 datetime"})
			return
		}
		q = q.Where("due_date < ?", t.UTC())
	}

	// due_after filter
	if dueAfter := c.Query("due_after"); dueAfter != "" {
		t, err := time.Parse(time.RFC3339, dueAfter)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "due_after must be RFC3339 datetime"})
			return
		}
		q = q.Where("due_date > ?", t.UTC())
	}

	// search filter (title + description)
	if search := strings.TrimSpace(c.Query("search")); search != "" {
		like := "%" + strings.ToLower(search) + "%"
		q = q.Where("LOWER(title) LIKE ? OR LOWER(description) LIKE ?", like, like)
	}

	// Get total count
	var total int64
	if err := q.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "count failed"})
		return
	}

	// Fetch tasks with pagination
	if err := q.Order("due_date ASC").Limit(size).Offset(offset).Find(&tasks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "query failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":       tasks,
		"pagination": gin.H{"page": page, "page_size": size, "total": total},
	})
}

func (h *TaskHandler) GetTask(c *gin.Context) {
	id := c.Param("id")
	var task models.Task
	if err := h.db.First(&task, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "lookup failed"})
		return
	}
	c.JSON(http.StatusOK, task)
}

func (h *TaskHandler) UpdateTask(c *gin.Context) {
	id := c.Param("id")
	var task models.Task
	if err := h.db.First(&task, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "lookup failed"})
		return
	}

	var in updateTaskDTO
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload: " + err.Error()})
		return
	}

	if in.Title != nil {
		*in.Title = strings.TrimSpace(*in.Title)
		if *in.Title == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "title cannot be empty"})
			return
		}
		task.Title = *in.Title
	}
	if in.Description != nil {
		task.Description = *in.Description
	}
	if in.Status != nil {
		if !isValidStatus(*in.Status) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "status must be 'pending' or 'completed'"})
			return
		}
		task.Status = *in.Status
	}
	if in.DueDate != nil {
		if !in.DueDate.After(time.Now().UTC()) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "due_date must be in the future"})
			return
		}
		task.DueDate = in.DueDate.UTC()
	}

	if err := h.db.Save(&task).Error; err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "title must be unique"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "update failed"})
		return
	}
	c.JSON(http.StatusOK, task)
}

func (h *TaskHandler) DeleteTask(c *gin.Context) {
	id := c.Param("id")
	if err := h.db.Delete(&models.Task{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "delete failed"})
		return
	}
	c.Status(http.StatusNoContent)
}
