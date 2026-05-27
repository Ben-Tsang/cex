// 封装 localStorage，处理 JSON 序列化
export const Storage = {
  set(key, value) {
    if (value === undefined) {
      localStorage.removeItem(key);
      return;
    }
    localStorage.setItem(key, JSON.stringify(value));
  },

  get(key, defaultValue = null) {
    const data = localStorage.getItem(key);

    // 关键防御
    if (!data || data === "undefined") {
      return defaultValue;
    }

    try {
      return JSON.parse(data);
    } catch (e) {
      console.warn("Storage parse error:", data);
      return defaultValue;
    }
  },

  remove(key) {
    localStorage.removeItem(key);
  },

  clear() {
    localStorage.clear();
  },
};
