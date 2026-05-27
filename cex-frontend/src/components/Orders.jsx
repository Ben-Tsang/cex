import React, { useCallback, useEffect, useMemo, useState } from "react";
import { useSearchParams } from "react-router-dom";
import orderApi from "@/js/api/orderApi";
import perpetualApi from "@/js/api/perpetualApi";

const marketOptions = [
  { key: "spot", label: "现货订单" },
  { key: "perpetual", label: "永续合约订单" },
];

const statusOptions = [
  { key: "ALL", label: "全部" },
  { key: "OPEN", label: "待成交" },
  { key: "PART_FILLED", label: "部分成交" },
  { key: "FILLED", label: "已成交" },
  { key: "CANCELED", label: "已取消" },
];

function pick(item, keys, fallback = undefined) {
  for (const key of keys) {
    if (item?.[key] !== undefined && item?.[key] !== null) return item[key];
  }
  return fallback;
}

function normalizeStatus(status) {
  const raw = String(status ?? "").trim().toLowerCase();
  if (raw === "1" || raw.includes("partial")) return "PART_FILLED";
  if (raw === "2" || raw === "filled" || raw.includes("complete")) {
    return "FILLED";
  }
  if (raw === "3" || raw.includes("cancel")) return "CANCELED";
  if (raw === "0" || raw.includes("open") || raw.includes("waiting")) {
    return "OPEN";
  }
  return "OPEN";
}

function getStatusText(status) {
  const found = statusOptions.find((item) => item.key === status);
  return found?.label || "-";
}

function getStatusClass(status) {
  switch (status) {
    case "OPEN":
      return "border-blue-500/20 bg-blue-500/10 text-blue-400";
    case "PART_FILLED":
      return "border-amber-500/20 bg-amber-500/10 text-amber-400";
    case "FILLED":
      return "border-emerald-500/20 bg-emerald-500/10 text-emerald-400";
    case "CANCELED":
      return "border-slate-500/20 bg-slate-500/10 text-slate-400";
    default:
      return "border-slate-500/20 bg-slate-500/10 text-slate-400";
  }
}

function formatNum(num, digits = 4) {
  const n = Number(num ?? 0);
  if (!Number.isFinite(n)) return "-";
  return n.toLocaleString("en-US", {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  });
}

function formatMoney(num) {
  return formatNum(num, 2);
}

function formatTime(timeStr) {
  if (!timeStr) return "-";
  const date = new Date(timeStr);
  if (Number.isNaN(date.getTime())) return "-";
  const y = date.getFullYear();
  const m = String(date.getMonth() + 1).padStart(2, "0");
  const d = String(date.getDate()).padStart(2, "0");
  const hh = String(date.getHours()).padStart(2, "0");
  const mm = String(date.getMinutes()).padStart(2, "0");
  const ss = String(date.getSeconds()).padStart(2, "0");
  return `${y}-${m}-${d} ${hh}:${mm}:${ss}`;
}

function formatDateParts(timeStr) {
  const full = formatTime(timeStr);
  if (full === "-") return { date: "-", time: "" };
  const [date, time] = full.split(" ");
  return { date, time };
}

function getOrderNoTail(orderNo) {
  const value = String(orderNo || "-");
  if (value.length <= 14) return value;
  return `...${value.slice(-14)}`;
}

function calcProgress(amount, filledAmount) {
  const total = Number(amount || 0);
  const filled = Number(filledAmount || 0);
  if (total <= 0) return 0;
  return Math.max(0, Math.min(100, (filled / total) * 100));
}

function getTypeText(type) {
  const v = String(type || "").toLowerCase();
  if (v === "market") return "市价";
  if (v === "limit") return "限价";
  return type || "-";
}

function getSpotSideText(side) {
  const v = String(side || "").toLowerCase();
  if (v === "buy") return "买入";
  if (v === "sell") return "卖出";
  return "-";
}

function getPerpetualSideText(item) {
  const positionSide = String(item.positionSide || "").toLowerCase();
  const side = String(item.side || "").toLowerCase();
  if (item.reduceOnly) {
    if (positionSide === "long") return "平多";
    if (positionSide === "short") return "平空";
  }
  if (positionSide === "long") return "开多";
  if (positionSide === "short") return "开空";
  if (side === "buy") return "开多";
  if (side === "sell") return "开空";
  return "-";
}

function getSideClass(direction) {
  if (direction.includes("买") || direction.includes("多")) return "text-emerald-400";
  if (direction.includes("卖") || direction.includes("空")) return "text-red-400";
  return "text-slate-400";
}

function getMarginModeText(mode) {
  return String(mode).toLowerCase() === "cross" ? "全仓" : "逐仓";
}

function normalizeSpotOrder(item) {
  const amount = Number(pick(item, ["amount", "Amount"], 0));
  const filledAmount = Number(pick(item, ["dealAmount", "DealAmount"], 0));
  const totalAmount = Number(pick(item, ["total", "Total"], 0));
  const filledTurnover = Number(pick(item, ["dealTotal", "DealTotal"], 0));

  return {
    id: pick(item, ["id", "ID"]),
    market: "spot",
    orderNo: pick(item, ["orderNo", "OrderNo"], "-"),
    symbol: pick(item, ["symbol", "Symbol"], "-"),
    side: pick(item, ["side", "Side"], ""),
    type: pick(item, ["type", "Type"], ""),
    price: Number(pick(item, ["price", "Price"], 0)),
    amount,
    totalAmount,
    filledAmount,
    filledTurnover,
    remainingAmount: Math.max(amount - filledAmount, 0),
    progress: calcProgress(amount, filledAmount),
    status: normalizeStatus(pick(item, ["status", "Status"], 0)),
    createTime: pick(item, ["createdAt", "CreatedAt", "createTime", "CreateTime"]),
    updateTime: pick(item, ["updatedAt", "UpdatedAt", "updateTime", "UpdateTime"]),
  };
}

function normalizePerpetualOrder(item) {
  const amount = Number(pick(item, ["amount", "Amount"], 0));
  const filledAmount = Number(pick(item, ["dealAmount", "DealAmount", "filledAmount", "FilledAmount"], 0));
  const price = Number(pick(item, ["price", "Price"], 0));
  const notional = Number(pick(item, ["notional", "Notional"], price * amount));
  const dealValue = Number(pick(item, ["dealValue", "DealValue", "dealTotal", "DealTotal"], 0));

  return {
    id: pick(item, ["id", "ID"]),
    market: "perpetual",
    orderNo: pick(item, ["orderNo", "OrderNo"], "-"),
    symbol: pick(item, ["symbol", "Symbol"], "-"),
    side: pick(item, ["side", "Side"], ""),
    positionSide: pick(item, ["positionSide", "PositionSide"], ""),
    reduceOnly: Boolean(pick(item, ["reduceOnly", "ReduceOnly"], false)),
    type: pick(item, ["type", "Type", "orderType", "OrderType"], ""),
    price,
    amount,
    totalAmount: notional,
    filledAmount,
    filledTurnover: dealValue,
    remainingAmount: Math.max(amount - filledAmount, 0),
    progress: calcProgress(amount, filledAmount),
    status: normalizeStatus(pick(item, ["status", "Status"], 0)),
    leverage: Number(pick(item, ["leverage", "Leverage"], 1)),
    margin: Number(pick(item, ["margin", "Margin"], 0)),
    marginMode: pick(item, ["marginMode", "MarginMode"], ""),
    createTime: pick(item, ["createdAt", "CreatedAt", "createTime", "CreateTime"]),
    updateTime: pick(item, ["updatedAt", "UpdatedAt", "updateTime", "UpdateTime"]),
  };
}

function uniqueOrders(list) {
  const map = new Map();
  list.forEach((item, index) => {
    const key = `${item.market}-${item.id ?? item.orderNo ?? index}`;
    map.set(key, item);
  });
  return [...map.values()];
}

export default function Orders() {
  const [searchParams] = useSearchParams();
  const initialType = searchParams.get("type") === "perpetual" ? "perpetual" : "spot";
  const [activeMarket, setActiveMarket] = useState(initialType);
  const [activeStatus, setActiveStatus] = useState("ALL");
  const [keyword, setKeyword] = useState("");
  const [orderList, setOrderList] = useState([]);
  const [loading, setLoading] = useState(false);
  const [cancelingId, setCancelingId] = useState(null);
  const [toast, setToast] = useState("");

  const showToast = useCallback((message) => {
    setToast(message);
    window.clearTimeout(showToast.timer);
    showToast.timer = window.setTimeout(() => setToast(""), 1800);
  }, []);

  const loadOrderList = useCallback(
    async (showLoading = true) => {
      try {
        if (showLoading) setLoading(true);

        if (activeMarket === "spot") {
          const res = await orderApi.list({});
          const list = Array.isArray(res?.data) ? res.data : [];
          setOrderList(list.map(normalizeSpotOrder));
        } else {
          const [openRes, historyRes] = await Promise.all([
            perpetualApi.getOpenOrders({}, { skipErrorAlert: true }),
            perpetualApi.getHistoryOrders({}, { skipErrorAlert: true }),
          ]);
          const openList = Array.isArray(openRes?.data) ? openRes.data : [];
          const historyList = Array.isArray(historyRes?.data) ? historyRes.data : [];
          setOrderList(
            uniqueOrders([...openList, ...historyList].map(normalizePerpetualOrder)),
          );
        }
      } catch (err) {
        console.error("加载订单失败", err);
        showToast("订单加载失败");
      } finally {
        if (showLoading) setLoading(false);
      }
    },
    [activeMarket, showToast],
  );

  const handleCancel = async (item) => {
    if (!window.confirm(`确认撤销这笔${item.market === "spot" ? "现货" : "永续合约"}委托？`)) return;
    try {
      setCancelingId(`${item.market}-${item.id}`);
      if (item.market === "spot") {
        await orderApi.cancel({ orderId: item.id });
      } else {
        await perpetualApi.cancelOrder(item.id, { skipErrorAlert: true });
      }
      await loadOrderList(false);
      showToast("撤单成功");
    } catch {
      showToast("撤单失败");
    } finally {
      setCancelingId(null);
    }
  };

  const handleCopyOrderNo = async (orderNo) => {
    const value = String(orderNo || "");
    if (!value || value === "-") return;
    try {
      await navigator.clipboard.writeText(value);
      showToast("订单号已复制");
    } catch {
      showToast("复制失败");
    }
  };

  useEffect(() => {
    setActiveStatus("ALL");
    setKeyword("");
    loadOrderList(true);
  }, [loadOrderList]);

  useEffect(() => {
    const type = searchParams.get("type") === "perpetual" ? "perpetual" : "spot";
    if (type !== activeMarket) {
      setActiveMarket(type);
    }
  }, [activeMarket, searchParams]);

  const filteredOrders = useMemo(() => {
    const kw = keyword.trim().toUpperCase();
    return orderList.filter((item) => {
      const statusMatch = activeStatus === "ALL" || item.status === activeStatus;
      const keywordMatch =
        !kw ||
        item.symbol?.toUpperCase().includes(kw) ||
        item.orderNo?.toUpperCase().includes(kw);
      return statusMatch && keywordMatch;
    });
  }, [orderList, activeStatus, keyword]);

  const stats = useMemo(
    () => ({
      total: orderList.length,
      open: orderList.filter((o) => o.status === "OPEN").length,
      partFilled: orderList.filter((o) => o.status === "PART_FILLED").length,
      filled: orderList.filter((o) => o.status === "FILLED").length,
    }),
    [orderList],
  );

  const activeMarketLabel =
    marketOptions.find((item) => item.key === activeMarket)?.label || "订单";

  return (
    <div className="h-full min-h-0 overflow-hidden bg-[#0F1118] px-4 py-6 text-white">
      {toast && (
        <div className="fixed left-1/2 top-5 z-[9999] -translate-x-1/2 rounded-xl border border-slate-700 bg-[#101827] px-5 py-2.5 text-sm text-slate-100 shadow-2xl">
          {toast}
        </div>
      )}

      <div className="mx-auto flex h-full min-h-0 max-w-7xl flex-col">
        <div className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
          <div>
            <h2 className="text-2xl font-bold">{activeMarketLabel}</h2>
            <p className="mt-1 text-sm text-slate-400">
              查看当前账户的委托状态、成交进度和订单明细。
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <button
              onClick={() => loadOrderList(true)}
              disabled={loading}
              className="rounded-xl border border-slate-700 bg-slate-800 px-4 py-2 text-sm text-slate-200 hover:bg-slate-700 disabled:opacity-60"
            >
              {loading ? "刷新中..." : "刷新"}
            </button>
          </div>
        </div>

        <div className="mt-5 grid grid-cols-2 gap-4 lg:grid-cols-4">
          <div className="rounded-2xl border border-slate-800 bg-[#151d2f] p-4">
            <div className="text-sm text-slate-400">{activeMarketLabel}总数</div>
            <div className="mt-2 text-2xl font-bold">{stats.total}</div>
          </div>
          <div className="rounded-2xl border border-slate-800 bg-[#151d2f] p-4">
            <div className="text-sm text-slate-400">待成交</div>
            <div className="mt-2 text-2xl font-bold text-blue-400">{stats.open}</div>
          </div>
          <div className="rounded-2xl border border-slate-800 bg-[#151d2f] p-4">
            <div className="text-sm text-slate-400">部分成交</div>
            <div className="mt-2 text-2xl font-bold text-amber-400">{stats.partFilled}</div>
          </div>
          <div className="rounded-2xl border border-slate-800 bg-[#151d2f] p-4">
            <div className="text-sm text-slate-400">已成交</div>
            <div className="mt-2 text-2xl font-bold text-emerald-400">{stats.filled}</div>
          </div>
        </div>

        <div className="mt-4 flex min-h-0 flex-1 flex-col rounded-2xl border border-slate-800 bg-[#151d2f] p-5">
          <div className="mb-4 flex flex-col gap-4 xl:flex-row xl:items-center xl:justify-between">
            <div className="flex flex-wrap gap-2">
              {statusOptions.map((item) => (
                <button
                  key={item.key}
                  onClick={() => setActiveStatus(item.key)}
                  className={`rounded-full px-4 py-2 text-sm transition ${
                    activeStatus === item.key
                      ? "bg-blue-600 text-white"
                      : "bg-[#0d1422] text-slate-300 hover:bg-slate-800"
                  }`}
                >
                  {item.label}
                </button>
              ))}
            </div>
            <div className="flex gap-2">
              <input
                value={keyword}
                onChange={(e) => setKeyword(e.target.value)}
                placeholder="搜索订单号 / 交易对"
                className="w-64 rounded-xl border border-slate-700 bg-[#0d1422] px-4 py-2.5 text-sm outline-none focus:border-blue-500"
              />
              <button
                onClick={() => loadOrderList(true)}
                className="rounded-xl bg-blue-600 px-4 py-2.5 text-sm text-white hover:bg-blue-500"
              >
                查询
              </button>
            </div>
          </div>

          <div className="min-h-0 flex-1 overflow-hidden rounded-xl border border-slate-800">
            <div className="h-full overflow-auto">
              <table className="w-full table-fixed text-sm">
                <colgroup>
                  <col className="w-[11%]" />
                  <col className="w-[6%]" />
                  <col className="w-[8%]" />
                  <col className="w-[9%]" />
                  <col className="w-[13%]" />
                  <col className="w-[16%]" />
                  <col className="w-[12%]" />
                  <col className="w-[7%]" />
                  <col className="w-[10%]" />
                  <col className="w-[8%]" />
                </colgroup>
                <thead className="sticky top-0 z-10 bg-[#0d1422] text-slate-400">
                  <tr className="border-b border-slate-800">
                    <th className="px-3 py-3 text-center whitespace-nowrap">订单号</th>
                    <th className="px-3 py-3 text-center whitespace-nowrap">市场</th>
                    <th className="px-3 py-3 text-center whitespace-nowrap">交易对</th>
                    <th className="px-3 py-3 text-center whitespace-nowrap">方向/类型</th>
                    <th className="px-3 py-3 text-center whitespace-nowrap">委托信息</th>
                    <th className="px-3 py-3 text-center whitespace-nowrap">成交信息</th>
                    <th className="px-3 py-3 text-center whitespace-nowrap">合约信息</th>
                    <th className="px-3 py-3 text-center whitespace-nowrap">状态</th>
                    <th className="px-3 py-3 text-center whitespace-nowrap">下单时间</th>
                    <th className="px-3 py-3 text-center whitespace-nowrap">操作</th>
                  </tr>
                </thead>
                <tbody>
                  {loading && orderList.length === 0 ? (
                    <tr>
                      <td colSpan={10} className="py-12 text-center text-slate-400">
                        订单加载中...
                      </td>
                    </tr>
                  ) : filteredOrders.length === 0 ? (
                    <tr>
                      <td colSpan={10} className="py-12 text-center text-slate-400">
                        暂无{activeMarketLabel}数据
                      </td>
                    </tr>
                  ) : (
                    filteredOrders.map((item) => {
                      const direction =
                        item.market === "spot"
                          ? getSpotSideText(item.side)
                          : getPerpetualSideText(item);
                      const cancelKey = `${item.market}-${item.id}`;
                      const createTime = formatDateParts(item.createTime);
                      return (
                        <tr
                          key={cancelKey}
                          className="border-b border-slate-800/80 hover:bg-white/[0.02]"
                        >
                          <td className="px-3 py-3 text-center align-middle">
                            <button
                              type="button"
                              title={item.orderNo}
                              onClick={() => handleCopyOrderNo(item.orderNo)}
                              className="block w-full truncate text-right font-medium text-white transition hover:text-blue-300"
                            >
                              {getOrderNoTail(item.orderNo)}
                            </button>
                          </td>
                          <td className="px-3 py-3 text-center align-middle text-slate-300 whitespace-nowrap">
                            {item.market === "spot" ? "现货" : "永续"}
                          </td>
                          <td className="px-3 py-3 text-center align-middle font-medium whitespace-nowrap">
                            {item.symbol}
                          </td>
                          <td
                            className="px-3 py-3 text-center align-middle whitespace-nowrap"
                          >
                            <div className={`font-medium ${getSideClass(direction)}`}>
                              {direction}
                            </div>
                            <div className="mt-1 text-xs text-slate-400">
                              {getTypeText(item.type)}
                            </div>
                          </td>
                          <td className="px-3 py-3 align-middle">
                            <div className="rounded-lg bg-[#0d1422] px-3 py-2 text-xs">
                              <div className="flex items-center justify-between gap-2">
                                <span className="text-slate-400">价格</span>
                                <span className="truncate font-medium text-white">{formatMoney(item.price)}</span>
                              </div>
                              <div className="mt-1 flex items-center justify-between gap-2">
                                <span className="text-slate-400">数量</span>
                                <span className="truncate font-medium text-white">{formatNum(item.amount)}</span>
                              </div>
                              <div className="mt-1 flex items-center justify-between gap-2">
                                <span className="text-slate-400">
                                  {item.market === "spot" ? "委托额" : "名义值"}
                                </span>
                                <span className="truncate font-medium text-white">{formatMoney(item.totalAmount)}</span>
                              </div>
                            </div>
                          </td>
                          <td className="px-3 py-3 align-middle">
                            <div className="rounded-lg bg-[#0d1422] px-3 py-2 text-xs">
                              <div className="flex items-center justify-between gap-2">
                                <span className="text-slate-400">成交</span>
                                <span className="truncate text-white">
                                  {formatNum(item.filledAmount)} / {formatNum(item.amount)}
                                </span>
                              </div>
                              <div className="mt-1.5 flex items-center gap-2">
                                <div className="h-1.5 flex-1 rounded-full bg-slate-800">
                                  <div
                                    className={`h-1.5 rounded-full transition-all ${
                                      item.status === "FILLED"
                                        ? "bg-emerald-500"
                                        : item.status === "PART_FILLED"
                                          ? "bg-amber-500"
                                          : "bg-blue-500"
                                    }`}
                                    style={{ width: `${item.progress}%` }}
                                  />
                                </div>
                                <span className="w-8 text-right text-slate-500">{item.progress.toFixed(0)}%</span>
                              </div>
                              <div className="mt-1 flex items-center justify-between gap-2">
                                <span className="text-slate-400">成交额</span>
                                <span className="truncate font-medium text-white">{formatMoney(item.filledTurnover)}</span>
                              </div>
                              <div className="mt-1 flex items-center justify-between gap-2">
                                <span className="text-slate-400">剩余</span>
                                <span className="truncate font-medium text-white">{formatNum(item.remainingAmount)}</span>
                              </div>
                            </div>
                          </td>
                          <td className="px-3 py-3 text-center align-middle">
                            {item.market === "perpetual" ? (
                              <div className="rounded-lg bg-[#0d1422] px-3 py-2 text-xs">
                                <div className="flex items-center justify-between gap-2">
                                  <span className="text-slate-400">杠杆</span>
                                  <span className="text-white">{item.leverage}x</span>
                                </div>
                                <div className="mt-1 flex items-center justify-between gap-2">
                                  <span className="text-slate-400">模式</span>
                                  <span className="text-white">{getMarginModeText(item.marginMode)}</span>
                                </div>
                                <div className="mt-1 flex items-center justify-between gap-2">
                                  <span className="text-slate-400">保证金</span>
                                  <span className="truncate text-white">{formatMoney(item.margin)}</span>
                                </div>
                              </div>
                            ) : (
                              <span className="text-slate-500 whitespace-nowrap">-</span>
                            )}
                          </td>
                          <td className="px-3 py-3 text-center align-middle">
                            <span
                              className={`inline-flex whitespace-nowrap rounded-full border px-2 py-1 text-xs ${getStatusClass(item.status)}`}
                            >
                              {getStatusText(item.status)}
                            </span>
                          </td>
                          <td className="px-3 py-3 text-center align-middle text-sm text-slate-400">
                            <div className="whitespace-nowrap">{createTime.date}</div>
                            <div className="mt-1 whitespace-nowrap text-xs text-slate-500">
                              {createTime.time}
                            </div>
                          </td>
                          <td className="px-3 py-3 text-center align-middle">
                            {item.status === "OPEN" || item.status === "PART_FILLED" ? (
                              <button
                                onClick={() => handleCancel(item)}
                                disabled={cancelingId === cancelKey || item.market !== "spot"}
                                className={`rounded px-3 py-1.5 text-xs transition ${
                                  item.market === "spot"
                                    ? "bg-red-600 text-white hover:bg-red-500 disabled:opacity-50"
                                    : "cursor-not-allowed bg-slate-700 text-slate-400"
                                }`}
                              >
                                {item.market !== "spot"
                                  ? "待接入"
                                  : cancelingId === cancelKey
                                    ? "撤单中..."
                                    : "撤单"}
                              </button>
                            ) : (
                              <span className="text-slate-600">-</span>
                            )}
                          </td>
                        </tr>
                      );
                    })
                  )}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
