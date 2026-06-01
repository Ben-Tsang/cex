import { post, get } from "./request";

const spotOrderPrefix = "/api/v1/user/spot/order";

const orderApi = {
  // 创建订单（下单）
  create(data) {
    return post(`${spotOrderPrefix}/create`, data);
  },

  // 撤单
  cancel(data) {
    return post(`${spotOrderPrefix}/cancel`, {
      order_id: data?.order_id ?? data?.orderId,
    });
  },

  // 当前订单（未成交 / 部分成交）
  open(params) {
    return get(`${spotOrderPrefix}/open`, params);
  },

  // 历史订单（已成交 / 已取消）
  history(params) {
    return get(`${spotOrderPrefix}/history`, params);
  },

  // 所有订单
  list(params) {
    return get(`${spotOrderPrefix}/list`, params);
  },

  // 订单成交明细
  trades(params) {
    return get(`${spotOrderPrefix}/trades`, params);
  },
};

export default orderApi;
