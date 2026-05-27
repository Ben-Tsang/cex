import { useEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { createChart, CandlestickSeries, HistogramSeries } from "lightweight-charts";
import spotApi from "@/js/api/spotApi";
import orderApi from "@/js/api/orderApi";
import { privateWS, publicWS } from "@/js/websocket/wsManager";

function formatNum(value, precision = 4) {
  const num = Number(value || 0);
  if (Number.isNaN(num)) return "0";
  return num.toFixed(precision);
}

function formatPercent(value) {
  const num = Number(value || 0);
  if (!Number.isFinite(num)) return "0.00";
  const abs = Math.abs(num);
  if (abs > 0 && abs < 0.01) return num.toFixed(4);
  if (abs > 0 && abs < 0.1) return num.toFixed(3);
  return num.toFixed(2);
}

function normalizePair(item) {
  return {
    ...item,
    id: item.id ?? item.ID ?? "",
    symbol: item.symbol ?? "",
    name: item.name ?? "",
    baseCoin: item.baseCoin ?? "",
    quoteCoin: item.quoteCoin ?? "",
    pricePrecision: Number(item.pricePrecision ?? 2),
    amountPrecision: Number(item.amountPrecision ?? 4),
    minAmount: Number(item.minAmount ?? 0.0001),
    minTotal: Number(item.minTotal ?? 1),
    status: Number(item.status ?? 1),
  };
}

function normalizeOrder(item) {
  const status = Number(item.status ?? 0);
  const updatedAt = item.updatedAt ?? item.UpdatedAt ?? "";
  return {
    ...item,
    id: item.id ?? item.ID ?? "",
    orderNo: item.orderNo ?? item.OrderNo ?? "",
    symbol: item.symbol ?? item.Symbol ?? "",
    side: (item.side || "").toLowerCase(),
    status,
    price: Number(item.price ?? 0),
    amount: Number(item.amount ?? 0),
    dealAmount: Number(item.dealAmount ?? item.filledAmount ?? 0),
    createTime: item.createdAt ?? item.CreatedAt ?? "",
    updateTime: updatedAt,
    finishTime: status === 2 || status === 3 ? updatedAt : "",
  };
}

function normalizeTimestamp(value) {
  const time = Number(value);
  if (!Number.isFinite(time) || time <= 0) return 0;
  if (time >= 1000000000000) return Math.floor(time / 1000);
  return Math.floor(time);
}

function toLocalChartTime(value) {
  const utcSeconds = normalizeTimestamp(value);
  if (!utcSeconds) return 0;

  const offsetSeconds = new Date(utcSeconds * 1000).getTimezoneOffset() * 60;
  return utcSeconds - offsetSeconds;
}

function formatChartTime(time) {
  const timestamp = typeof time === "number" ? time : Date.UTC(time.year, time.month - 1, time.day) / 1000;
  const date = new Date(timestamp * 1000);
  const pad = (value) => String(value).padStart(2, "0");

  return `${date.getUTCFullYear()}-${pad(date.getUTCMonth() + 1)}-${pad(date.getUTCDate())} ${pad(date.getUTCHours())}:${pad(date.getUTCMinutes())}`;
}

const disabledInputClass =
  "w-full cursor-not-allowed rounded-lg border border-[#475569] bg-slate-200/15 p-2.5 text-sm text-slate-300 opacity-90 shadow-inner";

function pickNumber(source, keys, fallback = 0) {
  for (const key of keys) {
    const value = source?.[key];
    if (value !== undefined && value !== null && value !== "") {
      const num = Number(value);
      if (Number.isFinite(num)) return num;
    }
  }
  return fallback;
}

function normalizeKline(item) {
  if (Array.isArray(item)) {
    const close = Number(item[4] ?? item[1] ?? 0);
    const open = Number(item[1] ?? close);
    const high = Number(item[2] ?? Math.max(open, close));
    const low = Number(item[3] ?? Math.min(open, close));

    return {
      time: toLocalChartTime(item[0]),
      open,
      high,
      low,
      close,
      volume: Number(item[5] ?? 0),
    };
  }

  const time = toLocalChartTime(
    item?.StartTime ??
      item?.startTime ??
      item?.start_time ??
      item?.time ??
      item?.timestamp ??
      item?.t ??
      item?.T,
  );
  const close = pickNumber(item, ["Close", "close", "c", "last", "lastPrice"]);
  const open = pickNumber(item, ["Open", "open", "o"], close);
  const high = pickNumber(item, ["High", "high", "h"], Math.max(open, close));
  const low = pickNumber(item, ["Low", "low", "l"], Math.min(open, close));
  const volume = pickNumber(item, ["Volume", "volume", "v", "amount", "Amount"]);

  return {
    time,
    open,
    high,
    low,
    close,
    volume,
  };
}

function klineToVolumeBar(item) {
  return {
    time: item.time,
    value: Number(item.volume || 0),
    color:
      item.close >= item.open
        ? "rgba(34, 197, 94, 0.45)"
        : "rgba(239, 68, 68, 0.45)",
  };
}

function KlineHoverPanel({ item, symbol, pricePrecision, amountPrecision }) {
  if (!item) return null;
  const up = item.close >= item.open;
  const valueClass = up ? "text-green-300" : "text-red-300";
  const fields = [
    ["开", formatNum(item.open, pricePrecision)],
    ["高", formatNum(item.high, pricePrecision)],
    ["低", formatNum(item.low, pricePrecision)],
    ["收", formatNum(item.close, pricePrecision)],
    ["量", `${formatNum(item.volume, amountPrecision)} ${symbol?.baseCoin || ""}`],
  ];

  return (
    <div className="ml-auto flex min-w-0 items-center justify-end overflow-hidden border-l border-[#243244] pl-3 text-xs">
      <span className="mr-3 shrink-0 text-slate-400">
        {formatChartTime(item.time)}
      </span>
      <div className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1 leading-4">
        {fields.map(([label, value]) => (
          <span key={label} className="whitespace-nowrap text-slate-500">
            {label}
            <span className={`ml-1 ${label === "量" ? "text-slate-200" : valueClass}`}>{value}</span>
          </span>
        ))}
      </div>
    </div>
  );
}

function isValidKline(item) {
  return (
    item.time > 0 &&
    item.open > 0 &&
    item.high > 0 &&
    item.low > 0 &&
    item.close > 0
  );
}

function normalizeKlineList(list) {
  const map = new Map();
  (list || []).forEach((item) => {
    const kline = normalizeKline(item);
    if (isValidKline(kline)) {
      map.set(kline.time, kline);
    }
  });

  return Array.from(map.values()).sort((a, b) => a.time - b.time);
}

function normalizeDepthRows(rows) {
  let total = 0;
  return (rows || []).slice(0, 8).map((item) => {
    const price = Array.isArray(item)
      ? Number(item[0] || 0)
      : pickNumber(item, ["price", "Price"]);
    const amount = Array.isArray(item)
      ? Number(item[1] || 0)
      : pickNumber(item, ["amount", "Amount"]);

    total += amount;
    return { price, amount, total };
  });
}

function recalcDepthTotals(rows) {
  let total = 0;
  return (rows || [])
    .filter((item) => item.price > 0 && item.amount > 0)
    .map((item) => {
      total += item.amount;
      return { ...item, total };
    });
}

function mergeDepthRows(prevRows, deltaRows, desc) {
  const rowMap = new Map();
  (prevRows || []).forEach((item) => {
    if (item.price > 0 && item.amount > 0) rowMap.set(item.price, item.amount);
  });
  normalizeDepthRows(deltaRows).forEach((item) => {
    if (item.amount <= 0) {
      rowMap.delete(item.price);
    } else {
      rowMap.set(item.price, item.amount);
    }
  });
  const rows = Array.from(rowMap.entries())
    .map(([price, amount]) => ({ price, amount, total: 0 }))
    .sort((a, b) => (desc ? b.price - a.price : a.price - b.price))
    .slice(0, 8);
  return recalcDepthTotals(rows);
}

function applyDepthPayload(prev, data) {
  const asks = data?.asks ?? data?.Asks;
  const bids = data?.bids ?? data?.Bids;
  if (data?.type === "delta") {
    return {
      asks: mergeDepthRows(prev.asks, asks, false),
      bids: mergeDepthRows(prev.bids, bids, true),
    };
  }
  return {
    asks: normalizeDepthRows(asks),
    bids: normalizeDepthRows(bids),
  };
}

function normalizeTicker(data) {
  const last = pickNumber(data, [
    "lastPrice",
    "last_price",
    "last",
    "close",
    "Close",
  ]);
  const open = pickNumber(data, ["open24h", "open", "Open"]);
  const changeRate = pickNumber(data, [
    "changeRate",
    "change_percent",
    "changePercent",
  ]);

  return {
    last,
    open,
    changeRate: changeRate || (open ? ((last - open) / open) * 100 : 0),
    high: pickNumber(data, ["high24h", "high", "High"]),
    low: pickNumber(data, ["low24h", "low", "Low"]),
    volume: pickNumber(data, ["volume24h", "volume", "Volume"]),
    amount: pickNumber(data, ["amount24h", "amount", "Amount"]),
  };
}

function normalizeTrade(item, index = 0) {
  const createdAt =
    item?.createdAt ?? item?.CreatedAt ?? item?.time ?? item?.Time ?? Date.now();

  return {
    id: item?.id ?? item?.ID ?? `${createdAt}-${index}-${Math.random()}`,
    time: new Date(createdAt).toLocaleTimeString(),
    price: pickNumber(item, ["price", "Price"]),
    amount: pickNumber(item, ["amount", "Amount"]),
    side: String(item?.side ?? item?.Side ?? (item?.isBuyer ? "BUY" : "SELL"))
      .toUpperCase()
      .includes("BUY")
      ? "BUY"
      : "SELL",
  };
}

function getOrderStatusText(status) {
  if (status === 2) return "完全成交";
  if (status === 3) return "已取消";
  if (status === 1) return "部分成交";
  return "进行中";
}

function getOrderFillPercent(order) {
  const amount = Number(order?.amount || 0);
  const dealAmount = Number(order?.dealAmount || 0);
  if (!Number.isFinite(amount) || amount <= 0) return 0;
  if (!Number.isFinite(dealAmount) || dealAmount <= 0) return 0;
  return Math.min(100, Math.max(0, (dealAmount / amount) * 100));
}

function formatOrderTime(value) {
  if (!value) return "-";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "-";
  const pad = (num) => String(num).padStart(2, "0");
  return `${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`;
}

function isOpenOrderStatus(status) {
  return status === 0 || status === 1;
}

function HintIcon({ text }) {
  const buttonRef = useRef(null);
  const [open, setOpen] = useState(false);
  const [position, setPosition] = useState({ left: 0, top: 0 });
  if (!text) return null;

  const toggleOpen = (event) => {
    event.stopPropagation();
    const rect = buttonRef.current?.getBoundingClientRect();
    if (rect) {
      const viewportWidth = window.innerWidth || document.documentElement.clientWidth;
      setPosition({
        left: Math.min(Math.max(rect.left + rect.width / 2, 140), viewportWidth - 140),
        top: rect.bottom + 8,
      });
    }
    setOpen((prev) => !prev);
  };

  return (
    <span className="inline-flex shrink-0">
      <button
        ref={buttonRef}
        type="button"
        onClick={toggleOpen}
        onBlur={() => setOpen(false)}
        className={`inline-flex h-3.5 w-3.5 items-center justify-center rounded-full border text-[10px] leading-none transition ${
          open
            ? "border-green-400/60 bg-green-500/10 text-green-300"
            : "border-[#334155] bg-[#0d1422] text-slate-400 hover:border-green-400/50 hover:text-green-300"
        }`}
        aria-label="查看说明"
      >
        ?
      </button>
      {open && typeof document !== "undefined" ? createPortal(
        <span
          className="fixed z-[9999] w-64 -translate-x-1/2 rounded-md border border-[#2f3b52] bg-[#101827] p-3 text-left text-xs leading-5 text-slate-300 shadow-2xl"
          style={{ left: position.left, top: position.top }}
        >
          {text}
        </span>,
        document.body,
      ) : null}
    </span>
  );
}

function MetricLabel({ children, hint }) {
  return (
    <div className="flex min-w-0 items-center gap-1 text-slate-500">
      <span className="truncate">{children}</span>
      <HintIcon text={hint} />
    </div>
  );
}

function InfoTooltip({ currentSymbol }) {
  const [visible, setVisible] = useState(false);
  return (
    <div className="relative">
      <button
        type="button"
        onClick={() => setVisible((prev) => !prev)}
        onBlur={() => setVisible(false)}
        className="flex h-5 w-5 items-center justify-center rounded-full border border-[#31355c] bg-[#0d1422] text-[11px] text-slate-300 transition hover:border-green-400/50 hover:text-green-300"
      >
        ?
      </button>
      {visible && (
        <div className="absolute right-0 top-7 z-[9999] w-72 rounded-xl border border-[#243244] bg-[#101827] p-3 text-xs leading-6 text-slate-300 shadow-2xl">
          <div className="font-semibold text-white">交易说明</div>
          <div className="mt-2">
            最小下单数量：{currentSymbol.minAmount} {currentSymbol.baseCoin}
          </div>
          <div>
            最小交易额：{currentSymbol.minTotal} {currentSymbol.quoteCoin}
          </div>
          <div>价格精度：{currentSymbol.pricePrecision}</div>
          <div>数量精度：{currentSymbol.amountPrecision}</div>
          <div className="mt-2">
            价格含义：1 {currentSymbol.baseCoin} = ? {currentSymbol.quoteCoin}
          </div>
          <div className="text-slate-400">
            例如价格输入 100000，表示你愿意用 100000 {currentSymbol.quoteCoin}{" "}
            买 1 个 {currentSymbol.baseCoin}。
          </div>
          <div className="mt-2 text-slate-400">
            当前页面已接入交易对、资产、当前委托、历史委托、下单与撤单。订单簿和最新成交、K线实时推送已全部接入WebSocket。
          </div>
        </div>
      )}
    </div>
  );
}

export default function SpotTradePage() {
  const containerRef = useRef(null);
  const chartRef = useRef(null);
  const seriesRef = useRef(null);
  const volumeSeriesRef = useRef(null);
  const pendingKlineRef = useRef([]);
  const marketInitRef = useRef({
    klineLoading: false,
    tradeLoading: false,
    depthLoading: false,
    klineBuffer: [],
    tradeBuffer: [],
    depthBuffer: [],
  });
  const lastKlineTimeRef = useRef(0);
  const dayOpenRef = useRef(0);
  const lastMarketMessageAtRef = useRef(0);

  const [symbolList, setSymbolList] = useState([]);
  const [currentSymbol, setCurrentSymbol] = useState(null);

  const [klinePeriod, setKlinePeriod] = useState("1m");
  const [orderType, setOrderType] = useState("limit");
  const [tradeSide, setTradeSide] = useState("BUY");
  const [price, setPrice] = useState("");
  const [amount, setAmount] = useState("");
  const [total, setTotal] = useState("");
  const [activeTab, setActiveTab] = useState("open");

  const [currentPrice, setCurrentPrice] = useState(0);
  const [priceChangeRate, setPriceChangeRate] = useState(0);
  const [dayHigh, setDayHigh] = useState(0);
  const [dayLow, setDayLow] = useState(0);
  const [dayVolume, setDayVolume] = useState(0);
  const [dayAmount, setDayAmount] = useState(0);

  const [baseBalance, setBaseBalance] = useState({ available: 0, frozen: 0 });
  const [quoteBalance, setQuoteBalance] = useState({ available: 0, frozen: 0 });

  const [openOrders, setOpenOrders] = useState([]);
  const [historyOrders, setHistoryOrders] = useState([]);

  const [orderBook, setOrderBook] = useState({ asks: [], bids: [] });
  const [tradeList, setTradeList] = useState([]);
  const [klineEmpty, setKlineEmpty] = useState(true);
  const [chartKlineInfo, setChartKlineInfo] = useState(null);

  const [loadingSymbols, setLoadingSymbols] = useState(false);
  const [loadingOrders, setLoadingOrders] = useState(false);
  const [loadingDepth, setLoadingDepth] = useState(false);
  const [loadingTrades, setLoadingTrades] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [cancelingId, setCancelingId] = useState("");
  const [toast, setToast] = useState(null);
  const [formErrors, setFormErrors] = useState({});
  const [detailOrder, setDetailOrder] = useState(null);
  const [detailTrades, setDetailTrades] = useState([]);
  const [loadingDetailTrades, setLoadingDetailTrades] = useState(false);

  const maxBuyTotal = Number(quoteBalance.available || 0);
  const maxSellAmount = Number(baseBalance.available || 0);

  const calcChangeRate = (price) => {
    const value = Number(price || 0);
    const open = Number(dayOpenRef.current || 0);
    if (!Number.isFinite(value) || value <= 0 || open <= 0) return null;
    return ((value - open) / open) * 100;
  };

  const showToast = (message, type = "info") => {
    setToast({ id: Date.now(), message, type });
  };

  const getInputClass = (field) =>
    "w-full rounded-lg border border-[#243244] bg-[#0d1422] p-2.5 text-sm text-white outline-none focus:border-green-500";

  const fieldError = (field) =>
    formErrors[field] ? (
      <span className="absolute right-0 top-0 z-10 bg-[#151d2f] pl-2 text-xs text-red-300">
        {formErrors[field]}
      </span>
    ) : null;

  const applyCurrentPrice = (nextPrice) => {
    const value = Number(nextPrice || 0);
    if (!Number.isFinite(value) || value <= 0) return;

    setCurrentPrice(value);
    const nextChangeRate = calcChangeRate(value);
    if (nextChangeRate !== null) {
      setPriceChangeRate(nextChangeRate);
    }
  };

  const applyTicker = (data) => {
    const tick = normalizeTicker(data || {});

    if (tick.open > 0) {
      dayOpenRef.current = tick.open;
    }

    if (tick.last > 0) {
      applyCurrentPrice(tick.last);
    } else if (tick.changeRate !== 0) {
      setPriceChangeRate(tick.changeRate);
    }

    setDayHigh(tick.high);
    setDayLow(tick.low);
    setDayVolume(tick.volume);
    setDayAmount(tick.amount);

    return tick;
  };

  const setChartKlineData = (data) => {
    const nextData = normalizeKlineList(data);
    pendingKlineRef.current = nextData;
    lastKlineTimeRef.current = nextData.at(-1)?.time || 0;
    setKlineEmpty(nextData.length === 0);
    setChartKlineInfo(nextData.at(-1) || null);

    if (seriesRef.current && chartRef.current) {
      seriesRef.current.setData(nextData);
      if (volumeSeriesRef.current) {
        volumeSeriesRef.current.setData(nextData.map(klineToVolumeBar));
      }
      chartRef.current.timeScale().fitContent();
    }
  };

  const updateChartKline = (rawData) => {
    const kline = normalizeKline(rawData);
    if (!isValidKline(kline)) return;

    const pending = pendingKlineRef.current;
    const last = pending.at(-1);
    if (!last || kline.time > last.time) {
      pendingKlineRef.current = [...pending, kline].slice(-300);
    } else if (kline.time === last.time) {
      pendingKlineRef.current = [...pending.slice(0, -1), kline];
    } else {
      return;
    }

    lastKlineTimeRef.current = kline.time;
    setKlineEmpty(false);
    setChartKlineInfo(kline);

    if (seriesRef.current) {
      seriesRef.current.update(kline);
    }
    if (volumeSeriesRef.current) {
      volumeSeriesRef.current.update(klineToVolumeBar(kline));
    }

    applyCurrentPrice(kline.close);
  };

  // --- 盘口深度自动计算（卖盘 / 买盘 独立最大值 + 进度条宽度）---
  const processedOrderBook = useMemo(() => {
    const asks = [...orderBook.asks]
      .sort((a, b) => b.price - a.price)
      .slice(0, 8);
    const bids = [...orderBook.bids]
      .sort((a, b) => b.price - a.price)
      .slice(0, 8);

    const asksWithTotal = recalcDepthTotals(asks);
    const bidsWithTotal = recalcDepthTotals(bids);
    const maxAskTotal = asksWithTotal.length
      ? Math.max(...asksWithTotal.map((x) => x.total))
      : 0;
    const maxBidTotal = bidsWithTotal.length
      ? Math.max(...bidsWithTotal.map((x) => x.total))
      : 0;

    return {
      asks: asksWithTotal.map((x) => ({
        ...x,
        width: maxAskTotal ? (x.total / maxAskTotal) * 100 : 0,
      })),
      bids: bidsWithTotal.map((x) => ({
        ...x,
        width: maxBidTotal ? (x.total / maxBidTotal) * 100 : 0,
      })),
    };
  }, [orderBook]);

  const bestAsk = orderBook.asks.length
    ? Math.min(...orderBook.asks.map((item) => item.price))
    : 0;
  const bestBid = orderBook.bids.length
    ? Math.max(...orderBook.bids.map((item) => item.price))
    : 0;
  const spread = bestAsk > 0 && bestBid > 0 ? bestAsk - bestBid : 0;

  // ================================================================================
  // ✅ 完整版 WebSocket 实时推送（100% 适配你的 WSManager + 最新价自动同步）
  // ================================================================================
  useEffect(() => {
    if (!currentSymbol) return;

    publicWS.connect();
    const symbol = currentSymbol.symbol;
    const period = klinePeriod;
    lastMarketMessageAtRef.current = Date.now();

    const topicList = [
      `kline:${symbol}:${period}`,
      `depth:${symbol}`,
      `trades:${symbol}`,
      `ticker:${symbol}`,
    ];

    publicWS.send("subscribe", {
      op: "subscribe",
      topics: topicList,
    });

    const handleKline = (data) => {
      lastMarketMessageAtRef.current = Date.now();
      if (marketInitRef.current.klineLoading) {
        marketInitRef.current.klineBuffer.push(data);
        return;
      }
      updateChartKline(data);
    };

    const handleDepth = (data) => {
      lastMarketMessageAtRef.current = Date.now();
      if (marketInitRef.current.depthLoading) {
        marketInitRef.current.depthBuffer.push(data);
        return;
      }
      setOrderBook((prev) => applyDepthPayload(prev, data));
    };

    const handleTrades = (data) => {
      lastMarketMessageAtRef.current = Date.now();
      if (marketInitRef.current.tradeLoading) {
        marketInitRef.current.tradeBuffer.push(data);
        return;
      }
      const trade = normalizeTrade(data);
      setTradeList((prev) => [trade, ...prev].slice(0, 15));
      applyCurrentPrice(trade.price);
    };

    const handleTicker = (data) => {
      lastMarketMessageAtRef.current = Date.now();
      applyTicker(data);
    };

    const offKline = publicWS.on("kline", handleKline);
    const offDepth = publicWS.on("depth8", handleDepth);
    const offDepthAlias = publicWS.on("depth", handleDepth);
    const offOrderBookAlias = publicWS.on("orderbook", handleDepth);
    const offTrades = publicWS.on("trades", handleTrades);
    const offTradeAlias = publicWS.on("trade", handleTrades);
    const offTicker = publicWS.on("ticker", handleTicker);
    const offTickerAlias = publicWS.on("ticker24h", handleTicker);
    const resubscribeTimer = window.setInterval(() => {
      if (Date.now() - lastMarketMessageAtRef.current < 15000) return;
      publicWS.connect();
      publicWS.resubscribeTopics(topicList);
    }, 10000);

    return () => {
      window.clearInterval(resubscribeTimer);
      publicWS.send("subscribe", { op: "unsubscribe", topics: topicList });
      offKline();
      offDepth();
      offDepthAlias();
      offOrderBookAlias();
      offTrades();
      offTradeAlias();
      offTicker();
      offTickerAlias();
    };
  }, [currentSymbol, klinePeriod]);

  const loadSymbolList = async () => {
    try {
      setLoadingSymbols(true);
      const res = await spotApi.getPairList();
      const records = Array.isArray(res?.data) ? res.data : [];
      const enabledList = records
        .map(normalizePair)
        .filter((item) => item.status === 1);

      setSymbolList(enabledList);

      if (!currentSymbol && enabledList.length > 0) {
        setCurrentSymbol(enabledList[0]);
      }
    } catch (err) {
      console.error("加载交易对失败", err);
    } finally {
      setLoadingSymbols(false);
    }
  };

  const loadTicker24h = async () => {
    if (!currentSymbol) return;
    try {
      const res = await spotApi.getTicker24h({
        symbol: currentSymbol.symbol,
      });
      const tick = applyTicker(res?.data || {});

      setPrice((prev) => {
        if (orderType === "market") return "";
        return prev || tick.last <= 0
          ? prev
          : formatNum(tick.last, currentSymbol.pricePrecision);
      });
    } catch (err) {
      console.error("加载行情失败", err);
    }
  };

  const loadKline = async () => {
    if (!currentSymbol) return;

    try {
      marketInitRef.current.klineLoading = true;
      marketInitRef.current.klineBuffer = [];
      const res = await spotApi.getKline({
        symbol: currentSymbol.symbol,
        interval: klinePeriod,
        limit: 200,
      });

      setChartKlineData(Array.isArray(res?.data) ? res.data : []);
      marketInitRef.current.klineBuffer
        .sort((a, b) => normalizeKline(a).time - normalizeKline(b).time)
        .forEach(updateChartKline);
    } catch (err) {
      console.error("加载K线失败", err);
      setKlineEmpty(true);
      setChartKlineInfo(null);
      pendingKlineRef.current = [];
      lastKlineTimeRef.current = 0;
      if (seriesRef.current) seriesRef.current.setData([]);
      if (volumeSeriesRef.current) volumeSeriesRef.current.setData([]);
    } finally {
      marketInitRef.current.klineLoading = false;
      marketInitRef.current.klineBuffer = [];
    }
  };

  const loadDepth = async () => {
    if (!currentSymbol) return;
    try {
      setLoadingDepth(true);
      marketInitRef.current.depthLoading = true;
      marketInitRef.current.depthBuffer = [];
      const res = await spotApi.getDepth({
        symbol: currentSymbol.symbol,
        limit: 10,
      });
      const data = res?.data || {};
      let nextBook = applyDepthPayload({ asks: [], bids: [] }, data);
      marketInitRef.current.depthBuffer.forEach((item) => {
        nextBook = applyDepthPayload(nextBook, item);
      });
      setOrderBook(nextBook);
    } catch (err) {
      console.error("加载盘口失败", err);
      setOrderBook({ asks: [], bids: [] });
    } finally {
      setLoadingDepth(false);
      marketInitRef.current.depthLoading = false;
      marketInitRef.current.depthBuffer = [];
    }
  };

  const loadTrades = async () => {
    if (!currentSymbol) return;
    try {
      setLoadingTrades(true);
      marketInitRef.current.tradeLoading = true;
      marketInitRef.current.tradeBuffer = [];
      const res = await spotApi.getTrades({
        symbol: currentSymbol.symbol,
        limit: 15,
      });
      const list = Array.isArray(res?.data) ? res.data : [];
      const tradeMap = new Map();
      [...list, ...marketInitRef.current.tradeBuffer].forEach((item) => {
        const trade = normalizeTrade(item);
        tradeMap.set(trade.id, trade);
      });
      const trades = Array.from(tradeMap.values()).slice(0, 15);
      setTradeList(trades);
    } catch (err) {
      console.error("加载成交记录失败", err);
      setTradeList([]);
    } finally {
      setLoadingTrades(false);
      marketInitRef.current.tradeLoading = false;
      marketInitRef.current.tradeBuffer = [];
    }
  };

  const loadUserBalance = async () => {
    try {
      const res = await spotApi.getUserBalance();
      const list = Array.isArray(res?.data) ? res.data : [];
      const baseCoin = currentSymbol?.baseCoin;
      const quoteCoin = currentSymbol?.quoteCoin;
      const baseItem = list.find((x) => x.symbol === baseCoin) || {
        available: 0,
        frozen: 0,
      };
      const quoteItem = list.find((x) => x.symbol === quoteCoin) || {
        available: 0,
        frozen: 0,
      };
      setBaseBalance({
        available: Number(baseItem.available || 0),
        frozen: Number(baseItem.frozen || 0),
      });
      setQuoteBalance({
        available: Number(quoteItem.available || 0),
        frozen: Number(quoteItem.frozen || 0),
      });
    } catch (err) {
      console.error("加载资产失败", err);
    }
  };

  const loadOpenOrders = async () => {
    try {
      const res = await orderApi.open({ symbol: currentSymbol?.symbol });
      const list = Array.isArray(res?.data) ? res.data : [];
      setOpenOrders(list.map(normalizeOrder));
    } catch (err) {
      console.error("加载当前订单失败", err);
      setOpenOrders([]);
    }
  };

  const loadHistoryOrders = async () => {
    try {
      const res = await orderApi.history({ symbol: currentSymbol?.symbol });
      const list = Array.isArray(res?.data) ? res.data : [];
      setHistoryOrders(list.map(normalizeOrder));
    } catch (err) {
      console.error("加载历史订单失败", err);
      setHistoryOrders([]);
    }
  };

  const applyPrivateOrderUpdate = (payload) => {
    if (!payload) return;

    const order = normalizeOrder(payload);
    if (currentSymbol?.symbol && order.symbol && order.symbol !== currentSymbol.symbol) {
      return;
    }

    const matchOrder = (item) =>
      (order.id && String(item.id) === String(order.id)) ||
      (order.orderNo && item.orderNo === order.orderNo);

    if (isOpenOrderStatus(order.status)) {
      setOpenOrders((prev) => {
        const next = prev.filter((item) => !matchOrder(item));
        return [order, ...next];
      });
      setHistoryOrders((prev) => prev.filter((item) => !matchOrder(item)));
    } else {
      setOpenOrders((prev) => prev.filter((item) => !matchOrder(item)));
      setHistoryOrders((prev) => {
        const next = prev.filter((item) => !matchOrder(item));
        return [order, ...next];
      });
    }
  };

  const refreshUserTradeState = async () => {
    if (!currentSymbol) return;
    await Promise.all([loadUserBalance(), loadOpenOrders(), loadHistoryOrders()]);
  };

  const refreshAll = async () => {
    if (!currentSymbol) return;
    try {
      setLoadingOrders(true);
      await Promise.all([
        loadUserBalance(),
        loadOpenOrders(),
        loadHistoryOrders(),
      ]);
    } finally {
      setLoadingOrders(false);
    }
  };

  useEffect(() => {
    if (!toast) return undefined;
    const timer = window.setTimeout(() => setToast(null), 2600);
    return () => window.clearTimeout(timer);
  }, [toast]);

  useEffect(() => {
    if (Object.values(formErrors).every((value) => !value)) return undefined;
    const timer = window.setTimeout(() => setFormErrors({}), 2600);
    return () => window.clearTimeout(timer);
  }, [formErrors]);

  const handleOrder = async () => {
    const errors = {};
    if (!currentSymbol) {
      showToast("请选择交易对", "warning");
      return;
    }
    if (orderType === "limit" && (!price || Number(price) <= 0)) {
      errors.price = "请输入有效价格";
    }
    if (tradeSide === "BUY" && (!total || Number(total) <= 0)) {
      errors.total = "请输入有效总额";
    }
    if (tradeSide === "SELL" && (!amount || Number(amount) <= 0)) {
      errors.amount = "请输入有效数量";
    }
    if (Object.keys(errors).length > 0) {
      setFormErrors(errors);
      return;
    }
    if (Number(amount) < Number(currentSymbol.minAmount || 0)) {
      setFormErrors({ amount: `下单数量不能小于 ${currentSymbol.minAmount}` });
      return;
    }
    const calcTotal = Number(total || 0);
    if (calcTotal < Number(currentSymbol.minTotal || 0)) {
      setFormErrors({ total: `交易额不能小于 ${currentSymbol.minTotal}` });
      return;
    }
    if (
      tradeSide === "BUY" &&
      calcTotal > Number(quoteBalance.available || 0)
    ) {
      setFormErrors({ total: `可用 ${currentSymbol.quoteCoin} 余额不足` });
      return;
    }
    if (
      tradeSide === "SELL" &&
      Number(amount) > Number(baseBalance.available || 0)
    ) {
      setFormErrors({ amount: `可用 ${currentSymbol.baseCoin} 余额不足` });
      return;
    }
    try {
      setSubmitting(true);
      setFormErrors({});
      await orderApi.create({
        symbol: currentSymbol.symbol,
        side: tradeSide.toLowerCase(),
        type: orderType.toLowerCase(),
        price: orderType === "market" ? currentPrice : Number(price),
        amount: Number(amount),
      });
      showToast("下单成功", "success");
      setAmount("");
      setTotal("");
      setPrice(orderType === "limit" ? price : "");
      await refreshAll();
    } catch (err) {
      console.error("下单失败", err);
      showToast("下单失败：" + (err?.msg || err?.message || "未知错误"), "error");
    } finally {
      setSubmitting(false);
    }
  };

  const cancelOrder = async (id) => {
    try {
      setCancelingId(String(id));
      await orderApi.cancel({ orderId: id });
      await refreshAll();
      showToast("撤单成功", "success");
    } catch (err) {
      console.error("撤单失败", err);
      showToast("撤单失败：" + (err?.msg || err?.message || "未知错误"), "error");
    } finally {
      setCancelingId("");
    }
  };

  const openOrderDetail = async (order) => {
    if (!order?.id) return;
    setDetailOrder(order);
    setDetailTrades([]);
    setLoadingDetailTrades(true);
    try {
      const res = await orderApi.trades({ order_id: order.id });
      const list = Array.isArray(res?.data) ? res.data : [];
      setDetailTrades(list);
    } catch (err) {
      console.error("加载订单成交明细失败", err);
      showToast("加载成交明细失败", "error");
    } finally {
      setLoadingDetailTrades(false);
    }
  };

  useEffect(() => {
    loadSymbolList();
  }, []);

  useEffect(() => {
    if (currentSymbol) {
      setAmount("");
      setTotal("");
      setPrice("");
      setCurrentPrice(0);
      setPriceChangeRate(0);
      setDayHigh(0);
      setDayLow(0);
      setDayVolume(0);
      setDayAmount(0);
      dayOpenRef.current = 0;
      refreshAll();
      loadTicker24h();
      loadDepth();
      loadTrades();
    }
  }, [currentSymbol]);

  useEffect(() => {
    if (currentSymbol) {
      loadKline();
    }
  }, [klinePeriod, currentSymbol]);

  useEffect(() => {
    if (!currentSymbol) return;

    privateWS.connect();

    const handleOrderUpdate = (data) => {
      applyPrivateOrderUpdate(data);
      loadUserBalance();
    };

    const handleOrderCreated = () => {
      refreshUserTradeState();
    };

    const handleOrderCanceled = () => {
      refreshUserTradeState();
    };

    const handleTradeExecution = (data) => {
      if (data?.symbol && data.symbol !== currentSymbol.symbol) return;
      refreshUserTradeState();
    };

    const offOrderUpdate = privateWS.on("order_update", handleOrderUpdate);
    const offOrderUpdatedAlias = privateWS.on("orderUpdate", handleOrderUpdate);
    const offOrderCreated = privateWS.on("order_created", handleOrderCreated);
    const offOrderCanceled = privateWS.on("order_canceled", handleOrderCanceled);
    const offTradeExecution = privateWS.on("trade_execution", handleTradeExecution);

    return () => {
      offOrderUpdate();
      offOrderUpdatedAlias();
      offOrderCreated();
      offOrderCanceled();
      offTradeExecution();
    };
  }, [currentSymbol]);

  useEffect(() => {
    if (!containerRef.current || !currentSymbol) return;

    const chart = createChart(containerRef.current, {
      width: containerRef.current.clientWidth,
      height: containerRef.current.clientHeight || 320,
      layout: {
        background: { color: "#0b1220" },
        textColor: "#94a3b8",
      },
      localization: {
        timeFormatter: formatChartTime,
      },
      grid: {
        vertLines: { color: "#162033" },
        horzLines: { color: "#162033" },
      },
      rightPriceScale: {
        borderColor: "#263246",
        scaleMargins: {
          top: 0.05,
          bottom: 0.28,
        },
      },
      timeScale: {
        borderColor: "#243244",
        timeVisible: true,
        secondsVisible: false,
        rightOffset: 3,
      },
      crosshair: {
        mode: 1,
        vertLine: { labelVisible: true, color: "#334155" },
        horzLine: { color: "#334155" },
      },
    });

    const series = chart.addSeries(CandlestickSeries, {
      upColor: "#22c55e",
      downColor: "#ef4444",
      wickUpColor: "#22c55e",
      wickDownColor: "#ef4444",
      borderVisible: false,
    });
    const volumeSeries = chart.addSeries(HistogramSeries, {
      priceFormat: {
        type: "volume",
      },
      priceScaleId: "",
      color: "rgba(148, 163, 184, 0.35)",
    });
    chart.priceScale("").applyOptions({
      scaleMargins: {
        top: 0.78,
        bottom: 0,
      },
    });

    chartRef.current = chart;
    seriesRef.current = series;
    volumeSeriesRef.current = volumeSeries;

    if (pendingKlineRef.current.length > 0) {
      series.setData(pendingKlineRef.current);
      volumeSeries.setData(pendingKlineRef.current.map(klineToVolumeBar));
      chart.timeScale().fitContent();
      lastKlineTimeRef.current = pendingKlineRef.current.at(-1)?.time || 0;
      setKlineEmpty(false);
      setChartKlineInfo(pendingKlineRef.current.at(-1) || null);
    }

    const handleCrosshairMove = (param) => {
      const point = param?.point;
      const container = containerRef.current;
      if (
        !param?.time ||
        !point ||
        !container ||
        point.x < 0 ||
        point.y < 0 ||
        point.x > container.clientWidth ||
        point.y > container.clientHeight
      ) {
        setChartKlineInfo(pendingKlineRef.current.at(-1) || null);
        return;
      }
      const data = param.seriesData?.get(series);
      if (!data?.time) return;
      const source = pendingKlineRef.current.find((item) => item.time === data.time);
      setChartKlineInfo({
        time: data.time,
        open: data.open,
        high: data.high,
        low: data.low,
        close: data.close,
        volume: source?.volume || 0,
      });
    };
    chart.subscribeCrosshairMove(handleCrosshairMove);

    const resizeObserver = new ResizeObserver(() => {
      if (containerRef.current && chartRef.current) {
        chartRef.current.applyOptions({
          width: containerRef.current.clientWidth,
          height: containerRef.current.clientHeight || 320,
        });
      }
    });

    resizeObserver.observe(containerRef.current);

    return () => {
      chart.unsubscribeCrosshairMove(handleCrosshairMove);
      resizeObserver.disconnect();
      chart.remove();
      chartRef.current = null;
      seriesRef.current = null;
      volumeSeriesRef.current = null;
    };
  }, [currentSymbol]);

  const effectivePrice = useMemo(() => {
    if (orderType === "market") return currentPrice || 0;
    return Number(price || 0) || currentPrice || 0;
  }, [orderType, currentPrice, price]);

  const handlePriceChange = (val) => {
    setFormErrors((prev) => ({ ...prev, price: "" }));
    setPrice(val);
    const p = Number(val || 0);
    const a = Number(amount || 0);
    if (p > 0 && a > 0) {
      setTotal((p * a).toFixed(currentSymbol?.pricePrecision || 2));
    } else if (tradeSide === "BUY") {
      const t = Number(total || 0);
      if (p > 0 && t > 0) {
        setAmount((t / p).toFixed(currentSymbol?.amountPrecision || 4));
      } else {
        setAmount("");
      }
    } else {
      setTotal("");
    }
  };

  const fillLimitPrice = (value) => {
    if (!currentSymbol || !value || Number(value) <= 0) return;
    const nextPrice = formatNum(value, currentSymbol.pricePrecision);
    setOrderType("limit");
    handlePriceChange(nextPrice);
    showToast(`已填入价格 ${nextPrice}`, "info");
  };

  const handleAmountChange = (val) => {
    setFormErrors((prev) => ({ ...prev, amount: "", total: "" }));
    setAmount(val);
    const a = Number(val || 0);
    const p = effectivePrice;
    if (a > 0 && p > 0) {
      setTotal((a * p).toFixed(currentSymbol?.pricePrecision || 2));
    } else {
      setTotal("");
    }
  };

  const handleTotalChange = (val) => {
    setFormErrors((prev) => ({ ...prev, total: "", amount: "" }));
    setTotal(val);
    const t = Number(val || 0);
    const p = effectivePrice;
    if (t > 0 && p > 0) {
      setAmount((t / p).toFixed(currentSymbol?.amountPrecision || 4));
    } else {
      setAmount("");
    }
  };

  const setPercent = (percent) => {
    if (!currentSymbol) return;
    const marketPrice = parseFloat(currentPrice) || 0;
    if (marketPrice <= 0) return;
    if (orderType === "limit") {
      setPrice(formatNum(marketPrice, currentSymbol.pricePrecision));
    }
    if (tradeSide === "BUY") {
      const totalVal = maxBuyTotal * percent;
      const amountVal = totalVal / marketPrice;
      setTotal(totalVal.toFixed(currentSymbol.pricePrecision));
      setAmount(amountVal.toFixed(currentSymbol.amountPrecision));
    } else {
      const amountVal = maxSellAmount * percent;
      const totalVal = amountVal * marketPrice;
      setAmount(amountVal.toFixed(currentSymbol.amountPrecision));
      setTotal(totalVal.toFixed(currentSymbol.pricePrecision));
    }
  };

  if (loadingSymbols && !currentSymbol) {
    return (
      <div className="flex h-full min-h-0 items-center justify-center bg-[#0F1118] text-white">
        加载交易对...
      </div>
    );
  }

  if (!currentSymbol) {
    return (
      <div className="flex h-full min-h-0 items-center justify-center bg-[#0F1118] text-white">
        暂无可用交易对
      </div>
    );
  }

  return (
    <div className="h-full min-h-0 w-full bg-[#0F1118] text-white">
      <div className="h-full min-h-0 flex flex-col p-2">
        <div className="mb-2 h-[82px] flex-shrink-0 rounded-xl border border-[#243244] bg-[#151d2f] px-4 py-3">
          <div className="flex flex-col gap-3 xl:flex-row xl:items-center xl:justify-between">
            <div className="flex flex-wrap items-center gap-3">
              <select
                value={currentSymbol.symbol}
                onChange={(e) => {
                  const sel = symbolList.find(
                    (s) => s.symbol === e.target.value,
                  );
                  if (sel) setCurrentSymbol(sel);
                }}
                className="w-[210px] rounded-lg border border-[#2d3548] bg-[#0d1422] px-4 py-2.5 text-lg font-semibold text-white outline-none transition-colors focus:border-green-400 focus:ring-1 focus:ring-green-400/35"
              >
                {symbolList.map((item) => (
                  <option key={item.symbol} value={item.symbol}>
                    {item.name}
                  </option>
                ))}
              </select>
              <div>
                <div className="flex items-center gap-1.5">
                  <span className="text-xl font-bold">
                    {formatNum(currentPrice, currentSymbol.pricePrecision)}
                  </span>
                  <HintIcon text="最新价：当前交易对最近一笔成交价格，会随实时成交推送变化。" />
                </div>
                <div
                  className={`text-sm ${priceChangeRate >= 0 ? "text-green-400" : "text-red-400"}`}
                >
                  {priceChangeRate >= 0 ? "+" : ""}
                  {formatPercent(priceChangeRate)}%
                </div>
              </div>
            </div>

            <div className="grid grid-cols-2 gap-3 text-xs text-slate-300 md:grid-cols-3 xl:min-w-[760px] xl:grid-cols-6">
              <div className="rounded-lg bg-[#0d1422] px-3 py-2">
                <MetricLabel hint="24H最高：最近24小时内该交易对成交过的最高价格。">24H 最高</MetricLabel>
                <div className="mt-1 text-white">
                  {formatNum(dayHigh, currentSymbol.pricePrecision)}
                </div>
              </div>
              <div className="rounded-lg bg-[#0d1422] px-3 py-2">
                <MetricLabel hint="24H最低：最近24小时内该交易对成交过的最低价格。">24H 最低</MetricLabel>
                <div className="mt-1 text-white">
                  {formatNum(dayLow, currentSymbol.pricePrecision)}
                </div>
              </div>
              <div className="rounded-lg bg-[#0d1422] px-3 py-2">
                <MetricLabel hint="24H成交量：最近24小时内成交的基础币数量。">24H 成交量</MetricLabel>
                <div className="mt-1 text-white">
                  {formatNum(dayVolume, 2)} {currentSymbol.baseCoin}
                </div>
              </div>
              <div className="rounded-lg bg-[#0d1422] px-3 py-2">
                <MetricLabel hint="24H成交额：最近24小时内成交金额，按计价币统计。">24H 成交额</MetricLabel>
                <div className="mt-1 text-white">
                  {formatNum(dayAmount, 2)} {currentSymbol.quoteCoin}
                </div>
              </div>
              <button
                type="button"
                onClick={() => fillLimitPrice(bestBid)}
                className="rounded-lg bg-[#0d1422] px-3 py-2 text-left transition hover:bg-[#142033]"
              >
                <MetricLabel hint="买一：当前订单簿里最高的买入挂单价，点击可填入限价价格。">买一</MetricLabel>
                <div className="mt-1 text-green-400">
                  {formatNum(bestBid, currentSymbol.pricePrecision)}
                </div>
              </button>
              <button
                type="button"
                onClick={() => fillLimitPrice(bestAsk)}
                className="rounded-lg bg-[#0d1422] px-3 py-2 text-left transition hover:bg-[#142033]"
              >
                <MetricLabel hint="卖一：当前订单簿里最低的卖出挂单价。价差是卖一减买一，反映买卖盘之间的距离。">卖一 / 价差</MetricLabel>
                <div className="mt-1 text-red-400">
                  {formatNum(bestAsk, currentSymbol.pricePrecision)}
                  <span className="ml-1 text-slate-500">
                    / {formatNum(spread, currentSymbol.pricePrecision)}
                  </span>
                </div>
              </button>
            </div>
          </div>
        </div>

        <div className="min-h-0 flex-1 overflow-hidden">
          <div className="h-full min-h-0 grid min-w-0 grid-cols-1 gap-2 xl:grid-cols-12">
            <div className="min-h-0 min-w-0 xl:col-span-7">
              <div className="h-full min-h-0 grid grid-rows-[minmax(0,1fr)_250px] gap-2">
                <div className="min-h-0 min-w-0">
                  <div className="h-full min-h-0 flex flex-col overflow-hidden rounded-xl border border-[#243244] bg-[#151d2f]">
                    <div className="flex h-12 flex-shrink-0 items-center gap-3 border-b border-[#243244] px-4">
                      <div className="flex shrink-0 gap-2">
                        {[
                          { key: "1m", label: "1分" },
                          { key: "5m", label: "5分" },
                          { key: "15m", label: "15分" },
                          { key: "1h", label: "1时" },
                          { key: "1d", label: "1日" },
                        ].map((item) => (
                          <button
                            key={item.key}
                            onClick={() => setKlinePeriod(item.key)}
                            className={`rounded-lg px-3 py-1.5 text-xs ${
                              klinePeriod === item.key
                                ? "bg-green-500/10 text-green-400"
                                : "text-slate-400 hover:bg-[#0d1422]"
                            }`}
                          >
                            {item.label}
                          </button>
                        ))}
                      </div>
                      <KlineHoverPanel
                        item={chartKlineInfo}
                        symbol={currentSymbol}
                        pricePrecision={currentSymbol.pricePrecision}
                        amountPrecision={currentSymbol.amountPrecision}
                      />
                    </div>

                    <div className="relative min-h-0 min-w-0 flex-1">
                      <div
                        ref={containerRef}
                        className="h-full w-full min-h-0"
                      />
                      {klineEmpty && (
                        <div className="absolute inset-0 flex items-center justify-center text-sm text-slate-400">
                          暂无K线数据
                        </div>
                      )}
                    </div>
                  </div>
                </div>

                <div className="min-h-0 min-w-0">
                  <div className="h-full min-h-0 flex flex-col rounded-xl border border-[#243244] bg-[#151d2f]">
                    <div className="flex h-12 flex-shrink-0 items-center gap-6 border-b border-[#243244] px-4">
                      <button
                        onClick={() => setActiveTab("open")}
                        className={`text-sm ${activeTab === "open" ? "font-medium text-green-400" : "text-slate-400"}`}
                      >
                        当前委托
                      </button>
                      <button
                        onClick={() => setActiveTab("history")}
                        className={`text-sm ${activeTab === "history" ? "font-medium text-green-400" : "text-slate-400"}`}
                      >
                        历史委托
                      </button>
                      <button
                        onClick={refreshAll}
                        className="ml-auto rounded-lg border border-[#2f3b52] bg-[#101827] px-3 py-1.5 text-xs font-medium text-slate-200 shadow-sm transition hover:border-green-400/40 hover:bg-[#132033] hover:text-white active:scale-[0.98]"
                      >
                        刷新
                      </button>
                    </div>

                    <div className="min-h-0 min-w-0 flex-1 overflow-auto">
                      <table className="w-full table-fixed text-sm">
                        <thead className="sticky top-0 z-10 bg-[#151d2f] text-slate-400 shadow-[0_1px_0_0_#243244]">
                          <tr>
                            <th className="w-[9%] px-2 py-2.5 text-center">方向</th>
                            <th className="w-[13%] px-2 py-2.5 text-center">价格</th>
                            <th className="w-[13%] px-2 py-2.5 text-center">数量</th>
                            <th className="w-[17%] px-2 py-2.5 text-center">成交数量</th>
                            <th className="w-[11%] px-2 py-2.5 text-center">状态</th>
                            <th className="w-[18%] px-2 py-2.5 text-center">订单时间</th>
                            <th className="w-[19%] px-2 py-2.5 text-center">
                              {activeTab === "open" ? "操作" : "完成/撤单时间"}
                            </th>
                          </tr>
                        </thead>
                        <tbody>
                          {loadingOrders ? (
                            <tr>
                              <td
                                colSpan={7}
                                className="px-4 py-8 text-center text-slate-400"
                              >
                                加载中...
                              </td>
                            </tr>
                          ) : activeTab === "open" ? (
                            openOrders.length > 0 ? (
                              openOrders.map((o) => (
                                <tr
                                  key={o.id}
                                  onClick={() => openOrderDetail(o)}
                                  className="cursor-pointer border-b border-[#243244]/60 transition hover:bg-white/[0.03]"
                                  title="点击查看订单详情"
                                >
                                  <td
                                    className={`w-[9%] px-2 py-2.5 text-center ${o.side === "buy" ? "text-green-400" : "text-red-400"}`}
                                  >
                                    {o.side === "buy" ? "买入" : "卖出"}
                                  </td>
                                  <td className="w-[13%] px-2 py-2.5 text-center text-slate-200">
                                    {formatNum(
                                      o.price,
                                      currentSymbol.pricePrecision,
                                    )}
                                  </td>
                                  <td className="w-[13%] px-2 py-2.5 text-center text-slate-200">
                                    {formatNum(
                                      o.amount,
                                      currentSymbol.amountPrecision,
                                    )}
                                  </td>
                                  <td className="w-[17%] px-2 py-2.5 text-slate-400">
                                    <div className="flex items-center justify-center gap-2">
                                      <span className="text-slate-300">
                                        {formatNum(
                                          o.dealAmount,
                                          currentSymbol.amountPrecision,
                                        )}
                                      </span>
                                      <span className="text-xs text-slate-500">
                                        ({formatPercent(getOrderFillPercent(o))}
                                        %)
                                      </span>
                                    </div>
                                    <div className="mx-auto mt-1 h-1 w-24 overflow-hidden rounded-full bg-[#243244]">
                                      <div
                                        className="h-full rounded-full bg-green-400/70"
                                        style={{
                                          width: `${getOrderFillPercent(o)}%`,
                                        }}
                                      />
                                    </div>
                                  </td>
                                  <td className="w-[11%] px-2 py-2.5 text-center text-slate-400">
                                    {getOrderStatusText(o.status)}
                                  </td>
                                  <td className="w-[18%] px-2 py-2.5 text-center text-xs text-slate-400">
                                    {formatOrderTime(o.createTime)}
                                  </td>
                                  <td className="w-[19%] px-2 py-2.5 text-center">
                                    <button
                                      onClick={(event) => {
                                        event.stopPropagation();
                                        cancelOrder(o.id);
                                      }}
                                      disabled={cancelingId === String(o.id)}
                                      className="inline-flex min-w-[64px] items-center justify-center rounded-lg border border-red-500/30 bg-red-500/10 px-3 py-1.5 text-xs font-medium text-red-300 shadow-sm transition hover:border-red-400/60 hover:bg-red-500/20 hover:text-red-100 active:scale-[0.98] disabled:cursor-not-allowed disabled:border-slate-600/40 disabled:bg-slate-700/20 disabled:text-slate-500 disabled:opacity-80"
                                    >
                                      {cancelingId === String(o.id)
                                        ? "撤单中..."
                                        : "撤单"}
                                    </button>
                                  </td>
                                </tr>
                              ))
                            ) : (
                              <tr>
                                <td
                                  colSpan={7}
                                  className="px-4 py-8 text-center text-slate-400"
                                >
                                  暂无当前委托
                                </td>
                              </tr>
                            )
                          ) : historyOrders.length > 0 ? (
                            historyOrders.map((o) => (
                              <tr
                                key={o.id}
                                onClick={() => openOrderDetail(o)}
                                className="cursor-pointer border-b border-[#243244]/60 transition hover:bg-white/[0.03]"
                                title="点击查看订单详情"
                              >
                                <td
                                  className={`w-[9%] px-2 py-2.5 text-center ${o.side === "buy" ? "text-green-400" : "text-red-400"}`}
                                >
                                  {o.side === "buy" ? "买入" : "卖出"}
                                </td>
                                <td className="w-[13%] px-2 py-2.5 text-center text-slate-200">
                                  {formatNum(
                                    o.price,
                                    currentSymbol.pricePrecision,
                                  )}
                                </td>
                                <td className="w-[13%] px-2 py-2.5 text-center text-slate-200">
                                  {formatNum(
                                    o.amount,
                                    currentSymbol.amountPrecision,
                                  )}
                                </td>
                                <td className="w-[17%] px-2 py-2.5 text-slate-400">
                                  <div className="flex items-center justify-center gap-2">
                                    <span className="text-slate-300">
                                      {formatNum(
                                        o.dealAmount,
                                        currentSymbol.amountPrecision,
                                      )}
                                    </span>
                                    <span className="text-xs text-slate-500">
                                      ({formatPercent(getOrderFillPercent(o))}%)
                                    </span>
                                  </div>
                                  <div className="mx-auto mt-1 h-1 w-24 overflow-hidden rounded-full bg-[#243244]">
                                    <div
                                      className="h-full rounded-full bg-green-400/70"
                                      style={{
                                        width: `${getOrderFillPercent(o)}%`,
                                      }}
                                    />
                                  </div>
                                </td>
                                <td className="w-[11%] px-2 py-2.5 text-center text-slate-400">
                                  {getOrderStatusText(o.status)}
                                </td>
                                <td className="w-[18%] px-2 py-2.5 text-center text-xs text-slate-400">
                                  {formatOrderTime(o.createTime)}
                                </td>
                                <td className="w-[19%] px-2 py-2.5 text-center text-xs text-slate-500">
                                  {formatOrderTime(o.finishTime)}
                                </td>
                              </tr>
                            ))
                          ) : (
                            <tr>
                              <td
                                colSpan={7}
                                className="px-4 py-8 text-center text-slate-400"
                              >
                                暂无历史委托
                              </td>
                            </tr>
                          )}
                        </tbody>
                      </table>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <div className="min-h-0 min-w-0 xl:col-span-2">
              <div className="h-full min-h-0 grid grid-rows-[minmax(0,1fr)_250px] gap-2">
                <div className="min-h-0 overflow-hidden rounded-xl border border-[#243244] bg-[#151d2f]">
                  <div className="flex h-12 items-center justify-between border-b border-[#243244] px-4">
                    <h3 className="text-sm font-semibold">订单簿</h3>
                    <span className="text-xs text-slate-500">16档</span>
                  </div>
                  <div className="flex items-center justify-between px-4 py-1.5 text-xs text-slate-500">
                    <div className="flex w-[86px] items-center gap-1 text-left">
                      价格({currentSymbol.quoteCoin})
                      <HintIcon text="盘口价格：当前买卖双方挂出的限价价格，点击某一档可带入下单价格。" />
                    </div>
                    <div className="flex w-[82px] items-center justify-center gap-1 whitespace-nowrap text-center">
                      数量({currentSymbol.baseCoin})
                      <HintIcon text="数量：该价格档位上等待成交的基础币数量。" />
                    </div>
                    <div className="flex w-[70px] items-center justify-end gap-1 text-right">
                      累计
                      <HintIcon text="累计：从当前展示方向向下累加挂单数量；深度条百分比 = 当前行累计 / 本侧最大累计 × 100%。因此卖盘越靠近卖一越长，买盘越往下越长。" />
                    </div>
                  </div>
                  <div className="grid h-[calc(100%-78px)] grid-rows-[minmax(0,1fr)_34px_minmax(0,1fr)] gap-y-1 overflow-hidden px-2 text-xs">
                    {loadingDepth ? (
                      <div className="py-4 text-center text-slate-400">
                        加载盘口...
                      </div>
                    ) : (
                      <>
                        <div className="flex min-h-0 flex-col overflow-hidden">
                          {processedOrderBook.asks.map((item, idx) => (
                            <button
                              key={`ask-${idx}`}
                              type="button"
                              onClick={() => fillLimitPrice(item.price)}
                              className="relative flex min-h-[19px] w-full flex-1 items-center justify-between overflow-hidden rounded-sm px-3 text-left transition hover:bg-red-500/10"
                              title="点击填入限价价格"
                            >
                              <span
                                className="absolute right-0 top-0 h-full rounded-sm bg-red-500/20"
                                style={{
                                  width: `${item.width}%`,
                                  minWidth: item.amount > 0 ? "3px" : 0,
                                }}
                              />
                              <span className="relative z-10 w-[86px] text-left tabular-nums text-red-400">
                                {formatNum(item.price, currentSymbol.pricePrecision)}
                              </span>
                              <span className="relative z-10 w-[82px] text-center tabular-nums text-slate-300">
                                {formatNum(item.amount, currentSymbol.amountPrecision)}
                              </span>
                              <span className="relative z-10 w-[70px] text-right tabular-nums text-slate-500">
                                {formatNum(item.total, currentSymbol.amountPrecision)}
                              </span>
                            </button>
                          ))}
                        </div>

                        {/* ✅ 订单簿中间最新价（实时跟随推送更新） */}
                        <div className="flex items-center justify-center rounded-md border border-[#243244] bg-[#0d1422] px-2 text-center">
                          <div className="flex items-center justify-center">
                            <span
                              className={`text-base font-semibold ${priceChangeRate >= 0 ? "text-green-400" : "text-red-400"}`}
                            >
                              {formatNum(
                                currentPrice,
                                currentSymbol.pricePrecision,
                              )}
                            </span>
                            <span className="ml-2 inline-flex items-center gap-1 text-xs text-slate-500">
                              最新价
                              <HintIcon text="最新价：最近一笔实际成交价格，可能和买一、卖一不同。" />
                            </span>
                          </div>
                        </div>

                        <div className="flex min-h-0 flex-col overflow-hidden">
                          {processedOrderBook.bids.map((item, idx) => (
                            <button
                              key={`bid-${idx}`}
                              type="button"
                              onClick={() => fillLimitPrice(item.price)}
                              className="relative flex min-h-[19px] w-full flex-1 items-center justify-between overflow-hidden rounded-sm px-3 text-left transition hover:bg-green-500/10"
                              title="点击填入限价价格"
                            >
                              <span
                                className="absolute right-0 top-0 h-full rounded-sm bg-green-500/20"
                                style={{
                                  width: `${item.width}%`,
                                  minWidth: item.amount > 0 ? "3px" : 0,
                                }}
                              />
                              <span className="relative z-10 w-[86px] text-left tabular-nums text-green-400">
                                {formatNum(item.price, currentSymbol.pricePrecision)}
                              </span>
                              <span className="relative z-10 w-[82px] text-center tabular-nums text-slate-300">
                                {formatNum(item.amount, currentSymbol.amountPrecision)}
                              </span>
                              <span className="relative z-10 w-[70px] text-right tabular-nums text-slate-500">
                                {formatNum(item.total, currentSymbol.amountPrecision)}
                              </span>
                            </button>
                          ))}
                        </div>
                      </>
                    )}
                  </div>
                </div>

                <div className="min-h-0 overflow-hidden rounded-xl border border-[#243244] bg-[#151d2f]">
                  <div className="flex h-12 items-center border-b border-[#243244] px-4">
                    <h3 className="text-sm font-semibold">最新成交（实时）</h3>
                  </div>
                  <div className="grid grid-cols-3 px-4 py-1.5 text-xs text-slate-500">
                    <div className="relative flex items-center justify-center text-center">
                      <span>时间</span>
                      <span className="absolute left-1/2 ml-5">
                        <HintIcon text="成交时间：该笔成交发生的本地时间。" />
                      </span>
                    </div>
                    <div className="relative flex items-center justify-center text-center">
                      <span>价格</span>
                      <span className="absolute left-1/2 ml-5">
                        <HintIcon text="成交价格：买卖双方实际撮合成交的价格。" />
                      </span>
                    </div>
                    <div className="relative flex items-center justify-center text-center">
                      <span>数量</span>
                      <span className="absolute left-1/2 ml-5">
                        <HintIcon text="成交数量：该笔成交的基础币数量。" />
                      </span>
                    </div>
                  </div>
                  <div className="h-[calc(100%-72px)] overflow-y-auto px-4 text-xs">
                    {loadingTrades ? (
                      <div className="py-4 text-center text-slate-400">
                        加载成交...
                      </div>
                    ) : tradeList.length > 0 ? (
                      tradeList.map((item) => (
                        <div key={item.id} className="grid grid-cols-3 py-1.5">
                          <div className="text-center text-slate-500">{item.time}</div>
                          <div
                            className={`text-center ${item.side === "BUY" ? "text-green-400" : "text-red-400"}`}
                          >
                            {formatNum(
                              item.price,
                              currentSymbol.pricePrecision,
                            )}
                          </div>
                          <div className="text-center text-slate-300">
                            {formatNum(
                              item.amount,
                              currentSymbol.amountPrecision,
                            )}
                          </div>
                        </div>
                      ))
                    ) : (
                      <div className="py-4 text-center text-slate-400">
                        暂无成交
                      </div>
                    )}
                  </div>
                </div>
              </div>
            </div>

            <div className="min-h-0 min-w-0 xl:col-span-3">
              <div className="h-full min-h-0 flex flex-col rounded-xl border border-[#243244] bg-[#151d2f]">
                <div className="flex h-12 flex-shrink-0 items-center justify-between border-b border-[#243244] px-4">
                  <div className="flex gap-3">
                    <button
                      onClick={() => {
                        setOrderType("limit");
                        setFormErrors({});
                      }}
                      className={`rounded-lg px-3 py-1.5 text-xs ${orderType === "limit" ? "bg-green-500/10 text-green-400" : "text-slate-400 hover:bg-[#0d1422]"}`}
                    >
                      限价单
                    </button>
                    <button
                      onClick={() => {
                        setOrderType("market");
                        setFormErrors({});
                      }}
                      className={`rounded-lg px-3 py-1.5 text-xs ${orderType === "market" ? "bg-green-500/10 text-green-400" : "text-slate-400 hover:bg-[#0d1422]"}`}
                    >
                      市价单
                    </button>
                  </div>
                  <div className="flex min-w-0 items-center gap-2">
                    {toast && (
                      <div
                        className={`max-w-[190px] truncate rounded-md border px-2 py-1 text-xs ${
                          toast.type === "success"
                            ? "border-green-500/30 bg-green-500/15 text-green-200"
                            : toast.type === "error"
                              ? "border-red-500/30 bg-red-500/15 text-red-200"
                              : toast.type === "warning"
                                ? "border-amber-500/30 bg-amber-500/15 text-amber-200"
                                : "border-slate-500/30 bg-slate-700/80 text-slate-100"
                        }`}
                      >
                        {toast.message}
                      </div>
                    )}
                    <InfoTooltip currentSymbol={currentSymbol} />
                  </div>
                </div>

                <div className="flex gap-2 border-b border-[#243244] px-4 py-3">
                  <button
                    onClick={() => {
                      setTradeSide("BUY");
                      setFormErrors({});
                    }}
                    className={`flex-1 rounded-lg py-2.5 text-sm font-medium ${tradeSide === "BUY" ? "bg-green-500 text-white" : "bg-green-500/10 text-green-400"}`}
                  >
                    买入 {currentSymbol.baseCoin}
                  </button>
                  <button
                    onClick={() => {
                      setTradeSide("SELL");
                      setFormErrors({});
                    }}
                    className={`flex-1 rounded-lg py-2.5 text-sm font-medium ${tradeSide === "SELL" ? "bg-red-500 text-white" : "bg-red-500/10 text-red-400"}`}
                  >
                    卖出 {currentSymbol.baseCoin}
                  </button>
                </div>

                <div className="flex-1 overflow-hidden px-4 py-4">
                  <div className="flex h-full flex-col justify-between space-y-2">
                    <div className="grid grid-cols-2 gap-3 text-xs">
                      <div className="rounded-lg bg-[#0d1422] px-3 py-2.5">
                        <div className="text-slate-500">
                          可用 {currentSymbol.baseCoin}
                        </div>
                        <div className="mt-1 text-white">
                          {formatNum(
                            baseBalance.available,
                            currentSymbol.amountPrecision,
                          )}
                        </div>
                      </div>
                      <div className="rounded-lg bg-[#0d1422] px-3 py-2.5">
                        <div className="text-slate-500">
                          可用 {currentSymbol.quoteCoin}
                        </div>
                        <div className="mt-1 text-white">
                          {formatNum(
                            quoteBalance.available,
                            currentSymbol.pricePrecision,
                          )}
                        </div>
                      </div>
                    </div>

                    {orderType === "limit" ? (
                      <div className="relative">
                        <div className="mb-1 text-xs">
                          <span className="flex items-center gap-1 text-slate-400">
                            价格（{currentSymbol.quoteCoin} /{" "}
                            {currentSymbol.baseCoin}）
                            <HintIcon text="限价价格：你愿意买入或卖出的单价。订单只会以该价格或更优价格成交。" />
                          </span>
                        </div>
                        {fieldError("price")}
                        <input
                          value={price}
                          onChange={(e) => handlePriceChange(e.target.value)}
                          className={getInputClass("price")}
                          placeholder={`请输入单价`}
                        />
                      </div>
                    ) : (
                      <div className="relative">
                        <div className="mb-1 text-xs">
                          <span className="flex items-center gap-1 text-slate-400">
                            市价
                            <HintIcon text="市价单：不指定价格，直接按当前盘口最优可成交价格撮合，实际成交均价可能随盘口深度变化。" />
                          </span>
                        </div>
                        {fieldError("price")}
                        <input
                          value={`参考 ${formatNum(currentPrice, currentSymbol.pricePrecision)}`}
                          disabled
                          className={disabledInputClass}
                        />
                      </div>
                    )}

                    {tradeSide === "BUY" ? (
                      <>
                        <div className="relative">
                          <div className="mb-1 text-xs">
                          <span className="flex items-center gap-1 text-slate-400">
                              总额（{currentSymbol.quoteCoin}）
                              <HintIcon text="买入总额：计划花费的计价币金额，系统会按价格估算可买入数量。" />
                            </span>
                          </div>
                          {fieldError("total")}
                          <input
                            value={total}
                            onChange={(e) => handleTotalChange(e.target.value)}
                            className={getInputClass("total")}
                            placeholder="总额"
                          />
                        </div>
                        <div className="relative">
                          <div className="mb-1 text-xs">
                          <span className="flex items-center gap-1 text-slate-400">
                              预计数量（{currentSymbol.baseCoin}）
                              <HintIcon text="预计数量：根据价格和买入总额估算得到，实际成交可能因精度和盘口变化略有差异。" />
                            </span>
                          </div>
                          {fieldError("amount")}
                          <input
                            value={amount}
                            disabled
                            className={disabledInputClass}
                          />
                        </div>
                      </>
                    ) : (
                      <>
                        <div className="relative">
                          <div className="mb-1 text-xs">
                          <span className="flex items-center gap-1 text-slate-400">
                              数量（{currentSymbol.baseCoin}）
                              <HintIcon text="卖出数量：你计划卖出的基础币数量。" />
                            </span>
                          </div>
                          {fieldError("amount")}
                          <input
                            value={amount}
                            onChange={(e) => handleAmountChange(e.target.value)}
                            className={getInputClass("amount")}
                            placeholder="数量"
                          />
                        </div>
                        <div className="relative">
                          <div className="mb-1 text-xs">
                          <span className="flex items-center gap-1 text-slate-400">
                              预计总额（{currentSymbol.quoteCoin}）
                              <HintIcon text="预计总额：根据卖出数量和价格估算得到的计价币金额，实际成交可能因盘口变化略有差异。" />
                            </span>
                          </div>
                          {fieldError("total")}
                          <input
                            value={total}
                            disabled
                            className={disabledInputClass}
                          />
                        </div>
                      </>
                    )}

                    <div>
                      <div className="mb-1 flex items-center justify-between text-xs text-slate-400">
                        <span>
                          {tradeSide === "BUY"
                            ? "按可用资金比例"
                            : "按持仓数量比例"}
                          <HintIcon text="比例按钮：按当前可用余额或可卖数量快速填充 25%、50%、75%、100%。" />
                        </span>
                      </div>
                      <div className="grid grid-cols-4 gap-2 mt-1">
                        {[0.25, 0.5, 0.75, 1].map((p) => (
                          <button
                            key={p}
                            onClick={() => setPercent(p)}
                            className="rounded-lg bg-[#0d1422] py-3 text-xs text-slate-300 transition-colors hover:bg-slate-700"
                          >
                            {p * 100}%
                          </button>
                        ))}
                      </div>
                    </div>

                    <button
                      onClick={handleOrder}
                      disabled={submitting}
                      className={`w-full rounded-lg py-2.5 text-sm font-medium text-white ${tradeSide === "BUY" ? "bg-green-500" : "bg-red-500"} disabled:opacity-60`}
                    >
                      {submitting
                        ? "提交中..."
                        : `${tradeSide === "BUY" ? "买入" : "卖出"} ${currentSymbol.baseCoin}`}
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
      {detailOrder && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 px-4">
          <div className="w-full max-w-3xl rounded-xl border border-[#243244] bg-[#151d2f] shadow-2xl">
            <div className="flex items-center justify-between border-b border-[#243244] px-5 py-3">
              <div>
                <div className="text-base font-semibold">订单详情</div>
                <div className="mt-0.5 text-xs text-slate-500">
                  {detailOrder.orderNo || detailOrder.id}
                </div>
              </div>
              <button
                onClick={() => setDetailOrder(null)}
                className="rounded-lg border border-[#2f3b52] px-3 py-1 text-xs text-slate-300 hover:bg-[#0d1422]"
              >
                关闭
              </button>
            </div>

            <div className="grid grid-cols-2 gap-3 px-5 py-4 text-xs text-slate-400 md:grid-cols-4">
              <div>
                <div>方向</div>
                <div className={detailOrder.side === "buy" ? "mt-1 text-green-400" : "mt-1 text-red-400"}>
                  {detailOrder.side === "buy" ? "买入" : "卖出"}
                </div>
              </div>
              <div>
                <div>状态</div>
                <div className="mt-1 text-slate-200">{getOrderStatusText(detailOrder.status)}</div>
              </div>
              <div>
                <div>委托价</div>
                <div className="mt-1 text-slate-200">
                  {formatNum(detailOrder.price, currentSymbol.pricePrecision)}
                </div>
              </div>
              <div>
                <div>成交进度</div>
                <div className="mt-1 text-slate-200">
                  {formatPercent(getOrderFillPercent(detailOrder))}%
                </div>
              </div>
              <div>
                <div>委托数量</div>
                <div className="mt-1 text-slate-200">
                  {formatNum(detailOrder.amount, currentSymbol.amountPrecision)}
                </div>
              </div>
              <div>
                <div>成交数量</div>
                <div className="mt-1 text-slate-200">
                  {formatNum(detailOrder.dealAmount, currentSymbol.amountPrecision)}
                </div>
              </div>
              <div>
                <div>订单时间</div>
                <div className="mt-1 text-slate-200">{formatOrderTime(detailOrder.createTime)}</div>
              </div>
              <div>
                <div>完成/撤单时间</div>
                <div className="mt-1 text-slate-200">{formatOrderTime(detailOrder.finishTime)}</div>
              </div>
            </div>

            <div className="border-t border-[#243244] px-5 py-4">
              <div className="mb-3 text-sm font-medium">成交记录</div>
              <div className="overflow-hidden rounded-lg border border-[#243244]">
                <div className="grid grid-cols-4 bg-[#0d1422] px-3 py-2 text-xs text-slate-500">
                  <div>时间</div>
                  <div className="text-right">价格</div>
                  <div className="text-right">数量</div>
                  <div className="text-right">成交额</div>
                </div>
                <div className="max-h-56 overflow-y-auto text-xs">
                  {loadingDetailTrades ? (
                    <div className="py-8 text-center text-slate-400">加载中...</div>
                  ) : detailTrades.length > 0 ? (
                    detailTrades.map((trade) => (
                      <div
                        key={trade.id ?? trade.ID}
                        className="grid grid-cols-4 border-t border-[#243244]/60 px-3 py-2"
                      >
                        <div className="text-slate-500">
                          {formatOrderTime(trade.createdAt ?? trade.CreatedAt)}
                        </div>
                        <div className="text-right text-slate-200">
                          {formatNum(trade.price ?? trade.Price, currentSymbol.pricePrecision)}
                        </div>
                        <div className="text-right text-slate-300">
                          {formatNum(trade.amount ?? trade.Amount, currentSymbol.amountPrecision)}
                        </div>
                        <div className="text-right text-slate-300">
                          {formatNum(trade.total ?? trade.Total, currentSymbol.pricePrecision)}
                        </div>
                      </div>
                    ))
                  ) : (
                    <div className="py-8 text-center text-slate-400">暂无成交记录</div>
                  )}
                </div>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
