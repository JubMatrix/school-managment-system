import { useCallback, useEffect, useState } from "react";
import Icon from "../../components/Icon.jsx";
import { Empty, Loading, Modal, Pager, Status } from "../../components/Common.jsx";
import { del, errorText, get, patch, post } from "../../api.js";
import { formatDate, taka } from "../../utils.js";
import { ClassSelect, classStudents, useClasses } from "./shared.jsx";
import { PageHead } from "./Admin.jsx";

export default function Fees() {
  const [classes] = useClasses();
  const [filter, setFilter] = useState({ class_id: 0, status: "", search: "" });
  const [page, setPage] = useState(1);
  const [data, setData] = useState(null);
  const [msg, setMsg] = useState(null);
  const [adding, setAdding] = useState(false);

  const load = useCallback(() => {
    get("/fees", { class_id: filter.class_id || undefined, status: filter.status || undefined, search: filter.search || undefined, page, limit: 15 })
      .then(setData)
      .catch((e) => setMsg({ ok: false, text: errorText(e) }));
  }, [filter, page]);
  useEffect(() => {
    const t = setTimeout(load, 250);
    return () => clearTimeout(t);
  }, [load]);

  async function toggle(f) {
    try {
      await patch(`/fees/${f.id}/status`, { status: f.status === "paid" ? "unpaid" : "paid" });
      load();
    } catch (e) {
      setMsg({ ok: false, text: errorText(e) });
    }
  }
  async function remove(f) {
    if (!window.confirm(`Delete "${f.title}" of ${f.student_name}?`)) return;
    await del(`/fees/${f.id}`).catch((e) => setMsg({ ok: false, text: errorText(e) }));
    load();
  }
  const setF = (k, v) => { setFilter({ ...filter, [k]: v }); setPage(1); };
  const now = new Date().toISOString().slice(0, 10);

  return (
    <>
      <PageHead title="Fees" sub="Tuition and exam fees. Click Paid / Unpaid to change the status.">
        <button className="btn btn-green" onClick={() => setAdding(true)}><Icon name="plus" size={18} /> Add fee</button>
      </PageHead>
      <div className="toolbar">
        <ClassSelect classes={classes} value={filter.class_id} onChange={(v) => setF("class_id", v)} allLabel="All classes" />
        <select value={filter.status} onChange={(e) => setF("status", e.target.value)}>
          <option value="">Paid and unpaid</option><option value="unpaid">Unpaid only</option><option value="paid">Paid only</option>
        </select>
        <div className="search"><Icon name="search" size={18} /><input placeholder="Search name, roll or fee" value={filter.search} onChange={(e) => setF("search", e.target.value)} /></div>
      </div>
      <Status msg={msg} />
      {!data ? <Loading /> : data.items.length === 0 ? <Empty text="No fees match." /> : (
        <div className="panel no-pad">
          <div className="table-wrap">
            <table className="table">
              <thead><tr><th>Student</th><th>Class</th><th>Fee</th><th className="num">Amount</th><th>Due</th><th>Status</th><th /></tr></thead>
              <tbody>
                {data.items.map((f) => (
                  <tr key={f.id}>
                    <td><b>{f.student_name}</b><br /><span className="muted small">Roll {f.roll_no}</span></td>
                    <td>{f.class_name.replace("Class ", "")} {f.class_section}</td>
                    <td>{f.title}</td>
                    <td className="num">{taka(f.amount)}</td>
                    <td>{formatDate(f.due_date)}</td>
                    <td>
                      <button className={"pill btn-pill " + (f.status === "paid" ? "green" : f.due_date < now ? "red" : "amber")} onClick={() => toggle(f)} title="Click to change">
                        {f.status === "paid" ? "Paid" : f.due_date < now ? "Overdue" : "Unpaid"}
                      </button>
                    </td>
                    <td className="row-actions"><button className="icon-btn" onClick={() => remove(f)} aria-label="Delete fee"><Icon name="trash" size={16} /></button></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <Pager data={data} onPage={setPage} />
        </div>
      )}
      {adding && <AddFee classes={classes} onClose={() => setAdding(false)} onSaved={(text) => { setAdding(false); setMsg({ ok: true, text }); load(); }} />}
    </>
  );
}

function AddFee({ classes, onClose, onSaved }) {
  const [form, setForm] = useState({ class_id: classes[0]?.id || 0, student_id: 0, title: "", amount: "", due_date: "" });
  const [students, setStudents] = useState([]);
  const [msg, setMsg] = useState(null);

  useEffect(() => {
    if (form.class_id) classStudents(form.class_id).then(setStudents);
  }, [form.class_id]);

  async function save(e) {
    e.preventDefault();
    const body = { title: form.title, amount: Number(form.amount), due_date: form.due_date };
    try {
      if (form.student_id) {
        await post("/fees", { ...body, student_id: form.student_id });
        onSaved("Fee added.");
      } else {
        const res = await post("/fees/class", { ...body, class_id: form.class_id });
        onSaved(`Fee added for ${res.data.created} students.`);
      }
    } catch (err) {
      setMsg({ ok: false, text: errorText(err) });
    }
  }

  return (
    <Modal title="Add fee" onClose={onClose}>
      <form className="form" onSubmit={save}>
        <label>Class<ClassSelect classes={classes} value={form.class_id} onChange={(v) => setForm({ ...form, class_id: v, student_id: 0 })} /></label>
        <label>Student
          <select value={form.student_id} onChange={(e) => setForm({ ...form, student_id: Number(e.target.value) })}>
            <option value={0}>Everyone in this class</option>
            {students.map((s) => <option key={s.id} value={s.id}>{s.roll_no} · {s.name}</option>)}
          </select>
        </label>
        <label>Fee title<input required value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} placeholder="Tuition Fee - January 2027" /></label>
        <div className="grid-2">
          <label>Amount (৳)<input required type="number" min="1" step="0.01" value={form.amount} onChange={(e) => setForm({ ...form, amount: e.target.value })} /></label>
          <label>Due date<input required type="date" value={form.due_date} onChange={(e) => setForm({ ...form, due_date: e.target.value })} /></label>
        </div>
        <button className="btn btn-green">Add fee</button>
        <Status msg={msg} />
      </form>
    </Modal>
  );
}
