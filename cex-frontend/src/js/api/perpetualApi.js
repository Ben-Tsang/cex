import { get, post } from "./request";

const perpetualApi = {
  // 合约配置
  getContractList(config = {}) {
    return get("/api/v1/user/perpetual/contract/list", undefined, config);
  },

  getAdminContractList(params, config = {}) {
    return get("/api/v1/admin/perpetual/contract/list", params, config);
  },

  getContractDetail(params, config = {}) {
    return get("/api/v1/user/perpetual/contract/detail", params, config);
  },

  createContract(data, config = {}) {
    return post("/api/v1/admin/perpetual/contract/create", data, config);
  },

  updateContract(data, config = {}) {
    return post("/api/v1/admin/perpetual/contract/update", data, config);
  },

  deleteContract(data, config = {}) {
    return post("/api/v1/admin/perpetual/contract/delete", data, config);
  },

  // 合约账户
  getAccount(config = {}) {
    return get("/api/v1/user/perpetual/account/detail", undefined, config);
  },

  transferIn(data, config = {}) {
    return post("/api/v1/user/perpetual/account/transfer-in", data, config);
  },

  transferOut(data, config = {}) {
    return post("/api/v1/user/perpetual/account/transfer-out", data, config);
  },

  // 合约委托
  createOrder(data, config = {}) {
    return post("/api/v1/user/perpetual/order/create", data, config);
  },

  estimateRisk(data, config = {}) {
    return post("/api/v1/user/perpetual/order/risk", data, config);
  },

  getOpenOrders(params, config = {}) {
    return get("/api/v1/user/perpetual/order/open", params, config);
  },

  getHistoryOrders(params, config = {}) {
    return get("/api/v1/user/perpetual/order/history", params, config);
  },

  cancelOrder(id, config = {}) {
    return post(`/api/v1/user/perpetual/order/${id}/cancel`, {}, config);
  },

  // 持仓、成交、资金流水
  getPositions(params, config = {}) {
    return get("/api/v1/user/perpetual/position/list", params, config);
  },

  closePosition(data, config = {}) {
    return post("/api/v1/user/perpetual/position/close", data, config);
  },

  getTrades(params, config = {}) {
    return get("/api/v1/user/perpetual/trade/list", params, config);
  },

  getBalanceFlows(params, config = {}) {
    return get("/api/v1/user/perpetual/balance-flow/list", params, config);
  },

  getTriggerOrders(params, config = {}) {
    return get("/api/v1/user/perpetual/trigger-order/list", params, config);
  },

  // 资金费率与公开行情
  getLatestFundingRate(params, config = {}) {
    return get("/api/v1/user/perpetual/funding-rate/latest", params, config);
  },

  getDepth(params, config = {}) {
    return get("/api/v1/user/perpetual/market/depth", params, config);
  },

  getMarketPrice(params, config = {}) {
    return get("/api/v1/user/perpetual/market/price", params, config);
  },

  getMarketTrades(params, config = {}) {
    return get("/api/v1/user/perpetual/market/trades", params, config);
  },

  getMarketKline(params, config = {}) {
    return get("/api/v1/user/perpetual/market/kline", params, config);
  },

  // 后台资金费率
  createFundingRate(data, config = {}) {
    return post("/api/v1/admin/perpetual/funding-rate/create", data, config);
  },

  getPendingFundingRates(config = {}) {
    return get("/api/v1/admin/perpetual/funding-rate/pending", undefined, config);
  },

  settlePendingFundingRates(config = {}) {
    return post("/api/v1/admin/perpetual/funding-rate/settle-pending", {}, config);
  },

  getInsuranceFundDetail(params, config = {}) {
    return get("/api/v1/admin/perpetual/insurance-fund/detail", params, config);
  },

  getInsuranceFundFlows(params, config = {}) {
    return get("/api/v1/admin/perpetual/insurance-fund/flows", params, config);
  },

  injectInsuranceFund(data, config = {}) {
    return post("/api/v1/admin/perpetual/insurance-fund/inject", data, config);
  },

  getRiskDashboard(params, config = {}) {
    return get("/api/v1/admin/perpetual/risk/dashboard", params, config);
  },

  getLiquidationEvents(params, config = {}) {
    return get("/api/v1/admin/perpetual/liquidation-events", params, config);
  },
};

export default perpetualApi;
