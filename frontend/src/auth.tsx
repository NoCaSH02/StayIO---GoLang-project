import React from "react";
import { api, User } from "./api";

type AuthState = { user: User | null; token: string };
type AuthCtx = AuthState & {
  login: (email: string, password: string) => Promise<void>;
  register: (email: string, password: string, name?: string) => Promise<void>;
  logout: () => void;
};

const Ctx = React.createContext<AuthCtx | null>(null);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [token, setToken] = React.useState(localStorage.getItem("token") || "");
  const [user, setUser] = React.useState<User | null>(() => {
    const raw = localStorage.getItem("user");
    return raw ? (JSON.parse(raw) as User) : null;
  });

  const persist = (t: string, u: User | null) => {
    setToken(t);
    setUser(u);
    if (t) localStorage.setItem("token", t);
    else localStorage.removeItem("token");
    if (u) localStorage.setItem("user", JSON.stringify(u));
    else localStorage.removeItem("user");
  };

  const login = async (email: string, password: string) => {
    const res = await api<{ user: User; token: string }>("/auth/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    });
    persist(res.token, res.user);
  };

  const register = async (email: string, password: string, name?: string) => {
    const res = await api<{ user_id: number; token: string }>("/auth/register", {
      method: "POST",
      body: JSON.stringify({ email, password, name: name || "" }),
    });
    persist(res.token, { id: res.user_id, email, name, role: "USER" });
  };

  const logout = () => persist("", null);

  return <Ctx.Provider value={{ user, token, login, register, logout }}>{children}</Ctx.Provider>;
}

export function useAuth() {
  const v = React.useContext(Ctx);
  if (!v) throw new Error("AuthProvider missing");
  return v;
}
