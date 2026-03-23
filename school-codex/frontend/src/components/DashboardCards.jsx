const cards = [
  { key: "totalStudents", label: "Students" },
  { key: "totalClasses", label: "Classes" },
  { key: "schoolAverage", label: "School Average" },
];

export default function DashboardCards({ dashboard }) {
  return (
    <section className="cards-grid">
      {cards.map((card) => (
        <article className="metric-card" key={card.key}>
          <p>{card.label}</p>
          <strong>{dashboard[card.key]}</strong>
        </article>
      ))}
    </section>
  );
}
