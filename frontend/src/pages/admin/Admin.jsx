import { useState } from "react";
import { NavLink, Navigate, Route, Routes, useNavigate } from "react-router-dom";
import Icon from "../../components/Icon.jsx";
import { Avatar } from "../../components/Common.jsx";
import { useAuth } from "../../auth.jsx";
import { ChangePassword } from "../Portal.jsx";
import Overview from "./Overview.jsx";
import Students from "./Students.jsx";
import Results from "./Results.jsx";
import Attendance from "./Attendance.jsx";
import Fees from "./Fees.jsx";
import Notices from "./Notices.jsx";
import Inbox from "./Inbox.jsx";
import Setup from "./Setup.jsx";
import "../../styles/app.css";

const LINKS = [
  ["", "Overview", "chart", ["admin", "teacher"]],
  ["students", "Students", "users", ["admin", "teacher"]],
  ["results", "Exams & results", "award", ["admin", "teacher"]],
  ["attendance", "Attendance", "check", ["admin", "teacher"]],
  ["fees", "Fees", "money", ["admin"]],
  ["notices", "Notices", "bell", ["admin", "teacher"]],
  ["inbox", "Inbox", "inbox", ["admin"]],
  ["setup", "Classes & teachers", "layers", ["admin"]],
  ["password", "Password", "key", ["admin", "teacher"]],
];

export default function Admin() {
  const { user, logout } = useAuth();
  const navigate = useNavigate();
  const [open, setOpen] = useState(false);
  const links = LINKS.filter((l) => l[3].includes(user.role));

  return (
    <div className="app">
      <aside className={"sidebar" + (open ? " open" : "")}>
        <div className="side-brand">
          <img src="/images/logo.png" alt="" width="44" height="44" />
          <span>Student Management System</span>
        </div>
        <nav onClick={() => setOpen(false)}>
          {links.map(([path, label, icon]) => (
            <NavLink key={path} to={"/admin/" + path} end={path === ""}>
              <Icon name={icon} /> {label}
            </NavLink>
          ))}
        </nav>
        <div className="side-user">
          <Avatar name={user.name} size={36} />
          <div><b>{user.name}</b><span>{user.role === "admin" ? "Administrator" : "Teacher"}</span></div>
        </div>
        <button className="side-logout" onClick={() => { logout(); navigate("/login"); }}><Icon name="logout" /> Log out</button>
      </aside>
      <button className="mobile-menu icon-btn" onClick={() => setOpen(!open)} aria-label="Menu"><Icon name="menu" /></button>

      <main className="app-main">
        <Routes>
          <Route index element={<Overview />} />
          <Route path="students" element={<Students />} />
          <Route path="results" element={<Results />} />
          <Route path="attendance" element={<Attendance />} />
          <Route path="notices" element={<Notices />} />
          <Route path="password" element={<ChangePassword />} />
          {user.role === "admin" && <Route path="fees" element={<Fees />} />}
          {user.role === "admin" && <Route path="inbox" element={<Inbox />} />}
          {user.role === "admin" && <Route path="setup" element={<Setup />} />}
          <Route path="*" element={<Navigate to="/admin" replace />} />
        </Routes>
      </main>
    </div>
  );
}

export function PageHead({ title, sub, children }) {
  return (
    <header className="page-head">
      <div><h1>{title}</h1>{sub && <p>{sub}</p>}</div>
      <div className="head-actions">{children}</div>
    </header>
  );
}
