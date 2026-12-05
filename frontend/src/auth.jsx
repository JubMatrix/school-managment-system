import { createContext, useContext, useState } from "react";
import { post, setToken } from "./api.js";

const AuthContext = createContext(null);
const USER_KEY = "atps_user";

function savedUser() {
  try {
    return JSON.parse(localStorage.getItem(USER_KEY));
  } catch {
    return null;
  }
}

export function AuthProvider({ children }) {
  const [user, setUser] = useState(savedUser);

  function remember(res) {
    setToken(res.data.token);
    localStorage.setItem(USER_KEY, JSON.stringify(res.data.user));
    setUser(res.data.user);
    return res.data.user;
  }

  const value = {
    user,
    loginStaff: async (email, password) => remember(await post("/auth/login", { email, password })),
    loginStudent: async (roll_no, password) => remember(await post("/auth/student-login", { roll_no, password })),
    logout: () => {
      setToken(null);
      localStorage.removeItem(USER_KEY);
      setUser(null);
    },
  };
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  return useContext(AuthContext);
}
