import { useEffect, useState } from "react";
import { get } from "../../api.js";

// Loads the class list once. Teachers only get the classes they teach.
export function useClasses() {
  const [classes, setClasses] = useState([]);
  const [reload, setReload] = useState(0);
  useEffect(() => {
    get("/classes", { limit: 100 }).then((d) => setClasses(d.items)).catch(() => setClasses([]));
  }, [reload]);
  return [classes, () => setReload((n) => n + 1)];
}

export function classLabel(c) {
  return c ? `${c.name} · ${c.section}` : "";
}

// Dropdown of classes (each class + section is one option).
export function ClassSelect({ classes, value, onChange, allLabel, required }) {
  return (
    <select value={value || ""} onChange={(e) => onChange(Number(e.target.value) || 0)} required={required}>
      {allLabel !== undefined && <option value="">{allLabel}</option>}
      {classes.map((c) => <option key={c.id} value={c.id}>{classLabel(c)}</option>)}
    </select>
  );
}

// Every student of a class (up to 100), sorted by roll.
export async function classStudents(classId) {
  const d = await get("/students", { class_id: classId, limit: 100 });
  return d.items.sort((a, b) => a.roll_no.localeCompare(b.roll_no));
}
