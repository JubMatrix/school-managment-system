import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import Icon from "../components/Icon.jsx";
import Marksheet from "../components/Marksheet.jsx";
import { Avatar, Status } from "../components/Common.jsx";
import { errorText, get, post } from "../api.js";
import { useAuth } from "../auth.jsx";
import { GRADES, NOTICE_CATEGORIES, SCHOOL, formatDate } from "../utils.js";
import "../styles/site.css";

const NAV = [
  ["about", "About"],
  ["academics", "Academics"],
  ["result", "Result"],
  ["notices", "Notices"],
  ["teachers", "Teachers"],
  ["admission", "Admission"],
  ["contact", "Contact"],
];

const LEVELS = [
  {
    title: "Primary", classes: "Class 3 – 5", icon: "book",
    text: "Strong basics in reading, writing and numbers, with lots of drawing, games and story time.",
    subjects: ["Bangla", "English", "Mathematics", "Science", "Bangladesh & Global Studies", "Religion & Moral Education"],
  },
  {
    title: "Junior Secondary", classes: "Class 6 – 8", icon: "layers",
    text: "ICT joins the timetable. Students prepare for the Junior School exams and join clubs.",
    subjects: ["Bangla", "English", "Mathematics", "Science", "Bangladesh & Global Studies", "ICT", "Religion & Moral Education"],
  },
  {
    title: "Secondary (Science)", classes: "Class 9 – 10", icon: "award",
    text: "SSC preparation with separate Physics, Chemistry and Biology and well equipped labs.",
    subjects: ["Bangla", "English", "Mathematics", "Physics", "Chemistry", "Biology", "ICT", "Religion & Moral Education"],
  },
];

const STEPS = [
  ["Collect the form", "From the school office or fill in the enquiry form on this page."],
  ["Submit by 20 December", "With two photos, the birth certificate and the last report card."],
  ["Admission test", "27 December 2026 at 10:00 am. Bangla, English and Mathematics."],
  ["Result & admission", "The list is published on the notice board on 31 December."],
];

export default function Home() {
  const { user } = useAuth();
  const [menuOpen, setMenuOpen] = useState(false);
  const [overview, setOverview] = useState(null);
  const [notices, setNotices] = useState([]);
  const [teachers, setTeachers] = useState([]);
  const [category, setCategory] = useState("All");
  const [visitors, setVisitors] = useState(null);

  useEffect(() => {
    get("/public/overview").then((o) => { setOverview(o); setVisitors(o.visitors); }).catch(() => {});
    get("/public/notices", { limit: 20 }).then((d) => setNotices(d.items)).catch(() => {});
    get("/public/teachers").then(setTeachers).catch(() => {});

    // count each browser once a day
    const todayKey = new Date().toISOString().slice(0, 10);
    if (localStorage.getItem("atps_visit") !== todayKey) {
      post("/public/visit").then((r) => { localStorage.setItem("atps_visit", todayKey); setVisitors(r.data.visitors); }).catch(() => {});
    }
  }, []);

  const shownNotices = useMemo(
    () => (category === "All" ? notices : notices.filter((n) => n.category === category)),
    [notices, category]
  );
  const years = new Date().getFullYear() - SCHOOL.founded;
  const portalLink = user ? (user.role === "student" ? "/portal" : "/admin") : "/login";

  return (
    <div className="site">
      <div className="topbar">
        <div className="container topbar-in">
          <span>Ashuganj, Brahmanbaria · Estd. {SCHOOL.founded}</span>
          <span className="topbar-links">
            <a href={`tel:${SCHOOL.phone.replace(/[^+\d]/g, "")}`}><Icon name="phone" size={14} /> {SCHOOL.phone}</a>
            <a href={`mailto:${SCHOOL.email}`}><Icon name="mail" size={14} /> {SCHOOL.email}</a>
          </span>
        </div>
      </div>

      <header className="site-header">
        <div className="container header-in">
          <a href="#top" className="brand">
            <img src="/images/logo.png" alt="School logo" width="58" height="58" />
            <span>
              <b className="bn">{SCHOOL.nameBn}</b>
              <small>{SCHOOL.nameEn} · Estd. {SCHOOL.founded}</small>
            </span>
          </a>
          <button className="menu-btn" onClick={() => setMenuOpen(!menuOpen)} aria-label="Menu" aria-expanded={menuOpen}>
            <Icon name="menu" />
          </button>
          <nav className={"site-nav" + (menuOpen ? " open" : "")} onClick={() => setMenuOpen(false)}>
            {NAV.map(([id, label]) => <a key={id} href={`#${id}`}>{label}</a>)}
            <Link to={portalLink} className="btn btn-red btn-sm">
              <Icon name="key" size={16} /> {user ? "My portal" : "Login"}
            </Link>
          </nav>
        </div>
      </header>

      <div className="ticker" aria-label="Latest notices">
        <span className="ticker-label">Notice</span>
        <div className="ticker-track">
          <div className="ticker-move">
            {[...notices, ...notices].slice(0, 16).map((n, i) => (
              <a key={i} href="#notices">{n.is_important && <b>★ </b>}{n.title} <em>({formatDate(n.created_at)})</em></a>
            ))}
          </div>
        </div>
      </div>

      <main id="top">
        <section className="hero">
          <div className="container hero-in">
            <div className="hero-text">
              <p className="motto"><span className="bn">{SCHOOL.mottoBn}</span> · {SCHOOL.motto}</p>
              <h1>Lighting up young minds beside the Meghna since {SCHOOL.founded}</h1>
              <p className="lead">
                A school started for the children of the Ashuganj Power Station, now open to every family in Ashuganj.
                Classes 3 to 10, science labs, a computer lab and a big playground.
              </p>
              <div className="hero-actions">
                <a href="#result" className="btn btn-green"><Icon name="search" size={18} /> Check result</a>
                <a href="#admission" className="btn btn-outline">Admission 2027 <Icon name="arrow" size={18} /></a>
              </div>
              <dl className="hero-stats">
                <div><dt>{overview ? overview.students : "–"}</dt><dd>Students</dd></div>
                <div><dt>{overview ? overview.teachers : "–"}</dt><dd>Teachers</dd></div>
                <div><dt>{overview ? overview.pass_rate + "%" : "–"}</dt><dd>Pass rate</dd></div>
                <div><dt>{years}</dt><dd>Years</dd></div>
              </dl>
            </div>
            <div className="hero-photo">
              <div className="photo-frame">
                <img src="/images/school.png" alt="The school building with students in the yard" />
              </div>
              <div className="since-badge">
                <img src="/images/logo.png" alt="" />
                <span>Since<br /><b>{SCHOOL.founded}</b></span>
              </div>
            </div>
          </div>
        </section>

        <section className="quick">
          <div className="container quick-grid">
            <a href="#result" className="quick-card"><Icon name="award" size={26} /><b>Results</b><span>Marksheet by roll number</span></a>
            <a href="#notices" className="quick-card"><Icon name="bell" size={26} /><b>Notice board</b><span>Exams, holidays, events</span></a>
            <Link to={portalLink} className="quick-card"><Icon name="user" size={26} /><b>Student portal</b><span>Marks, attendance, fees</span></Link>
            <a href="#admission" className="quick-card"><Icon name="teacher" size={26} /><b>Admission</b><span>2027 session is open</span></a>
          </div>
        </section>

        <section id="about" className="section">
          <div className="container about-grid">
            <div>
              <p className="eyebrow">About us</p>
              <h2>A power station school with a big heart</h2>
              <p>
                {SCHOOL.nameEn} was set up in {SCHOOL.founded}, a year after independence, inside the
                Ashuganj Power Station area. What began with a handful of classrooms for the workers' children is
                today a full high school where girls and boys from the whole upazila study together.
              </p>
              <p>
                Our motto <b className="bn">“{SCHOOL.mottoBn}”</b> means <i>knowledge is power</i>, a good fit for a school
                that grew up next to the plant that lights up half the country.
              </p>
              <ul className="ticks">
                <li>Physics, chemistry and biology labs</li>
                <li>Computer lab with internet</li>
                <li>Scouts, debate club and science club</li>
                <li>Large field for cricket and football</li>
              </ul>
            </div>
            <figure className="head-message">
              <Avatar name="Md. Abdul Kader Bhuiyan" size={64} />
              <blockquote>
                “Every child who walks through our gate deserves a teacher who believes in them. We teach for exams,
                but more than that we teach for life.”
              </blockquote>
              <figcaption><b>Md. Abdul Kader Bhuiyan</b><span>Headmaster</span></figcaption>
            </figure>
          </div>
        </section>

        <section id="academics" className="section section-tint">
          <div className="container">
            <p className="eyebrow center">Academics</p>
            <h2 className="center">Classes 3 to 10, national curriculum</h2>
            <div className="level-grid">
              {LEVELS.map((l) => (
                <article className="level-card" key={l.title}>
                  <span className="level-icon"><Icon name={l.icon} size={24} /></span>
                  <h3>{l.title}</h3>
                  <p className="level-classes">{l.classes}</p>
                  <p>{l.text}</p>
                  <ul className="chips">{l.subjects.map((s) => <li key={s}>{s}</li>)}</ul>
                </article>
              ))}
            </div>
            <div className="grading">
              <h3>Grading system</h3>
              <table className="grade-table">
                <thead><tr><th>Marks</th>{GRADES.map((g) => <th key={g[1]}>{g[0]}</th>)}</tr></thead>
                <tbody>
                  <tr><th>Grade</th>{GRADES.map((g) => <td key={g[1]}><b>{g[1]}</b></td>)}</tr>
                  <tr><th>Point</th>{GRADES.map((g) => <td key={g[1]}>{g[2]}</td>)}</tr>
                </tbody>
              </table>
              <p className="muted small">GPA is the average of the subject points. An F in any subject makes the GPA 0.00.</p>
            </div>
          </div>
        </section>

        <ResultChecker />

        <section id="notices" className="section">
          <div className="container">
            <div className="section-head">
              <div>
                <p className="eyebrow">Notice board</p>
                <h2>Latest from the school office</h2>
              </div>
              <div className="filter-chips" role="group" aria-label="Filter notices">
                {["All", ...NOTICE_CATEGORIES].map((c) => (
                  <button key={c} className={"chip" + (category === c ? " active" : "")} onClick={() => setCategory(c)}>{c}</button>
                ))}
              </div>
            </div>
            <div className="notice-list">
              {shownNotices.length === 0 && <p className="empty">No notices in this category.</p>}
              {shownNotices.map((n) => (
                <article className={"notice" + (n.is_important ? " important" : "")} key={n.id}>
                  <time className="notice-date">
                    <b>{formatDate(n.created_at, { day: "2-digit" })}</b>
                    <span>{formatDate(n.created_at, { month: "short", year: "numeric" })}</span>
                  </time>
                  <div>
                    <p className="notice-meta"><span className="tag">{n.category}</span>{n.is_important && <span className="tag red">Important</span>}</p>
                    <h3>{n.title}</h3>
                    <p>{n.body}</p>
                  </div>
                </article>
              ))}
            </div>
          </div>
        </section>

        <section id="teachers" className="section section-tint">
          <div className="container">
            <p className="eyebrow center">Our teachers</p>
            <h2 className="center">The people behind the results</h2>
            <div className="teacher-grid">
              {teachers.map((t) => (
                <article className="teacher-card" key={t.id}>
                  <Avatar name={t.name} size={58} />
                  <h3>{t.name}</h3>
                  <p className="designation">{t.designation}</p>
                  <p className="muted small">{t.qualification}</p>
                  {t.subjects.length > 0 && <p className="teaches">Teaches {t.subjects.join(", ")}</p>}
                </article>
              ))}
            </div>
          </div>
        </section>

        <section id="admission" className="section">
          <div className="container admission-grid">
            <div>
              <p className="eyebrow">Admission 2027</p>
              <h2>Join us in January</h2>
              <p>Seats are open in classes 3 to 9. Send the form below and the office will call you back.</p>
              <ol className="steps">
                {STEPS.map(([t, d], i) => (
                  <li key={t}><span>{i + 1}</span><div><b>{t}</b><p>{d}</p></div></li>
                ))}
              </ol>
            </div>
            <AdmissionForm />
          </div>
        </section>

        <section id="contact" className="section contact-band">
          <div className="container contact-grid">
            <div>
              <p className="eyebrow light">Contact</p>
              <h2>Visit or write to us</h2>
              <ul className="contact-list">
                <li><Icon name="pin" /> {SCHOOL.address}</li>
                <li><Icon name="phone" /> {SCHOOL.phone}</li>
                <li><Icon name="mail" /> {SCHOOL.email}</li>
                <li><Icon name="clock" /> Sunday – Thursday, 8:00 am – 4:00 pm</li>
              </ul>
            </div>
            <ContactForm />
          </div>
        </section>
      </main>

      <footer className="site-footer">
        <div className="container footer-in">
          <div className="footer-brand">
            <img src="/images/logo.png" alt="" width="54" height="54" />
            <div>
              <b>{SCHOOL.nameEn}</b>
              <span className="bn">{SCHOOL.nameBn}</span>
            </div>
          </div>
          <nav>{NAV.map(([id, label]) => <a key={id} href={`#${id}`}>{label}</a>)}</nav>
          <p className="visitors"><Icon name="eye" size={16} /> Visitors: <b>{visitors ?? "–"}</b></p>
        </div>
        <p className="container footer-note">
          Student project for Web Technology Project 250. Not the official school website; every student, teacher, mark
          and phone number here is demo data.
        </p>
      </footer>
    </div>
  );
}

function ResultChecker() {
  const [roll, setRoll] = useState("");
  const [data, setData] = useState(null);
  const [msg, setMsg] = useState(null);
  const [busy, setBusy] = useState(false);

  async function check(e) {
    e.preventDefault();
    setMsg(null);
    setData(null);
    if (!roll.trim()) return setMsg({ ok: false, text: "Type a roll number first." });
    setBusy(true);
    try {
      setData(await get(`/public/results/${encodeURIComponent(roll.trim())}`));
    } catch (err) {
      setMsg({ ok: false, text: err.response?.status === 404 ? "No student found with that roll number." : errorText(err) });
    } finally {
      setBusy(false);
    }
  }

  return (
    <section id="result" className="section result-band">
      <div className="container">
        <div className="result-head">
          <div>
            <p className="eyebrow light">Exam result</p>
            <h2>Check a result with the roll number</h2>
            <p>Roll = class + section + roll. For example <b>090201</b> is class 9, section B, roll 1.</p>
          </div>
          <form className="result-form" onSubmit={check}>
            <label className="sr-only" htmlFor="roll">Roll number</label>
            <input id="roll" inputMode="numeric" placeholder="e.g. 090201" value={roll} onChange={(e) => setRoll(e.target.value)} />
            <button className="btn btn-red" disabled={busy}>{busy ? "Checking…" : "Show result"}</button>
          </form>
        </div>
        <Status msg={msg} />
        {data && data.map((s) => (
          <div className="result-card" key={s.student_id}>
            <Marksheet
              results={s.results}
              header={
                <div className="result-student">
                  <h3>{s.student_name}</h3>
                  <p>Roll {s.roll_no} · {s.class_name} · Section {s.class_section}</p>
                </div>
              }
            />
          </div>
        ))}
      </div>
    </section>
  );
}

function AdmissionForm() {
  const empty = { student_name: "", class_wanted: "Class 6", guardian_name: "", phone: "", email: "", message: "" };
  const [form, setForm] = useState(empty);
  const [msg, setMsg] = useState(null);
  const [busy, setBusy] = useState(false);
  const set = (k) => (e) => setForm({ ...form, [k]: e.target.value });

  async function send(e) {
    e.preventDefault();
    setBusy(true);
    try {
      const res = await post("/public/admissions", form);
      setMsg({ ok: true, text: res.message });
      setForm(empty);
    } catch (err) {
      setMsg({ ok: false, text: errorText(err) });
    } finally {
      setBusy(false);
    }
  }

  return (
    <form className="card form" onSubmit={send}>
      <h3>Admission enquiry</h3>
      <div className="grid-2">
        <label>Student's name<input required value={form.student_name} onChange={set("student_name")} /></label>
        <label>Class
          <select value={form.class_wanted} onChange={set("class_wanted")}>
            {[3, 4, 5, 6, 7, 8, 9].map((c) => <option key={c}>Class {c}</option>)}
          </select>
        </label>
        <label>Guardian's name<input required value={form.guardian_name} onChange={set("guardian_name")} /></label>
        <label>Phone<input required type="tel" value={form.phone} onChange={set("phone")} placeholder="01XXXXXXXXX" /></label>
      </div>
      <label>Email (optional)<input type="email" value={form.email} onChange={set("email")} /></label>
      <label>Anything we should know?<textarea rows="3" value={form.message} onChange={set("message")} /></label>
      <button className="btn btn-green" disabled={busy}>{busy ? "Sending…" : "Send enquiry"}</button>
      <Status msg={msg} />
    </form>
  );
}

function ContactForm() {
  const empty = { name: "", email: "", phone: "", subject: "", message: "" };
  const [form, setForm] = useState(empty);
  const [msg, setMsg] = useState(null);
  const [busy, setBusy] = useState(false);
  const set = (k) => (e) => setForm({ ...form, [k]: e.target.value });

  async function send(e) {
    e.preventDefault();
    setBusy(true);
    try {
      const res = await post("/public/messages", form);
      setMsg({ ok: true, text: res.message });
      setForm(empty);
    } catch (err) {
      setMsg({ ok: false, text: errorText(err) });
    } finally {
      setBusy(false);
    }
  }

  return (
    <form className="card form" onSubmit={send}>
      <h3>Send a message</h3>
      <div className="grid-2">
        <label>Your name<input required value={form.name} onChange={set("name")} /></label>
        <label>Phone<input type="tel" value={form.phone} onChange={set("phone")} /></label>
      </div>
      <label>Email<input type="email" value={form.email} onChange={set("email")} /></label>
      <label>Subject<input required value={form.subject} onChange={set("subject")} /></label>
      <label>Message<textarea required rows="4" value={form.message} onChange={set("message")} /></label>
      <button className="btn btn-red" disabled={busy}>{busy ? "Sending…" : "Send message"}</button>
      <Status msg={msg} />
    </form>
  );
}
