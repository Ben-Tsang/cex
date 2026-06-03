import axios from "axios";
import TokenManager from "../utils/token";

const BASE_URL = import.meta.env.VITE_BASE_URL || "http://localhost:8080";
const NO_AUTH_WHITELIST = ["/auth/login", "/auth/register"];
const PUBLIC_GET_PREFIXES = [
  "/api/v1/user/spot/pair/",
  "/api/v1/user/spot/market/",
  "/api/v1/user/perpetual/contract/",
  "/api/v1/user/perpetual/market/",
  "/api/v1/user/perpetual/funding-rate/latest",
];

const showMessage = (text, type = "error") => {
  if (type === "error" && !window.__CEX_SILENT_REQUEST_ERROR__) {
    alert(text);
  }
};

const handleError = (message, type = "error", skipAlert = false) => {
  if (skipAlert) {
    console.log(`[request ignored] ${message}`);
    return;
  }
  showMessage(message, type);
};

const notifyAuthRequired = () => {
  window.dispatchEvent(new Event("cex:auth-required"));
};

const service = axios.create({
  baseURL: BASE_URL,
  timeout: 10000,
});

service.interceptors.request.use((config) => {
  const method = (config.method || "get").toLowerCase();
  const isPublic =
    NO_AUTH_WHITELIST.some((url) => config.url?.includes(url)) ||
    (method === "get" &&
      PUBLIC_GET_PREFIXES.some((url) => config.url?.startsWith(url)));
  if (isPublic) return config;

  const token = TokenManager.getToken();
  const needClear = token && token.startsWith("invalid_");
  if (needClear) {
    TokenManager.clear();
    notifyAuthRequired();
    return Promise.reject(new Error("token cleared"));
  }

  if (!token) {
    notifyAuthRequired();
    return Promise.reject(new Error("not logged in"));
  }

  config.headers.Authorization = `Bearer ${token}`;
  return config;
});

service.interceptors.response.use(
  (response) => {
    const res = response.data;
    const skipAlert = Boolean(response.config?.skipErrorAlert);
    if (res.code === 0) return res;

    if (res.code === 401) {
      handleError("登录已过期，请重新登录", "error", skipAlert);
      TokenManager.clear();
      notifyAuthRequired();
    } else {
      handleError(res.msg || res.message || "请求失败", "error", skipAlert);
    }
    return Promise.reject(new Error(res.msg || res.message || "Error"));
  },
  (error) => {
    const skipAlert = Boolean(error.config?.skipErrorAlert);
    if (error.response) {
      const status = error.response.status;
      if (status === 401) {
        handleError("未授权，请重新登录", "error", skipAlert);
        TokenManager.clear();
        notifyAuthRequired();
      } else if (status === 404) {
        handleError("请求地址不存在", "error", skipAlert);
      } else if (status === 500) {
        handleError("服务器内部错误", "error", skipAlert);
      } else {
        handleError(`请求错误: ${status}`, "error", skipAlert);
      }
    } else if (error.request) {
      handleError("网络异常，请检查连接", "error", skipAlert);
    } else {
      const message = error.message === "not logged in" ? "请先登录" : "请求配置错误";
      handleError(message, "error", skipAlert);
    }
    return Promise.reject(error);
  },
);

export const get = (url, params, config = {}) =>
  service.get(url, { params, ...config });

export const post = (url, data, config = {}) => service.post(url, data, config);

export const put = (url, data, config = {}) => service.put(url, data, config);

export const del = (url, params, config = {}) =>
  service.delete(url, { params, ...config });

export default service;
