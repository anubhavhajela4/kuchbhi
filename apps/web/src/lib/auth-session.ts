const authTokenKey = "auth_token";
const authTokenExpiresAtKey = "auth_token_expires_at";
const pendingRememberMeKey = "auth_pending_remember_me";
const rememberedSessionDays = 30;

type StoreTokenOptions = {
  remember: boolean;
};

export function getAuthToken() {
  if (typeof window === "undefined") {
    return null;
  }

  const rememberedToken = localStorage.getItem(authTokenKey);
  if (rememberedToken) {
    const expiresAt = Number(localStorage.getItem(authTokenExpiresAtKey));
    if (expiresAt && Date.now() > expiresAt) {
      clearAuthToken();
      return null;
    }

    return rememberedToken;
  }

  return sessionStorage.getItem(authTokenKey);
}

export function storeAuthToken(token: string, options: StoreTokenOptions) {
  if (typeof window === "undefined") {
    return;
  }

  if (options.remember) {
    const expiresAt = Date.now() + rememberedSessionDays * 24 * 60 * 60 * 1000;
    localStorage.setItem(authTokenKey, token);
    localStorage.setItem(authTokenExpiresAtKey, String(expiresAt));
    sessionStorage.removeItem(authTokenKey);
    return;
  }

  sessionStorage.setItem(authTokenKey, token);
  localStorage.removeItem(authTokenKey);
  localStorage.removeItem(authTokenExpiresAtKey);
}

export function clearAuthToken() {
  if (typeof window === "undefined") {
    return;
  }

  localStorage.removeItem(authTokenKey);
  localStorage.removeItem(authTokenExpiresAtKey);
  sessionStorage.removeItem(authTokenKey);
}

export function signOut(apiBaseUrl: string | undefined) {
  clearAuthToken();

  if (typeof window === "undefined" || !apiBaseUrl) {
    return Promise.resolve();
  }

  return fetch(`${apiBaseUrl}/auth/logout`, {
    credentials: "include",
    keepalive: true,
    method: "POST",
  }).then(
    () => undefined,
    () => undefined,
  );
}

export function setPendingRememberMe(remember: boolean) {
  if (typeof window === "undefined") {
    return;
  }

  localStorage.setItem(pendingRememberMeKey, remember ? "true" : "false");
}

export function consumePendingRememberMe(defaultValue = false) {
  if (typeof window === "undefined") {
    return defaultValue;
  }

  const raw = localStorage.getItem(pendingRememberMeKey);
  localStorage.removeItem(pendingRememberMeKey);
  if (raw == null) {
    return defaultValue;
  }

  return raw === "true";
}
