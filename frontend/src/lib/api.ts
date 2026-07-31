const API_BASE = import.meta.env.VITE_API_BASE || "https://vyta-backend.fly.dev/api/v1";

async function request<T>(
  path: string,
  options: RequestInit = {}
): Promise<T> {
  const token = localStorage.getItem("vyta_token");

  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    ...(options.headers as Record<string, string> || {}),
  };

  if (token) {
    headers["Authorization"] = `Bearer ${token}`;
  }

  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers,
  });

  if (res.status === 401) {
    const isKiosk = window.location.pathname.startsWith("/kiosk");
    if (!isKiosk) {
      localStorage.removeItem("vyta_token");
      window.location.href = "/login";
    }
    throw new Error("Unauthorized");
  }

  if (!res.ok) {
    const error = await res.json().catch(() => ({ detail: "Request failed" }));
    throw new Error(error.detail || "Request failed");
  }

  return res.json();
}

export const api = {
  auth: {
    register: (email: string, password: string) =>
      request<{ access_token: string }>("/auth/register", {
        method: "POST",
        body: JSON.stringify({ email, password }),
      }),
    login: (email: string, password: string) =>
      request<{ access_token: string }>("/auth/login", {
        method: "POST",
        body: JSON.stringify({ email, password }),
      }),
    loginPin: (email: string, pin: string) =>
      request<{ access_token: string }>("/auth/login-pin", {
        method: "POST",
        body: JSON.stringify({ email, pin }),
      }),
    verifyQr: (token: string) =>
      request<{ access_token: string; user_id: string; email: string; requires_pin: boolean }>("/auth/verify-qr", {
        method: "POST",
        body: JSON.stringify({ token }),
      }),
    me: () =>
      request<{ id: string; email: string; full_name?: string; is_active: boolean; has_profile: boolean; has_pin: boolean }>("/auth/me"),
  },

  profile: {
    get: () =>
      request<any>("/profile"),
    update: (profile: any) =>
      request<{ message: string }>("/profile", {
        method: "PUT",
        body: JSON.stringify(profile),
      }),
  },

  recommendations: {
    generate: () =>
      request<{ recommendations: any[]; profile_summary?: string }>(
        "/recommendations/generate",
        { method: "POST" }
      ),
  },

  products: {
    list: (search?: string) => {
      const params = search ? `?search=${encodeURIComponent(search)}` : "";
      return request<any[]>(`/products${params}`);
    },
    get: (id: string) => request<any>(`/products/${id}`),
  },
};
