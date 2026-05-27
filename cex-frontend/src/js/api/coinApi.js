import { post, get } from "./request";

const coinApi = {
  // 列表：分页 + 搜索
  list(params) {
    return get("/api/v1/admin/coin/list", params);
  },

  // 创建币种
  create(data) {
    return post("/api/v1/admin/coin/create", data);
  },

  // 修改币种
  update(data) {
    return post("/api/v1/admin/coin/update", data);
  },

  // 删除币种
  delete(data) {
    return post("/api/v1/admin/coin/delete", data);
  },

  // ==============================================
  // ✅ 新增：获取【可充值计价币】（充值中心用）
  // ==============================================
  listQuoteDeposit() {
    return get("/api/v1/user/coin/quote-deposit");
  },
};

export default coinApi;
