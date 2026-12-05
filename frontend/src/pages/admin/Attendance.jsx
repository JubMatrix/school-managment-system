import { useCallback, useEffect, useState } from "react";
import { Empty, Loading, Status } from "../../components/Common.jsx";
import { errorText, get, post } from "../../api.js";
import { today } from "../../utils.js";
import { ClassSelect, classStudents, useClasses } from "./shared.jsx";
import { PageHead } from "./Admin.jsx";

const STATUSES = ["present", "late", "absent"];

export default function Attendance() {
  const [classes] = useClasses();
  const [classId, setClassId] = useState(0);
  const [date, setDate] = useState(today());
  const [students, setStudents] = useState(null);
  const [marks, setMarks] = useState({});
  const [report, setReport] = useState(null);
  const [msg, setMsg] = useState(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (!classId && classes.length) setClassId(classes[0].id);
  }, [classes, classId]);

  const load = useCallback(async () => {
    if (!classId) return;
    setStudents(null);
    setMsg(null);
    try {
      const [list, existing, rep] = await Promise.all([
        classStudents(classId),
        get("/attendance", { class_id: classId, date, limit: 100 }),
        get(`/attendance/reports/class/${classId}`),
      ]);
      const m = {};
      list.forEach((s) => { m[s.id] = "present"; });
      existing.items.forEach((r) => { m[r.student_id] = r.status; });
      setMarks(m);
      setStudents(list);
      setReport(rep);
      if (existing.items.length) setMsg({ ok: true, text: "Attendance for this day is already saved. Changes will update it." });
    } catch (e) {
      setMsg({ ok: false, text: errorText(e) });
      setStudents([]);
    }
  }, [classId, date]);
  useEffect(() => { load(); }, [load]);

  async function save() {
    setBusy(true);
    try {
      await post("/attendance/mark", {
        class_id: classId, date,
        records: students.map((s) => ({ student_id: s.id, status: marks[s.id] })),
      });
      await load();
      setMsg({ ok: true, text: "Attendance saved." });
    } catch (e) {
      setMsg({ ok: false, text: errorText(e) });
    } finally {
      setBusy(false);
    }
  }

  const count = (st) => Object.values(marks).filter((v) => v === st).length;

  return (
    <>
      <PageHead title="Attendance" sub="Mark the daily attendance of a class. Everyone starts as present." />
      <div className="toolbar">
        <ClassSelect classes={classes} value={classId} onChange={setClassId} />
        <input type="date" value={date} max={today()} onChange={(e) => setDate(e.target.value)} />
        {students && students.length > 0 && (
          <span className="muted">{count("present")} present · {count("late")} late · {count("absent")} absent</span>
        )}
      </div>
      <Status msg={msg} />
      <div className="grid-dash">
        <section className="panel">
          <h2>Roll call</h2>
          {!students ? <Loading /> : students.length === 0 ? <Empty text="No students in this class." /> : (
            <>
              <ul className="roll-call">
                {students.map((s) => (
                  <li key={s.id}>
                    <span><b>{s.roll_no}</b> {s.name}</span>
                    <span className="seg small">
                      {STATUSES.map((st) => (
                        <button key={st} type="button" className={marks[s.id] === st ? "active " + st : ""} onClick={() => setMarks({ ...marks, [s.id]: st })}>
                          {st[0].toUpperCase() + st.slice(1)}
                        </button>
                      ))}
                    </span>
                  </li>
                ))}
              </ul>
              <button className="btn btn-green" onClick={save} disabled={busy}>{busy ? "Saving…" : "Save attendance"}</button>
            </>
          )}
        </section>
        <section className="panel">
          <h2>Class report</h2>
          {!report ? <Loading /> : (
            <>
              <p className="muted">Overall {report.summary.attendance_percentage}% over {report.summary.total_days} student-days.</p>
              <table className="table compact">
                <thead><tr><th>Roll</th><th>Name</th><th className="num">P</th><th className="num">L</th><th className="num">A</th><th className="num">%</th></tr></thead>
                <tbody>
                  {report.students.map((s) => (
                    <tr key={s.student_id} className={s.attendance_percentage < 75 && s.total_days ? "failed" : ""}>
                      <td>{s.roll_no}</td><td>{s.student_name}</td>
                      <td className="num">{s.present_days}</td><td className="num">{s.late_days}</td><td className="num">{s.absent_days}</td>
                      <td className="num"><b>{s.attendance_percentage}</b></td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </>
          )}
        </section>
      </div>
    </>
  );
}
