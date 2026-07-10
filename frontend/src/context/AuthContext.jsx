import { createContext, useContext, useState, useCallback } from "react";
import * as api from "../api/endpoints";

const AuthContext = createContext(null);

export function AuthProvider({ children }) {
  const [user, setUser] = useState(() => {
    const raw = localStorage.getItem("thaitax_user");
    return raw ? JSON.parse(raw) : null;
  });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);

  const persist = (token, userData) => {
    localStorage.setItem("thaitax_token", token);
    localStorage.setItem("thaitax_user", JSON.stringify(userData));
    setUser(userData);
  };

  const doLogin = useCallback(async (email, password) => {
    setLoading(true);
    setError(null);
    try {
      const res = await api.login({ email, password });
      persist(res.data.token, res.data.user);
      return true;
    } catch (err) {
      setError(err?.response?.data?.error || "เข้าสู่ระบบไม่สำเร็จ");
      return false;
    } finally {
      setLoading(false);
    }
  }, []);

  const doRegister = useCallback(async (email, password, fullName) => {
    setLoading(true);
    setError(null);
    try {
      const res = await api.register({ email, password, full_name: fullName });
      persist(res.data.token, res.data.user);
      return true;
    } catch (err) {
      setError(err?.response?.data?.error || "สมัครสมาชิกไม่สำเร็จ");
      return false;
    } finally {
      setLoading(false);
    }
  }, []);

  const logout = useCallback(() => {
    localStorage.removeItem("thaitax_token");
    localStorage.removeItem("thaitax_user");
    setUser(null);
  }, []);

  return (
    <AuthContext.Provider value={{ user, loading, error, doLogin, doRegister, logout }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used within AuthProvider");
  return ctx;
}
