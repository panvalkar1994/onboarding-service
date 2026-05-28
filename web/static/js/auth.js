const API = "/api/v1";
const RETURN_KEY = "onboarding_auth_return";

function getReturnParamsFromURL() {
  const params = new URLSearchParams(window.location.search);
  return {
    redirectUri: params.get("redirect_uri") || params.get("return_to") || "",
    state: params.get("state") || "",
  };
}

function saveReturnParams() {
  const fromURL = getReturnParamsFromURL();
  if (fromURL.redirectUri) {
    sessionStorage.setItem(RETURN_KEY, JSON.stringify(fromURL));
  }
}

function loadReturnParams() {
  const fromURL = getReturnParamsFromURL();
  if (fromURL.redirectUri) {
    return fromURL;
  }
  const raw = sessionStorage.getItem(RETURN_KEY);
  if (!raw) {
    return { redirectUri: "", state: "" };
  }
  try {
    return JSON.parse(raw);
  } catch {
    return { redirectUri: "", state: "" };
  }
}

function appendReturnQuery(path) {
  const { redirectUri, state } = loadReturnParams();
  if (!redirectUri) {
    return path;
  }
  const q = new URLSearchParams();
  q.set("redirect_uri", redirectUri);
  if (state) {
    q.set("state", state);
  }
  return `${path}?${q.toString()}`;
}

function initAuthPages() {
  saveReturnParams();
  document.querySelectorAll("[data-auth-link]").forEach((el) => {
    const base = el.getAttribute("href");
    if (base) {
      el.setAttribute("href", appendReturnQuery(base));
    }
  });
}

function getToken() {
  return localStorage.getItem("token");
}

function saveToken(token) {
  localStorage.setItem("token", token);
}

function clearToken() {
  localStorage.removeItem("token");
}

function completeAuth(data) {
  saveToken(data.token);
  sessionStorage.removeItem(RETURN_KEY);

  if (data.redirect_url) {
    window.location.href = data.redirect_url;
    return;
  }

  window.location.href = "/profile";
}

function redirectIfAuthed() {
  const token = getToken();
  if (!token) {
    return;
  }

  const { redirectUri, state } = loadReturnParams();
  if (redirectUri) {
    try {
      const url = new URL(redirectUri);
      url.searchParams.set("token", token);
      if (state) {
        url.searchParams.set("state", state);
      }
      window.location.href = url.toString();
      return;
    } catch {
      clearToken();
    }
  }

  window.location.href = "/profile";
}

function requireAuth() {
  if (!getToken()) {
    window.location.href = "/login";
    return false;
  }
  return true;
}

function authRequestBody(fields) {
  const body = { ...fields };
  const { redirectUri, state } = loadReturnParams();
  if (redirectUri) {
    body.redirect_uri = redirectUri;
    if (state) {
      body.state = state;
    }
  }
  return body;
}

async function api(path, options = {}) {
  const headers = { "Content-Type": "application/json", ...(options.headers || {}) };
  const token = getToken();
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }

  const res = await fetch(`${API}${path}`, { ...options, headers });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || `Request failed (${res.status})`);
  }
  return data;
}

function bindAlert() {
  const alertBox = document.getElementById("alert");
  if (!alertBox) {
    return { show: () => {}, clear: () => {} };
  }

  return {
    show(message, type = "error") {
      alertBox.textContent = message;
      alertBox.className = `alert show ${type}`;
    },
    clear() {
      alertBox.className = "alert";
      alertBox.textContent = "";
    },
  };
}
