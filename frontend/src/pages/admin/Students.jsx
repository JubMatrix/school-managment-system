import { useCallback, useEffect, useState } from "react";
import Icon from "../../components/Icon.jsx";
import Marksheet from "../../components/Marksheet.jsx";
import { Avatar, Empty, GradeBadge, Loading, Modal, Pager, Status } from "../../components/Common.jsx";
import { FeeTable } from "../Portal.jsx";
import { del, errorText, get, post, put } from "../../api.js";
import { useAuth } from "../../auth.jsx";
import { BLOOD_GROUPS, SCHOOL, formatDate, gradeForMarks } from "../../utils.js";
import { ClassSelect, useClasses } from "./shared.jsx";
import { PageHead } from "./Admin.jsx";

export default function Students() {
  const { user } = useAuth();
  const isAdmin = user.role === "admin";
  const [classes] = useClasses();
  const [classId, setClassId] = useState(0);
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [data, setData] = useState(null);
  const [err, setErr] = useState(null);
  const [openId, setOpenId] = useState(null);
  const [editing, setEditing] = useState(null); // null, "new" or a student

  const load = useCallback(() => {
    setErr(null);
    get("/students", { class_id: classId || undefined, search: search || undefined, page, limit: 15 })
      .then(setData)
      .catch((e) => setErr(errorText(e)));
  }, [classId, search, page]);

  useEffect(() => {
    const t = setTimeout(load, 250); // wait until typing stops
    return () => clearTimeout(t);
  }, [load]);

  return (
    <>
      <PageHead title="Students" sub={data ? `${data.total} students found` : ""}>
        {isAdmin && <button className="btn btn-green" onClick={() => setEditing("new")}><Icon name="plus" size={18} /> Add student</button>}
      </PageHead>

      <div className="toolbar">
        <ClassSelect classes={classes} value={classId} onChange={(v) => { setClassId(v); setPage(1); }} allLabel="All classes" />
        <div className="search">
          <Icon name="search" size={18} />
          <input placeholder="Search name, roll, email, father's name or blood group" value={search}
            onChange={(e) => { setSearch(e.target.value); setPage(1); }} />
        </div>
      </div>

      {err && <Status msg={{ ok: false, text: err }} />}
      {!data ? <Loading /> : data.items.length === 0 ? <Empty text="No students match." /> : (
        <div className="panel no-pad">
          <div className="table-wrap">
            <table className="table hover">
              <thead><tr><th>Student</th><th>Roll</th><th>Class</th><th>Father</th><th>Blood</th><th>Phone</th><th /></tr></thead>
              <tbody>
                {data.items.map((s) => (
                  <tr key={s.id} onClick={() => setOpenId(s.id)}>
                    <td><span className="cell-user"><Avatar name={s.name} size={34} /><span><b>{s.name}</b><small>{s.email}</small></span></span></td>
                    <td>{s.roll_no}</td>
                    <td>{s.class_name.replace("Class ", "")} {s.class_section}</td>
                    <td>{s.father_name || "–"}</td>
                    <td>{s.blood_group ? <span className="pill red">{s.blood_group}</span> : "–"}</td>
                    <td>{s.guardian_phone || "–"}</td>
                    <td>{!s.is_active && <span className="pill">Inactive</span>}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <Pager data={data} onPage={setPage} />
        </div>
      )}

      {openId && (
        <StudentProfile id={openId} isAdmin={isAdmin} onClose={() => setOpenId(null)}
          onEdit={(s) => { setOpenId(null); setEditing(s); }}
          onDeleted={() => { setOpenId(null); load(); }} />
      )}
      {editing && (
        <StudentForm student={editing === "new" ? null : editing} classes={classes}
          onClose={() => setEditing(null)} onSaved={(s) => { setEditing(null); load(); setOpenId(s.id); }} />
      )}
    </>
  );
}

function StudentProfile({ id, isAdmin, onClose, onEdit, onDeleted }) {
  const [st, setSt] = useState(null);
  const [results, setResults] = useState(null);
  const [att, setAtt] = useState(null);
  const [fees, setFees] = useState(null);
  const [tab, setTab] = useState("marks");
  const [marksFor, setMarksFor] = useState(false);
  const [err, setErr] = useState(null);

  const loadResults = useCallback(() => get(`/results/student/${id}`).then(setResults), [id]);

  useEffect(() => {
    get(`/students/${id}`).then(setSt).catch((e) => setErr(errorText(e)));
    loadResults().catch(() => {});
    get(`/attendance/reports/student/${id}`).then(setAtt).catch(() => {});
    if (isAdmin) get(`/fees/student/${id}`).then(setFees).catch(() => {});
  }, [id, isAdmin, loadResults]);

  async function remove() {
    if (!window.confirm(`Delete ${st.name}? Their marks, attendance and fees are deleted too.`)) return;
    try {
      await del(`/students/${id}`);
      onDeleted();
    } catch (e) {
      setErr(errorText(e));
    }
  }

  return (
    <Modal title="Student profile" onClose={onClose} wide>
      {err && <Status msg={{ ok: false, text: err }} />}
      {!st ? <Loading /> : (
        <div className="printable">
          <div className="print-only print-title"><b>{SCHOOL.nameEn}</b><span>Student marksheet</span></div>
          <div className="profile-head">
            <Avatar name={st.name} size={64} />
            <div>
              <h2>{st.name}</h2>
              <p>Roll {st.roll_no} · {st.class_name} · Section {st.class_section} {!st.is_active && <span className="pill">Inactive</span>}</p>
            </div>
            <div className="head-actions no-print">
              <button className="btn btn-ghost btn-sm" onClick={() => window.print()}><Icon name="print" size={16} /> Print</button>
              {isAdmin && <button className="btn btn-ghost btn-sm" onClick={() => onEdit(st)}><Icon name="edit" size={16} /> Edit</button>}
              {isAdmin && <button className="btn btn-danger btn-sm" onClick={remove}><Icon name="trash" size={16} /> Delete</button>}
            </div>
          </div>
          <dl className="details">
            <div><dt>Father</dt><dd>{st.father_name || "–"}</dd></div>
            <div><dt>Mother</dt><dd>{st.mother_name || "–"}</dd></div>
            <div><dt>Date of birth</dt><dd>{formatDate(st.date_of_birth)}</dd></div>
            <div><dt>Blood group</dt><dd>{st.blood_group || "–"}</dd></div>
            <div><dt>Gender</dt><dd>{st.gender || "–"}</dd></div>
            <div><dt>Religion</dt><dd>{st.religion || "–"}</dd></div>
            <div><dt>Guardian</dt><dd>{st.guardian_name || "–"}</dd></div>
            <div><dt>Phone</dt><dd>{st.guardian_phone || "–"}</dd></div>
            <div className="full"><dt>Address</dt><dd>{st.address || "–"}</dd></div>
          </dl>

          <div className="tabs no-print">
            <button className={"tab" + (tab === "marks" ? " active" : "")} onClick={() => setTab("marks")}>Marksheets</button>
            <button className={"tab" + (tab === "att" ? " active" : "")} onClick={() => setTab("att")}>Attendance</button>
            {isAdmin && <button className={"tab" + (tab === "fees" ? " active" : "")} onClick={() => setTab("fees")}>Fees</button>}
          </div>

          {tab === "marks" && (
            <>
              <div className="no-print right"><button className="btn btn-green btn-sm" onClick={() => setMarksFor(true)}><Icon name="edit" size={16} /> Enter / edit marks</button></div>
              {!results ? <Loading /> : <Marksheet results={results.results} />}
            </>
          )}
          {tab === "att" && (!att ? <Loading /> : (
            <div className="stat-row small">
              <div className="stat"><span>Days marked</span><b>{att.summary.total_days}</b></div>
              <div className="stat"><span>Present</span><b>{att.summary.present_days}</b></div>
              <div className="stat"><span>Late</span><b>{att.summary.late_days}</b></div>
              <div className="stat"><span>Absent</span><b>{att.summary.absent_days}</b></div>
              <div className="stat"><span>Attendance</span><b>{att.summary.attendance_percentage}%</b></div>
            </div>
          ))}
          {tab === "fees" && (!fees ? <Loading /> : <FeeTable fees={fees.fees} />)}
        </div>
      )}
      {marksFor && st && (
        <MarksEditor student={st} results={results?.results || []} onClose={() => setMarksFor(false)}
          onSaved={() => { setMarksFor(false); loadResults(); }} />
      )}
    </Modal>
  );
}

// Enter the marks of one student for one exam. Grades update while typing.
function MarksEditor({ student, results, onClose, onSaved }) {
  const [exams, setExams] = useState([]);
  const [examId, setExamId] = useState(0);
  const [subjects, setSubjects] = useState([]);
  const [marks, setMarks] = useState({});
  const [msg, setMsg] = useState(null);

  useEffect(() => {
    get("/exams", { class_id: student.class_id, limit: 50 }).then((d) => {
      setExams(d.items);
      if (d.items.length) setExamId(d.items[0].id);
    });
    // teachers only get the subjects they teach, so only those can be edited
    get("/subjects", { class_id: student.class_id, limit: 100 }).then((d) => setSubjects(d.items.sort((a, b) => a.id - b.id)));
  }, [student.class_id]);

  useEffect(() => {
    const r = results.find((x) => x.exam_id === examId);
    const m = {};
    r?.subjects.forEach((s) => { m[s.subject_id] = s.marks_obtained; });
    setMarks(m);
    setMsg(null);
  }, [examId, results]);

  async function save(e) {
    e.preventDefault();
    const list = subjects
      .filter((s) => marks[s.id] !== undefined && marks[s.id] !== "")
      .map((s) => ({ student_id: student.id, subject_id: s.id, marks_obtained: Number(marks[s.id]) }));
    if (!list.length) return setMsg({ ok: false, text: "Type at least one mark." });
    if (list.some((m) => isNaN(m.marks_obtained) || m.marks_obtained < 0 || m.marks_obtained > 100)) {
      return setMsg({ ok: false, text: "Marks must be between 0 and 100." });
    }
    try {
      await put(`/exams/${examId}/marks`, { marks: list });
      onSaved();
    } catch (err) {
      setMsg({ ok: false, text: errorText(err) });
    }
  }

  return (
    <Modal title={`Marks · ${student.name}`} onClose={onClose}>
      {exams.length === 0 ? <Empty text="No exam created for this class yet. Create one in Exams & results." /> : (
        <form className="form" onSubmit={save}>
          <label>Exam
            <select value={examId} onChange={(e) => setExamId(Number(e.target.value))}>
              {exams.map((x) => <option key={x.id} value={x.id}>{x.name} ({formatDate(x.exam_date)})</option>)}
            </select>
          </label>
          <table className="table compact">
            <thead><tr><th>Subject</th><th className="num">Marks (of 100)</th><th className="num">Grade</th></tr></thead>
            <tbody>
              {subjects.map((s) => (
                <tr key={s.id}>
                  <td>{s.name}</td>
                  <td className="num">
                    <input className="mark-input" type="number" min="0" max="100" step="0.5" value={marks[s.id] ?? ""}
                      onChange={(e) => setMarks({ ...marks, [s.id]: e.target.value })} />
                  </td>
                  <td className="num">{marks[s.id] !== undefined && marks[s.id] !== "" ? <GradeBadge grade={gradeForMarks(Number(marks[s.id]))} /> : "–"}</td>
                </tr>
              ))}
            </tbody>
          </table>
          <button className="btn btn-green">Save marks</button>
          <Status msg={msg} />
        </form>
      )}
    </Modal>
  );
}

function StudentForm({ student, classes, onClose, onSaved }) {
  const isNew = !student;
  const [form, setForm] = useState(() => ({
    name: student?.name || "",
    email: student?.email || "",
    password: "",
    roll_no: student?.roll_no || "",
    class_id: student?.class_id || classes[0]?.id || 0,
    gender: student?.gender || "",
    date_of_birth: student?.date_of_birth || "",
    religion: student?.religion || "",
    blood_group: student?.blood_group || "",
    father_name: student?.father_name || "",
    mother_name: student?.mother_name || "",
    guardian_name: student?.guardian_name || "",
    guardian_phone: student?.guardian_phone || "",
    address: student?.address || "",
    is_active: student ? student.is_active : true,
  }));
  const [msg, setMsg] = useState(null);
  const [busy, setBusy] = useState(false);
  const set = (k) => (e) => setForm({ ...form, [k]: e.target.type === "checkbox" ? e.target.checked : e.target.value });

  async function save(e) {
    e.preventDefault();
    setBusy(true);
    const body = { ...form, class_id: Number(form.class_id), date_of_birth: form.date_of_birth || null };
    if (!isNew) delete body.password;
    try {
      const res = isNew ? await post("/students", body) : await put(`/students/${student.id}`, body);
      onSaved(res.data);
    } catch (err) {
      setMsg({ ok: false, text: errorText(err) });
    } finally {
      setBusy(false);
    }
  }

  return (
    <Modal title={isNew ? "Add student" : `Edit ${student.name}`} onClose={onClose} wide>
      <form className="form" onSubmit={save}>
        <div className="grid-3">
          <label>Full name<input required value={form.name} onChange={set("name")} /></label>
          <label>Roll number<input required value={form.roll_no} onChange={set("roll_no")} placeholder="e.g. 090206" /></label>
          <label>Class<ClassSelect classes={classes} value={form.class_id} onChange={(v) => setForm({ ...form, class_id: v })} required /></label>
          <label>Email (login)<input required type="email" value={form.email} onChange={set("email")} /></label>
          {isNew && <label>First password<input required minLength={8} value={form.password} onChange={set("password")} placeholder="at least 8 characters" /></label>}
          <label>Date of birth<input type="date" value={form.date_of_birth} onChange={set("date_of_birth")} /></label>
          <label>Gender
            <select value={form.gender} onChange={set("gender")}><option value="">–</option><option>Male</option><option>Female</option></select>
          </label>
          <label>Religion<input value={form.religion} onChange={set("religion")} /></label>
          <label>Blood group
            <select value={form.blood_group} onChange={set("blood_group")}><option value="">–</option>{BLOOD_GROUPS.map((b) => <option key={b}>{b}</option>)}</select>
          </label>
          <label>Father's name<input value={form.father_name} onChange={set("father_name")} /></label>
          <label>Mother's name<input value={form.mother_name} onChange={set("mother_name")} /></label>
          <label>Guardian's name<input value={form.guardian_name} onChange={set("guardian_name")} /></label>
          <label>Guardian's phone<input value={form.guardian_phone} onChange={set("guardian_phone")} /></label>
        </div>
        <label>Address<input value={form.address} onChange={set("address")} /></label>
        {!isNew && <label className="check"><input type="checkbox" checked={form.is_active} onChange={set("is_active")} /> Active (can log in)</label>}
        <button className="btn btn-green" disabled={busy}>{busy ? "Saving…" : "Save student"}</button>
        <Status msg={msg} />
      </form>
    </Modal>
  );
}
