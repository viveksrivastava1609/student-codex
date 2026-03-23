package handlers

import (
	"net/http"

	"school-codex/backend/internal/models"
	"school-codex/backend/internal/repository"
	"school-codex/backend/internal/service"

	"github.com/gin-gonic/gin"
)

// StudentHandler coordinates HTTP requests for student and dashboard data.
type StudentHandler struct {
	studentRepository repository.StudentRepository
	dashboardService  *service.DashboardService
}

// NewStudentHandler builds a handler with its dependencies.
func NewStudentHandler(studentRepository repository.StudentRepository, dashboardService *service.DashboardService) *StudentHandler {
	return &StudentHandler{
		studentRepository: studentRepository,
		dashboardService:  dashboardService,
	}
}

// RegisterRoutes wires the API endpoints used by the React application.
func RegisterRoutes(router *gin.Engine, studentHandler *StudentHandler) {
	api := router.Group("/api")

	api.GET("/health", studentHandler.GetHealth)
	api.GET("/students", studentHandler.GetStudents)
	api.POST("/students", studentHandler.CreateStudent)
	api.GET("/dashboard", studentHandler.GetDashboard)
}

// GetHealth confirms the API is available.
func (handler *StudentHandler) GetHealth(context *gin.Context) {
	context.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// GetStudents returns all students, including personal details and marks.
func (handler *StudentHandler) GetStudents(context *gin.Context) {
	context.JSON(http.StatusOK, handler.studentRepository.GetAll())
}

// CreateStudent stores a new student record in memory.
func (handler *StudentHandler) CreateStudent(context *gin.Context) {
	var student models.Student
	if err := context.ShouldBindJSON(&student); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "invalid student payload"})
		return
	}

	if len(student.Marks) == 0 || student.FirstName == "" || student.ClassName == "" {
		context.JSON(http.StatusBadRequest, gin.H{"message": "firstName, className, and marks are required"})
		return
	}

	createdStudent := handler.studentRepository.Create(student)
	context.JSON(http.StatusCreated, createdStudent)
}

// GetDashboard returns summary metrics grouped by class.
func (handler *StudentHandler) GetDashboard(context *gin.Context) {
	context.JSON(http.StatusOK, handler.dashboardService.BuildSummary())
}
