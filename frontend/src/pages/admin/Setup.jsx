import { useCallback, useEffect, useState } from "react";
import Icon from "../../components/Icon.jsx";
import { Avatar, Empty, Loading, Modal, Status } from "../../components/Common.jsx";
import { del, errorText, get, post, put } from "../../api.js";
import { ClassSelect, classLabel, useClasses } from "./shared.jsx";
import { PageHead } from "./Admin.jsx";

export default function Setup() {
  const [classes, reloadClasses] = useClasses();
  const [teachers, setTeachers] = useState(null);
  const [msg, setMsg] = useState(null);
  const [editingTeacher, setEditingTeacher] = useState(null);

  const loadTeachers = useCallback(() => {
    get("/teachers", { limit: 100 }).then((d) => setTeachers(d.items.sort((a, b) => a.id - b.id))).catch((e) => setMsg({ ok: false, text: errorText(e) }));
  }, []);
  useEffect(loadTeachers, [loadTeachers]);

  async function removeTeacher(t) {
    if (!window.confirm(`Delete ${t.name}? This only works if they have no subjects.`)) return;
    try {
      await del(`/teachers/${t.id}`);
      loadTeachers();
    } catch (e) {
      setMsg({ ok: false, text: errorText(e) });
    }
  }

  return (
    <>
      <PageHead title="Classes & teachers" sub="Class sections, their subjects and the teachers who take them." />
      <Status msg={msg} />
      <div className="grid-dash">
        <ClassesPanel classes={classes} reload={reloadClasses} setMsg={setMsg} />
        <SubjectsPanel classes={classes} teachers={teachers || []} setMsg={setMsg} />
        <section className="panel span-2">
          <div className="panel-head">
            <h2>Teachers</h2>
            <button className="btn btn-green btn-sm" onClick={() => setEditingTeacher("new")}><Icon name="plus" size={16} /> Add teacher</button>
          </div>
          {!teachers ? <Loading /> : (
            <div className="table-wrap">
              <table className="table">
                <thead><tr><th>Name</th><th>Designation</th><th>Qualification</th><th>Phone</th><th /></tr></thead>
                <tbody>
                  {teachers.map((t) => (
                    <tr key={t.id}>
                      <td><span className="cell-user"><Avatar name={t.name} size={32} /><span><b>{t.name}</b><small>{t.email}</small></span></span></td>
                      <td>{t.designation || "–"}</td>
                      <td>{t.qualification || "–"}</td>
                      <td>{t.phone || "–"}</td>
                      <td className="row-actions">
                        {!t.is_active && <span className="pill">Inactive</span>}
                        <button className="icon-btn" onClick={() => setEditingTeacher(t)} aria-label="Edit teacher"><Icon name="edit" size={16} /></button>
                        <button className="icon-btn" onClick={() => removeTeacher(t)} aria-label="Delete teacher"><Icon name="trash" size={16} /></button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </section>
      </div>
      {editingTeacher && (
        <TeacherForm teacher={editingTeacher === "new" ? null : editingTeacher} onClose={() => setEditingTeacher(null)}
          onSaved={() => { setEditingTeacher(null); loadTeachers(); }} />
      )}
    </>
  );
}

function ClassesPanel({ classes, reload, setMsg }) {
  const [form, setForm] = useState({ name: "", section: "" });

  async function add(e) {
    e.preventDefault();
    try {
      await post("/classes", form);
      setForm({ name: "", section: "" });
      reload();
    } catch (err) {
      setMsg({ ok: false, text: errorText(err) });
    }
  }
  async function remove(c) {
    if (!window.confirm(`Delete ${classLabel(c)}?`)) return;
    try {
      await del(`/classes/${c.id}`);
      reload();
    } catch (err) {
      setMsg({ ok: false, text: errorText(err) });
    }
  }

  return (
    <section className="panel">
      <h2>Classes</h2>
      <form className="inline-form" onSubmit={add}>
        <input required placeholder="Class name, e.g. Class 9" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
        <input required placeholder="Section" value={form.section} onChange={(e) => setForm({ ...form, section: e.target.value })} style={{ maxWidth: 100 }} />
        <button className="btn btn-green btn-sm">Add</button>
      </form>
      <ul className="simple-list">
        {classes.map((c) => (
          <li key={c.id}>{classLabel(c)}<button className="icon-btn" onClick={() => remove(c)} aria-label="Delete class"><Icon name="trash" size={16} /></button></li>
        ))}
      </ul>
    </section>
  );
}

function SubjectsPanel({ classes, teachers, setMsg }) {
  const [classId, setClassId] = useState(0);
  const [subjects, setSubjects] = useState(null);
  const [form, setForm] = useState({ name: "", teacher_id: 0 });

  useEffect(() => {
    if (!classId && classes.length) setClassId(classes[0].id);
  }, [classes, classId]);

  const load = useCallback(() => {
    if (!classId) return;
    get("/subjects", { class_id: classId, limit: 100 }).then((d) => setSubjects(d.items.sort((a, b) => a.id - b.id)));
  }, [classId]);
  useEffect(load, [load]);

  async function add(e) {
    e.preventDefault();
    try {
      await post("/subjects", { name: form.name, class_id: classId, teacher_id: Number(form.teacher_id) });
      setForm({ name: "", teacher_id: 0 });
      load();
    } catch (err) {
      setMsg({ ok: false, text: errorText(err) });
    }
  }
  async function changeTeacher(s, teacherId) {
    try {
      await put(`/subjects/${s.id}`, { name: s.name, class_id: s.class_id, teacher_id: Number(teacherId) });
      load();
    } catch (err) {
      setMsg({ ok: false, text: errorText(err) });
    }
  }
  async function remove(s) {
    if (!window.confirm(`Delete ${s.name}? Its marks are deleted too.`)) return;
    try {
      await del(`/subjects/${s.id}`);
      load();
    } catch (err) {
      setMsg({ ok: false, text: errorText(err) });
    }
  }

  return (
    <section className="panel">
      <div className="panel-head"><h2>Subjects</h2><ClassSelect classes={classes} value={classId} onChange={setClassId} /></div>
      <form className="inline-form" onSubmit={add}>
        <input required placeholder="Subject" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
        <select required value={form.teacher_id} onChange={(e) => setForm({ ...form, teacher_id: e.target.value })}>
          <option value="">Teacher…</option>
          {teachers.map((t) => <option key={t.id} value={t.id}>{t.name}</option>)}
        </select>
        <button className="btn btn-green btn-sm">Add</button>
      </form>
      {!subjects ? <Loading /> : subjects.length === 0 ? <Empty text="No subjects yet." /> : (
        <ul className="simple-list">
          {subjects.map((s) => (
            <li key={s.id}>
              <span>{s.name}</span>
              <span className="row-actions">
                <select value={s.teacher_id} onChange={(e) => changeTeacher(s, e.target.value)} aria-label={`Teacher of ${s.name}`}>
                  {teachers.map((t) => <option key={t.id} value={t.id}>{t.name}</option>)}
                </select>
                <button className="icon-btn" onClick={() => remove(s)} aria-label="Delete subject"><Icon name="trash" size={16} /></button>
              </span>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

function TeacherForm({ teacher, onClose, onSaved }) {
  const isNew = !teacher;
  const [form, setForm] = useState({
    name: teacher?.name || "", email: teacher?.email || "", password: "", phone: teacher?.phone || "",
    qualification: teacher?.qualification || "", designation: teacher?.designation || "Assistant Teacher",
    is_active: teacher ? teacher.is_active : true,
  });
  const [msg, setMsg] = useState(null);
  const set = (k) => (e) => setForm({ ...form, [k]: e.target.type === "checkbox" ? e.target.checked : e.target.value });

  async function save(e) {
    e.preventDefault();
    const body = { ...form };
    if (!isNew) delete body.password;
    try {
      if (isNew) await post("/teachers", body);
      else await put(`/teachers/${teacher.id}`, body);
      onSaved();
    } catch (err) {
      setMsg({ ok: false, text: errorText(err) });
    }
  }

  return (
    <Modal title={isNew ? "Add teacher" : `Edit ${teacher.name}`} onClose={onClose}>
      <form className="form" onSubmit={save}>
        <label>Full name<input required value={form.name} onChange={set("name")} /></label>
        <div className="grid-2">
          <label>Email (login)<input required type="email" value={form.email} onChange={set("email")} /></label>
          {isNew ? <label>First password<input required minLength={8} value={form.password} onChange={set("password")} /></label>
            : <label>Phone<input value={form.phone} onChange={set("phone")} /></label>}
          {isNew && <label>Phone<input value={form.phone} onChange={set("phone")} /></label>}
          <label>Designation
            <select value={form.designation} onChange={set("designation")}>
              {["Headmaster", "Assistant Headmaster", "Senior Teacher", "Assistant Teacher"].map((d) => <option key={d}>{d}</option>)}
            </select>
          </label>
        </div>
        <label>Qualification<input value={form.qualification} onChange={set("qualification")} /></label>
        {!isNew && <label className="check"><input type="checkbox" checked={form.is_active} onChange={set("is_active")} /> Active (can log in)</label>}
        <button className="btn btn-green">Save teacher</button>
        <Status msg={msg} />
      </form>
    </Modal>
  );
}
