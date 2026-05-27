// @/js/utils/token.js
import { Storage } from "./storage";

const TOKEN_KEY = "app_token";
const USER_KEY = "user_info";

function decodeJwtPayload(token) {
  if (!token || typeof token !== "string") return null;
  const parts = token.split(".");
  if (parts.length < 2) return null;
  try {
    const base64 = parts[1].replace(/-/g, "+").replace(/_/g, "/");
    const padded = base64.padEnd(base64.length + ((4 - (base64.length % 4)) % 4), "=");
    const json = decodeURIComponent(
      atob(padded)
        .split("")
        .map((char) => `%${char.charCodeAt(0).toString(16).padStart(2, "0")}`)
        .join(""),
    );
    return JSON.parse(json);
  } catch (error) {
    console.warn("JWT payload parse error:", error);
    return null;
  }
}

const TokenManager = {
  setToken(token) {
    Storage.set(TOKEN_KEY, token);
  },

  getToken() {
    return Storage.get(TOKEN_KEY, "");
  },

  setUser(user) {
    Storage.set(USER_KEY, user);
  },

  getUser() {
    const cachedUser = Storage.get(USER_KEY, null) || {};
    const claims = decodeJwtPayload(this.getToken()) || {};
    const mergedUser = {
      ...cachedUser,
      id: claims.user_id ?? cachedUser.id,
      username: claims.username ?? cachedUser.username,
      role: claims.role ?? cachedUser.role,
    };
    return Object.keys(mergedUser).length > 0 ? mergedUser : null;
  },

  clear() {
    Storage.remove(TOKEN_KEY);
    Storage.remove(USER_KEY);
  },

  isLogin() {
    const token = this.getToken();
    return typeof token === "string" && token.length > 0;
  },
};

export default TokenManager;
