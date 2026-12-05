import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { Bars, Columns, Empty, GradeBadge, Loading, Status } from "../../components/Common.jsx";
import { NoticeList } from "../Portal.jsx";
import { errorText, get } from "../../api.js";
import { useAuth } from "../../auth.jsx";
import { formatDate, gradeForGPA, taka } from "../../utils.js";
import { PageHead } from "./Admin.jsx";

const GRADE_COLORS = { "A+": "#0f7b3f", A: "#2f9e5b", "A-": "#5fb878", B: "#c47f00", C: "#e09a2b", D: "#e2683c", F: "#d7262e" };

export default function Overview() {
  const { user } = useAuth();
  const [d, setD] = useState(null);
  const [err, setErr] = useState(null);

  useEffect(() => {
    get("/dashboard").then(setD).catch((e) => setErr(errorText(e)));
  }, []);

  if (err) return <Status msg={{ ok: false, text: err }} />;
  if (!d) return <Loading />;
  const today = d.attendance[d.attendance.length - 1];
  const isAdmin = d.role === "admin";

  return (
    <>
      <PageHead title={`Hello, ${user.name.split(" ").slice(-1)[0]}`}
        sub={isAdmin ? "The whole school at a glance." : "Your classes at a glance."} />

      <div className="stat-row">
        <div className="stat"><span>Students</span><b>{d.counts.students}</b><small>{d.counts.male} boys · {d.counts.female} girls</small></div>
        <div className="stat"><span>Average GPA</span><b>{d.results.average_gpa.toFixed(2)}</b><small>latest exam of each class</small></div>
        <div className="stat"><span>Pass rate</span><b>{d.results.pass_rate}%</b><small>{d.results.passed} of {d.results.appeared} passed</small></div>
        <div className="stat"><span>Attendance</span><b>{today ? today.percentage + "%" : "–"}</b><small>{today ? formatDate(today.date) : "not marked yet"}</small></div>
        {isAdmin && d.fees && <div className="stat warn"><span>Fees due</span><b>{taka(d.fees.due_amount)}</b><small>{d.fees.overdue_count} overdue</small></div>}
        {!isAdmin && <div className="stat"><span>My subjects</span><b>{d.my_subjects.length}</b><small>in {d.results.by_class.length} classes</small></div>}
      </div>

      <div className="grid-dash">
        <section className="panel">
          <h2>Average GPA by class</h2>
          {d.results.by_class.length === 0 ? <Empty text="No results yet." /> : (
            <Bars max={5} items={d.results.by_class.map((c) => ({
              label: `${c.class_name.replace("Class ", "")}${c.class_section}`, value: c.average_gpa,
              note: `${c.average_gpa.toFixed(2)} · ${c.pass_rate}%`,
            }))} />
          )}
        </section>

        <section className="panel">
          <h2>Grade distribution</h2>
          <Columns items={d.results.grade_distribution.map((g) => ({ label: g.label, value: g.count, color: GRADE_COLORS[g.label] }))} />
        </section>

        <section className="panel">
          <h2>Attendance, last days</h2>
          {d.attendance.length === 0 ? <Empty text="No attendance yet." /> : (
            <Columns max={100} items={d.attendance.map((a) => ({ label: formatDate(a.date, { day: "numeric", month: "short" }), value: a.percentage, note: a.percentage + "%" }))} />
          )}
        </section>

        <section className="panel">
          <h2>Blood groups</h2>
          <Bars items={d.blood_groups.map((b) => ({ label: b.label, value: b.count, color: "#d7262e" }))} />
        </section>

        <section className="panel">
          <div className="panel-head"><h2>Top students</h2><Link to="/admin/results" className="link">All results →</Link></div>
          <table className="table compact">
            <thead><tr><th>#</th><th>Name</th><th>Class</th><th className="num">GPA</th></tr></thead>
            <tbody>
              {d.results.top_students.map((s, i) => (
                <tr key={s.student_id}>
                  <td>{i + 1}</td>
                  <td><b>{s.name}</b><br /><span className="muted small">Roll {s.roll_no}</span></td>
                  <td>{s.class_name.replace("Class ", "")} {s.class_section}</td>
                  <td className="num"><GradeBadge grade={gradeForGPA(s.gpa)} /> {s.gpa.toFixed(2)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>

        <section className="panel">
          <div className="panel-head"><h2>Recent notices</h2><Link to="/admin/notices" className="link">Notice board →</Link></div>
          <NoticeList items={d.recent_notices} />
        </section>

        {isAdmin && (
          <section className="panel span-2 mini-stats">
            <div><b>{d.counts.teachers}</b><span>Teachers</span></div>
            <div><b>{d.counts.classes}</b><span>Class sections</span></div>
            <div><b>{d.counts.subjects}</b><span>Subjects</span></div>
            <div><b>{d.counts.exams}</b><span>Exams</span></div>
            <div><b>{d.counts.admissions}</b><span>Admission enquiries</span></div>
            <div><b>{d.counts.messages}</b><span>Messages</span></div>
            <div><b>{taka(d.fees.paid_amount)}</b><span>Fees collected</span></div>
          </section>
        )}
        {!isAdmin && (
          <section className="panel span-2">
            <h2>My subjects</h2>
            <ul className="chips">{d.my_subjects.map((s) => <li key={s.id}>{s.name} · {s.class_name.replace("Class ", "")}{s.class_section}</li>)}</ul>
          </section>
        )}
      </div>
    </>
  );
}
