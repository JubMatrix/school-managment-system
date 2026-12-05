import { useEffect, useState } from "react";
import { useNavigate } from "react-router-dom";
import Icon from "../components/Icon.jsx";
import Marksheet from "../components/Marksheet.jsx";
import { Avatar, Columns, Empty, Loading, Status } from "../components/Common.jsx";
import { useAuth } from "../auth.jsx";
import { errorText, get, put } from "../api.js";
import { SCHOOL, formatDate, taka } from "../utils.js";
import "../styles/app.css";

const TABS = [
  ["overview", "Overview", "home"],
  ["results", "Results", "award"],
  ["attendance", "Attendance", "check"],
  ["fees", "Fees", "money"],
  ["notices", "Notices", "bell"],
  ["password", "Password", "key"],
];

export default function Portal() {
  const { logout } = useAuth();
  const navigate = useNavigate();
  const [tab, setTab] = useState("overview");
  const [open, setOpen] = useState(false);
  const [dash, setDash] = useState(null);
  const [err, setErr] = useState(null);

  useEffect(() => {
    get("/dashboard").then(setDash).catch((e) => setErr(errorText(e)));
  }, []);

  function doLogout() {
    logout();
    navigate("/login");
  }

  const st = dash?.student;
  return (
    <div className="app">
      <aside className={"sidebar" + (open ? " open" : "")}>
        <div className="side-brand">
          <img src="/images/logo.png" alt="" width="44" height="44" />
          <span>Student portal</span>
        </div>
        <nav>
          {TABS.map(([id, label, icon]) => (
            <button key={id} className={tab === id ? "active" : ""} onClick={() => { setTab(id); setOpen(false); }}>
              <Icon name={icon} /> {label}
            </button>
          ))}
        </nav>
        <button className="side-logout" onClick={doLogout}><Icon name="logout" /> Log out</button>
      </aside>
      <button className="mobile-menu icon-btn" onClick={() => setOpen(!open)} aria-label="Menu"><Icon name="menu" /></button>

      <main className="app-main">
        {err && <Status msg={{ ok: false, text: err }} />}
        {!dash && !err && <Loading />}
        {st && (
          <>
            <header className="page-head">
              <div className="who">
                <Avatar name={st.name} size={52} />
                <div>
                  <h1>{st.name}</h1>
                  <p>Roll {st.roll_no} · {st.class_name} · Section {st.class_section}</p>
                </div>
              </div>
              <a className="btn btn-ghost btn-sm" href="/">{SCHOOL.nameEn}</a>
            </header>
            {tab === "overview" && <StudentOverview dash={dash} />}
            {tab === "results" && <MyResults />}
            {tab === "attendance" && <MyAttendance />}
            {tab === "fees" && <MyFees />}
            {tab === "notices" && <MyNotices />}
            {tab === "password" && <ChangePassword />}
          </>
        )}
      </main>
    </div>
  );
}

function StudentOverview({ dash }) {
  const st = dash.student;
  const r = dash.latest_result;
  return (
    <div className="grid-dash">
      <div className="stat-row">
        <div className="stat"><span>Latest GPA</span><b>{r ? r.gpa.toFixed(2) : "–"}</b><small>{r ? r.exam : "No exam yet"}</small></div>
        <div className="stat"><span>Class position</span><b>{r?.position || "–"}</b><small>{r?.class_size ? `out of ${r.class_size}` : ""}</small></div>
        <div className="stat"><span>Attendance</span><b>{dash.attendance.attendance_percentage}%</b><small>{dash.attendance.present_days + dash.attendance.late_days} of {dash.attendance.total_days} days</small></div>
        <div className={"stat" + (dash.fees.due_amount > 0 ? " warn" : "")}><span>Fees due</span><b>{taka(dash.fees.due_amount)}</b><small>{dash.fees.overdue_count ? `${dash.fees.overdue_count} overdue` : "Nothing overdue"}</small></div>
      </div>

      <section className="panel">
        <h2>My details</h2>
        <dl className="details">
          <div><dt>Father</dt><dd>{st.father_name || "–"}</dd></div>
          <div><dt>Mother</dt><dd>{st.mother_name || "–"}</dd></div>
          <div><dt>Date of birth</dt><dd>{formatDate(st.date_of_birth)}</dd></div>
          <div><dt>Blood group</dt><dd>{st.blood_group || "–"}</dd></div>
          <div><dt>Gender</dt><dd>{st.gender || "–"}</dd></div>
          <div><dt>Religion</dt><dd>{st.religion || "–"}</dd></div>
          <div><dt>Guardian phone</dt><dd>{st.guardian_phone || "–"}</dd></div>
          <div><dt>Email</dt><dd>{st.email}</dd></div>
          <div className="full"><dt>Address</dt><dd>{st.address || "–"}</dd></div>
        </dl>
      </section>

      <section className="panel">
        <h2>GPA progress</h2>
        {dash.gpa_trend.length === 0 ? <Empty text="No exams yet." /> : (
          <Columns max={5} items={dash.gpa_trend.map((g) => ({ label: g.exam.replace(" Examination", ""), value: g.gpa, note: g.gpa.toFixed(2) }))} />
        )}
      </section>

      <section className="panel span-2">
        <h2>Latest notices</h2>
        <NoticeList items={dash.recent_notices} />
      </section>
    </div>
  );
}

function MyResults() {
  const [data, setData] = useState(null);
  const [err, setErr] = useState(null);
  useEffect(() => {
    get("/results/me").then(setData).catch((e) => setErr(errorText(e)));
  }, []);
  if (err) return <Status msg={{ ok: false, text: err }} />;
  if (!data) return <Loading />;
  return (
    <section className="panel printable">
      <div className="panel-head">
        <h2>My marksheets</h2>
        <button className="btn btn-ghost btn-sm no-print" onClick={() => window.print()}><Icon name="print" size={16} /> Print</button>
      </div>
      <div className="print-only print-title">
        <b>{SCHOOL.nameEn}</b><span>{data.student_name} · Roll {data.roll_no} · {data.class_name} {data.class_section}</span>
      </div>
      <Marksheet results={data.results} />
    </section>
  );
}

function MyAttendance() {
  const [data, setData] = useState(null);
  const [err, setErr] = useState(null);
  useEffect(() => {
    get("/attendance/me").then(setData).catch((e) => setErr(errorText(e)));
  }, []);
  if (err) return <Status msg={{ ok: false, text: err }} />;
  if (!data) return <Loading />;
  const s = data.summary;
  return (
    <section className="panel">
      <h2>My attendance</h2>
      <div className="stat-row small">
        <div className="stat"><span>Present</span><b>{s.present_days}</b></div>
        <div className="stat"><span>Late</span><b>{s.late_days}</b></div>
        <div className="stat"><span>Absent</span><b>{s.absent_days}</b></div>
        <div className="stat"><span>Attendance</span><b>{s.attendance_percentage}%</b></div>
      </div>
      {data.records.length === 0 ? <Empty text="No attendance marked yet." /> : (
        <div className="day-grid">
          {data.records.map((r) => (
            <span key={r.id} className={"day " + r.status} title={`${formatDate(r.date)}: ${r.status}`}>
              <b>{formatDate(r.date, { day: "numeric" })}</b>{formatDate(r.date, { month: "short" })}
            </span>
          ))}
        </div>
      )}
    </section>
  );
}

function MyFees() {
  const [data, setData] = useState(null);
  const [err, setErr] = useState(null);
  useEffect(() => {
    get("/fees/me").then(setData).catch((e) => setErr(errorText(e)));
  }, []);
  if (err) return <Status msg={{ ok: false, text: err }} />;
  if (!data) return <Loading />;
  return (
    <section className="panel">
      <h2>My fees</h2>
      <div className="stat-row small">
        <div className="stat"><span>Total</span><b>{taka(data.summary.total_amount)}</b></div>
        <div className="stat"><span>Paid</span><b>{taka(data.summary.paid_amount)}</b></div>
        <div className={"stat" + (data.summary.due_amount ? " warn" : "")}><span>Due</span><b>{taka(data.summary.due_amount)}</b></div>
      </div>
      <FeeTable fees={data.fees} />
      <p className="muted small">Pay at the school office. The office marks the fee as paid.</p>
    </section>
  );
}

export function FeeTable({ fees, actions }) {
  if (!fees.length) return <Empty text="No fees yet." />;
  const now = new Date().toISOString().slice(0, 10);
  return (
    <div className="table-wrap">
      <table className="table">
        <thead><tr><th>Fee</th><th className="num">Amount</th><th>Due date</th><th>Status</th>{actions && <th />}</tr></thead>
        <tbody>
          {fees.map((f) => (
            <tr key={f.id}>
              <td>{f.title}</td>
              <td className="num">{taka(f.amount)}</td>
              <td>{formatDate(f.due_date)}</td>
              <td>
                {f.status === "paid"
                  ? <span className="pill green">Paid {f.paid_at && formatDate(f.paid_at)}</span>
                  : <span className={"pill " + (f.due_date < now ? "red" : "amber")}>{f.due_date < now ? "Overdue" : "Unpaid"}</span>}
              </td>
              {actions && <td className="row-actions">{actions(f)}</td>}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function MyNotices() {
  const [data, setData] = useState(null);
  useEffect(() => {
    get("/notices", { limit: 30 }).then((d) => setData(d.items)).catch(() => setData([]));
  }, []);
  if (!data) return <Loading />;
  return <section className="panel"><h2>Notices</h2><NoticeList items={data} /></section>;
}

export function NoticeList({ items, actions }) {
  if (!items?.length) return <Empty text="No notices." />;
  return (
    <ul className="notice-mini">
      {items.map((n) => (
        <li key={n.id} className={n.is_important ? "important" : ""}>
          <div>
            <p className="notice-meta">
              <span className="tag">{n.category}</span>
              {n.audience !== "all" && <span className="tag outline">For {n.audience}</span>}
              {n.is_important && <span className="tag red">Important</span>}
              <span className="muted small">{formatDate(n.created_at)} · {n.created_by_name}</span>
            </p>
            <b>{n.title}</b>
            <p>{n.body}</p>
          </div>
          {actions && <div className="row-actions">{actions(n)}</div>}
        </li>
      ))}
    </ul>
  );
}

export function ChangePassword() {
  const [form, setForm] = useState({ current_password: "", new_password: "", repeat: "" });
  const [msg, setMsg] = useState(null);
  const set = (k) => (e) => setForm({ ...form, [k]: e.target.value });

  async function save(e) {
    e.preventDefault();
    if (form.new_password.length < 8) return setMsg({ ok: false, text: "The new password needs at least 8 characters." });
    if (form.new_password !== form.repeat) return setMsg({ ok: false, text: "The two new passwords are not the same." });
    try {
      const res = await put("/auth/change-password", { current_password: form.current_password, new_password: form.new_password });
      setMsg({ ok: true, text: res.message });
      setForm({ current_password: "", new_password: "", repeat: "" });
    } catch (err) {
      setMsg({ ok: false, text: errorText(err) });
    }
  }

  return (
    <section className="panel narrow">
      <h2>Change password</h2>
      <form className="form" onSubmit={save}>
        <label>Current password<input type="password" required value={form.current_password} onChange={set("current_password")} /></label>
        <label>New password<input type="password" required value={form.new_password} onChange={set("new_password")} /></label>
        <label>New password again<input type="password" required value={form.repeat} onChange={set("repeat")} /></label>
        <button className="btn btn-green">Save password</button>
        <Status msg={msg} />
      </form>
    </section>
  );
}
