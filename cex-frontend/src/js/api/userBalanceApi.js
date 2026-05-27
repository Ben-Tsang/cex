import { post, get } from "./request";

const userBalanceApi = {
  // 获取用户资产列表
  list(params, config = {}) {
    return get("/api/v1/user/balance/list", params, config);
  },
};

export default userBalanceApi;
