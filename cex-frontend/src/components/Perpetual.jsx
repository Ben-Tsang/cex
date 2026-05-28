import { useEffect, useMemo, useRef, useState } from "react";
import { CandlestickSeries, createChart, HistogramSeries } from "lightweight-charts";
import { FiAlertTriangle, FiInfo, FiPlus, FiX } from "react-icons/fi";
import perpetualApi from "@/js/api/perpetualApi";
import userBalanceApi from "@/js/api/userBalanceApi";
import { privateWS, publicWS } from "@/js/websocket/wsManager";

const PERIODS = [
  { key: "1m", label: "1分" },
  { key: "5m", label: "5分" },
  { key: "15m", label: "15分" },
  { key: "1h", label: "1时" },
  { key: "1d", label: "1日" },
];

const DEFAULT_CONTRACT = {
  symbol: "BTCUSDT",
  name: "BTC/USDT",
  baseCoin: "BTC",
  quoteCoin: "USDT",
  pricePrecision: 2,
  amountPrecision: 4,
  minAmount: 0.001,
};

const BOOK_SIDE_SIZE = 8;
const LEVERAGE_PRESETS = [1, 5, 10, 20, 50, 100];

function unwrap(res, fallback) {
  return res?.data?.data ?? res?.data ?? fallback;
}

function listOf(res) {
  const data = unwrap(res, []);
  if (Array.isArray(data)) return data;
  if (Array.isArray(data?.list)) return data.list;
  if (Array.isArray(data?.records)) return data.records;
  if (Array.isArray(data?.items)) return data.items;
  return [];
}

function num(value, fallback = 0) {
  const n = Number(value);
  return Number.isFinite(n) ? n : fallback;
}

function pick(source, keys, fallback = 0) {
  for (const key of keys) {
    if (source?.[key] !== undefined && source?.[key] !== null && source?.[key] !== "") {
      return num(source[key], fallback);
    }
  }
  return fallback;
}

function fmt(value, precision = 2) {
  const n = num(value);
  return n.toLocaleString("en-US", {
    minimumFractionDigits: precision,
    maximumFractionDigits: precision,
  });
}

function compact(value) {
  const n = num(value);
  if (Math.abs(n) >= 10000) return `${fmt(n / 10000, 2)}万`;
  return fmt(n, 2);
}

function pct(value) {
  const n = num(value);
  return `${n >= 0 ? "+" : ""}${n.toFixed(Math.abs(n) < 0.1 ? 4 : 2)}%`;
}

function sideText(side, reduceOnly) {
  if (reduceOnly && side === "long") return "平多";
  if (reduceOnly && side === "short") return "平空";
  return side === "short" ? "开空" : "开多";
}

function normalizeContract(item) {
  if (!item) return DEFAULT_CONTRACT;
  const symbol = item.symbol || item.Symbol || DEFAULT_CONTRACT.symbol;
  return {
    ...DEFAULT_CONTRACT,
    ...item,
    symbol,
    name: item.name || item.Name || symbol.replace(/(USDT|USDC|USD)$/i, "/$1"),
    baseCoin: item.baseCoin || item.base_coin || item.base || "BTC",
    quoteCoin: item.quoteCoin || item.quote_coin || item.quote || "USDT",
    pricePrecision: num(item.pricePrecision ?? item.price_precision, 2),
    amountPrecision: num(item.amountPrecision ?? item.amount_precision, 4),
    minAmount: num(item.minAmount ?? item.min_amount, 0.001),
  };
}

function toChartTime(value) {
  if (!value) return Math.floor(Date.now() / 1000);
  if (typeof value === "number") return value > 10000000000 ? Math.floor(value / 1000) : value;
  const parsed = Date.parse(value);
  return Number.isFinite(parsed) ? Math.floor(parsed / 1000) : Math.floor(Date.now() / 1000);
}

function formatTime(value, withDate = false) {
  const d = new Date(toChartTime(value) * 1000);
  const pad = (n) => String(n).padStart(2, "0");
  const time = `${pad(d.getHours())}:${pad(d.getMinutes())}`;
  if (!withDate) return time;
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${time}`;
}

function normalizeKline(item) {
  const time = toChartTime(item.time ?? item.Time ?? item.timestamp ?? item.createdAt ?? item.openTime);
  const open = pick(item, ["open", "Open", "o"], 0);
  const high = pick(item, ["high", "High", "h"], open);
  const low = pick(item, ["low", "Low", "l"], open);
  const close = pick(item, ["close", "Close", "c"], open);
  const volume = pick(item, ["volume", "Volume", "amount", "Amount", "v"], 0);
  return { time, open, high, low, close, volume };
}

function normalizeKlineList(res) {
  const rows = listOf(res)
    .map(normalizeKline)
    .filter((item) => item.time && item.open > 0 && item.high > 0 && item.low > 0 && item.close > 0)
    .sort((a, b) => a.time - b.time);
  return Array.from(new Map(rows.map((item) => [item.time, item])).values()).slice(-300);
}

function mergeKline(list, next) {
  if (!next?.time) return list;
  const map = new Map(list.map((item) => [item.time, item]));
  map.set(next.time, next);
  return Array.from(map.values()).sort((a, b) => a.time - b.time).slice(-300);
}

function normalizeDepthRow(item) {
  if (Array.isArray(item)) {
    return { price: num(item[0]), amount: num(item[1]) };
  }
  return {
    price: pick(item, ["price", "Price", "p"], 0),
    amount: pick(item, ["amount", "Amount", "qty", "quantity", "size", "s"], 0),
  };
}

function sortBookRows(rows, side) {
  const sorted = rows
    .map(normalizeDepthRow)
    .filter((item) => item.price > 0 && item.amount > 0)
    .sort((a, b) => (side === "ask" ? a.price - b.price : b.price - a.price));
  return sorted.slice(0, BOOK_SIDE_SIZE);
}

function normalizeDepth(data) {
  const payload = data?.data ?? data;
  return {
    asks: sortBookRows(payload?.asks || payload?.Asks || [], "ask"),
    bids: sortBookRows(payload?.bids || payload?.Bids || [], "bid"),
  };
}

function mergeDepthRows(current, incoming, side) {
  if (!incoming.length) return current;
  const map = new Map(current.map((item) => [item.price, item.amount]));
  incoming.forEach((item) => {
    if (item.amount <= 0) map.delete(item.price);
    else map.set(item.price, item.amount);
  });
  return sortBookRows(Array.from(map.entries()).map(([price, amount]) => ({ price, amount })), side);
}

function buildBookSide(rows, side) {
  const display = side === "ask" ? [...rows].reverse() : rows;
  let running = 0;
  const withTotal = display.map((item) => {
    running += item.amount;
    return { ...item, total: running };
  });
  const maxTotal = Math.max(...withTotal.map((item) => item.total), 0);
  const padded = [...withTotal];
  while (padded.length < BOOK_SIDE_SIZE) padded.unshift(null);
  return padded.map((item) =>
    item ? { ...item, percent: maxTotal > 0 ? (item.total / maxTotal) * 100 : 0 } : null,
  );
}

function normalizeTrade(item) {
  return {
    id: item.id || `${item.price}-${item.createdAt}-${Math.random()}`,
    time: item.createdAt || item.time || item.timestamp || item.CreatedAt,
    price: pick(item, ["price", "Price"], 0),
    amount: pick(item, ["amount", "Amount", "qty", "quantity"], 0),
    side: item.side || item.Side || "buy",
  };
}

function normalizeOrder(item) {
  return {
    id: item.id || item.ID,
    time: item.createdAt || item.CreatedAt || item.updatedAt,
    symbol: item.symbol || item.Symbol,
    side: item.positionSide || item.PositionSide || "long",
    reduceOnly: Boolean(item.reduceOnly ?? item.ReduceOnly),
    type: item.type || item.Type || "limit",
    price: pick(item, ["price", "Price"], 0),
    amount: pick(item, ["amount", "Amount"], 0),
    filled: pick(item, ["filledAmount", "FilledAmount"], 0),
    leverage: pick(item, ["leverage", "Leverage"], 1),
    status: item.statusText || item.status || item.Status || "-",
  };
}

function normalizePosition(item) {
  return {
    id: item.id || item.ID || `${item.symbol}-${item.positionSide}`,
    symbol: item.symbol || item.Symbol,
    side: item.positionSide || item.PositionSide || "long",
    amount: pick(item, ["amount", "Amount"], 0),
    entryPrice: pick(item, ["entryPrice", "EntryPrice"], 0),
    markPrice: pick(item, ["markPrice", "MarkPrice"], 0),
    liquidationPrice: pick(item, ["liquidationPrice", "LiquidationPrice"], 0),
    margin: pick(item, ["positionMargin", "PositionMargin", "margin"], 0),
    marginRate: pick(item, ["marginRate", "MarginRate"], 0),
    unrealizedPnl: pick(item, ["unrealizedPnl", "UnrealizedPnl"], 0),
    leverage: pick(item, ["leverage", "Leverage"], 1),
  };
}

function mmr(leverage) {
  const lev = Math.max(1, num(leverage, 1));
  if (lev <= 1) return 0.005;
  if (lev <= 20) return 0.005 + ((lev - 1) / 19) * 0.005;
  if (lev < 100) return 0.01 + ((lev - 20) / 80) * 0.01;
  return 0.02;
}

function calcEstimate({ price, amount, leverage, side, available }) {
  const notional = price * amount;
  const margin = leverage > 0 ? notional / leverage : 0;
  const fee = notional * 0.0004;
  const remain = available - margin - fee;
  const rate = mmr(leverage);
  let liq = 0;
  if (leverage > 1 && price > 0) {
    liq =
      side === "short"
        ? price * (1 + (1 - rate) / leverage)
        : price * (1 - (1 - rate) / leverage);
  }
  const distance = liq > 0 && price > 0 ? (Math.abs(price - liq) / price) * 100 : 0;
  const risk = liq > 0 ? Math.max(0, Math.min(100, 100 - distance)) : 0;
  return { notional, margin, fee, remain, liq, distance, risk, mmr: rate };
}

function Tip({ title, children }) {
  return (
    <span className="group relative inline-flex align-middle">
      <FiInfo className="h-3.5 w-3.5 cursor-pointer text-slate-500 hover:text-sky-300" />
      <span className="pointer-events-none fixed left-1/2 top-24 z-[9999] hidden w-80 -translate-x-1/2 rounded border border-sky-500/30 bg-slate-950 p-3 text-left text-xs leading-5 text-slate-200 shadow-2xl shadow-black/40 group-hover:block">
        <b className="mb-1 block text-sky-200">{title}</b>
        {children}
      </span>
    </span>
  );
}

function MiniStat({ label, value, sub, tip }) {
  return (
    <div className="min-w-0 flex-1 rounded-lg bg-[#0d1422] px-3 py-2">
      <div className="flex items-center gap-1 text-xs text-slate-500">
        {label}
        {tip}
      </div>
      <div className="mt-1 truncate text-sm font-semibold text-white">{value}</div>
      {sub && <div className="mt-0.5 truncate text-xs text-slate-500">{sub}</div>}
    </div>
  );
}

function SectionTitle({ children, right }) {
  return (
    <div className="mb-2 flex items-center gap-2 text-[11px] font-medium text-slate-400">
      <span className="h-1.5 w-1.5 flex-shrink-0 rounded-full bg-sky-400 shadow-[0_0_8px_rgba(56,189,248,.65)]" />
      <span className="whitespace-nowrap">{children}</span>
      <span className="h-px flex-1 bg-[#243244]" />
      {right}
    </div>
  );
}

export default function Perpetual() {
  const chartBoxRef = useRef(null);
  const chartRef = useRef(null);
  const candleRef = useRef(null);
  const volumeRef = useRef(null);

  const [contracts, setContracts] = useState([DEFAULT_CONTRACT]);
  const [symbol, setSymbol] = useState(DEFAULT_CONTRACT.symbol);
  const [period, setPeriod] = useState("1m");
  const [klines, setKlines] = useState([]);
  const [hoverKline, setHoverKline] = useState(null);
  const [book, setBook] = useState({ asks: [], bids: [] });
  const [trades, setTrades] = useState([]);
  const [priceInfo, setPriceInfo] = useState({
    symbol: DEFAULT_CONTRACT.symbol,
    lastPrice: 50000,
    markPrice: 50000,
    indexPrice: 50000,
  });
  const [fundingRate, setFundingRate] = useState(0);
  const [account, setAccount] = useState({ availableMargin: 0, balance: 0 });
  const [spotBalances, setSpotBalances] = useState([]);
  const [showTransferModal, setShowTransferModal] = useState(false);
  const [transferDirection, setTransferDirection] = useState("in");
  const [transferAmount, setTransferAmount] = useState("");
  const [transferLoading, setTransferLoading] = useState(false);
  const [positions, setPositions] = useState([]);
  const [openOrders, setOpenOrders] = useState([]);
  const [historyOrders, setHistoryOrders] = useState([]);
  const [tab, setTab] = useState("positions");
  const [toast, setToast] = useState("");
  const [orderSide, setOrderSide] = useState("long");
  const [orderType, setOrderType] = useState("limit");
  const [marginMode, setMarginMode] = useState("isolated");
  const [leverage, setLeverage] = useState(1);
  const [price, setPrice] = useState("");
  const [priceTouched, setPriceTouched] = useState(false);
  const [amount, setAmount] = useState("0.001");
  const [reduceOnly, setReduceOnly] = useState(false);
  const [takeProfitPrice, setTakeProfitPrice] = useState("");
  const [stopLossPrice, setStopLossPrice] = useState("");
  const [errors, setErrors] = useState({});

  const contract = useMemo(
    () => contracts.find((item) => item.symbol === symbol) || DEFAULT_CONTRACT,
    [contracts, symbol],
  );

  const availableMargin = pick(account, ["availableMargin", "AvailableMargin", "available", "balance"], 0);
  const settleCoin = contract.settleCoin || contract.quoteCoin || "USDT";
  const spotSettleBalance =
    spotBalances.find((item) => String(item.symbol || item.Symbol || item.coinCode || "").toUpperCase() === settleCoin) ||
    {};
  const spotAvailable = pick(spotSettleBalance, ["available", "Available"], 0);
  const transferAvailable = transferDirection === "in" ? spotAvailable : availableMargin;
  const referenceOrderPrice =
    priceInfo.symbol === symbol ? num(priceInfo.markPrice || priceInfo.lastPrice || priceInfo.indexPrice, 0) : 0;
  const effectivePrice = orderType === "market" ? referenceOrderPrice : num(price);
  const estimate = calcEstimate({
    price: effectivePrice,
    amount: num(amount),
    leverage,
    side: orderSide,
    available: availableMargin,
  });
  const insufficient = estimate.margin > 0 && estimate.remain < 0;
  const submitDisabled = insufficient || num(amount) < contract.minAmount || effectivePrice <= 0;
  const askRows = buildBookSide(book.asks, "ask");
  const bidRows = buildBookSide(book.bids, "bid");
  const activeKline = hoverKline || klines[klines.length - 1];

  const showToast = (text) => {
    setToast(text);
    window.clearTimeout(showToast.timer);
    showToast.timer = window.setTimeout(() => setToast(""), 1800);
  };

  const openTransferModal = (direction = "in") => {
    setTransferDirection(direction);
    setTransferAmount("");
    setShowTransferModal(true);
  };

  const fillTransferPercent = (percent) => {
    const nextAmount = Math.max(transferAvailable, 0) * percent;
    setTransferAmount(nextAmount > 0 ? nextAmount.toFixed(2) : "");
  };

  const transferMargin = async () => {
    const nextAmount = num(transferAmount);
    if (transferLoading) return;
    if (nextAmount <= 0) {
      showToast(`请输入划${transferDirection === "in" ? "入" : "出"}金额`);
      return;
    }
    if (nextAmount > transferAvailable) {
      showToast(`可划${transferDirection === "in" ? "入" : "出"}数量不足`);
      return;
    }
    try {
      setTransferLoading(true);
      const payload = {
        settleCoin,
        amount: nextAmount,
      };
      const res =
        transferDirection === "in"
          ? await perpetualApi.transferIn(payload, { skipErrorAlert: true })
          : await perpetualApi.transferOut(payload, { skipErrorAlert: true });
      setAccount(unwrap(res, {}));
      setShowTransferModal(false);
      setTransferAmount("");
      await loadUserData();
      showToast(`已划${transferDirection === "in" ? "入" : "出"}`);
    } catch (e) {
      showToast(e.message || "划转失败");
    } finally {
      setTransferLoading(false);
    }
  };

  const loadUserData = async () => {
    const params = { symbol };
    const [accountRes, balanceRes, positionRes, openRes, historyRes] = await Promise.allSettled([
      perpetualApi.getAccount({ skipErrorAlert: true }),
      userBalanceApi.list(undefined, { skipErrorAlert: true }),
      perpetualApi.getPositions(params, { skipErrorAlert: true }),
      perpetualApi.getOpenOrders(params, { skipErrorAlert: true }),
      perpetualApi.getHistoryOrders(params, { skipErrorAlert: true }),
    ]);
    if (accountRes.status === "fulfilled") setAccount(unwrap(accountRes.value, {}));
    if (balanceRes.status === "fulfilled") setSpotBalances(listOf(balanceRes.value));
    if (positionRes.status === "fulfilled") setPositions(listOf(positionRes.value).map(normalizePosition));
    if (openRes.status === "fulfilled") setOpenOrders(listOf(openRes.value).map(normalizeOrder));
    if (historyRes.status === "fulfilled") setHistoryOrders(listOf(historyRes.value).map(normalizeOrder));
  };

  useEffect(() => {
    perpetualApi
      .getContractList({ skipErrorAlert: true })
      .then((res) => {
        const list = listOf(res).map(normalizeContract);
        if (list.length) {
          setContracts(list);
          setSymbol((prev) => (list.some((item) => item.symbol === prev) ? prev : list[0].symbol));
        }
      })
      .catch(() => {});
  }, []);

  useEffect(() => {
    setAmount(String(contract.minAmount || 0.001));
    setPrice("");
    setPriceTouched(false);
    setErrors({});
  }, [contract.symbol]);

  useEffect(() => {
    if (orderType !== "limit" || priceTouched || price || referenceOrderPrice <= 0) return;
    setPrice(fmt(referenceOrderPrice, contract.pricePrecision));
  }, [orderType, priceTouched, price, referenceOrderPrice, contract.pricePrecision]);

  useEffect(() => {
    let alive = true;
    const load = async () => {
      const params = { symbol };
      const [priceRes, depthRes, tradesRes, klineRes, fundingRes] = await Promise.allSettled([
        perpetualApi.getMarketPrice(params, { skipErrorAlert: true }),
        perpetualApi.getDepth({ ...params, limit: 16 }, { skipErrorAlert: true }),
        perpetualApi.getMarketTrades({ ...params, limit: 24 }, { skipErrorAlert: true }),
        perpetualApi.getMarketKline({ ...params, interval: period, limit: 200 }, { skipErrorAlert: true }),
        perpetualApi.getLatestFundingRate(params, { skipErrorAlert: true }),
      ]);
      if (!alive) return;
      if (priceRes.status === "fulfilled") setPriceInfo((old) => ({ ...old, ...unwrap(priceRes.value, {}), symbol }));
      if (depthRes.status === "fulfilled") setBook(normalizeDepth(unwrap(depthRes.value, {})));
      if (tradesRes.status === "fulfilled") setTrades(listOf(tradesRes.value).map(normalizeTrade).slice(0, 24));
      if (klineRes.status === "fulfilled") setKlines(normalizeKlineList(klineRes.value));
      if (fundingRes.status === "fulfilled") {
        setFundingRate(pick(unwrap(fundingRes.value, {}), ["rate", "fundingRate", "FundingRate"], 0));
      }
    };
    load();
    loadUserData();
    return () => {
      alive = false;
    };
  }, [symbol, period]);

  useEffect(() => {
    publicWS.connect();
    privateWS.connect();
    const topics = [`perpetual_depth:${symbol}`, `perpetual_trades:${symbol}`];
    publicWS.send("subscribe", { op: "subscribe", topics });

    const offDepth = publicWS.on(`perpetual_depth:${symbol}`, (data) => {
      const next = normalizeDepth(data);
      setBook((old) => ({
        asks: mergeDepthRows(old.asks, next.asks, "ask"),
        bids: mergeDepthRows(old.bids, next.bids, "bid"),
      }));
    });
    const offDepthBase = publicWS.on("perpetual_depth", (data) => {
      if ((data?.symbol || data?.Symbol) && (data.symbol || data.Symbol) !== symbol) return;
      const next = normalizeDepth(data);
      setBook((old) => ({
        asks: mergeDepthRows(old.asks, next.asks, "ask"),
        bids: mergeDepthRows(old.bids, next.bids, "bid"),
      }));
    });
    const offTrade = publicWS.on(`perpetual_trades:${symbol}`, (data) => {
      const rows = Array.isArray(data) ? data : [data];
      setTrades((old) => [...rows.map(normalizeTrade), ...old].filter((item) => item.price > 0).slice(0, 24));
      const latest = normalizeTrade(rows[0] || {});
      if (latest.price > 0) {
        setPriceInfo((old) => ({ ...old, symbol, lastPrice: latest.price, markPrice: latest.price, indexPrice: latest.price }));
      }
    });
    const offTradeBase = publicWS.on("perpetual_trade", (data) => {
      const latest = normalizeTrade(data);
      if (latest.price <= 0) return;
      setTrades((old) => [latest, ...old].slice(0, 24));
      setPriceInfo((old) => ({ ...old, symbol, lastPrice: latest.price, markPrice: latest.price, indexPrice: latest.price }));
    });
    const offPrivate = privateWS.on("perpetual_order_update", () => loadUserData());

    return () => {
      publicWS.send("subscribe", { op: "unsubscribe", topics });
      offDepth();
      offDepthBase();
      offTrade();
      offTradeBase();
      offPrivate();
    };
  }, [symbol]);

  useEffect(() => {
    if (!chartBoxRef.current || chartRef.current) return;
    const chart = createChart(chartBoxRef.current, {
      layout: { background: { color: "#07111f" }, textColor: "#94a3b8" },
      grid: { vertLines: { color: "#172238" }, horzLines: { color: "#172238" } },
      rightPriceScale: { borderColor: "#24324a" },
      timeScale: { borderColor: "#24324a", timeVisible: true },
      crosshair: { mode: 1 },
      width: chartBoxRef.current.clientWidth,
      height: chartBoxRef.current.clientHeight,
    });
    const candles = chart.addSeries(CandlestickSeries, {
      upColor: "#22c55e",
      downColor: "#ef4444",
      borderUpColor: "#22c55e",
      borderDownColor: "#ef4444",
      wickUpColor: "#22c55e",
      wickDownColor: "#ef4444",
    });
    const volume = chart.addSeries(HistogramSeries, {
      priceFormat: { type: "volume" },
      priceScaleId: "",
      color: "#334155",
    });
    volume.priceScale().applyOptions({ scaleMargins: { top: 0.82, bottom: 0 } });
    chart.subscribeCrosshairMove((param) => {
      if (!param?.time) {
        setHoverKline(null);
        return;
      }
      const item = klines.find((row) => row.time === param.time);
      setHoverKline(item || null);
    });
    chartRef.current = chart;
    candleRef.current = candles;
    volumeRef.current = volume;
    const onResize = () => {
      if (!chartBoxRef.current) return;
      chart.applyOptions({
        width: chartBoxRef.current.clientWidth,
        height: chartBoxRef.current.clientHeight,
      });
    };
    window.addEventListener("resize", onResize);
    return () => {
      window.removeEventListener("resize", onResize);
      chart.remove();
      chartRef.current = null;
    };
  }, []);

  useEffect(() => {
    if (!candleRef.current || !volumeRef.current) return;
    candleRef.current.setData(klines.map(({ time, open, high, low, close }) => ({ time, open, high, low, close })));
    volumeRef.current.setData(
      klines.map((item) => ({
        time: item.time,
        value: item.volume,
        color: item.close >= item.open ? "rgba(34,197,94,.35)" : "rgba(239,68,68,.35)",
      })),
    );
    chartRef.current?.timeScale().fitContent();
  }, [klines]);

  const validate = () => {
    const next = {};
    if (orderType === "limit" && num(price) <= 0) next.price = "必填";
    if (num(amount) < contract.minAmount) next.amount = `最小 ${contract.minAmount}`;
    if (takeProfitPrice && orderSide === "long" && num(takeProfitPrice) <= effectivePrice) next.takeProfitPrice = "需高于开仓";
    if (takeProfitPrice && orderSide === "short" && num(takeProfitPrice) >= effectivePrice) next.takeProfitPrice = "需低于开仓";
    if (stopLossPrice && orderSide === "long" && num(stopLossPrice) >= effectivePrice) next.stopLossPrice = "需低于开仓";
    if (stopLossPrice && orderSide === "short" && num(stopLossPrice) <= effectivePrice) next.stopLossPrice = "需高于开仓";
    if (insufficient) next.margin = "可用保证金不足";
    setErrors(next);
    return Object.keys(next).length === 0;
  };

  const submitOrder = async () => {
    if (!validate()) return;
    const side = orderSide === "short" ? "sell" : "buy";
    try {
      await perpetualApi.createOrder(
        {
          symbol,
          side,
          type: orderType,
          positionSide: orderSide,
          marginMode,
          reduceOnly,
          price: orderType === "market" ? 0 : num(price),
          amount: num(amount),
          leverage,
          takeProfitPrice: num(takeProfitPrice),
          stopLossPrice: num(stopLossPrice),
          markPrice: priceInfo.markPrice || priceInfo.lastPrice,
        },
        { skipErrorAlert: true },
      );
      showToast(`${sideText(orderSide, reduceOnly)}委托已提交`);
      setAmount(String(contract.minAmount || 0.001));
      setTakeProfitPrice("");
      setStopLossPrice("");
      await loadUserData();
    } catch (e) {
      showToast(e.message || "下单失败");
    }
  };

  const cancelOrder = async (id) => {
    await perpetualApi.cancelOrder(id, { skipErrorAlert: true });
    showToast("撤单成功");
    loadUserData();
  };

  const closePosition = async (position) => {
    await perpetualApi.closePosition(
      {
        symbol: position.symbol,
        positionSide: position.side,
        amount: position.amount,
        type: "market",
        markPrice: priceInfo.markPrice || priceInfo.lastPrice,
      },
      { skipErrorAlert: true },
    );
    showToast("平仓委托已提交");
    loadUserData();
  };

  const renderBookRow = (row, side) => {
    if (!row) {
      return <div className="grid h-6 grid-cols-3 items-center text-sm text-slate-600"><span /> <span /> <span /></div>;
    }
    const isAsk = side === "ask";
    return (
      <div className="relative grid h-6 grid-cols-3 items-center overflow-hidden text-sm">
        <div
          className={`absolute inset-y-0 right-0 ${isAsk ? "bg-red-500/20" : "bg-green-500/20"}`}
          style={{ width: `${row.percent}%` }}
        />
        <span className={`relative text-left ${isAsk ? "text-red-400" : "text-green-400"}`}>{fmt(row.price, contract.pricePrecision)}</span>
        <span className="relative text-center text-slate-100">{fmt(row.amount, contract.amountPrecision)}</span>
        <span className="relative text-right text-slate-500">{fmt(row.total, contract.amountPrecision)}</span>
      </div>
    );
  };

  const renderRows = (rows, type) => {
    if (!rows.length) {
      return <div className="py-10 text-center text-sm text-slate-500">暂无数据</div>;
    }
    return rows.map((item) => (
      <div key={`${type}-${item.id}`} className="grid grid-cols-[1.2fr_1fr_1fr_1fr_1fr_1fr_90px] items-center border-b border-[#243244]/60 px-4 py-2.5 text-sm transition hover:bg-white/[0.03]">
        <span title={item.symbol}>{item.symbol}</span>
        <span className={item.side === "short" ? "text-red-400" : "text-green-400"}>{sideText(item.side, item.reduceOnly)}</span>
        <span>{fmt(item.price, contract.pricePrecision)}</span>
        <span>{fmt(item.amount, contract.amountPrecision)}</span>
        <span>{item.leverage}x</span>
        <span>{formatTime(item.time, true)}</span>
        <span className="text-right">
          {type === "open" ? (
            <button onClick={() => cancelOrder(item.id)} className="inline-flex min-w-[64px] items-center justify-center rounded-lg border border-red-500/30 bg-red-500/10 px-3 py-1.5 text-xs font-medium text-red-300 transition hover:border-red-400/60 hover:bg-red-500/20 hover:text-red-100 active:scale-[0.98]">撤单</button>
          ) : (
            <span className="text-slate-400">{item.status}</span>
          )}
        </span>
      </div>
    ));
  };

  return (
    <div className="h-full min-h-0 w-full bg-[#0F1118] text-slate-100">
      {toast && (
        <div className="fixed right-6 top-20 z-[9999] rounded border border-sky-400/30 bg-slate-950 px-4 py-2 text-sm text-sky-100 shadow-xl">
          {toast}
        </div>
      )}

      <div className="flex h-full min-h-0 flex-col p-2">
      <section className="mb-2 flex h-[82px] flex-shrink-0 items-center gap-3 overflow-hidden rounded-xl border border-[#243244] bg-[#151d2f] px-4 py-3">
        <select value={symbol} onChange={(e) => setSymbol(e.target.value)} className="h-12 w-[210px] flex-shrink-0 rounded-lg border border-[#2d3548] bg-[#0d1422] px-4 text-lg font-semibold text-white outline-none transition-colors focus:border-green-400 focus:ring-1 focus:ring-green-400/35">
          {contracts.map((item) => (
            <option key={item.symbol} value={item.symbol}>{item.name}</option>
          ))}
        </select>
        <div className="w-[150px] flex-shrink-0">
          <div className="text-xl font-bold text-white">{fmt(priceInfo.lastPrice || priceInfo.markPrice, contract.pricePrecision)}</div>
          <div className={`${num(priceInfo.changeRate) >= 0 ? "text-green-400" : "text-red-400"} text-sm`}>{pct(priceInfo.changeRate || 0)}</div>
        </div>
        <MiniStat label="标记价格" value={fmt(priceInfo.markPrice || priceInfo.lastPrice, contract.pricePrecision)} tip={<Tip title="标记价格">标记价格用于盈亏、强平和止盈止损触发，真实交易所通常由指数价格加资金费率基差计算。</Tip>} />
        <MiniStat label="指数价格" value={fmt(priceInfo.indexPrice || priceInfo.lastPrice, contract.pricePrecision)} tip={<Tip title="指数价格">指数价格代表外部市场综合价格，通常来自多个主流交易所的现货价格加权平均。</Tip>} />
        <MiniStat label="资金费率" value={pct(fundingRate * 100)} sub="周期结算" tip={<Tip title="资金费率">资金费率用于让永续合约价格贴近指数价格，多空双方按费率互相支付。</Tip>} />
        <MiniStat label="24H最高" value={fmt(priceInfo.high24h || priceInfo.high, contract.pricePrecision)} />
        <MiniStat label="24H最低" value={fmt(priceInfo.low24h || priceInfo.low, contract.pricePrecision)} />
        <MiniStat label="24H成交量" value={compact(priceInfo.volume24h || priceInfo.volume)} />
        <MiniStat label="24H成交额" value={`${compact(priceInfo.turnover24h || priceInfo.amount)} USDT`} />
        <MiniStat label="买一 / 卖一" value={`${fmt(book.bids[0]?.price, contract.pricePrecision)} / ${fmt(book.asks[0]?.price, contract.pricePrecision)}`} />
      </section>

      <main className="grid min-h-0 flex-1 grid-cols-1 gap-2 overflow-hidden xl:grid-cols-12">
        <section className="min-h-0 min-w-0 xl:col-span-7">
          <div className="grid h-full min-h-0 grid-rows-[minmax(0,1fr)_250px] gap-2">
          <div className="flex min-h-0 flex-col overflow-hidden rounded-xl border border-[#243244] bg-[#151d2f]">
            <div className="flex h-12 flex-shrink-0 items-center gap-3 border-b border-[#243244] px-4">
              <div className="flex gap-2">
                {PERIODS.map((item) => (
                  <button key={item.key} onClick={() => setPeriod(item.key)} className={`rounded-lg px-3 py-1.5 text-xs ${period === item.key ? "bg-green-500/10 text-green-400" : "text-slate-400 hover:bg-[#0d1422]"}`}>
                    {item.label}
                  </button>
                ))}
              </div>
              {activeKline && (
                <div className="ml-auto flex min-w-0 items-center justify-end overflow-hidden border-l border-[#243244] pl-3 text-xs text-slate-400">
                  <span>{formatTime(activeKline.time, true)}</span>
                  <span className="ml-3 whitespace-nowrap">开 {fmt(activeKline.open, contract.pricePrecision)}</span>
                  <span className="whitespace-nowrap">高 {fmt(activeKline.high, contract.pricePrecision)}</span>
                  <span className="whitespace-nowrap">低 {fmt(activeKline.low, contract.pricePrecision)}</span>
                  <span className="whitespace-nowrap">收 {fmt(activeKline.close, contract.pricePrecision)}</span>
                  <span className="whitespace-nowrap">量 {fmt(activeKline.volume, contract.amountPrecision)}</span>
                </div>
              )}
            </div>
            <div ref={chartBoxRef} className="min-h-0 w-full flex-1" />
          </div>

          <div className="min-h-0 overflow-hidden rounded-xl border border-[#243244] bg-[#151d2f]">
            <div className="flex h-12 flex-shrink-0 items-center gap-6 border-b border-[#243244] px-4">
              {[
                ["positions", `持仓(${positions.length})`],
                ["open", `当前委托(${openOrders.length})`],
                ["history", "历史委托"],
              ].map(([key, label]) => (
                <button key={key} onClick={() => setTab(key)} className={`text-sm ${tab === key ? "font-medium text-green-400" : "text-slate-400"}`}>{label}</button>
              ))}
            </div>
            {tab === "positions" ? (
              <div className="text-sm">
                <div className="grid grid-cols-[1fr_1fr_1fr_1fr_1fr_1fr_90px] px-4 py-2.5 font-semibold text-slate-400 shadow-[0_1px_0_0_#243244]">
                  <span>方向/杠杆</span><span>数量</span><span>开仓/标记</span><span>强平/距离</span><span>保证金/率</span><span>盈亏/ROE</span><span className="text-right">操作</span>
                </div>
                {positions.length ? positions.map((p) => (
                  <div key={p.id} className="grid grid-cols-[1fr_1fr_1fr_1fr_1fr_1fr_90px] items-center border-b border-[#243244]/60 px-4 py-2.5 transition hover:bg-white/[0.03]">
                    <span className={p.side === "short" ? "text-red-400" : "text-green-400"}>{p.symbol} {p.side === "short" ? "空仓" : "多仓"} <b className="text-slate-400">{p.leverage}x</b></span>
                    <span>{fmt(p.amount, contract.amountPrecision)}</span>
                    <span>{fmt(p.entryPrice, contract.pricePrecision)}<br /><small className="text-slate-500">{fmt(p.markPrice, contract.pricePrecision)}</small></span>
                    <span className="text-yellow-300">{p.liquidationPrice > 0 ? fmt(p.liquidationPrice, contract.pricePrecision) : "无"}<br /><small className="text-slate-500">--</small></span>
                    <span>{fmt(p.margin, 2)}<br /><small className="text-slate-500">{fmt(p.marginRate * 100, 2)}%</small></span>
                    <span className={p.unrealizedPnl >= 0 ? "text-green-400" : "text-red-400"}>{fmt(p.unrealizedPnl, 2)}</span>
                    <span className="text-right"><button onClick={() => closePosition(p)} className="inline-flex min-w-[64px] items-center justify-center rounded-lg border border-red-500/30 bg-red-500/10 px-3 py-1.5 text-xs font-medium text-red-300 transition hover:border-red-400/60 hover:bg-red-500/20 hover:text-red-100 active:scale-[0.98]">平仓</button></span>
                  </div>
                )) : <div className="py-12 text-center text-slate-500">暂无持仓</div>}
              </div>
            ) : (
              <div>
                <div className="grid grid-cols-[1.2fr_1fr_1fr_1fr_1fr_1fr_90px] px-4 py-2.5 text-sm font-semibold text-slate-400 shadow-[0_1px_0_0_#243244]">
                  <span>合约</span><span>方向</span><span>价格</span><span>数量</span><span>杠杆</span><span>时间</span><span className="text-right">操作</span>
                </div>
                {renderRows(tab === "open" ? openOrders : historyOrders, tab)}
              </div>
            )}
          </div>
          </div>
        </section>

        <aside className="min-h-0 min-w-0 xl:col-span-2">
          <div className="grid h-full min-h-0 grid-rows-[minmax(0,1fr)_250px] gap-2">
          <div className="min-h-0 overflow-hidden rounded-xl border border-[#243244] bg-[#151d2f]">
            <div className="flex h-12 items-center justify-between border-b border-[#243244] px-4">
              <h3 className="text-sm font-semibold">订单簿</h3><span className="text-xs text-slate-500">16档</span>
            </div>
            <div className="px-4 py-1.5">
              <div className="mb-1 grid grid-cols-3 text-xs text-slate-500">
                <span>价格(USDT) <Tip title="订单簿价格">卖盘最低价靠近最新价，买盘最高价靠近最新价。</Tip></span>
                <span className="text-center">数量({contract.baseCoin})</span>
                <span className="text-right">累计 <Tip title="深度条">每侧单独计算：当前累计数量 / 该侧最大累计数量。</Tip></span>
              </div>
              <div>{askRows.map((row, index) => <div key={`ask-${index}`}>{renderBookRow(row, "ask")}</div>)}</div>
              <div className="my-2 rounded-md border border-[#243244] bg-[#0d1422] px-2 py-2 text-center">
                <span className={`text-base font-semibold ${num(priceInfo.changeRate) >= 0 ? "text-green-400" : "text-red-400"}`}>
                {fmt(priceInfo.lastPrice || priceInfo.markPrice, contract.pricePrecision)}
                </span>
                <span className="ml-2 text-xs font-normal text-slate-500">标记 {fmt(priceInfo.markPrice || priceInfo.lastPrice, contract.pricePrecision)}</span>
              </div>
              <div>{bidRows.map((row, index) => <div key={`bid-${index}`}>{renderBookRow(row, "bid")}</div>)}</div>
            </div>
          </div>

          <div className="min-h-0 overflow-hidden rounded-xl border border-[#243244] bg-[#151d2f]">
            <div className="flex h-12 items-center justify-between border-b border-[#243244] px-4">
              <h3 className="text-sm font-semibold">最新成交</h3><span className="text-xs text-slate-500">{trades.length}</span>
            </div>
            <div className="px-4 py-1.5">
              <div className="grid grid-cols-3 text-xs text-slate-500"><span className="text-center">时间</span><span className="text-center">价格</span><span className="text-center">数量</span></div>
              {trades.slice(0, 9).map((item) => (
                <div key={item.id} className="grid h-7 grid-cols-3 items-center text-sm">
                  <span className="text-center text-slate-500">{formatTime(item.time)}</span>
                  <span className={`text-center ${item.side === "sell" ? "text-red-400" : "text-green-400"}`}>{fmt(item.price, contract.pricePrecision)}</span>
                  <span className="text-center text-slate-300">{fmt(item.amount, contract.amountPrecision)}</span>
                </div>
              ))}
            </div>
          </div>
          </div>
        </aside>

        <aside className="min-h-0 overflow-hidden rounded-xl border border-[#243244] bg-[#151d2f] xl:col-span-3">
          <div className="flex h-12 items-center justify-between border-b border-[#243244] px-4">
            <h3 className="text-sm font-semibold">合约下单</h3>
            <div className="ml-3 flex items-center gap-2 text-xs">
              <div className="flex rounded-md border border-[#243244] bg-[#0d1422] p-0.5">
                <button
                  type="button"
                  onClick={() => setOrderSide("long")}
                  className={`rounded px-2.5 py-1 transition ${orderSide === "long" ? "bg-green-500/20 text-green-300" : "text-slate-400 hover:text-slate-200"}`}
                >
                  开多
                </button>
                <button
                  type="button"
                  onClick={() => setOrderSide("short")}
                  className={`rounded px-2.5 py-1 transition ${orderSide === "short" ? "bg-red-500/20 text-red-300" : "text-slate-400 hover:text-slate-200"}`}
                >
                  开空
                </button>
              </div>
              <span className="h-5 w-px bg-[#243244]" />
              <div className="flex rounded-md border border-[#243244] bg-[#0d1422] p-0.5">
                <button
                  type="button"
                  onClick={() => setOrderType("limit")}
                  className={`rounded px-2.5 py-1 transition ${orderType === "limit" ? "bg-green-500/20 text-green-300" : "text-slate-400 hover:text-slate-200"}`}
                >
                  限价
                </button>
                <button
                  type="button"
                  onClick={() => setOrderType("market")}
                  className={`rounded px-2.5 py-1 transition ${orderType === "market" ? "bg-green-500/20 text-green-300" : "text-slate-400 hover:text-slate-200"}`}
                >
                  市价
                </button>
              </div>
              <span className="h-5 w-px bg-[#243244]" />
              <div className="flex rounded-md border border-[#243244] bg-[#0d1422] p-0.5">
                {["isolated", "cross"].map((mode) => (
                  <button
                    key={mode}
                    type="button"
                    onClick={() => setMarginMode(mode)}
                    className={`rounded px-2.5 py-1 transition ${marginMode === mode ? "bg-green-500/20 text-green-300" : "text-slate-400 hover:text-slate-200"}`}
                  >
                    {mode === "isolated" ? "逐仓" : "全仓"}
                  </button>
                ))}
              </div>
            </div>
          </div>
          <div className="flex h-[calc(100%-48px)] min-h-0 flex-col overflow-hidden px-4 py-2 text-xs">
            <div className="flex-shrink-0">
              <SectionTitle>账户状态</SectionTitle>
              <div className="rounded-lg border border-[#243244] bg-[#0d1422] px-3 py-1.5">
                <div className="flex items-center justify-between">
                  <span className="text-slate-500">可用保证金</span>
                  <div className="flex items-center gap-2">
                    <span className="truncate text-sm font-semibold text-slate-100">
                      {fmt(availableMargin, 2)}
                      <span className="ml-1 text-xs font-normal text-slate-500">USDT</span>
                    </span>
                  <button
                    type="button"
                    onClick={() => openTransferModal("in")}
                    className="inline-flex h-6 items-center gap-1 rounded-md border border-green-500/30 bg-green-500/10 px-2 text-[11px] text-green-300 transition hover:bg-green-500/20"
                  >
                    <FiPlus className="h-3 w-3" />
                    划转
                  </button>
                  </div>
                </div>
              </div>
            </div>

            <div className="mt-2 flex-shrink-0">
              <SectionTitle>杠杆设置</SectionTitle>
              <div className="rounded-lg border border-[#243244] bg-[#0d1422] px-3 py-1.5">
                <div className="flex items-center justify-between">
                  <span className="text-slate-400">当前倍数</span>
                  <span className={leverage >= 50 ? "font-semibold text-red-300" : leverage >= 10 ? "font-semibold text-yellow-300" : "font-semibold text-slate-300"}>{leverage}x</span>
                </div>
                <input type="range" min="1" max="100" value={leverage} onChange={(e) => setLeverage(num(e.target.value, 1))} className="mt-1.5 w-full accent-green-500" />
                <div className="mt-1.5 grid grid-cols-6 gap-1">
                  {LEVERAGE_PRESETS.map((item) => (
                    <button key={item} type="button" onClick={() => setLeverage(item)} className={`h-7 rounded-md border text-[11px] transition ${leverage === item ? "border-green-500/40 bg-green-500/15 text-green-300" : "border-[#243244] bg-[#111a2b] text-slate-400 hover:text-slate-200"}`}>{item}x</button>
                  ))}
                </div>
                <p className={`mt-1.5 truncate text-xs ${leverage >= 50 ? "text-red-300" : leverage >= 10 ? "text-yellow-300" : "text-slate-500"}`}>
                  {leverage >= 50 ? "高杠杆：价格小幅反向波动也可能触发强平" : leverage >= 10 ? "中高杠杆：注意控制仓位和止损位置" : "低杠杆：保证金占用较高，强平风险更低"}
                </p>
              </div>
            </div>

            <div className="mt-2 flex-shrink-0">
              <SectionTitle>委托信息</SectionTitle>
              <div className="grid grid-cols-2 gap-3">
              <label className="text-slate-400">
                <span className="flex items-center justify-between">
                  <span>委托价格 <b className="text-red-400">*</b></span>
                  {errors.price && <span className="text-red-400">{errors.price}</span>}
                </span>
                <div className={`mt-1 flex h-10 items-center rounded-lg border px-3 ${orderType === "market" ? "border-[#475569] bg-slate-200/15 text-slate-300" : "border-[#243244] bg-[#0d1422] text-slate-100"}`}>
                  <input disabled={orderType === "market"} value={orderType === "market" ? "最优市价" : price} onChange={(e) => { setPriceTouched(true); setPrice(e.target.value); }} placeholder={fmt(referenceOrderPrice, contract.pricePrecision)} className="min-w-0 flex-1 bg-transparent outline-none disabled:cursor-not-allowed" />
                  <span className="ml-2 text-slate-500">USDT</span>
                </div>
              </label>
              <label className="text-slate-400">
                <span className="flex items-center justify-between">
                  <span>数量 <b className="text-red-400">*</b></span>
                  <label className="inline-flex items-center gap-1 text-slate-500">
                    <input type="checkbox" checked={reduceOnly} onChange={(e) => setReduceOnly(e.target.checked)} className="accent-green-500" />
                    只减仓
                  </label>
                </span>
                <div className="mt-1 flex h-10 items-center rounded-lg border border-[#243244] bg-[#0d1422] px-3 text-slate-100">
                  <input value={amount} onChange={(e) => setAmount(e.target.value)} className="min-w-0 flex-1 bg-transparent outline-none" />
                  <span className="ml-2 text-slate-500">{contract.baseCoin}</span>
                </div>
                {errors.amount && <span className="text-red-400">{errors.amount}</span>}
              </label>
              </div>
            </div>

            <div className="mt-2 flex-shrink-0">
              <SectionTitle>止盈止损</SectionTitle>
              <div className="grid grid-cols-2 gap-3">
              <label className="text-slate-400">
                <span className="flex items-center justify-between">
                  <span>止盈价</span>
                  <small className="text-slate-500">{orderSide === "long" ? "高于开仓" : "低于开仓"}</small>
                </span>
                <div className="mt-1 flex h-9 items-center rounded-lg border border-[#243244] bg-[#0d1422] px-3 text-slate-100">
                  <input value={takeProfitPrice} onChange={(e) => setTakeProfitPrice(e.target.value)} className="min-w-0 flex-1 bg-transparent outline-none" />
                  <span className="ml-2 text-slate-500">USDT</span>
                </div>
                {errors.takeProfitPrice && <span className="text-red-400">{errors.takeProfitPrice}</span>}
              </label>
              <label className="text-slate-400">
                <span className="flex items-center justify-between">
                  <span>止损价</span>
                  <small className="text-slate-500">{orderSide === "long" ? "低于开仓" : "高于开仓"}</small>
                </span>
                <div className="mt-1 flex h-9 items-center rounded-lg border border-[#243244] bg-[#0d1422] px-3 text-slate-100">
                  <input value={stopLossPrice} onChange={(e) => setStopLossPrice(e.target.value)} className="min-w-0 flex-1 bg-transparent outline-none" />
                  <span className="ml-2 text-slate-500">USDT</span>
                </div>
                {errors.stopLossPrice && <span className="text-red-400">{errors.stopLossPrice}</span>}
              </label>
              </div>
            </div>

            <div className="mt-2 flex-shrink-0">
              <SectionTitle
                right={
                  insufficient ? (
                    <span className="inline-flex items-center gap-1 text-red-300">
                      <FiAlertTriangle />
                      保证金不足
                    </span>
                  ) : null
                }
              >
                风险预估
              </SectionTitle>
              <div className={`rounded-lg p-2 ${insufficient ? "bg-red-500/10" : "bg-[#0d1422]"}`} title={insufficient ? "所需保证金 + 预估手续费 已超过可用保证金" : ""}>
                <div className="grid grid-cols-3 gap-2">
                  <div className={`${insufficient ? "bg-red-500/15" : "bg-sky-500/10"} rounded-md px-2 py-1.5`}>
                    <div className="truncate text-[11px] text-slate-400">所需保证金</div>
                    <div className={`mt-0.5 truncate text-right font-semibold ${insufficient ? "text-red-300" : "text-slate-100"}`}>{fmt(estimate.margin, 2)}</div>
                  </div>
                  <div className={`${estimate.remain < 0 ? "bg-red-500/15" : "bg-emerald-500/10"} rounded-md px-2 py-1.5`}>
                    <div className="truncate text-[11px] text-slate-400">剩余可用</div>
                    <div className={`mt-0.5 truncate text-right font-semibold ${estimate.remain < 0 ? "text-red-300" : "text-emerald-200"}`}>{fmt(estimate.remain, 2)}</div>
                  </div>
                  <div className="rounded-md bg-yellow-500/10 px-2 py-1.5">
                    <div className="truncate text-[11px] text-slate-400">强平价</div>
                    <div className="mt-0.5 truncate text-right font-semibold text-yellow-300">{estimate.liq > 0 ? fmt(estimate.liq, contract.pricePrecision) : "无爆仓风险"}</div>
                  </div>
                </div>
                <div className="mt-1.5 grid grid-cols-3 gap-2 rounded-md bg-black/10 px-2 py-1 text-[11px] text-slate-500">
                  <span className="truncate">
                    名义 <b className="ml-1 font-medium text-slate-300">{fmt(estimate.notional, 2)}</b>
                  </span>
                  <span className="truncate text-center">
                    手续费 <b className="ml-1 font-medium text-slate-300">{fmt(estimate.fee, 2)}</b>
                  </span>
                  <span className="truncate text-right">
                    维持率 <b className="ml-1 font-medium text-slate-300">{fmt(estimate.mmr * 100, 2)}%</b>
                  </span>
                </div>
                <div className="mt-1.5 h-1.5 overflow-hidden rounded-full bg-[#243244]">
                  <div className={`${estimate.risk > 90 ? "bg-red-500" : estimate.risk > 70 ? "bg-orange-400" : "bg-green-400"} h-full rounded-full`} style={{ width: `${estimate.risk}%` }} />
                </div>
                <p className="mt-1 truncate text-slate-500">{estimate.liq > 0 ? `反向波动≥${fmt(estimate.distance, 2)}%将触发强平` : "1x 显示无爆仓风险"}</p>
              </div>
            </div>

            <button disabled={submitDisabled} onClick={submitOrder} className={`mt-auto h-10 flex-shrink-0 rounded-lg text-sm font-medium transition ${submitDisabled ? "cursor-not-allowed bg-slate-700 text-slate-400" : orderSide === "long" ? "bg-green-500 text-white hover:bg-green-400" : "bg-red-500 text-white hover:bg-red-400"}`}>
              确认{sideText(orderSide, reduceOnly)}（{orderType === "limit" ? "限价" : "市价"}）
            </button>
          </div>
        </aside>
      </main>
      {showTransferModal && (
        <div className="fixed inset-0 z-[9999] flex items-center justify-center bg-black/55 px-4">
          <div className="w-full max-w-md overflow-hidden rounded-lg border border-[#2f3b52] bg-[#101827] shadow-2xl">
            <div className="flex h-12 items-center justify-between border-b border-[#243244] px-4">
              <div className="text-sm font-semibold text-white">保证金划转</div>
              <button
                type="button"
                onClick={() => setShowTransferModal(false)}
                className="text-lg leading-none text-slate-400 transition hover:text-white"
              >
                x
              </button>
            </div>
            <div className="space-y-3 p-4 text-xs">
              <div className="grid grid-cols-2 gap-2 rounded-md border border-[#243244] bg-[#0d1422] p-1">
                {[
                  ["in", "划入"],
                  ["out", "划出"],
                ].map(([key, label]) => (
                  <button
                    key={key}
                    type="button"
                    onClick={() => {
                      setTransferDirection(key);
                      setTransferAmount("");
                    }}
                    className={`rounded py-2 font-semibold transition ${
                      transferDirection === key
                        ? "bg-green-500/15 text-green-300"
                        : "text-slate-400 hover:text-slate-200"
                    }`}
                  >
                    {label}
                  </button>
                ))}
              </div>

              <div className="rounded-lg border border-[#243244] bg-[#0d1422]/80 p-3">
                <div className="grid grid-cols-[1fr_auto_1fr] items-stretch gap-2">
                  <div className={`rounded-md border px-3 py-2 ${transferDirection === "in" ? "border-green-500/30 bg-green-500/10" : "border-[#243244] bg-[#0b1220]"}`}>
                    <div className="text-[11px] text-slate-400">
                      {transferDirection === "in" ? "现货账户" : "合约账户"}
                    </div>
                    <div className="mt-0.5 text-[11px] text-slate-500">
                      {transferDirection === "in" ? "可划入" : "可划出"}
                    </div>
                    <div className="mt-1 truncate text-sm font-semibold text-white" title={`${fmt(transferDirection === "in" ? spotAvailable : availableMargin, 2)} ${settleCoin}`}>
                      {fmt(transferDirection === "in" ? spotAvailable : availableMargin, 2)} <span className="text-xs font-normal text-slate-500">{settleCoin}</span>
                    </div>
                  </div>
                  <div className="flex items-center text-slate-500">→</div>
                  <div className={`rounded-md border px-3 py-2 ${transferDirection === "out" ? "border-green-500/30 bg-green-500/10" : "border-[#243244] bg-[#0b1220]"}`}>
                    <div className="text-[11px] text-slate-400">
                      {transferDirection === "in" ? "合约账户" : "现货账户"}
                    </div>
                    <div className="mt-0.5 text-[11px] text-slate-500">
                      {transferDirection === "in" ? "可划出" : "可划入"}
                    </div>
                    <div className="mt-1 truncate text-sm font-semibold text-white" title={`${fmt(transferDirection === "in" ? availableMargin : spotAvailable, 2)} ${settleCoin}`}>
                      {fmt(transferDirection === "in" ? availableMargin : spotAvailable, 2)} <span className="text-xs font-normal text-slate-500">{settleCoin}</span>
                    </div>
                  </div>
                </div>
              </div>

              <div>
                <div className="mb-1 flex items-center justify-between text-xs">
                  <span className="text-slate-400">划转数量</span>
                  <span className="text-slate-500">
                    当前最多 {fmt(transferAvailable, 2)} {settleCoin}
                  </span>
                </div>
                <div className="relative">
                  <input
                    type="number"
                    min="0"
                    max={Math.max(transferAvailable, 0)}
                    value={transferAmount}
                    onChange={(event) => setTransferAmount(event.target.value)}
                    placeholder={`请输入划${transferDirection === "in" ? "入" : "出"}金额`}
                    className="h-10 w-full rounded-md border border-[#243244] bg-[#0b1220] px-3 pr-16 text-sm text-white outline-none transition placeholder:text-slate-600 focus:border-green-400/60"
                  />
                  <span className="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-xs text-slate-500">
                    {settleCoin}
                  </span>
                </div>
                <div className="mt-2 grid grid-cols-4 gap-2">
                  {[0.25, 0.5, 0.75, 1].map((item) => (
                    <button
                      key={item}
                      type="button"
                      onClick={() => fillTransferPercent(item)}
                      disabled={transferAvailable <= 0}
                      className="h-8 rounded-md border border-[#243244] bg-[#111a2b] text-slate-300 transition hover:border-green-500/40 hover:bg-green-500/10 hover:text-green-300 disabled:cursor-not-allowed disabled:opacity-40"
                    >
                      {Math.round(item * 100)}%
                    </button>
                  ))}
                </div>
              </div>
            </div>
            <div className="flex justify-end gap-2 border-t border-[#243244] px-4 py-3">
              <button
                type="button"
                onClick={() => setShowTransferModal(false)}
                className="rounded-md border border-[#2f3b52] px-4 py-2 text-xs text-slate-300 transition hover:border-slate-500 hover:text-white"
              >
                取消
              </button>
              <button
                type="button"
                onClick={transferMargin}
                disabled={transferLoading || num(transferAmount) <= 0 || num(transferAmount) > transferAvailable}
                className="rounded-md bg-green-500 px-4 py-2 text-xs font-semibold text-white transition hover:bg-green-400 disabled:cursor-not-allowed disabled:bg-slate-600"
              >
                {transferLoading ? "处理中" : transferDirection === "in" ? "确认划入" : "确认划出"}
              </button>
            </div>
          </div>
        </div>
      )}
      </div>
    </div>
  );
}
