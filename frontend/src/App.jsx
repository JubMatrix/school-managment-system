import { Navigate, Route, Routes } from "react-router-dom";
import { useAuth } from "./auth.jsx";
import Home from "./pages/Home.jsx";
import Login from "./pages/Login.jsx";
import Portal from "./pages/Portal.jsx";
import Admin from "./pages/admin/Admin.jsx";

// Only lets in users with one of the given roles, everyone else goes to the login page.
function Protected({ roles, children }) {
  const { user } = useAuth();
  if (!user) return <Navigate to="/login" replace />;
  if (!roles.includes(user.role)) return <Navigate to={user.role === "student" ? "/portal" : "/admin"} replace />;
  return children;
}

export default function App() {
  return (
    <Routes>
      <Route path="/" element={<Home />} />
      <Route path="/login" element={<Login />} />
      <Route path="/portal/*" element={<Protected roles={["student"]}><Portal /></Protected>} />
      <Route path="/admin/*" element={<Protected roles={["admin", "teacher"]}><Admin /></Protected>} />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}
