import { createContext, useContext, useState, useEffect, ReactNode } from "react";

interface AuthContextType {
  token: string | null;
  isAuthenticated: boolean;
  login: (token: string) => void;
  logout: () => void;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [token, setToken] = useState<string | null>(() =>
    localStorage.getItem("vyta_token")
  );

  useEffect(() => {
    if (token) {
      localStorage.setItem("vyta_token", token);
    } else {
      localStorage.removeItem("vyta_token");
    }
  }, [token]);

  const login = (newToken: string) => {
    localStorage.setItem("vyta_token", newToken);
    setToken(newToken);
  };
  const logout = () => setToken(null);

  return (
    <AuthContext.Provider
      value={{
        token,
        isAuthenticated: !!token,
        login,
        logout,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (!context) throw new Error("useAuth must be used within AuthProvider");
  return context;
}
