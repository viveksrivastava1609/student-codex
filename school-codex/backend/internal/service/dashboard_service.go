package service

import (
	"math"
	"sort"

	"school-codex/backend/internal/models"
	"school-codex/backend/internal/repository"
)

const passMark = 40.0

// DashboardService computes summary insights used by the dashboard.
type DashboardService struct {
	studentRepository repository.StudentRepository
}

// NewDashboardService creates a service for summary calculations.
func NewDashboardService(studentRepository repository.StudentRepository) *DashboardService {
	return &DashboardService{studentRepository: studentRepository}
}

// BuildSummary returns aggregated school and class performance metrics.
func (service *DashboardService) BuildSummary() models.DashboardSummary {
	students := service.studentRepository.GetAll()
	classBuckets := make(map[string][]models.Student)

	totalAverage := 0.0
	for _, student := range students {
		classBuckets[student.ClassName] = append(classBuckets[student.ClassName], student)
		totalAverage += averageMark(student.Marks)
	}

	classNames := make([]string, 0, len(classBuckets))
	for className := range classBuckets {
		classNames = append(classNames, className)
	}
	sort.Strings(classNames)

	classResults := make([]models.ClassSummary, 0, len(classNames))
	for _, className := range classNames {
		classResults = append(classResults, summarizeClass(className, classBuckets[className]))
	}

	schoolAverage := 0.0
	if len(students) > 0 {
		schoolAverage = round(totalAverage / float64(len(students)))
	}

	return models.DashboardSummary{
		TotalStudents: len(students),
		TotalClasses:  len(classResults),
		SchoolAverage: schoolAverage,
		ClassResults:  classResults,
	}
}

func summarizeClass(className string, students []models.Student) models.ClassSummary {
	totalAverage := 0.0
	passCount := 0
	topPerformer := ""
	topPerformerMark := 0.0

	for _, student := range students {
		studentAverage := averageMark(student.Marks)
		totalAverage += studentAverage

		if studentAverage >= passMark {
			passCount++
		}

		if studentAverage > topPerformerMark {
			topPerformerMark = studentAverage
			topPerformer = student.FullName()
		}
	}

	return models.ClassSummary{
		ClassName:        className,
		StudentCount:     len(students),
		AverageScore:     round(totalAverage / float64(len(students))),
		TopPerformer:     topPerformer,
		TopPerformerMark: round(topPerformerMark),
		PassRate:         round((float64(passCount) / float64(len(students))) * 100),
	}
}

func averageMark(marks []models.SubjectMark) float64 {
	if len(marks) == 0 {
		return 0
	}

	total := 0.0
	for _, mark := range marks {
		total += mark.Score
	}

	return round(total / float64(len(marks)))
}

func round(value float64) float64 {
	return math.Round(value*100) / 100
}
