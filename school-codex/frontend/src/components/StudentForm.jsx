const subjectFields = ["Mathematics", "Science", "English", "History"];

export default function StudentForm({ formState, setFormState, onSubmit }) {
  function updateField(fieldName, value) {
    setFormState((previousState) => ({
      ...previousState,
      [fieldName]: value,
    }));
  }

  function updateMark(subjectName, value) {
    setFormState((previousState) => ({
      ...previousState,
      marks: previousState.marks.map((mark) =>
        mark.subject === subjectName ? { ...mark, score: value } : mark
      ),
    }));
  }

  return (
    <form className="student-form" onSubmit={onSubmit}>
      <div className="form-grid">
        <label>
          First Name
          <input
            required
            value={formState.firstName}
            onChange={(event) => updateField("firstName", event.target.value)}
          />
        </label>
        <label>
          Last Name
          <input
            value={formState.lastName}
            onChange={(event) => updateField("lastName", event.target.value)}
          />
        </label>
        <label>
          Age
          <input
            min="1"
            type="number"
            value={formState.age}
            onChange={(event) => updateField("age", event.target.value)}
          />
        </label>
        <label>
          Gender
          <input
            value={formState.gender}
            onChange={(event) => updateField("gender", event.target.value)}
          />
        </label>
        <label>
          Class
          <input
            required
            value={formState.className}
            onChange={(event) => updateField("className", event.target.value)}
          />
        </label>
        <label>
          Section
          <input
            value={formState.section}
            onChange={(event) => updateField("section", event.target.value)}
          />
        </label>
        <label>
          Roll Number
          <input
            value={formState.rollNumber}
            onChange={(event) => updateField("rollNumber", event.target.value)}
          />
        </label>
        <label>
          Guardian
          <input
            value={formState.guardianName}
            onChange={(event) => updateField("guardianName", event.target.value)}
          />
        </label>
        <label>
          Phone
          <input
            value={formState.phoneNumber}
            onChange={(event) => updateField("phoneNumber", event.target.value)}
          />
        </label>
        <label>
          Email
          <input
            type="email"
            value={formState.email}
            onChange={(event) => updateField("email", event.target.value)}
          />
        </label>
      </div>

      <label>
        Address
        <textarea
          rows="3"
          value={formState.address}
          onChange={(event) => updateField("address", event.target.value)}
        />
      </label>

      <div className="marks-grid">
        {subjectFields.map((subjectName) => {
          const mark = formState.marks.find((item) => item.subject === subjectName);
          return (
            <label key={subjectName}>
              {subjectName}
              <input
                min="0"
                max="100"
                type="number"
                value={mark?.score ?? 0}
                onChange={(event) => updateMark(subjectName, event.target.value)}
              />
            </label>
          );
        })}
      </div>

      <button type="submit">Save Student Record</button>
    </form>
  );
}
