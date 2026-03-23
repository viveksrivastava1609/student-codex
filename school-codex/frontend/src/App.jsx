import { useEffect, useState } from "react";
import DashboardCards from "./components/DashboardCards";
import StudentForm from "./components/StudentForm";
import StudentTable from "./components/StudentTable";
import ClassSummaryTable from "./components/ClassSummaryTable";
import { useSchoolApi } from "./hooks/useSchoolApi";

const emptyForm = {
  firstName: "",
  lastName: "",
  age: 0,
  gender: "",
  className: "",
  section: "",
  rollNumber: "",
  guardianName: "",
  phoneNumber: "",
  address: "",
  email: "",
  marks: [
    { subject: "Mathematics", score: 0 },
    { subject: "Science", score: 0 },
    { subject: "English", score: 0 },
    { subject: "History", score: 0 },
  ],
};

export default function App() {
  const {
    dashboard,
    students,
    loading,
    error,
    fetchDashboard,
    fetchStudents,
    createStudent,
  } = useSchoolApi();
  const [formState, setFormState] = useState(emptyForm);

  useEffect(() => {
    fetchDashboard();
    fetchStudents();
  }, [fetchDashboard, fetchStudents]);

  async function handleSubmit(event) {
    event.preventDefault();
    await createStudent(formState);
    setFormState(emptyForm);
    fetchDashboard();
    fetchStudents();
  }

  return (
    <main className="page-shell">
      <section className="hero">
        <div>
          <p className="eyebrow">School System</p>
          <h1>Student Records and Class Results Dashboard</h1>
          <p className="hero-copy">
            Track personal information, store subject marks, and review
            performance trends class by class from one admin dashboard.
          </p>
        </div>
      </section>

      {error ? <p className="status error">{error}</p> : null}
      {loading ? <p className="status">Loading school data...</p> : null}

      <DashboardCards dashboard={dashboard} />

      <section className="content-grid">
        <div className="panel">
          <div className="panel-header">
            <div>
              <p className="section-label">Summary</p>
              <h2>Class-wise Results</h2>
            </div>
          </div>
          <ClassSummaryTable classResults={dashboard.classResults} />
        </div>

        <div className="panel">
          <div className="panel-header">
            <div>
              <p className="section-label">Add Record</p>
              <h2>New Student</h2>
            </div>
          </div>
          <StudentForm
            formState={formState}
            setFormState={setFormState}
            onSubmit={handleSubmit}
          />
        </div>
      </section>

      <section className="panel">
        <div className="panel-header">
          <div>
            <p className="section-label">Records</p>
            <h2>Students and Marks</h2>
          </div>
        </div>
        <StudentTable students={students} />
      </section>
    </main>
  );
}
