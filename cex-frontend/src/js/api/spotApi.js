import { post, get } from "./request";

// ==============================================
// 现货交易 - 全套 API
// 前缀：/api/v1/user/spot/
// 仅包含：交易对、行情、盘口、资产
// 订单接口使用原有 orderApi
// ==============================================
const spotApi = {
  // ------------------------------
  // 1. 交易对信息
  // ------------------------------

  // 获取所有可交易现货交易对
  getPairList() {
    return get("/api/v1/user/spot/pair/list");
  },

  // 获取单个交易对详情
  getPairDetail(params) {
    return get("/api/v1/user/spot/pair/detail", params);
  },

  // ------------------------------
  // 2. 行情 / K线
  // ------------------------------

  // 获取K线数据
  getKline(params) {
    return get("/api/v1/user/spot/market/kline", params);
  },

  // 获取24h行情（价格、涨跌、成交量）
  getTicker24h(params) {
    return get("/api/v1/user/spot/market/ticker/24h", params);
  },

  // ------------------------------
  // 3. 盘口深度（订单簿）
  // ------------------------------

  // 获取盘口深度
  getDepth(params) {
    return get("/api/v1/user/spot/market/depth", params);
  },

  // 获取最新成交记录
  getTrades(params) {
    return get("/api/v1/user/spot/market/trades", params);
  },

  // ------------------------------
  // 4. 用户现货资产（下单面板显示）
  // ------------------------------

  // 获取用户现货资产余额
  getUserBalance() {
    return get("/api/v1/user/spot/asset/balance");
  },
};

export default spotApi;
