import { useCallback, useState } from "react";

const apiBaseUrl = import.meta.env.VITE_API_BASE_URL || "http://localhost:8080/api";

// useSchoolApi centralizes API interaction and loading/error state management.
export function useSchoolApi() {
  const [dashboard, setDashboard] = useState({
    totalStudents: 0,
    totalClasses: 0,
    schoolAverage: 0,
    classResults: [],
  });
  const [students, setStudents] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  const fetchDashboard = useCallback(async () => {
    setLoading(true);
    setError("");

    try {
      const response = await fetch(`${apiBaseUrl}/dashboard`);
      if (!response.ok) {
        throw new Error("Could not fetch dashboard data");
      }

      const summary = await response.json();
      setDashboard(summary);
    } catch (fetchError) {
      setError(fetchError.message);
    } finally {
      setLoading(false);
    }
  }, []);

  const fetchStudents = useCallback(async () => {
    setLoading(true);
    setError("");

    try {
      const response = await fetch(`${apiBaseUrl}/students`);
      if (!response.ok) {
        throw new Error("Could not fetch students");
      }

      const studentList = await response.json();
      setStudents(studentList);
    } catch (fetchError) {
      setError(fetchError.message);
    } finally {
      setLoading(false);
    }
  }, []);

  const createStudent = useCallback(async (studentPayload) => {
    setLoading(true);
    setError("");

    try {
      const response = await fetch(`${apiBaseUrl}/students`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({
          ...studentPayload,
          age: Number(studentPayload.age),
          marks: studentPayload.marks.map((mark) => ({
            ...mark,
            score: Number(mark.score),
          })),
        }),
      });

      if (!response.ok) {
        const responseBody = await response.json();
        throw new Error(responseBody.message || "Could not save student");
      }

      return await response.json();
    } catch (createError) {
      setError(createError.message);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  return {
    dashboard,
    students,
    loading,
    error,
    fetchDashboard,
    fetchStudents,
    createStudent,
  };
}
