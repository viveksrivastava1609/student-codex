# School System Web App

A full-stack school management sample built with a Go Gin backend and a React frontend. It stores student personal information, subject marks, and exposes a dashboard that summarizes class-wise academic performance.

## Features

- Student records with personal details and subject-wise marks
- Dashboard cards for total students, class count, and school average
- Class-wise result summary with average, pass rate, and top performer
- In-memory backend seed data so the app works immediately
- Environment-variable based configuration for API and frontend settings
- Code comments and layered backend structure for easier maintenance

## Project Structure

```text
school-codex/
├── backend/
│   ├── cmd/server
│   └── internal/{config,handlers,models,repository,service}
├── frontend/
│   ├── src/components
│   ├── src/hooks
│   └── src/styles
└── .env.example
```

## Environment Variable Manager

This project uses environment variables as a simple variable manager.

- Backend config lives in `backend/internal/config/config.go`
- Frontend API config lives in `frontend/src/hooks/useSchoolApi.js`
- Sample values are listed in `.env.example`

Recommended local values:

```bash
APP_NAME=School System
PORT=8080
FRONTEND_ORIGIN=http://localhost:5173
VITE_API_BASE_URL=http://localhost:8080/api
```

## Run the Backend

```bash
cd /Users/vivek/goprojects/school-codex/backend
go mod tidy
go run ./cmd/server
```

Backend API endpoints:

- `GET /api/health`
- `GET /api/students`
- `POST /api/students`
- `GET /api/dashboard`

## Run the Frontend

```bash
cd /Users/vivek/goprojects/school-codex/frontend
npm install
npm run dev
```

## Sample Student Payload

```json
{
  "firstName": "Riya",
  "lastName": "Sen",
  "age": 14,
  "gender": "Female",
  "className": "Grade 8",
  "section": "A",
  "rollNumber": "8A-15",
  "guardianName": "Sanjay Sen",
  "phoneNumber": "+91-9000000000",
  "address": "15 Market Road",
  "email": "riya.sen@example.com",
  "marks": [
    { "subject": "Mathematics", "score": 87 },
    { "subject": "Science", "score": 85 },
    { "subject": "English", "score": 90 },
    { "subject": "History", "score": 83 }
  ]
}
```

## Notes

- The backend uses in-memory storage, so data resets when the server restarts.
- Node.js and npm are required to run the React app locally.
- A database layer and authentication can be added later without changing the overall architecture.
