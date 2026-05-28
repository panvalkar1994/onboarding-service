/**
 * Drop this helper into any web app that should use the onboarding service as login UI.
 *
 * Usage:
 *   OnboardingAuth.requireLogin({ loginBaseUrl: "http://localhost:8080" });
 */
(function (global) {
  const TOKEN_KEY = "onboarding_token";
  const STATE_KEY = "onboarding_auth_state";

  function getToken() {
    return localStorage.getItem(TOKEN_KEY);
  }

  function saveTokenFromURL() {
    const params = new URLSearchParams(window.location.search);
    const token = params.get("token");
    const state = params.get("state");
    const expectedState = sessionStorage.getItem(STATE_KEY);

    if (!token) {
      return false;
    }

    if (expectedState && state && state !== expectedState) {
      return false;
    }

    localStorage.setItem(TOKEN_KEY, token);
    sessionStorage.removeItem(STATE_KEY);

    params.delete("token");
    params.delete("state");
    const clean =
      window.location.pathname +
      (params.toString() ? `?${params.toString()}` : "") +
      window.location.hash;
    window.history.replaceState({}, "", clean);
    return true;
  }

  function requireLogin(options) {
    const loginBase = (options && options.loginBaseUrl) || "http://localhost:8080";

    if (saveTokenFromURL()) {
      return getToken();
    }

    if (getToken()) {
      return getToken();
    }

    const state = crypto.randomUUID ? crypto.randomUUID() : String(Date.now());
    sessionStorage.setItem(STATE_KEY, state);

    const redirectUri = encodeURIComponent(window.location.href.split("#")[0]);
    window.location.href = `${loginBase}/login?redirect_uri=${redirectUri}&state=${encodeURIComponent(state)}`;
    return null;
  }

  global.OnboardingAuth = {
    getToken,
    requireLogin,
    saveTokenFromURL,
    clearToken() {
      localStorage.removeItem(TOKEN_KEY);
    },
  };
})(window);
