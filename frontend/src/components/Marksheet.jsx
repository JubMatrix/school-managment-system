import { useState } from "react";
import { GradeBadge } from "./Common.jsx";
import { formatDate, ordinal } from "../utils.js";

// Exam tabs + marksheet table. `results` is newest exam first.
export default function Marksheet({ results, header }) {
  const [active, setActive] = useState(0);
  if (!results || results.length === 0) return <p className="empty">No exam marks saved yet.</p>;
  const r = results[Math.min(active, results.length - 1)];

  return (
    <div className="marksheet-wrap">
      <div className="tabs no-print" role="tablist">
        {results.map((x, i) => (
          <button key={x.exam_id} type="button" role="tab" aria-selected={i === active}
            className={"tab" + (i === active ? " active" : "")} onClick={() => setActive(i)}>
            {x.exam} · {formatDate(x.exam_date, { month: "short", year: "numeric" })}
          </button>
        ))}
      </div>
      {header}
      <div className="ms-summary">
        <div className="ms-gpa"><b>{r.gpa.toFixed(2)}</b><span>GPA</span></div>
        <div><b><GradeBadge grade={r.grade} /></b><span>Grade</span></div>
        <div><b>{r.total}<small>/{r.full_marks}</small></b><span>{r.percentage}%</span></div>
        <div><b>{r.position ? ordinal(r.position) : "–"}</b><span>{r.class_size ? `Position of ${r.class_size}` : "Position"}</span></div>
      </div>
      <table className="table marksheet">
        <thead>
          <tr><th>Subject</th><th className="num">Full</th><th className="num">Obtained</th><th className="bar-cell" /><th className="num">Grade</th><th className="num">Point</th></tr>
        </thead>
        <tbody>
          {r.subjects.map((s) => (
            <tr key={s.subject_id}>
              <td><strong>{s.subject}</strong></td>
              <td className="num">{s.total_marks}</td>
              <td className="num"><strong>{s.marks_obtained}</strong></td>
              <td className="bar-cell"><span className="mini-bar"><i style={{ width: `${(s.marks_obtained / s.total_marks) * 100}%` }} className={s.grade === "F" ? "fail" : ""} /></span></td>
              <td className="num"><GradeBadge grade={s.grade} /></td>
              <td className="num">{s.point.toFixed(2)}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <p className={"ms-verdict " + (r.passed ? "pass" : "fail")}>
        {r.passed ? "✔ Passed" : "✘ Failed in one or more subjects"} · {r.exam}, {formatDate(r.exam_date)}
      </p>
    </div>
  );
}
