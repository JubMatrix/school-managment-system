import { useState } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import Icon from "../components/Icon.jsx";
import { Status } from "../components/Common.jsx";
import { useAuth } from "../auth.jsx";
import { errorText } from "../api.js";
import { SCHOOL } from "../utils.js";
import "../styles/site.css";

export default function Login() {
  const { loginStaff, loginStudent } = useAuth();
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const [tab, setTab] = useState("student");
  const [id, setId] = useState("");
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [msg, setMsg] = useState(params.get("expired") ? { ok: false, text: "Your session ended. Please log in again." } : null);

  function switchTab(t) {
    setTab(t);
    setId("");
    setPassword("");
    setMsg(null);
  }

  async function submit(e) {
    e.preventDefault();
    setBusy(true);
    setMsg(null);
    try {
      const user = tab === "student" ? await loginStudent(id.trim(), password) : await loginStaff(id.trim(), password);
      navigate(user.role === "student" ? "/portal" : "/admin");
    } catch (err) {
      setMsg({ ok: false, text: errorText(err) });
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="login-page">
      <div className="login-photo">
        <img src="/images/school.png" alt="" />
        <div className="login-photo-text">
          <p className="bn">{SCHOOL.mottoBn}</p>
          <h2>{SCHOOL.nameEn}</h2>
          <span>Student Management System</span>
        </div>
      </div>
      <div className="login-side">
        <form className="login-card" onSubmit={submit}>
          <Link to="/" className="login-brand">
            <img src="/images/logo.png" alt="School logo" width="64" height="64" />
            <span className="bn">{SCHOOL.nameBn}</span>
          </Link>
          <div className="seg" role="tablist">
            <button type="button" role="tab" aria-selected={tab === "student"} className={tab === "student" ? "active" : ""} onClick={() => switchTab("student")}>
              <Icon name="user" size={16} /> Student
            </button>
            <button type="button" role="tab" aria-selected={tab === "staff"} className={tab === "staff" ? "active" : ""} onClick={() => switchTab("staff")}>
              <Icon name="teacher" size={16} /> Teacher / Admin
            </button>
          </div>

          {tab === "student" ? (
            <label>Roll number
              <input autoFocus inputMode="numeric" required value={id} onChange={(e) => setId(e.target.value)} placeholder="e.g. 090201" />
            </label>
          ) : (
            <label>Email
              <input autoFocus type="email" required value={id} onChange={(e) => setId(e.target.value)} placeholder="you@school.com" />
            </label>
          )}
          <label>Password
            <input type="password" required value={password} onChange={(e) => setPassword(e.target.value)} autoComplete="current-password" />
          </label>
          <button className="btn btn-green btn-block" disabled={busy}>{busy ? "Logging in…" : "Log in"}</button>
          <Status msg={msg} />
          <p className="login-hint">
            {tab === "student"
              ? "First time? Your password is your roll number. You can change it after logging in."
              : "Teachers and the admin log in with the email given by the school office."}
          </p>
          <Link to="/" className="back-link">← Back to the home page</Link>
        </form>
      </div>
    </div>
  );
}
