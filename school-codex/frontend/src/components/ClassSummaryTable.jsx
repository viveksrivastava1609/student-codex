export default function ClassSummaryTable({ classResults }) {
  return (
    <div className="table-wrapper">
      <table>
        <thead>
          <tr>
            <th>Class</th>
            <th>Students</th>
            <th>Average</th>
            <th>Pass Rate</th>
            <th>Top Performer</th>
          </tr>
        </thead>
        <tbody>
          {classResults.map((result) => (
            <tr key={result.className}>
              <td>{result.className}</td>
              <td>{result.studentCount}</td>
              <td>{result.averageScore}</td>
              <td>{result.passRate}%</td>
              <td>
                {result.topPerformer} ({result.topPerformerMark})
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
