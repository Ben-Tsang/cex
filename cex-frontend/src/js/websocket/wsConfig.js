// wsConfig.js

// 公共 WS：行情（无需token）
export const WS_PUBLIC_URL = "ws://localhost:8080/ws/public";

// 私有 WS：账户（需要登录token）
export const WS_PRIVATE_URL = "ws://localhost:8080/ws/private";

// 重连配置
export const WS_OPTIONS = {
  reconnectInterval: 3000,
  maxReconnectAttempts: 10,
};
