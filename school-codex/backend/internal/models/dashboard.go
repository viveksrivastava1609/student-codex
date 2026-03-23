package models

// ClassSummary aggregates academic performance per class.
type ClassSummary struct {
	ClassName        string  `json:"className"`
	StudentCount     int     `json:"studentCount"`
	AverageScore     float64 `json:"averageScore"`
	TopPerformer     string  `json:"topPerformer"`
	TopPerformerMark float64 `json:"topPerformerMark"`
	PassRate         float64 `json:"passRate"`
}

// DashboardSummary represents the data shown on the frontend dashboard.
type DashboardSummary struct {
	TotalStudents int            `json:"totalStudents"`
	TotalClasses  int            `json:"totalClasses"`
	SchoolAverage float64        `json:"schoolAverage"`
	ClassResults  []ClassSummary `json:"classResults"`
}
