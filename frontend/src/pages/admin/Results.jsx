import { useCallback, useEffect, useState } from "react";
import Icon from "../../components/Icon.jsx";
import { Empty, GradeBadge, Loading, Modal, Status } from "../../components/Common.jsx";
import { del, errorText, get, post, put } from "../../api.js";
import { useAuth } from "../../auth.jsx";
import { SCHOOL, formatDate, gradeForMarks, ordinal } from "../../utils.js";
import { ClassSelect, classLabel, useClasses } from "./shared.jsx";
import { PageHead } from "./Admin.jsx";

export default function Results() {
  const { user } = useAuth();
  const isAdmin = user.role === "admin";
  const [classes] = useClasses();
  const [classId, setClassId] = useState(0);
  const [exams, setExams] = useState([]);
  const [examId, setExamId] = useState(0);
  const [sheet, setSheet] = useState(null);
  const [editable, setEditable] = useState([]);
  const [mode, setMode] = useState("view");
  const [newExam, setNewExam] = useState(false);
  const [err, setErr] = useState(null);

  useEffect(() => {
    if (!classId && classes.length) setClassId(classes[0].id);
  }, [classes, classId]);

  const loadExams = useCallback(() => {
    if (!classId) return;
    get("/exams", { class_id: classId, limit: 50 }).then((d) => {
      setExams(d.items);
      setExamId(d.items[0]?.id || 0);
    });
    get("/subjects", { class_id: classId, limit: 100 }).then((d) => setEditable(d.items.map((s) => s.id))).catch(() => setEditable([]));
  }, [classId]);
  useEffect(loadExams, [loadExams]);

  const loadSheet = useCallback(() => {
    setSheet(null);
    setErr(null);
    if (!examId) return;
    get(`/exams/${examId}/results`).then(setSheet).catch((e) => setErr(errorText(e)));
  }, [examId]);
  useEffect(loadSheet, [loadSheet]);

  async function deleteExam() {
    const ex = exams.find((e) => e.id === examId);
    if (!window.confirm(`Delete "${ex.name}" of ${ex.class_name} ${ex.class_section} and all its marks?`)) return;
    try {
      await del(`/exams/${examId}`);
      loadExams();
    } catch (e) {
      setErr(errorText(e));
    }
  }

  return (
    <>
      <PageHead title="Exams & results" sub="Result sheet of a class, ranked by GPA and then total marks.">
        {isAdmin && <button className="btn btn-green" onClick={() => setNewExam(true)}><Icon name="plus" size={18} /> New exam</button>}
      </PageHead>

      <div className="toolbar">
        <ClassSelect classes={classes} value={classId} onChange={(v) => { setClassId(v); setMode("view"); }} />
        <select value={examId} onChange={(e) => { setExamId(Number(e.target.value)); setMode("view"); }}>
          {exams.length === 0 && <option value="0">No exams yet</option>}
          {exams.map((x) => <option key={x.id} value={x.id}>{x.name} · {formatDate(x.exam_date)}</option>)}
        </select>
        {sheet && (
          <div className="head-actions">
            <button className={"btn btn-sm " + (mode === "edit" ? "btn-green" : "btn-ghost")} onClick={() => setMode(mode === "edit" ? "view" : "edit")}>
              <Icon name="edit" size={16} /> {mode === "edit" ? "Back to result sheet" : "Enter marks"}
            </button>
            <button className="btn btn-ghost btn-sm" onClick={() => window.print()}><Icon name="print" size={16} /> Print</button>
            {isAdmin && <button className="btn btn-danger btn-sm" onClick={deleteExam}><Icon name="trash" size={16} /></button>}
          </div>
        )}
      </div>

      {err && <Status msg={{ ok: false, text: err }} />}
      {!examId ? <Empty text="Choose a class that has an exam, or create a new exam." /> : !sheet ? <Loading /> :
        mode === "edit"
          ? <MarkGrid sheet={sheet} editable={editable} onSaved={() => { setMode("view"); loadSheet(); }} />
          : <ResultSheet sheet={sheet} />}

      {newExam && <NewExam classes={classes} onClose={() => setNewExam(false)} onSaved={() => { setNewExam(false); loadExams(); }} />}
    </>
  );
}

function ResultSheet({ sheet }) {
  return (
    <div className="panel no-pad printable">
      <div className="print-only print-title">
        <b>{SCHOOL.nameEn}</b><span>{sheet.exam.name} · {sheet.exam.class_name} Section {sheet.exam.class_section}</span>
      </div>
      <div className="sheet-summary">
        <span><b>{sheet.appeared}</b> appeared</span>
        <span><b>{sheet.pass_count}</b> passed</span>
        <span><b>{sheet.pass_rate}%</b> pass rate</span>
        <span><b>{sheet.average_gpa.toFixed(2)}</b> average GPA</span>
      </div>
      <div className="table-wrap">
        <table className="table sheet">
          <thead>
            <tr>
              <th>Pos.</th><th>Roll</th><th>Name</th>
              {sheet.subjects.map((s) => <th key={s.id} className="num" title={s.name}>{short(s.name)}</th>)}
              <th className="num">Total</th><th className="num">GPA</th><th className="num">Grade</th>
            </tr>
          </thead>
          <tbody>
            {sheet.rows.map((r) => {
              const bySubject = Object.fromEntries(r.subjects.map((s) => [s.subject_id, s]));
              return (
                <tr key={r.student_id} className={r.passed ? "" : "failed"}>
                  <td><b>{r.subjects.length ? ordinal(r.position) : "–"}</b></td>
                  <td>{r.roll_no}</td>
                  <td>{r.student_name}</td>
                  {sheet.subjects.map((s) => {
                    const m = bySubject[s.id];
                    return <td key={s.id} className={"num" + (m?.grade === "F" ? " fail-text" : "")}>{m ? m.marks_obtained : "–"}</td>;
                  })}
                  <td className="num"><b>{r.total}</b></td>
                  <td className="num"><b>{r.gpa.toFixed(2)}</b></td>
                  <td className="num"><GradeBadge grade={r.grade} /></td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </div>
  );
}

// All students x all subjects as inputs. Teachers only get inputs for their own subjects.
function MarkGrid({ sheet, editable, onSaved }) {
  const [marks, setMarks] = useState(() => {
    const m = {};
    sheet.rows.forEach((r) => r.subjects.forEach((s) => { m[`${r.student_id}_${s.subject_id}`] = s.marks_obtained; }));
    return m;
  });
  const [msg, setMsg] = useState(null);
  const [busy, setBusy] = useState(false);

  async function save() {
    const list = [];
    for (const r of sheet.rows) {
      for (const s of sheet.subjects) {
        const v = marks[`${r.student_id}_${s.id}`];
        if (!editable.includes(s.id) || v === undefined || v === "") continue;
        const n = Number(v);
        if (isNaN(n) || n < 0 || n > 100) return setMsg({ ok: false, text: `Check the ${s.name} mark of roll ${r.roll_no} (0 to 100).` });
        list.push({ student_id: r.student_id, subject_id: s.id, marks_obtained: n });
      }
    }
    if (!list.length) return setMsg({ ok: false, text: "Nothing to save." });
    setBusy(true);
    try {
      await put(`/exams/${sheet.exam.id}/marks`, { marks: list });
      onSaved();
    } catch (err) {
      setMsg({ ok: false, text: errorText(err) });
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="panel no-pad">
      <p className="panel-note">Type marks out of 100. Grey columns belong to other teachers. The grade colour updates as you type.</p>
      <div className="table-wrap">
        <table className="table sheet grid-input">
          <thead>
            <tr><th>Roll</th><th>Name</th>{sheet.subjects.map((s) => <th key={s.id} className="num" title={s.name}>{short(s.name)}</th>)}</tr>
          </thead>
          <tbody>
            {sheet.rows.map((r) => (
              <tr key={r.student_id}>
                <td>{r.roll_no}</td>
                <td>{r.student_name}</td>
                {sheet.subjects.map((s) => {
                  const key = `${r.student_id}_${s.id}`;
                  const v = marks[key];
                  const can = editable.includes(s.id);
                  const g = v !== undefined && v !== "" ? gradeForMarks(Number(v)) : "";
                  return (
                    <td key={s.id} className="num">
                      <input className={"mark-input " + (g ? "g-" + g.replace("+", "p").replace("-", "m") : "")} type="number" min="0" max="100" step="0.5"
                        disabled={!can} value={v ?? ""} aria-label={`${s.name} marks of ${r.student_name}`}
                        onChange={(e) => setMarks({ ...marks, [key]: e.target.value })} />
                    </td>
                  );
                })}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <div className="panel-foot">
        <button className="btn btn-green" onClick={save} disabled={busy}>{busy ? "Saving…" : "Save all marks"}</button>
        <Status msg={msg} />
      </div>
    </div>
  );
}

function NewExam({ classes, onClose, onSaved }) {
  const [form, setForm] = useState({ name: "Annual Examination", exam_date: "", class_id: classes[0]?.id || 0, allSections: true });
  const [msg, setMsg] = useState(null);

  async function save(e) {
    e.preventDefault();
    const chosen = classes.find((c) => c.id === form.class_id);
    const targets = form.allSections ? classes.filter((c) => c.name === chosen.name) : [chosen];
    try {
      for (const c of targets) await post("/exams", { name: form.name, exam_date: form.exam_date, class_id: c.id });
      onSaved();
    } catch (err) {
      setMsg({ ok: false, text: errorText(err) });
    }
  }

  return (
    <Modal title="New exam" onClose={onClose}>
      <form className="form" onSubmit={save}>
        <label>Exam name<input required value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} /></label>
        <label>Date<input required type="date" value={form.exam_date} onChange={(e) => setForm({ ...form, exam_date: e.target.value })} /></label>
        <label>Class<ClassSelect classes={classes} value={form.class_id} onChange={(v) => setForm({ ...form, class_id: v })} /></label>
        <label className="check">
          <input type="checkbox" checked={form.allSections} onChange={(e) => setForm({ ...form, allSections: e.target.checked })} />
          Create it for every section of {classLabel(classes.find((c) => c.id === form.class_id)).split(" · ")[0]}
        </label>
        <button className="btn btn-green">Create exam</button>
        <Status msg={msg} />
      </form>
    </Modal>
  );
}

function short(name) {
  const map = { "Bangladesh & Global Studies": "BGS", "Religion & Moral Education": "Religion", Mathematics: "Math" };
  return map[name] || name;
}
