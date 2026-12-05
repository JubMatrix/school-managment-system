import { useCallback, useEffect, useState } from "react";
import Icon from "../../components/Icon.jsx";
import { Empty, Loading, Pager } from "../../components/Common.jsx";
import { del, get } from "../../api.js";
import { formatDate } from "../../utils.js";
import { PageHead } from "./Admin.jsx";

export default function Inbox() {
  const [tab, setTab] = useState("admissions");
  const [page, setPage] = useState(1);
  const [data, setData] = useState(null);

  const load = useCallback(() => {
    setData(null);
    get(`/inbox/${tab}`, { page, limit: 10 }).then(setData).catch(() => setData({ items: [] }));
  }, [tab, page]);
  useEffect(load, [load]);

  async function remove(id) {
    if (!window.confirm("Delete this message?")) return;
    await del(`/inbox/${tab}/${id}`).catch(() => {});
    load();
  }

  return (
    <>
      <PageHead title="Inbox" sub="Admission enquiries and messages sent from the home page." />
      <div className="tabs">
        <button className={"tab" + (tab === "admissions" ? " active" : "")} onClick={() => { setTab("admissions"); setPage(1); }}>Admission enquiries</button>
        <button className={"tab" + (tab === "messages" ? " active" : "")} onClick={() => { setTab("messages"); setPage(1); }}>Contact messages</button>
      </div>
      {!data ? <Loading /> : data.items.length === 0 ? <Empty text="Nothing here yet." /> : (
        <section className="panel">
          <ul className="inbox-list">
            {data.items.map((m) => (
              <li key={m.id}>
                <div>
                  {tab === "admissions" ? (
                    <>
                      <b>{m.student_name}</b> wants admission in <b>{m.class_wanted}</b>
                      <p className="muted small">Guardian {m.guardian_name} · {m.phone}{m.email && " · " + m.email} · {formatDate(m.created_at)}</p>
                    </>
                  ) : (
                    <>
                      <b>{m.subject}</b>
                      <p className="muted small">From {m.name}{m.phone && " · " + m.phone}{m.email && " · " + m.email} · {formatDate(m.created_at)}</p>
                    </>
                  )}
                  {m.message && <p>{m.message}</p>}
                </div>
                <button className="icon-btn" onClick={() => remove(m.id)} aria-label="Delete"><Icon name="trash" size={16} /></button>
              </li>
            ))}
          </ul>
          <Pager data={data} onPage={setPage} />
        </section>
      )}
    </>
  );
}
