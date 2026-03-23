function averageMark(marks) {
  if (!marks.length) {
    return 0;
  }

  const total = marks.reduce((sum, mark) => sum + mark.score, 0);
  return (total / marks.length).toFixed(2);
}

export default function StudentTable({ students }) {
  return (
    <div className="table-wrapper">
      <table>
        <thead>
          <tr>
            <th>Name</th>
            <th>Class</th>
            <th>Contact</th>
            <th>Guardian</th>
            <th>Average</th>
            <th>Marks</th>
          </tr>
        </thead>
        <tbody>
          {students.map((student) => (
            <tr key={student.id}>
              <td>
                <strong>
                  {student.firstName} {student.lastName}
                </strong>
                <span className="subtle-row">
                  Roll: {student.rollNumber || "N/A"} | {student.gender || "N/A"}
                </span>
              </td>
              <td>
                {student.className}
                <span className="subtle-row">Section {student.section || "N/A"}</span>
              </td>
              <td>
                {student.phoneNumber || "N/A"}
                <span className="subtle-row">{student.email || "No email"}</span>
              </td>
              <td>{student.guardianName || "N/A"}</td>
              <td>{averageMark(student.marks)}</td>
              <td>
                {student.marks.map((mark) => `${mark.subject}: ${mark.score}`).join(", ")}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
