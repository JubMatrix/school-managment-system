export const SCHOOL = {
  nameEn: "Ashuganj Tap Bidyut Kendra High School",
  nameBn: "আশুগঞ্জ তাপ বিদ্যুৎ কেন্দ্র উচ্চ বিদ্যালয়",
  mottoBn: "জ্ঞানই শক্তি",
  motto: "Knowledge is Power",
  founded: 1972,
  address: "Power Station Road, Ashuganj, Brahmanbaria",
  phone: "+880 1700-000100",
  email: "info@atpshs.example",
};

export const GRADES = [
  ["80 – 100", "A+", "5.00"],
  ["70 – 79", "A", "4.00"],
  ["60 – 69", "A-", "3.50"],
  ["50 – 59", "B", "3.00"],
  ["40 – 49", "C", "2.00"],
  ["33 – 39", "D", "1.00"],
  ["0 – 32", "F", "0.00"],
];

export const BLOOD_GROUPS = ["A+", "A-", "B+", "B-", "O+", "O-", "AB+", "AB-"];
export const NOTICE_CATEGORIES = ["General", "Exam", "Holiday", "Admission", "Event"];

export function gradeClass(g) {
  return "g-" + String(g).replace("+", "p").replace("-", "m");
}

export function initials(name) {
  const parts = String(name || "?").replace(/^(Md\.|Mr\.|Mrs\.)\s*/i, "").split(/\s+/).filter(Boolean);
  return ((parts[0] || "?")[0] + (parts.length > 1 ? parts[parts.length - 1][0] : "")).toUpperCase();
}

const AVATAR_COLORS = ["#0f7b3f", "#d7262e", "#0b6e8a", "#a0522d", "#6b4fbb", "#c47f00", "#2f855a", "#b83280"];
export function avatarColor(name) {
  let h = 0;
  for (const ch of String(name)) h = (h * 31 + ch.charCodeAt(0)) >>> 0;
  return AVATAR_COLORS[h % AVATAR_COLORS.length];
}

export function ordinal(n) {
  const s = ["th", "st", "nd", "rd"], v = n % 100;
  return n + (s[(v - 20) % 10] || s[v] || s[0]);
}

export function formatDate(iso, opts = { day: "numeric", month: "short", year: "numeric" }) {
  if (!iso) return "–";
  const d = new Date(String(iso).length === 10 ? iso + "T00:00:00" : iso);
  return isNaN(d) ? iso : d.toLocaleDateString("en-GB", opts);
}

export function taka(n) {
  return "৳ " + Number(n || 0).toLocaleString("en-IN", { maximumFractionDigits: 2 });
}

export function className(item) {
  if (!item) return "";
  return `${item.class_name}${item.class_section ? " · Section " + item.class_section : ""}`;
}

export function today() {
  const d = new Date();
  return new Date(d.getTime() - d.getTimezoneOffset() * 60000).toISOString().slice(0, 10);
}

export function gradeForGPA(gpa) {
  if (gpa >= 5) return "A+";
  if (gpa >= 4) return "A";
  if (gpa >= 3.5) return "A-";
  if (gpa >= 3) return "B";
  if (gpa >= 2) return "C";
  if (gpa >= 1) return "D";
  return "F";
}

// Same scale as the backend, used to show the grade while marks are typed.
export function gradeForMarks(obtained, total = 100) {
  const pct = total > 0 ? (obtained * 100) / total : 0;
  if (pct >= 80) return "A+";
  if (pct >= 70) return "A";
  if (pct >= 60) return "A-";
  if (pct >= 50) return "B";
  if (pct >= 40) return "C";
  if (pct >= 33) return "D";
  return "F";
}
