const API_BASE = "http://localhost:8000/api/v1";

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
    localStorage.removeItem("vyta_token");
    window.location.href = "/login";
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
  },

  profile: {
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
