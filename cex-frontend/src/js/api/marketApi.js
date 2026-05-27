import { post, get } from "./request";

const marketApi = {
  // 创建订单（下单）
  create(data) {
    return post("/api/v1/user/market/depth", data);
  },
};

export default marketApi;
