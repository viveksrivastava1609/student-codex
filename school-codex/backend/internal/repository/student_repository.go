package repository

import (
	"sync"

	"school-codex/backend/internal/models"
)

// StudentRepository defines student persistence operations.
type StudentRepository interface {
	GetAll() []models.Student
	Create(student models.Student) models.Student
}

// InMemoryStudentRepository stores records in memory to keep the sample app
// easy to run without a database.
type InMemoryStudentRepository struct {
	mutex    sync.RWMutex
	students []models.Student
	nextID   int
}

// NewInMemoryStudentRepository seeds demo data for the dashboard.
func NewInMemoryStudentRepository() *InMemoryStudentRepository {
	seedStudents := []models.Student{
		{
			ID:           1,
			FirstName:    "Aarav",
			LastName:     "Sharma",
			Age:          14,
			Gender:       "Male",
			ClassName:    "Grade 8",
			Section:      "A",
			RollNumber:   "8A-01",
			GuardianName: "Rohit Sharma",
			PhoneNumber:  "+91-9876543210",
			Address:      "12 Lake View Road",
			Email:        "aarav.sharma@example.com",
			Marks: []models.SubjectMark{
				{Subject: "Mathematics", Score: 91},
				{Subject: "Science", Score: 88},
				{Subject: "English", Score: 84},
				{Subject: "History", Score: 79},
			},
		},
		{
			ID:           2,
			FirstName:    "Diya",
			LastName:     "Patel",
			Age:          13,
			Gender:       "Female",
			ClassName:    "Grade 8",
			Section:      "A",
			RollNumber:   "8A-02",
			GuardianName: "Neha Patel",
			PhoneNumber:  "+91-9823456712",
			Address:      "34 Green Park",
			Email:        "diya.patel@example.com",
			Marks: []models.SubjectMark{
				{Subject: "Mathematics", Score: 95},
				{Subject: "Science", Score: 92},
				{Subject: "English", Score: 90},
				{Subject: "History", Score: 87},
			},
		},
		{
			ID:           3,
			FirstName:    "Kabir",
			LastName:     "Verma",
			Age:          15,
			Gender:       "Male",
			ClassName:    "Grade 9",
			Section:      "B",
			RollNumber:   "9B-05",
			GuardianName: "Anita Verma",
			PhoneNumber:  "+91-9811133355",
			Address:      "78 Sunrise Colony",
			Email:        "kabir.verma@example.com",
			Marks: []models.SubjectMark{
				{Subject: "Mathematics", Score: 76},
				{Subject: "Science", Score: 83},
				{Subject: "English", Score: 80},
				{Subject: "History", Score: 74},
			},
		},
		{
			ID:           4,
			FirstName:    "Meera",
			LastName:     "Iyer",
			Age:          15,
			Gender:       "Female",
			ClassName:    "Grade 9",
			Section:      "B",
			RollNumber:   "9B-06",
			GuardianName: "Suresh Iyer",
			PhoneNumber:  "+91-9898981234",
			Address:      "4 Temple Street",
			Email:        "meera.iyer@example.com",
			Marks: []models.SubjectMark{
				{Subject: "Mathematics", Score: 89},
				{Subject: "Science", Score: 93},
				{Subject: "English", Score: 88},
				{Subject: "History", Score: 91},
			},
		},
		{
			ID:           5,
			FirstName:    "Arjun",
			LastName:     "Nair",
			Age:          16,
			Gender:       "Male",
			ClassName:    "Grade 10",
			Section:      "C",
			RollNumber:   "10C-03",
			GuardianName: "Lekha Nair",
			PhoneNumber:  "+91-9765432198",
			Address:      "9 Palm Avenue",
			Email:        "arjun.nair@example.com",
			Marks: []models.SubjectMark{
				{Subject: "Mathematics", Score: 67},
				{Subject: "Science", Score: 72},
				{Subject: "English", Score: 70},
				{Subject: "History", Score: 65},
			},
		},
		{
			ID:           6,
			FirstName:    "Sara",
			LastName:     "Khan",
			Age:          16,
			Gender:       "Female",
			ClassName:    "Grade 10",
			Section:      "C",
			RollNumber:   "10C-04",
			GuardianName: "Imran Khan",
			PhoneNumber:  "+91-9700011122",
			Address:      "56 Riverfront Apartments",
			Email:        "sara.khan@example.com",
			Marks: []models.SubjectMark{
				{Subject: "Mathematics", Score: 98},
				{Subject: "Science", Score: 94},
				{Subject: "English", Score: 96},
				{Subject: "History", Score: 92},
			},
		},
	}

	return &InMemoryStudentRepository{
		students: seedStudents,
		nextID:   len(seedStudents) + 1,
	}
}

// GetAll returns a copy of the current student list.
func (repository *InMemoryStudentRepository) GetAll() []models.Student {
	repository.mutex.RLock()
	defer repository.mutex.RUnlock()

	studentsCopy := make([]models.Student, len(repository.students))
	copy(studentsCopy, repository.students)

	return studentsCopy
}

// Create inserts a new student record and assigns an ID.
func (repository *InMemoryStudentRepository) Create(student models.Student) models.Student {
	repository.mutex.Lock()
	defer repository.mutex.Unlock()

	student.ID = repository.nextID
	repository.nextID++
	repository.students = append(repository.students, student)

	return student
}
