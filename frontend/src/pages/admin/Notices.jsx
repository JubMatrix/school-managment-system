import { useCallback, useEffect, useState } from "react";
import Icon from "../../components/Icon.jsx";
import { Loading, Modal, Pager, Status } from "../../components/Common.jsx";
import { NoticeList } from "../Portal.jsx";
import { del, errorText, get, post, put } from "../../api.js";
import { useAuth } from "../../auth.jsx";
import { NOTICE_CATEGORIES } from "../../utils.js";
import { PageHead } from "./Admin.jsx";

export default function Notices() {
  const { user } = useAuth();
  const [category, setCategory] = useState("");
  const [page, setPage] = useState(1);
  const [data, setData] = useState(null);
  const [editing, setEditing] = useState(null);
  const [msg, setMsg] = useState(null);

  const load = useCallback(() => {
    get("/notices", { category: category || undefined, page, limit: 10 }).then(setData).catch((e) => setMsg({ ok: false, text: errorText(e) }));
  }, [category, page]);
  useEffect(load, [load]);

  async function remove(n) {
    if (!window.confirm(`Delete the notice "${n.title}"?`)) return;
    try {
      await del(`/notices/${n.id}`);
      load();
    } catch (e) {
      setMsg({ ok: false, text: errorText(e) });
    }
  }

  const canEdit = (n) => user.role === "admin" || n.created_by === user.id;

  return (
    <>
      <PageHead title="Notice board" sub="Notices for everyone show on the home page too.">
        <button className="btn btn-green" onClick={() => setEditing("new")}><Icon name="plus" size={18} /> Post notice</button>
      </PageHead>
      <div className="toolbar">
        <div className="filter-chips">
          {["", ...NOTICE_CATEGORIES].map((c) => (
            <button key={c} className={"chip" + (category === c ? " active" : "")} onClick={() => { setCategory(c); setPage(1); }}>{c || "All"}</button>
          ))}
        </div>
      </div>
      <Status msg={msg} />
      {!data ? <Loading /> : (
        <section className="panel">
          <NoticeList items={data.items} actions={(n) => canEdit(n) && (
            <>
              <button className="icon-btn" onClick={() => setEditing(n)} aria-label="Edit notice"><Icon name="edit" size={16} /></button>
              <button className="icon-btn" onClick={() => remove(n)} aria-label="Delete notice"><Icon name="trash" size={16} /></button>
            </>
          )} />
          <Pager data={data} onPage={setPage} />
        </section>
      )}
      {editing && <NoticeForm notice={editing === "new" ? null : editing} onClose={() => setEditing(null)} onSaved={() => { setEditing(null); load(); }} />}
    </>
  );
}

function NoticeForm({ notice, onClose, onSaved }) {
  const [form, setForm] = useState({
    title: notice?.title || "", body: notice?.body || "", audience: notice?.audience || "all",
    category: notice?.category || "General", is_important: notice?.is_important || false,
  });
  const [msg, setMsg] = useState(null);
  const set = (k) => (e) => setForm({ ...form, [k]: e.target.type === "checkbox" ? e.target.checked : e.target.value });

  async function save(e) {
    e.preventDefault();
    try {
      if (notice) await put(`/notices/${notice.id}`, form);
      else await post("/notices", form);
      onSaved();
    } catch (err) {
      setMsg({ ok: false, text: errorText(err) });
    }
  }

  return (
    <Modal title={notice ? "Edit notice" : "Post a notice"} onClose={onClose}>
      <form className="form" onSubmit={save}>
        <label>Title<input required minLength={3} value={form.title} onChange={set("title")} /></label>
        <label>Details<textarea required rows="5" value={form.body} onChange={set("body")} /></label>
        <div className="grid-2">
          <label>Category<select value={form.category} onChange={set("category")}>{NOTICE_CATEGORIES.map((c) => <option key={c}>{c}</option>)}</select></label>
          <label>Who can see it
            <select value={form.audience} onChange={set("audience")}>
              <option value="all">Everyone (also the home page)</option><option value="students">Students only</option><option value="teachers">Teachers only</option>
            </select>
          </label>
        </div>
        <label className="check"><input type="checkbox" checked={form.is_important} onChange={set("is_important")} /> Mark as important</label>
        <button className="btn btn-green">{notice ? "Save notice" : "Post notice"}</button>
        <Status msg={msg} />
      </form>
    </Modal>
  );
}
