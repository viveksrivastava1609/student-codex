package models

// SubjectMark stores a student's score for one subject.
type SubjectMark struct {
	Subject string  `json:"subject"`
	Score   float64 `json:"score"`
}

// Student stores personal details and academic performance together.
type Student struct {
	ID           int           `json:"id"`
	FirstName    string        `json:"firstName"`
	LastName     string        `json:"lastName"`
	Age          int           `json:"age"`
	Gender       string        `json:"gender"`
	ClassName    string        `json:"className"`
	Section      string        `json:"section"`
	RollNumber   string        `json:"rollNumber"`
	GuardianName string        `json:"guardianName"`
	PhoneNumber  string        `json:"phoneNumber"`
	Address      string        `json:"address"`
	Email        string        `json:"email"`
	Marks        []SubjectMark `json:"marks"`
}

// FullName returns a display-friendly student name for summaries.
func (s Student) FullName() string {
	return s.FirstName + " " + s.LastName
}
