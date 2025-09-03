const DEBUG = true;

// Figure out API base URL in Codespaces
const resolveApiBase = () => {
  if (typeof window !== "undefined") {
    const host = window.location.host;
    const [sub, ...rest] = host.split(".");
    const domain = rest.join(".");

    let apiSub = sub;
    if (/^\d+-/.test(sub)) {
      // 5173-name → 8000-name
      apiSub = sub.replace(/^\d+/, "8000");
    } else if (/-\d+$/.test(sub)) {
      // name-5173 → name-8000
      apiSub = sub.replace(/\d+$/, "8000");
    } else {
      // name → name-8000
      apiSub = `${sub}-8000`;
    }

    const apiBase = `https://${apiSub}.${domain}/api`;
    if (DEBUG) console.log("🌐 API base (derived):", apiBase);
    return apiBase;
  }

  // fallback for non-browser builds
  return "/api";
};

const API_BASE = resolveApiBase();

export const getApiUrl = () => API_BASE;

export const fetchAPI = async (endpoint, options = {}) => {
  const url = `${getApiUrl()}${endpoint}`;

  // Only set Content-Type if we have a body
  const hasBody = options.body != null;
  const headers = new Headers(options.headers || {});
  if (hasBody && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  const req = {
    credentials: "omit", // IMPORTANT: wildcard CORS only works if no cookies
    ...options,
    headers,
  };

  if (DEBUG) {
    console.log("📤 API Request:", {
      url,
      method: req.method || "GET",
      headers: Object.fromEntries(headers.entries()),
      credentials: req.credentials,
    });
  }

  const res = await fetch(url, req);

  if (DEBUG) {
    console.log("📥 API Response:", {
      status: res.status,
      statusText: res.statusText,
      ok: res.ok,
      headers: Object.fromEntries(res.headers.entries()),
    });
  }

  if (!res.ok) {
    let msg = `${res.status} ${res.statusText}`;
    try {
      msg = await res.text();
    } catch {}
    throw new Error(`API Error: ${msg}`);
  }

  const ct = res.headers.get("content-type") || "";
  if (!ct.includes("application/json")) return null;
  return res.json();
};

export const api = {
  health: () => fetchAPI("/health"),
  info: () => fetchAPI("/info"),
  corsDebug: () => fetchAPI("/cors-debug"),
  users: {
    list: () => fetchAPI("/users"),
    get: (id) => fetchAPI(`/users/${id}`),
    create: (data) => fetchAPI("/users", { method: "POST", body: JSON.stringify(data) }),
    update: (id, data) => fetchAPI(`/users/${id}`, { method: "PUT", body: JSON.stringify(data) }),
    delete: (id) => fetchAPI(`/users/${id}`, { method: "DELETE" }),
  },
};

export default api;
