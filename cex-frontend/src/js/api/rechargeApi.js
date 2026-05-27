import { post, get } from "./request";

const rechargeApi = {
  // 手动充值（对接后台）
  manualRecharge(data, config = {}) {
    return post("/api/v1/user/recharge/manual", data, config);
  },

  // 获取充值记录（后面你写好后台我再补）
  recordList(params, config = {}) {
    return get("/api/v1/user/recharge/list", params, config);
  },
};

export default rechargeApi;
