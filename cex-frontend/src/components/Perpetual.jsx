import { useEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import {
  CandlestickSeries,
  createChart,
  HistogramSeries,
} from "lightweight-charts";
import {
  FiAlertTriangle,
  FiArrowRightCircle,
  FiCheckCircle,
  FiPlus,
  FiX,
} from "react-icons/fi";
import perpetualApi from "@/js/api/perpetualApi";
import userBalanceApi from "@/js/api/userBalanceApi";
import TokenManager from "@/js/utils/token";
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
const RISK_CARD_CLASS =
  "flex min-h-[40px] flex-col justify-between rounded-md bg-[#111a2b] px-2 py-1 shadow-[inset_0_1px_0_rgba(255,255,255,.045),0_1px_0_rgba(0,0,0,.18)] transition hover:bg-[#162238]";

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
    if (
      source?.[key] !== undefined &&
      source?.[key] !== null &&
      source?.[key] !== ""
    ) {
      return num(source[key], fallback);
    }
  }
  return fallback;
}

function fmt(value, precision = 2) {
  const n = num(value);
  return n.toFixed(precision);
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
  if (typeof value === "number")
    return value > 10000000000 ? Math.floor(value / 1000) : value;
  const parsed = Date.parse(value);
  return Number.isFinite(parsed)
    ? Math.floor(parsed / 1000)
    : Math.floor(Date.now() / 1000);
}

function formatTime(value, withDate = false, withSeconds = false) {
  const d = new Date(toChartTime(value) * 1000);
  const pad = (n) => String(n).padStart(2, "0");
  const time = withSeconds
    ? `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
    : `${pad(d.getHours())}:${pad(d.getMinutes())}`;
  if (!withDate) return time;
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${time}`;
}

function formatRelativeTime(value) {
  if (!value) return "";
  const timestamp = toChartTime(value) * 1000;
  const diff = Date.now() - timestamp;
  if (!Number.isFinite(diff) || diff < 0) return "";
  const minute = 60 * 1000;
  const hour = 60 * minute;
  const day = 24 * hour;
  if (diff < minute) return "刚刚";
  if (diff < hour) return `${Math.floor(diff / minute)}分钟前`;
  if (diff < day) return `${Math.floor(diff / hour)}小时前`;
  return `${Math.floor(diff / day)}天前`;
}

function normalizeKline(item) {
  const time = toChartTime(
    item.StartTime ??
      item.startTime ??
      item.start_time ??
      item.time ??
      item.Time ??
      item.timestamp ??
      item.createdAt ??
      item.openTime ??
      item.t ??
      item.T,
  );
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
    .filter(
      (item) =>
        item.time &&
        item.open > 0 &&
        item.high > 0 &&
        item.low > 0 &&
        item.close > 0,
    )
    .sort((a, b) => a.time - b.time);
  return Array.from(
    new Map(rows.map((item) => [item.time, item])).values(),
  ).slice(-300);
}

function mergeKline(list, next) {
  if (!next?.time) return list;
  const map = new Map(list.map((item) => [item.time, item]));
  map.set(next.time, next);
  return Array.from(map.values())
    .sort((a, b) => a.time - b.time)
    .slice(-300);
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

// 订单簿推送是"首帧 snapshot + 后续 delta"协议（见后端 push/depth_delta.go）。
// snapshot 必须整体替换；delta 是增量，按档位合并，amount=0 表示删除该档位。
// 注意：delta 的原始行要直接交给 mergeDepthRows（保留 amount=0 的删除标记），
// 不能先过 normalizeDepth/sortBookRows，否则删除标记会被 amount>0 过滤掉。
function applyDepthPayload(prev, data) {
  const payload = data?.data ?? data;
  if (payload?.type === "delta") {
    const asks = (payload?.asks || payload?.Asks || []).map(normalizeDepthRow);
    const bids = (payload?.bids || payload?.Bids || []).map(normalizeDepthRow);
    return {
      asks: mergeDepthRows(prev.asks, asks, "ask"),
      bids: mergeDepthRows(prev.bids, bids, "bid"),
    };
  }
  return normalizeDepth(payload);
}

function mergeDepthRows(current, incoming, side) {
  if (!incoming.length) return current;
  const map = new Map(current.map((item) => [item.price, item.amount]));
  incoming.forEach((item) => {
    if (item.amount <= 0) map.delete(item.price);
    else map.set(item.price, item.amount);
  });
  return sortBookRows(
    Array.from(map.entries()).map(([price, amount]) => ({ price, amount })),
    side,
  );
}

function buildBookSide(rows, side) {
  // asks: 从高到低排列（远离市价在上，靠近市价在下），空行填在顶部
  // bids: 从高到低排列（靠近市价在上，远离市价在下），空行填在底部
  const display = side === "ask" ? [...rows].reverse() : rows;
  let running = 0;
  const withTotal = display.map((item) => {
    running += item.amount;
    return { ...item, total: running };
  });
  const maxTotal = Math.max(...withTotal.map((item) => item.total), 0);
  const padded = [...withTotal];
  while (padded.length < BOOK_SIDE_SIZE) {
    if (side === "ask")
      padded.unshift(null); // 空行在顶部
    else padded.push(null); // 空行在底部
  }
  return padded.map((item) =>
    item
      ? { ...item, percent: maxTotal > 0 ? (item.total / maxTotal) * 100 : 0 }
      : null,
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

function mergePriceInfo(old, next, symbol) {
  const payload = unwrap(next, {});
  const lastPrice = pick(
    payload,
    ["lastPrice", "LastPrice", "price", "Price"],
    old.lastPrice,
  );
  return {
    ...old,
    ...payload,
    symbol,
    lastPrice,
    markPrice: pick(
      payload,
      ["markPrice", "MarkPrice"],
      lastPrice || old.markPrice || old.lastPrice,
    ),
    indexPrice: pick(
      payload,
      ["indexPrice", "IndexPrice"],
      old.indexPrice || lastPrice || old.lastPrice,
    ),
    open24h: pick(payload, ["open24h", "Open24h"], old.open24h),
    high24h: pick(payload, ["high24h", "High24h", "high", "High"], old.high24h || old.high),
    low24h: pick(payload, ["low24h", "Low24h", "low", "Low"], old.low24h || old.low),
    volume24h: pick(payload, ["volume24h", "Volume24h", "volume", "Volume"], old.volume24h || old.volume),
    turnover24h: pick(payload, ["turnover24h", "Turnover24h", "amount24h", "Amount24h", "amount", "Amount"], old.turnover24h || old.amount),
    changeRate: pick(payload, ["changeRate", "ChangeRate"], old.changeRate),
    fundingRate: pick(payload, ["fundingRate", "FundingRate", "rate", "Rate"], old.fundingRate),
    premiumRate: pick(payload, ["premiumRate", "PremiumRate"], old.premiumRate),
    markPremiumRate: pick(payload, ["markPremiumRate", "MarkPremiumRate"], old.markPremiumRate),
  };
}

function applyTradeToPriceInfo(old, trade, symbol) {
  const price = num(trade.price);
  const amount = num(trade.amount);
  if (price <= 0) return old;
  const open24h = num(old.open24h) || price;
  const volume24h = num(old.volume24h || old.volume) + Math.max(0, amount);
  const turnover24h =
    num(old.turnover24h || old.amount) + Math.max(0, amount * price);
  return {
    ...old,
    symbol,
    lastPrice: price,
    // 模拟行情未持续推送独立标记价时，用最新成交价近似驱动标记价，保证风险距离随行情变化。
    markPrice: price,
    indexPrice: old.indexPrice || price,
    open24h,
    high24h: Math.max(num(old.high24h || old.high), price),
    low24h:
      num(old.low24h || old.low) > 0
        ? Math.min(num(old.low24h || old.low), price)
        : price,
    volume24h,
    turnover24h,
    amount24h: turnover24h,
    changeRate: open24h > 0 ? ((price - open24h) / open24h) * 100 : 0,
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
    filled: pick(item, ["dealAmount", "DealAmount", "filledAmount", "FilledAmount"], 0),
    leverage: pick(item, ["leverage", "Leverage"], 1),
    status: item.statusText ?? item.status ?? item.Status ?? "-",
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

function calcEstimate({ price, markPrice, amount, leverage, side, available }) {
  const safePrice = Math.max(0, num(price));
  const safeMarkPrice = Math.max(0, num(markPrice || price));
  const safeAmount = Math.max(0, num(amount));
  const safeLeverage = Math.max(1, num(leverage, 1));
  const notional = safePrice * safeAmount;
  const margin = safeLeverage > 0 ? notional / safeLeverage : 0;
  const fee = notional * 0.0004;
  const remain = available - margin - fee;
  const rate = mmr(safeLeverage);
  let liq = 0;
  if (safeLeverage > 1 && safePrice > 0 && safeAmount > 0) {
    liq =
      side === "short"
        ? safePrice * (1 + (1 - rate) / safeLeverage)
        : safePrice * (1 - (1 - rate) / safeLeverage);
  }
  const distance =
    liq > 0 && safeMarkPrice > 0
      ? (Math.abs(safeMarkPrice - liq) / safeMarkPrice) * 100
      : 0;
  let risk = 0;
  let riskLevel = "低";
  if (liq > 0) {
    if (distance < 3) {
      risk = 95;
      riskLevel = "高";
    } else if (distance < 8) {
      risk = 75;
      riskLevel = "偏高";
    } else if (distance < 15) {
      risk = 50;
      riskLevel = "中";
    } else if (distance < 30) {
      risk = 25;
      riskLevel = "低";
    } else {
      risk = 10;
      riskLevel = "很低";
    }
  }
  return {
    notional,
    margin,
    fee,
    remain,
    liq,
    distance,
    risk,
    riskLevel,
    mmr: rate,
  };
}

function Tip({ children }) {
  const buttonRef = useRef(null);
  const [open, setOpen] = useState(false);
  const [position, setPosition] = useState({ left: 0, top: 0 });
  if (!children) return null;

  const toggleOpen = (event) => {
    event.stopPropagation();
    const rect = buttonRef.current?.getBoundingClientRect();
    if (rect) {
      const viewportWidth =
        window.innerWidth || document.documentElement.clientWidth;
      setPosition({
        left: Math.min(
          Math.max(rect.left + rect.width / 2, 140),
          viewportWidth - 140,
        ),
        top: rect.bottom + 8,
      });
    }
    setOpen((prev) => !prev);
  };

  return (
    <span className="inline-flex h-3.5 w-3.5 shrink-0 items-center justify-center pointer-events-none">
      <button
        ref={buttonRef}
        type="button"
        onClick={toggleOpen}
        onBlur={() => setOpen(false)}
        className={`pointer-events-auto inline-flex h-3.5 w-3.5 items-center justify-center rounded-full border p-0 text-[10px] leading-none transition ${
          open
            ? "border-green-400/60 bg-green-500/10 text-green-300"
            : "border-[#334155] bg-[#0d1422] text-slate-400 hover:border-green-400/50 hover:text-green-300"
        }`}
        aria-label="查看说明"
      >
        ?
      </button>
      {open && typeof document !== "undefined"
        ? createPortal(
            <span
              className="pointer-events-auto fixed z-[9999] w-max min-w-[120px] max-w-[320px] -translate-x-1/2 rounded-md border border-[#2f3b52] bg-[#101827] p-3 text-left text-xs leading-5 text-slate-300 shadow-2xl"
              style={{ left: position.left, top: position.top }}
            >
              {children}
            </span>,
            document.body,
          )
        : null}
    </span>
  );
}

function Formula({ children }) {
  if (!children) return null;
  const lines =
    typeof children === "string"
      ? children
          .split(/[；;]/)
          .map((item) => item.trim())
          .filter(Boolean)
      : [children];
  return (
    <div className="mt-2 rounded-md bg-sky-400/10 px-2 py-1.5 text-[11px] leading-5 text-sky-100">
      <div className="mb-1 text-[10px] font-medium text-sky-300/90">
        计算方式
      </div>
      <div className="space-y-1">
        {lines.map((line, index) => (
          <div key={index} className="font-mono text-sky-50/90">
            {line}
          </div>
        ))}
      </div>
    </div>
  );
}

function TipFormula({ children }) {
  return <Formula>{children}</Formula>;
}

function InfoLabel({
  label,
  children,
  formula,
  required = false,
  className = "",
}) {
  return (
    <span className={`inline-flex min-w-0 items-center gap-1 ${className}`}>
      <span className="truncate">
        {label}
        {required && <b className="ml-0.5 text-red-400">*</b>}
      </span>
      <Tip>
        <span className="block text-slate-200">{children}</span>
        {formula && <Formula>{formula}</Formula>}
      </Tip>
    </span>
  );
}

function MiniStat({ label, value, sub, tip, valueNode }) {
  return (
    <div className="min-w-0 flex-1 rounded-lg bg-[#0d1422] px-3 py-2">
      <div className="flex items-center gap-1 whitespace-nowrap text-xs text-slate-500">
        <span className="truncate">{label}</span>
        {tip}
      </div>
      {valueNode ?? (
        <div className="mt-1 flex min-w-0 items-baseline gap-1.5">
          <span className="truncate text-sm font-semibold text-white">
            {value}
          </span>
          {sub && (
            <span className="shrink-0 text-[11px] text-slate-500">{sub}</span>
          )}
        </div>
      )}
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

function UnitInput({
  value,
  onChange,
  placeholder,
  unit,
  disabled = false,
  className = "",
}) {
  return (
    <div
      className={`mt-1 flex h-9 items-center rounded-lg border px-3 text-sm ${disabled ? "cursor-not-allowed border-[#243244] bg-[#111827] text-slate-400" : "border-[#243244] bg-[#0d1422] text-slate-100"} ${className}`}
    >
      <input
        disabled={disabled}
        value={value}
        onChange={(e) => onChange?.(e.target.value)}
        placeholder={placeholder}
        className="min-w-0 flex-1 bg-transparent outline-none disabled:cursor-not-allowed"
      />
      {unit && <span className="ml-2 shrink-0 text-xs text-slate-500">{unit}</span>}
    </div>
  );
}

function ResultCard({ label, value, unit, tone = "default", tip }) {
  const toneClass =
    tone === "danger"
      ? "bg-red-500/10 text-red-100"
      : tone === "success"
        ? "bg-green-500/10 text-green-100"
        : "bg-[#111a2b] text-slate-100";
  return (
    <div className={`rounded-lg px-2.5 py-2 ${toneClass}`}>
      <div className="flex items-center justify-between gap-2">
        <span className="inline-flex min-w-0 items-center gap-1 text-[11px] text-slate-400">
          <span className="truncate">{label}</span>
          {tip}
        </span>
      </div>
      <div className="mt-1 truncate text-sm font-semibold tabular-nums">
        {value}
        {unit ? (
          <span className="ml-1 text-xs font-normal text-slate-500">
            {unit}
          </span>
        ) : null}
      </div>
    </div>
  );
}

export default function Perpetual() {
  const chartBoxRef = useRef(null);
  const chartRef = useRef(null);
  const candleRef = useRef(null);
  const volumeRef = useRef(null);
  // 仅在整批重载（切换交易对/周期）时自适应视图，实时推送的单根更新不重置缩放。
  const shouldFitChartRef = useRef(true);
  // 订单簿深度推送序列号：用于检测 delta 丢包/乱序，缺口时回退拉 REST 快照补偿。
  const depthSeqRef = useRef(null);
  const depthResyncingRef = useRef(false);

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
  // 平仓弹窗：closeTarget 为当前要平的持仓，null 表示弹窗关闭。
  const [closeTarget, setCloseTarget] = useState(null);
  const [closeType, setCloseType] = useState("market");
  const [closeAmount, setCloseAmount] = useState("");
  const [closePrice, setClosePrice] = useState("");
  const [closeLoading, setCloseLoading] = useState(false);
  const [positions, setPositions] = useState([]);
  const [openOrders, setOpenOrders] = useState([]);
  const [historyOrders, setHistoryOrders] = useState([]);
  const [tab, setTab] = useState("positions");
  const [toast, setToast] = useState(null);
  const [formWarning, setFormWarning] = useState("");
  const [confirmOrder, setConfirmOrder] = useState(null);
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
  const [isLoggedIn, setIsLoggedIn] = useState(() => TokenManager.isLogin());

  const contract = useMemo(
    () => contracts.find((item) => item.symbol === symbol) || DEFAULT_CONTRACT,
    [contracts, symbol],
  );

  // 平仓弹窗按被平持仓所属合约取精度/币种，避免与当前选中合约不一致。
  const closeContract = useMemo(
    () =>
      (closeTarget &&
        contracts.find((item) => item.symbol === closeTarget.symbol)) ||
      contract,
    [closeTarget, contracts, contract],
  );

  const availableMargin = pick(
    account,
    ["availableMargin", "AvailableMargin", "available", "balance"],
    0,
  );
  const settleCoin = contract.settleCoin || contract.quoteCoin || "USDT";
  const spotSettleBalance =
    spotBalances.find(
      (item) =>
        String(
          item.symbol || item.Symbol || item.coinCode || "",
        ).toUpperCase() === settleCoin,
    ) || {};
  const spotAvailable = pick(spotSettleBalance, ["available", "Available"], 0);
  const transferAvailable =
    transferDirection === "in" ? spotAvailable : availableMargin;
  const referenceOrderPrice =
    priceInfo.symbol === symbol
      ? num(
          priceInfo.markPrice || priceInfo.lastPrice || priceInfo.indexPrice,
          0,
        )
      : 0;
  const effectivePrice =
    orderType === "market" ? referenceOrderPrice : num(price);
  const currentRiskPrice =
    priceInfo.symbol === symbol
      ? num(priceInfo.markPrice || priceInfo.indexPrice || priceInfo.lastPrice)
      : referenceOrderPrice;
  const estimate = calcEstimate({
    price: effectivePrice,
    markPrice: currentRiskPrice,
    amount: num(amount),
    leverage,
    side: orderSide,
    available: availableMargin,
  });
  const activePerpetualOrders = tab === "open" ? openOrders : historyOrders;
  const insufficient = estimate.margin > 0 && estimate.remain < 0;
  const submitDisabled =
    insufficient || num(amount) < contract.minAmount || effectivePrice <= 0;
  const askRows = buildBookSide(book.asks, "ask");
  const bidRows = buildBookSide(book.bids, "bid");
  const activeKline = hoverKline || klines[klines.length - 1];

  const showToast = (text, type = "info") => {
    setToast({ text, type });
    window.clearTimeout(showToast.timer);
    showToast.timer = window.setTimeout(() => setToast(null), 3200);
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
    if (!TokenManager.isLogin()) {
      setAccount({ availableMargin: 0, balance: 0 });
      setSpotBalances([]);
      setPositions([]);
      setOpenOrders([]);
      setHistoryOrders([]);
      return;
    }
    const params = { symbol };
    const [accountRes, balanceRes, positionRes, openRes, historyRes] =
      await Promise.allSettled([
        perpetualApi.getAccount({ skipErrorAlert: true }),
        userBalanceApi.list(undefined, { skipErrorAlert: true }),
        perpetualApi.getPositions(params, { skipErrorAlert: true }),
        perpetualApi.getOpenOrders(params, { skipErrorAlert: true }),
        perpetualApi.getHistoryOrders(params, { skipErrorAlert: true }),
      ]);
    if (accountRes.status === "fulfilled")
      setAccount(unwrap(accountRes.value, {}));
    if (balanceRes.status === "fulfilled")
      setSpotBalances(listOf(balanceRes.value));
    if (positionRes.status === "fulfilled")
      setPositions(listOf(positionRes.value).map(normalizePosition));
    if (openRes.status === "fulfilled")
      setOpenOrders(listOf(openRes.value).map(normalizeOrder));
    if (historyRes.status === "fulfilled")
      setHistoryOrders(listOf(historyRes.value).map(normalizeOrder));
  };

  useEffect(() => {
    perpetualApi
      .getContractList({ skipErrorAlert: true })
      .then((res) => {
        const list = listOf(res).map(normalizeContract);
        if (list.length) {
          setContracts(list);
          setSymbol((prev) =>
            list.some((item) => item.symbol === prev) ? prev : list[0].symbol,
          );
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
    if (
      orderType !== "limit" ||
      priceTouched ||
      price ||
      referenceOrderPrice <= 0
    )
      return;
    setPrice(fmt(referenceOrderPrice, contract.pricePrecision));
  }, [
    orderType,
    priceTouched,
    price,
    referenceOrderPrice,
    contract.pricePrecision,
  ]);

  useEffect(() => {
    let alive = true;
    const load = async () => {
      const params = { symbol };
      const [priceRes, depthRes, tradesRes, klineRes, fundingRes] =
        await Promise.allSettled([
          perpetualApi.getMarketPrice(params, { skipErrorAlert: true }),
          perpetualApi.getDepth(
            { ...params, limit: 16 },
            { skipErrorAlert: true },
          ),
          perpetualApi.getMarketTrades(
            { ...params, limit: 24 },
            { skipErrorAlert: true },
          ),
          perpetualApi.getMarketKline(
            { ...params, interval: period, limit: 200 },
            { skipErrorAlert: true },
          ),
          perpetualApi.getLatestFundingRate(params, { skipErrorAlert: true }),
        ]);
      if (!alive) return;
      if (priceRes.status === "fulfilled") {
        const payload = unwrap(priceRes.value, {});
        setPriceInfo((old) => mergePriceInfo(old, payload, symbol));
        setFundingRate(
          pick(
            payload,
            ["fundingRate", "FundingRate", "rate", "Rate"],
            fundingRate,
          ),
        );
      }
      if (depthRes.status === "fulfilled")
        setBook(normalizeDepth(unwrap(depthRes.value, {})));
      if (tradesRes.status === "fulfilled")
        setTrades(listOf(tradesRes.value).map(normalizeTrade).slice(0, 24));
      if (klineRes.status === "fulfilled") {
        shouldFitChartRef.current = true;
        setKlines(normalizeKlineList(klineRes.value));
      }
      if (fundingRes.status === "fulfilled") {
        setFundingRate(
          pick(
            unwrap(fundingRes.value, {}),
            ["rate", "fundingRate", "FundingRate"],
            0,
          ),
        );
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
    if (TokenManager.isLogin()) privateWS.connect();
    // 切换交易对：重置序列号基线，避免用上一个交易对的序号误判缺口。
    depthSeqRef.current = null;
    const topics = [
      `perpetual_depth:${symbol}`,
      `perpetual_trades:${symbol}`,
      `perpetual_ticker:${symbol}`,
    ];
    publicWS.send("subscribe", { op: "subscribe", topics });

    // resyncDepth 在检测到 delta 缺口时回退拉 REST 全量快照，重建订单簿基线。
    const resyncDepth = () => {
      if (depthResyncingRef.current) return;
      depthResyncingRef.current = true;
      perpetualApi
        .getDepth({ symbol, limit: 16 }, { skipErrorAlert: true })
        .then((res) => {
          setBook(normalizeDepth(unwrap(res, {})));
          depthSeqRef.current = null; // 下一条 delta 重新建立基线
        })
        .catch(() => {})
        .finally(() => {
          depthResyncingRef.current = false;
        });
    };

    const handleDepth = (data) => {
      const payload = data?.data ?? data;
      const sym = payload?.symbol ?? payload?.Symbol;
      if (sym && sym !== symbol) return;
      const seq = Number(payload?.sequence ?? payload?.Sequence ?? 0);
      const isDelta = payload?.type === "delta";

      if (isDelta && seq > 0 && depthSeqRef.current != null) {
        if (seq <= depthSeqRef.current) return; // 过期/重复帧，丢弃
        if (seq > depthSeqRef.current + 1) {
          // 序列号跳变 = 丢包/乱序，拉 REST 快照补偿后再以新帧重建基线
          depthSeqRef.current = null;
          resyncDepth();
          return;
        }
      }
      if (seq > 0) depthSeqRef.current = seq;
      setBook((old) => applyDepthPayload(old, data));
    };

    const offDepth = publicWS.on(`perpetual_depth:${symbol}`, handleDepth);
    const offDepthBase = publicWS.on("perpetual_depth", handleDepth);
    const offTrade = publicWS.on(`perpetual_trades:${symbol}`, (data) => {
      const rows = Array.isArray(data) ? data : [data];
      setTrades((old) =>
        [...rows.map(normalizeTrade), ...old]
          .filter((item) => item.price > 0)
          .slice(0, 24),
      );
      const latest = normalizeTrade(rows[0] || {});
      if (latest.price > 0) {
        setPriceInfo((old) => applyTradeToPriceInfo(old, latest, symbol));
      }
    });
    const offTradeBase = publicWS.on("perpetual_trade", (data) => {
      const latest = normalizeTrade(data);
      if (latest.price <= 0) return;
      setTrades((old) => [latest, ...old].slice(0, 24));
      setPriceInfo((old) => applyTradeToPriceInfo(old, latest, symbol));
    });
    const handleTicker = (data) => {
      const payload = data?.data ?? data;
      const sym = payload?.symbol ?? payload?.Symbol;
      if (sym && sym !== symbol) return;
      setPriceInfo((old) => mergePriceInfo(old, payload, symbol));
      setFundingRate(
        pick(
          payload,
          ["fundingRate", "FundingRate", "rate", "Rate"],
          fundingRate,
        ),
      );
    };
    const offTicker = publicWS.on(`perpetual_ticker:${symbol}`, handleTicker);
    const offTickerBase = publicWS.on("perpetual_ticker", handleTicker);
    const offPrivate = privateWS.on("perpetual_order_update", () =>
      loadUserData(),
    );
    const offPrivateRefresh = privateWS.on("perpetual_update", () =>
      loadUserData(),
    );

    return () => {
      publicWS.send("subscribe", { op: "unsubscribe", topics });
      offDepth();
      offDepthBase();
      offTrade();
      offTradeBase();
      offTicker();
      offTickerBase();
      offPrivate();
      offPrivateRefresh();
    };
  }, [symbol]);

  useEffect(() => {
    const handleAuthChanged = () => {
      setIsLoggedIn(TokenManager.isLogin());
      loadUserData();
    };
    window.addEventListener("cex:auth-changed", handleAuthChanged);
    return () => window.removeEventListener("cex:auth-changed", handleAuthChanged);
  }, [symbol]);

  // 永续 K 线实时推送：撮合产生新成交后，后端按 perpetual_kline:SYMBOL:PERIOD 推送当前 K 线，
  // 这里按当前交易对与周期过滤并并入图表，实现"自动撮合后实时推 K 线"。
  useEffect(() => {
    publicWS.connect();
    const topics = [`perpetual_kline:${symbol}:${period}`];
    publicWS.send("subscribe", { op: "subscribe", topics });

    const offKline = publicWS.on("perpetual_kline", (data) => {
      const payload = data?.data ?? data;
      const sym = payload?.Symbol ?? payload?.symbol;
      const per = payload?.Period ?? payload?.period;
      if (sym && sym !== symbol) return;
      if (per && per !== period) return;
      const candle = normalizeKline(payload);
      if (!candle.time || candle.open <= 0) return;
      setKlines((old) => mergeKline(old, candle));
    });

    return () => {
      publicWS.send("subscribe", { op: "unsubscribe", topics });
      offKline();
    };
  }, [symbol, period]);

  useEffect(() => {
    if (!chartBoxRef.current || chartRef.current) return;
    const chart = createChart(chartBoxRef.current, {
      layout: {
        background: { color: "#07111f" },
        textColor: "#94a3b8",
        attributionLogo: false,
      },
      grid: {
        vertLines: { color: "#172238" },
        horzLines: { color: "#172238" },
      },
      rightPriceScale: {
        borderColor: "#24324a",
        scaleMargins: {
          top: 0.05,
          bottom: 0.28,
        },
      },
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
    chart
      .priceScale("")
      .applyOptions({ scaleMargins: { top: 0.78, bottom: 0 } });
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
    candleRef.current.setData(
      klines.map(({ time, open, high, low, close }) => ({
        time,
        open,
        high,
        low,
        close,
      })),
    );
    volumeRef.current.setData(
      klines.map((item) => ({
        time: item.time,
        value: item.volume,
        color:
          item.close >= item.open
            ? "rgba(34,197,94,.35)"
            : "rgba(239,68,68,.35)",
      })),
    );
    if (shouldFitChartRef.current) {
      chartRef.current?.timeScale().fitContent();
      shouldFitChartRef.current = false;
    }
  }, [klines]);

  const validate = () => {
    const next = {};
    if (orderType === "limit" && num(price) <= 0)
      next.price = "请输入有效的限价委托价格";
    if (effectivePrice <= 0)
      next.price = next.price || "当前没有有效参考价格，不能提交委托";
    if (num(amount) < contract.minAmount)
      next.amount = `委托数量不能小于最小数量 ${contract.minAmount}`;
    if (
      takeProfitPrice &&
      orderSide === "long" &&
      num(takeProfitPrice) <= effectivePrice
    )
      next.takeProfitPrice = "开多止盈价需要高于开仓参考价";
    if (
      takeProfitPrice &&
      orderSide === "short" &&
      num(takeProfitPrice) >= effectivePrice
    )
      next.takeProfitPrice = "开空止盈价需要低于开仓参考价";
    if (
      stopLossPrice &&
      orderSide === "long" &&
      num(stopLossPrice) >= effectivePrice
    )
      next.stopLossPrice = "开多止损价需要低于开仓参考价";
    if (
      stopLossPrice &&
      orderSide === "short" &&
      num(stopLossPrice) <= effectivePrice
    )
      next.stopLossPrice = "开空止损价需要高于开仓参考价";
    if (insufficient)
      next.margin = "可用保证金不足，无法覆盖所需保证金和手续费测算";
    setErrors(next);
    const warning = Object.values(next)[0] || "";
    setFormWarning(warning);
    if (warning) showToast(warning, "error");
    return Object.keys(next).length === 0;
  };

  const submitOrder = async () => {
    if (!TokenManager.isLogin()) {
      const message = "请先登录后下单";
      setFormWarning(message);
      showToast(message, "error");
      window.dispatchEvent(new Event("cex:auth-required"));
      return;
    }
    if (!validate()) return;
    setFormWarning("");
    const side = reduceOnly
      ? orderSide === "short"
        ? "buy"
        : "sell"
      : orderSide === "short"
        ? "sell"
        : "buy";
    setConfirmOrder({
      symbol,
      side,
      orderSide,
      orderType,
      marginMode,
      reduceOnly,
      price: orderType === "market" ? 0 : num(price),
      amount: num(amount),
      leverage,
      takeProfitPrice: num(takeProfitPrice),
      stopLossPrice: num(stopLossPrice),
      markPrice: priceInfo.markPrice || priceInfo.lastPrice,
      estimate,
    });
  };

  const submitConfirmedOrder = async () => {
    if (!confirmOrder) return;
    try {
      await perpetualApi.createOrder(
        {
          symbol: confirmOrder.symbol,
          side: confirmOrder.side,
          type: confirmOrder.orderType,
          positionSide: confirmOrder.orderSide,
          marginMode: confirmOrder.marginMode,
          reduceOnly: confirmOrder.reduceOnly,
          price: confirmOrder.price,
          amount: confirmOrder.amount,
          leverage: confirmOrder.leverage,
          takeProfitPrice: confirmOrder.takeProfitPrice,
          stopLossPrice: confirmOrder.stopLossPrice,
          markPrice: confirmOrder.markPrice,
        },
        { skipErrorAlert: true },
      );
      showToast(
        `${sideText(confirmOrder.orderSide, confirmOrder.reduceOnly)}委托已提交`,
        "success",
      );
      setConfirmOrder(null);
      setAmount(String(contract.minAmount || 0.001));
      setTakeProfitPrice("");
      setStopLossPrice("");
      await loadUserData();
    } catch (e) {
      setFormWarning(e.message || "下单失败");
      showToast(e.message || "下单失败", "error");
    }
  };

  const cancelOrder = async (id) => {
    await perpetualApi.cancelOrder(id, { skipErrorAlert: true });
    showToast("撤单成功");
    loadUserData();
  };

  const openCloseModal = (position) => {
    const cc =
      contracts.find((item) => item.symbol === position.symbol) || contract;
    setCloseTarget(position);
    setCloseType("market");
    setCloseAmount(fmt(position.amount, cc.amountPrecision));
    setClosePrice(
      fmt(
        priceInfo.markPrice || priceInfo.lastPrice || position.markPrice,
        cc.pricePrecision,
      ),
    );
  };

  const fillClosePercent = (pct) => {
    if (!closeTarget) return;
    const next = (closeTarget.amount || 0) * pct;
    setCloseAmount(next > 0 ? fmt(next, closeContract.amountPrecision) : "");
  };

  const submitClose = async () => {
    if (!closeTarget || closeLoading) return;
    const amt = num(closeAmount);
    if (amt <= 0 || amt > closeTarget.amount + 1e-9) {
      showToast("平仓数量需大于 0 且不超过持仓数量");
      return;
    }
    if (closeType === "limit" && num(closePrice) <= 0) {
      showToast("请输入限价平仓价格");
      return;
    }
    try {
      setCloseLoading(true);
      const res = await perpetualApi.closePosition(
        {
          symbol: closeTarget.symbol,
          positionSide: closeTarget.side,
          type: closeType,
          price: closeType === "limit" ? num(closePrice) : 0,
          amount: amt,
          markPrice: priceInfo.markPrice || priceInfo.lastPrice,
        },
        { skipErrorAlert: true },
      );
      showToast(res?.message || res?.msg || "平仓委托已提交");
      setCloseTarget(null);
      await loadUserData();
    } catch (e) {
      showToast(e?.message || "平仓失败");
    } finally {
      setCloseLoading(false);
    }
  };

  const fillBookPrice = (price) => {
    if (!price || price <= 0) return;
    setOrderType("limit");
    setPrice(fmt(price, contract.pricePrecision));
    setPriceTouched(true);
  };

  const renderBookRow = (row, side) => {
    if (!row) {
      return <div className="h-full w-full" />;
    }
    const isAsk = side === "ask";
    return (
      <button
        type="button"
        onClick={() => fillBookPrice(row.price)}
        className={`relative grid h-full w-full grid-cols-3 items-center overflow-hidden rounded-sm px-2 text-left transition ${isAsk ? "hover:bg-red-500/10" : "hover:bg-green-500/10"}`}
        title="点击填入限价价格"
      >
        <span
          className={`absolute right-0 top-0 h-full rounded-sm ${isAsk ? "bg-red-500/20" : "bg-green-500/20"}`}
          style={{
            width: `${row.percent}%`,
            minWidth: row.amount > 0 ? "3px" : 0,
          }}
        />
        <span
          className={`relative z-10 text-left tabular-nums ${isAsk ? "text-red-400" : "text-green-400"}`}
        >
          {fmt(row.price, contract.pricePrecision)}
        </span>
        <span className="relative z-10 text-center tabular-nums text-slate-300">
          {fmt(row.amount, contract.amountPrecision)}
        </span>
        <span className="relative z-10 text-right tabular-nums text-slate-500">
          {fmt(row.total, contract.amountPrecision)}
        </span>
      </button>
    );
  };

  const getContractBySymbol = (targetSymbol) => {
    return contracts.find((item) => item.symbol === targetSymbol) || contract;
  };

  const fmtPriceBySymbol = (targetSymbol, value) => {
    const meta = getContractBySymbol(targetSymbol);
    return fmt(value, meta.pricePrecision ?? contract.pricePrecision);
  };

  const fmtAmountBySymbol = (targetSymbol, value) => {
    const meta = getContractBySymbol(targetSymbol);
    return fmt(value, meta.amountPrecision ?? contract.amountPrecision);
  };

  const positionRoe = (position) => {
    const margin = num(position.margin);
    if (margin <= 0) return 0;
    return (calcPositionPnl(position) / margin) * 100;
  };

  const calcPositionPnl = (position) => {
    const mark = num(
      liveMarkPriceBySymbol(position.symbol) || position.markPrice,
    );
    const entry = num(position.entryPrice);
    const amountValue = num(position.amount);
    if (mark <= 0 || entry <= 0 || amountValue <= 0) {
      return num(position.unrealizedPnl);
    }
    return position.side === "short"
      ? (entry - mark) * amountValue
      : (mark - entry) * amountValue;
  };

  const liveMarkPriceBySymbol = (positionSymbol) => {
    if (!positionSymbol || positionSymbol === symbol) {
      return priceInfo.markPrice || priceInfo.lastPrice;
    }
    return 0;
  };

  const liquidationDistance = (position) => {
    const mark = num(liveMarkPriceBySymbol(position.symbol) || position.markPrice);
    const liq = num(position.liquidationPrice);
    if (mark <= 0 || liq <= 0) return 0;
    return (Math.abs(mark - liq) / mark) * 100;
  };

  const orderTypeText = (type) => {
    const value = String(type || "").toLowerCase();
    if (value === "market") return "市价";
    if (value === "limit") return "限价";
    return type || "-";
  };

  const statusText = (status) => {
    const value = String(status || "").toLowerCase();
    const map = {
      open: "委托中",
      pending: "委托中",
      new: "委托中",
      "0": "委托中",
      partial: "部分成交",
      partially_filled: "部分成交",
      "1": "部分成交",
      filled: "已成交",
      done: "已成交",
      completed: "已成交",
      "2": "已成交",
      cancelled: "已撤销",
      canceled: "已撤销",
      "3": "已撤销",
      rejected: "已拒绝",
      expired: "已过期",
    };
    return map[value] || status || "-";
  };

  const statusClass = (status) => {
    const value = String(status || "").toLowerCase();
    if (["filled", "done", "completed", "2"].includes(value))
      return "border-green-500/25 bg-green-500/10 text-green-300";
    if (["cancelled", "canceled", "expired", "3"].includes(value))
      return "border-slate-500/20 bg-slate-500/10 text-slate-400";
    if (["rejected"].includes(value))
      return "border-red-500/25 bg-red-500/10 text-red-300";
    if (["partial", "partially_filled", "1"].includes(value))
      return "border-yellow-500/25 bg-yellow-500/10 text-yellow-300";
    return "border-sky-500/25 bg-sky-500/10 text-sky-300";
  };

  const EmptyState = ({ title, desc }) => (
    <div className="flex h-full min-h-0 flex-1 flex-col items-center justify-center px-4 text-center">
      <div className="text-sm font-medium text-slate-400">{title}</div>
      {desc && <div className="mt-1 text-xs text-slate-600">{desc}</div>}
    </div>
  );

  const SideBadge = ({ side, reduceOnly }) => {
    const isShort = side === "short";
    return (
      <span
        className={`inline-flex items-center rounded-md border px-2 py-1 text-xs font-semibold ${isShort ? "border-red-500/25 bg-red-500/10 text-red-300" : "border-green-500/25 bg-green-500/10 text-green-300"}`}
      >
        {sideText(side, reduceOnly)}
      </span>
    );
  };

  const ValueStack = ({
    main,
    sub,
    mainClass = "text-slate-100",
    subClass = "text-slate-500",
  }) => (
    <div className="min-w-0 leading-[18px]">
      <div className={`truncate font-medium ${mainClass}`}>{main}</div>
      {sub !== undefined && sub !== null && sub !== "" && (
        <div className={`truncate text-[11px] ${subClass}`}>{sub}</div>
      )}
    </div>
  );

  const renderRows = (rows, type) => {
    const isOpenTab = type === "open";
    if (!rows.length) {
      return (
        <tr>
          <td colSpan={isOpenTab ? 8 : 7}>
            <EmptyState
              title={
                !isLoggedIn
                  ? type === "open"
                    ? "登录后查看当前委托"
                    : "登录后查看历史委托"
                  : type === "open"
                    ? "暂无当前委托"
                    : "暂无历史委托"
              }
              desc={
                !isLoggedIn
                  ? type === "open"
                    ? "登录后可查看当前委托并进行撤单操作。"
                    : "登录后可查看成交、撤销和历史委托记录。"
                  : type === "open"
                    ? "提交限价单后会显示在这里，可快速撤单。"
                    : "成交、撤销、拒绝的订单会沉淀到这里。"
              }
            />
          </td>
        </tr>
      );
    }
    return rows.map((item) => {
      const meta = getContractBySymbol(item.symbol);
      const filledRate =
        item.amount > 0 ? Math.min(100, (item.filled / item.amount) * 100) : 0;
      const value = (item.price || 0) * (item.amount || 0);
      return (
        <tr
          key={`${type}-${item.id}`}
          className="border-b border-[#243244]/60 tabular-nums transition hover:bg-white/[0.03]"
        >
          <td className="w-[16%] px-2 py-1.5 text-left">
            <div className="flex min-w-0 items-center gap-2">
              <span
                className="truncate font-semibold text-slate-100"
                title={item.symbol}
              >
                {item.symbol || "-"}
              </span>
              <span
                className={`shrink-0 rounded-md border px-1.5 py-0.5 text-[11px] font-semibold ${item.side === "short" ? "border-red-500/25 bg-red-500/10 text-red-300" : "border-green-500/25 bg-green-500/10 text-green-300"}`}
              >
                {sideText(item.side, item.reduceOnly)}
              </span>
            </div>
          </td>
          <td className="w-[10%] px-2 py-1.5 text-center">
            <span className="text-slate-200">
              {orderTypeText(item.type)} · {item.leverage || 1}x
            </span>
          </td>
          <td
            className="w-[13%] px-2 py-1.5 text-center text-slate-200"
            title={
              value > 0
                ? `委托价值 ${fmt(value, 2)} ${meta.quoteCoin || contract.quoteCoin}`
                : undefined
            }
          >
            {item.type === "market"
              ? "市价"
              : fmtPriceBySymbol(item.symbol, item.price)}
          </td>
          <td className="w-[12%] px-2 py-1.5 text-center text-slate-200">
            {fmtAmountBySymbol(item.symbol, item.amount)}{" "}
            <span className="text-[11px] text-slate-500">
              {meta.baseCoin || contract.baseCoin}
            </span>
          </td>
          <td className="w-[17%] px-2 py-1.5 text-center">
            <div
              className="mx-auto flex h-5 max-w-[168px] items-center justify-center gap-2 overflow-hidden"
              title={`${fmtAmountBySymbol(item.symbol, item.filled)} / ${fmtAmountBySymbol(item.symbol, item.amount)} (${fmt(filledRate, 2)}%)`}
            >
              <span className="min-w-0 truncate font-mono text-[12px] leading-none text-slate-200">
                {fmtAmountBySymbol(item.symbol, item.filled)}
                <span className="mx-1 text-slate-600">/</span>
                <span className="text-slate-500">
                  {fmtAmountBySymbol(item.symbol, item.amount)}
                </span>
              </span>
              <span
                className={`shrink-0 font-mono text-[11px] leading-none ${
                  filledRate >= 100
                    ? "text-emerald-300/90"
                    : filledRate > 0
                      ? "text-amber-300/90"
                      : "text-slate-500"
                }`}
              >
                {fmt(filledRate, 0)}%
              </span>
            </div>
          </td>
          <td className="w-[10%] px-2 py-1.5 text-center">
            <span
              className={`inline-flex h-6 min-w-[64px] items-center justify-center rounded-lg border px-2 text-xs ${statusClass(item.status)}`}
            >
              {statusText(item.status)}
            </span>
          </td>
          <td className="w-[14%] px-2 py-1.5 text-center text-xs text-slate-400">
            <div>{formatTime(item.time, true, true)}</div>
            {isOpenTab && (
              <div className="mt-0.5 text-[11px] text-slate-500">
                {formatRelativeTime(item.time)}
              </div>
            )}
          </td>
          {isOpenTab && (
            <td className="w-[8%] px-2 py-1.5 text-center">
              <button
                type="button"
                onClick={() => cancelOrder(item.id)}
                className="inline-flex h-6 min-w-[56px] items-center justify-center rounded-lg border border-red-500/30 bg-red-500/10 px-2 text-xs font-medium text-red-300 transition hover:border-red-400/60 hover:bg-red-500/20 hover:text-red-100 active:scale-[0.98]"
              >
                撤单
              </button>
            </td>
          )}
        </tr>
      );
    });
  };

  return (
    <div className="h-full min-h-0 w-full bg-[#0F1118] text-slate-100">
      {toast && (
        <div className="fixed left-1/2 top-6 z-[9999] flex min-w-[300px] max-w-[520px] -translate-x-1/2 items-center gap-3 rounded-xl border border-sky-400/30 bg-slate-950/95 px-4 py-3 text-sm text-sky-50 shadow-[0_18px_60px_rgba(0,0,0,.45)] backdrop-blur">
          <span
            className={`inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-full ${toast.type === "success" ? "bg-green-500/20 text-green-300" : toast.type === "error" ? "bg-red-500/20 text-red-300" : "bg-sky-500/20 text-sky-300"}`}
          >
            {toast.type === "success" ? (
              <FiCheckCircle className="h-4 w-4" />
            ) : (
              <FiAlertTriangle className="h-4 w-4" />
            )}
          </span>
          <span className="min-w-0 flex-1 whitespace-normal break-words font-medium">
            {toast.text}
          </span>
          <button
            type="button"
            onClick={() => setToast(null)}
            className="shrink-0 text-slate-500 transition hover:text-white"
          >
            ×
          </button>
        </div>
      )}

      <div className="flex h-full min-h-0 flex-col p-2">
        <section className="mb-2 flex h-[82px] flex-shrink-0 items-center gap-3 overflow-hidden rounded-xl border border-[#243244] bg-[#151d2f] px-4 py-3">
          <select
            value={symbol}
            onChange={(e) => setSymbol(e.target.value)}
            className="w-[210px] flex-shrink-0 rounded-lg border border-[#2d3548] bg-[#0d1422] px-4 py-2.5 text-lg font-semibold text-white outline-none transition-colors focus:border-green-400 focus:ring-1 focus:ring-green-400/35"
          >
            {contracts.map((item) => (
              <option key={item.symbol} value={item.symbol}>
                {item.name}
              </option>
            ))}
          </select>
          <div className="w-[150px] flex-shrink-0">
            <div className="flex items-center gap-1.5">
              <span className="text-xl font-bold text-white">
                {fmt(
                  priceInfo.lastPrice || priceInfo.markPrice,
                  contract.pricePrecision,
                )}
              </span>
              <Tip>
                最新价：当前合约最近一笔成交价格，会随实时成交推送变化。
              </Tip>
            </div>
            <div
              className={`${num(priceInfo.changeRate) >= 0 ? "text-green-400" : "text-red-400"} text-sm`}
            >
              {pct(priceInfo.changeRate || 0)}
            </div>
          </div>
          <MiniStat
            label="标记价格"
            value={fmt(
              priceInfo.markPrice || priceInfo.lastPrice,
              contract.pricePrecision,
            )}
            tip={
              <Tip>
                <span className="block">
                  标记价格用于盈亏、强平和止盈止损触发，真实交易所通常由指数价格加资金费率基差计算。
                </span>
                <TipFormula>
                  标记价 ≈ 指数价 + 资金费率基差
                </TipFormula>
              </Tip>
            }
          />
          <MiniStat
            label="指数价格"
            value={fmt(
              priceInfo.indexPrice || priceInfo.lastPrice,
              contract.pricePrecision,
            )}
            tip={
              <Tip>
                <span className="block">
                  指数价格代表外部市场综合价格，通常来自多个主流交易所的现货价格加权平均。
                </span>
                <TipFormula>
                  指数价 = Σ(交易所价格 × 权重)
                </TipFormula>
              </Tip>
            }
          />
          <MiniStat
            label="资金费率"
            value={pct(fundingRate)}
            sub="周期结算"
            tip={
              <Tip>
                <span className="block">
                  资金费率用于让永续合约价格贴近指数价格，多空双方按费率互相支付。
                </span>
                <TipFormula>
                  资金费用 = 仓位名义价值 × 资金费率
                </TipFormula>
              </Tip>
            }
          />
          <MiniStat
            label="24H最高"
            value={fmt(
              priceInfo.high24h || priceInfo.high,
              contract.pricePrecision,
            )}
          />
          <MiniStat
            label="24H最低"
            value={fmt(
              priceInfo.low24h || priceInfo.low,
              contract.pricePrecision,
            )}
          />
          <MiniStat
            label="24H成交量"
            value={compact(priceInfo.volume24h || priceInfo.volume)}
          />
          <MiniStat
            label="24H成交额"
            value={`${compact(priceInfo.turnover24h || priceInfo.amount)} USDT`}
          />
          <div className="flex flex-shrink-0 flex-col rounded-lg bg-[#0d1422] px-3 py-2">
            <div className="flex items-center justify-between gap-3 whitespace-nowrap text-xs text-slate-500">
              <span className="flex items-center gap-1">
                买一 / 卖一
                <Tip>
                  <span className="block">
                    买一是订单簿里最高买入挂单价，卖一是最低卖出挂单价。
                  </span>
                  <TipFormula>价差 = 卖一 - 买一</TipFormula>
                </Tip>
              </span>
              <span className="text-[10px]">
                价差{" "}
                {fmt(
                  Math.max(
                    0,
                    num(book.asks[0]?.price) - num(book.bids[0]?.price),
                  ),
                  contract.pricePrecision,
                )}
              </span>
            </div>
            <div className="mt-1 flex items-baseline gap-1 whitespace-nowrap text-sm font-semibold">
              <span className="text-green-400">
                {fmt(book.bids[0]?.price, contract.pricePrecision)}
              </span>
              <span className="text-slate-600">/</span>
              <span className="text-red-400">
                {fmt(book.asks[0]?.price, contract.pricePrecision)}
              </span>
            </div>
          </div>
        </section>

        <main className="grid min-h-0 flex-1 grid-cols-1 gap-2 overflow-hidden xl:grid-cols-12">
          <section className="min-h-0 min-w-0 xl:col-span-7">
            <div className="grid h-full min-h-0 grid-rows-[minmax(0,1fr)_250px] gap-2">
              <div className="flex min-h-0 flex-col overflow-hidden rounded-xl border border-[#243244] bg-[#151d2f]">
                <div className="flex h-12 flex-shrink-0 items-center gap-3 border-b border-[#243244] px-4">
                  <div className="flex gap-2">
                    {PERIODS.map((item) => (
                      <button
                        key={item.key}
                        onClick={() => setPeriod(item.key)}
                        className={`rounded-lg px-3 py-1.5 text-xs ${period === item.key ? "bg-green-500/10 text-green-400" : "text-slate-400 hover:bg-[#0d1422]"}`}
                      >
                        {item.label}
                      </button>
                    ))}
                  </div>
                  {activeKline && (
                    <div className="ml-auto flex min-w-0 items-center justify-end overflow-hidden border-l border-[#243244] pl-3 text-xs">
                      <span className="mr-3 shrink-0 text-slate-400">
                        {formatTime(activeKline.time, true)}
                      </span>
                      <div className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1 leading-4">
                        {[
                          [
                            "开",
                            fmt(activeKline.open, contract.pricePrecision),
                          ],
                          [
                            "高",
                            fmt(activeKline.high, contract.pricePrecision),
                          ],
                          ["低", fmt(activeKline.low, contract.pricePrecision)],
                          [
                            "收",
                            fmt(activeKline.close, contract.pricePrecision),
                          ],
                          [
                            "量",
                            fmt(activeKline.volume, contract.amountPrecision),
                          ],
                        ].map(([label, value]) => {
                          const up = activeKline.close >= activeKline.open;
                          const valueClass =
                            label === "量"
                              ? "text-slate-200"
                              : up
                                ? "text-green-300"
                                : "text-red-300";
                          return (
                            <span
                              key={label}
                              className="whitespace-nowrap text-slate-500"
                            >
                              {label}
                              <span className={`ml-1 ${valueClass}`}>
                                {value}
                              </span>
                            </span>
                          );
                        })}
                      </div>
                    </div>
                  )}
                </div>
                <div ref={chartBoxRef} className="min-h-0 w-full flex-1" />
              </div>

              <div className="min-h-0 flex flex-col overflow-hidden rounded-xl border border-[#243244] bg-[#151d2f] shadow-[0_18px_50px_rgba(0,0,0,.16)]">
                <div className="flex h-12 flex-shrink-0 items-center justify-between border-b border-[#243244] px-4">
                  <div className="flex h-full items-center gap-1">
                    {[
                      ["positions", "持仓", positions.length],
                      ["open", "当前委托", openOrders.length],
                      ["history", "历史委托", historyOrders.length],
                    ].map(([key, label, count]) => {
                      const active = tab === key;
                      const hasCount = Number(count) > 0;
                      return (
                        <button
                          key={key}
                          type="button"
                          onClick={() => setTab(key)}
                          className={`relative flex h-full items-center gap-2 px-3 text-sm transition ${active ? "font-semibold text-green-300" : "text-slate-400 hover:text-slate-200"}`}
                        >
                          <span>{label}</span>
                          <span
                            className={`rounded-md px-1.5 py-0.5 text-[11px] ${
                              active
                                ? "bg-green-500/15 text-green-200"
                                : hasCount
                                  ? "bg-amber-500/15 text-amber-200"
                                  : "bg-[#0d1422] text-slate-500"
                            }`}
                          >
                            {count}
                          </span>
                          {active && (
                            <span className="absolute bottom-0 left-2 right-2 h-0.5 rounded-full bg-green-400" />
                          )}
                        </button>
                      );
                    })}
                  </div>
                  <div className="hidden items-center gap-4 text-xs text-slate-500 2xl:flex">
                    {tab === "positions" && (
                      <span className="inline-flex items-center gap-1.5 border-r border-[#243244] pr-4 text-green-300">
                        <FiArrowRightCircle className="h-3.5 w-3.5 shrink-0" />
                        <span>单向持仓</span>
                        <Tip>
                          单向持仓：同一合约只保留一个净仓位方向。反向下单会优先减少或平掉已有仓位，超过部分才会反向开仓。
                        </Tip>
                      </span>
                    )}
                    <span>
                      可用保证金{" "}
                      <b className="ml-1 font-semibold text-slate-300">
                        {fmt(availableMargin, 2)} {settleCoin}
                      </b>
                    </span>
                    <span>
                      标记价{" "}
                      <b className="ml-1 font-semibold text-slate-300">
                        {fmt(
                          priceInfo.markPrice || priceInfo.lastPrice,
                          contract.pricePrecision,
                        )}
                      </b>
                    </span>
                  </div>
                </div>

                {tab === "positions" ? (
                  positions.length ? (
                    <div className="min-h-0 min-w-0 flex-1 overflow-auto">
                      <table className="w-full table-fixed text-sm">
                      <thead className="sticky top-0 z-10 bg-[#151d2f] text-xs font-medium text-slate-400 shadow-[0_1px_0_0_#243244]">
                        <tr>
                          <th className="w-[15%] px-2 py-2.5 text-left">
                            <InfoLabel label="合约 / 方向">
                              当前持仓所属的合约，以及该仓位是多仓还是空仓。多仓看涨，空仓看跌。
                            </InfoLabel>
                          </th>
                          <th className="w-[13%] px-2 py-2.5 text-center">
                            <InfoLabel label="持仓数量">
                              当前还没有平掉的合约数量，下方展示估算名义价值。
                            </InfoLabel>
                          </th>
                          <th className="w-[16%] px-2 py-2.5 text-center">
                            <InfoLabel
                              label="开仓 / 标记"
                              formula="标记价通常用于浮动盈亏和强平判断，不等于最新成交价。"
                            >
                              开仓均价是实际建仓平均价格；标记价格用于计算未实现盈亏和强平风险。
                            </InfoLabel>
                          </th>
                          <th className="w-[14%] px-2 py-2.5 text-center">
                            <InfoLabel
                              label="保证金 / 杠杆"
                              formula="保证金率 = 保证金 / 仓位名义价值 × 100%"
                            >
                              保证金是当前仓位占用的资金；杠杆表示用较少保证金控制更大名义仓位。
                            </InfoLabel>
                          </th>
                          <th className="w-[16%] px-2 py-2.5 text-center">
                            <InfoLabel
                              label="强平风险"
                              formula="距离 = |标记价 - 强平价| / 标记价 × 100%"
                            >
                              强平价是保证金不足时系统可能强制平仓的价格；距离越小风险越高。
                            </InfoLabel>
                          </th>
                          <th className="w-[14%] px-2 py-2.5 text-center">
                            <InfoLabel
                              label="盈亏 / ROE"
                              formula="ROE = 未实现盈亏 / 仓位保证金 × 100%"
                            >
                              未实现盈亏是按照标记价格估算的浮动盈亏；ROE
                              是相对保证金的收益率。
                            </InfoLabel>
                          </th>
                          <th className="w-[12%] px-2 py-2.5 text-center">
                            <InfoLabel label="操作">
                              对当前持仓执行平仓操作。
                            </InfoLabel>
                          </th>
                        </tr>
                      </thead>
                      <tbody>
                        {positions.map((p) => {
                            const meta = getContractBySymbol(p.symbol);
                            const isShort = p.side === "short";
                            const livePnl = calcPositionPnl(p);
                            const pnlUp = livePnl >= 0;
                            const roe = positionRoe(p);
                            const liqDistance = liquidationDistance(p);
                            const quoteCoin = meta.quoteCoin || contract.quoteCoin;
                            const baseCoin = meta.baseCoin || contract.baseCoin;
                            const markPrice =
                              liveMarkPriceBySymbol(p.symbol) || p.markPrice;
                            const notional = num(p.entryPrice) * num(p.amount);
                            const hasLiqPrice = num(p.liquidationPrice) > 0;
                            const riskTone =
                              hasLiqPrice && liqDistance < 8
                                ? "red"
                                : hasLiqPrice && liqDistance < 20
                                  ? "yellow"
                                  : "green";
                            return (
                              <tr
                                key={p.id}
                                className="border-b border-[#243244]/60 tabular-nums transition hover:bg-white/[0.03]"
                              >
                                <td className="w-[15%] px-2 py-2 text-left">
                                  <div className="flex min-w-0 items-center gap-2">
                                    <span
                                      className="truncate font-semibold text-slate-100"
                                      title={p.symbol}
                                    >
                                      {p.symbol}
                                    </span>
                                    <span
                                      className={`shrink-0 rounded-md border px-2 py-0.5 text-[11px] font-semibold ${isShort ? "border-red-500/25 bg-red-500/10 text-red-300" : "border-green-500/25 bg-green-500/10 text-green-300"}`}
                                    >
                                      {isShort ? "空仓" : "多仓"}
                                    </span>
                                  </div>
                                  <div className="mt-0.5 truncate text-[11px] text-slate-500">
                                    逐仓 · {baseCoin}/{quoteCoin}
                                  </div>
                                </td>
                                <td className="w-[13%] px-2 py-2 text-center">
                                  <div className="font-medium text-slate-200">
                                    {fmtAmountBySymbol(p.symbol, p.amount)}{" "}
                                    {baseCoin}
                                  </div>
                                  <div className="mt-0.5 text-[11px] text-slate-500">
                                    ≈ {fmt(notional, 2)} {quoteCoin}
                                  </div>
                                </td>
                                <td className="w-[16%] px-2 py-2 text-center">
                                  <div className="font-medium text-slate-200">
                                    {fmtPriceBySymbol(p.symbol, p.entryPrice)}
                                  </div>
                                  <div className="mt-0.5 text-[11px] text-slate-500">
                                    标记 {fmtPriceBySymbol(p.symbol, markPrice)}
                                  </div>
                                </td>
                                <td className="w-[14%] px-2 py-2 text-center">
                                  <div className="font-medium text-slate-200">
                                    {fmt(p.margin, 2)} {quoteCoin}
                                  </div>
                                  <div className="mt-0.5 text-[11px] text-slate-500">
                                    {p.leverage}x ·{" "}
                                    {fmt(p.marginRate * 100, 2)}%
                                  </div>
                                </td>
                                <td className="w-[16%] px-2 py-2 text-center">
                                  <div
                                    className={`font-medium ${
                                      riskTone === "red"
                                        ? "text-red-300"
                                        : riskTone === "yellow"
                                          ? "text-yellow-300"
                                          : "text-green-300"
                                    }`}
                                  >
                                    {hasLiqPrice
                                      ? fmtPriceBySymbol(
                                          p.symbol,
                                          p.liquidationPrice,
                                        )
                                      : "无"}
                                  </div>
                                  <div className="mt-0.5 text-[11px] text-slate-500">
                                    {hasLiqPrice
                                      ? `距离 ${fmt(liqDistance, 2)}%`
                                      : "低风险"}
                                  </div>
                                  <div className="mx-auto mt-0.5 h-1 w-24 overflow-hidden rounded-full bg-[#243244]">
                                    <div
                                      className={`h-full rounded-full ${
                                        riskTone === "red"
                                          ? "bg-red-400/80"
                                          : riskTone === "yellow"
                                            ? "bg-yellow-300/80"
                                            : "bg-green-400/70"
                                      }`}
                                      style={{
                                        width: hasLiqPrice
                                          ? `${Math.max(8, Math.min(100, liqDistance))}%`
                                          : "100%",
                                      }}
                                    />
                                  </div>
                                </td>
                                <td className="w-[14%] px-2 py-2 text-center">
                                  <div
                                    className={`font-semibold ${pnlUp ? "text-green-400" : "text-red-400"}`}
                                  >
                                    {pnlUp ? "+" : ""}
                                    {fmt(livePnl, 2)} {quoteCoin}
                                  </div>
                                  <div
                                    className={`mt-0.5 text-[11px] ${roe >= 0 ? "text-green-500/80" : "text-red-500/80"}`}
                                  >
                                    ROE {roe >= 0 ? "+" : ""}
                                    {fmt(roe, 2)}%
                                  </div>
                                  <div className="mx-auto mt-0.5 h-1 w-24 overflow-hidden rounded-full bg-[#243244]">
                                    <div
                                      className={`${roe >= 0 ? "bg-green-400/80" : "bg-red-400/80"} h-full rounded-full`}
                                      style={{
                                        width: `${Math.min(100, Math.abs(roe))}%`,
                                      }}
                                    />
                                  </div>
                                </td>
                                <td className="w-[12%] px-2 py-2 text-center">
                                  <button
                                    type="button"
                                    onClick={() => openCloseModal(p)}
                                    className="inline-flex h-7 min-w-[64px] items-center justify-center rounded-lg border border-red-500/30 bg-red-500/10 px-2.5 text-xs font-medium text-red-300 transition hover:border-red-400/60 hover:bg-red-500/20 hover:text-red-100 active:scale-[0.98]"
                                  >
                                    平仓
                                  </button>
                                </td>
                              </tr>
                            );
                          })}
                      </tbody>
                      </table>
                    </div>
                  ) : (
                    <EmptyState
                      title={isLoggedIn ? "暂无持仓" : "登录后查看持仓"}
                      desc={
                        isLoggedIn
                          ? "开仓成交后，仓位会出现在这里。"
                          : "登录后可查看持仓、盈亏和强平风险。"
                      }
                    />
                  )
                ) : (
                  activePerpetualOrders.length ? (
                    <div className="min-h-0 min-w-0 flex-1 overflow-auto">
                      <table className="w-full table-fixed text-sm">
                      <thead className="sticky top-0 z-10 bg-[#151d2f] text-xs font-medium text-slate-400 shadow-[0_1px_0_0_#243244]">
                        <tr>
                          <th className="w-[16%] px-2 py-2.5 text-left">
                            <InfoLabel label="合约 / 方向">
                              当前委托所属交易合约，以及开多、开空、平多、平空方向。平多/平空来自只减仓委托，只会减少已有仓位，不会反向开新仓。
                            </InfoLabel>
                          </th>
                          <th className="w-[10%] px-2 py-2.5 text-center">
                            <InfoLabel label="类型 / 杠杆">
                              限价单按指定价格成交；市价单按当前盘口尽快成交。
                            </InfoLabel>
                          </th>
                          <th className="w-[13%] px-2 py-2.5 text-center">
                            <InfoLabel
                              label="价格"
                              formula="委托价值 ≈ 委托价格 × 委托数量"
                            >
                              限价单展示挂单价格；市价单展示为市价。下方展示估算委托价值。
                            </InfoLabel>
                          </th>
                          <th className="w-[12%] px-2 py-2.5 text-center">
                            <InfoLabel label="数量">
                              委托下单数量。
                            </InfoLabel>
                          </th>
                          <th className="w-[17%] px-2 py-2.5 text-center">
                            <InfoLabel
                              label="成交数量"
                              formula="成交进度 = 已成交数量 / 委托数量 × 100%"
                            >
                              已经撮合成功的数量和成交进度。
                            </InfoLabel>
                          </th>
                          <th className="w-[10%] px-2 py-2.5 text-center">
                            <InfoLabel label="状态">
                              委托当前状态。
                            </InfoLabel>
                          </th>
                          <th className="w-[14%] px-2 py-2.5 text-center">
                            <InfoLabel label="时间">
                              委托创建或更新的时间。
                            </InfoLabel>
                          </th>
                          {tab === "open" && (
                            <th className="w-[8%] px-2 py-2.5 text-center">
                              <InfoLabel label="操作">
                                当前委托可以撤单。
                              </InfoLabel>
                            </th>
                          )}
                        </tr>
                      </thead>
                      <tbody>
                        {renderRows(activePerpetualOrders, tab)}
                      </tbody>
                      </table>
                    </div>
                  ) : (
                    <EmptyState
                      title={
                        !isLoggedIn
                          ? tab === "open"
                            ? "登录后查看当前委托"
                            : "登录后查看历史委托"
                          : tab === "open"
                            ? "暂无当前委托"
                            : "暂无历史委托"
                      }
                      desc={
                        !isLoggedIn
                          ? tab === "open"
                            ? "登录后可查看当前委托并进行撤单操作。"
                            : "登录后可查看成交、撤销和历史委托记录。"
                          : tab === "open"
                            ? "提交限价单后会显示在这里，可快速撤单。"
                            : "成交、撤销、拒绝的订单会沉淀到这里。"
                      }
                    />
                  )
                )}
              </div>
            </div>
          </section>

          <aside className="min-h-0 min-w-0 xl:col-span-2">
            <div className="grid h-full min-h-0 grid-rows-[minmax(0,1fr)_250px] gap-2">
              <div className="min-h-0 flex flex-col overflow-hidden rounded-xl border border-[#243244] bg-[#151d2f]">
                <div className="flex h-12 flex-shrink-0 items-center justify-between border-b border-[#243244] px-4">
                  <h3 className="inline-flex items-center gap-1 text-sm font-semibold">
                    订单簿
                    <Tip>
                      订单簿展示当前合约买卖双方正在等待成交的限价委托，卖单在上、买单在下，中间显示最新成交价。
                    </Tip>
                  </h3>
                  <span className="text-xs text-slate-500">16档</span>
                </div>
                <div className="grid flex-shrink-0 grid-cols-3 px-2 py-1.5 text-xs text-slate-500">
                  <div className="flex items-center justify-start gap-1 whitespace-nowrap">
                    价格({contract.quoteCoin})
                    <Tip>
                      盘口价格：当前买卖双方挂出的限价价格，点击某一档可带入下单价格。
                    </Tip>
                  </div>
                  <div className="flex items-center justify-center gap-1 whitespace-nowrap">
                    数量({contract.baseCoin})
                    <Tip>数量：该价格档位上等待成交的合约数量。</Tip>
                  </div>
                  <div className="flex items-center justify-center gap-1 whitespace-nowrap">
                    累计
                    <Tip>
                      <span className="block">
                        累计：从当前展示方向向下累加挂单数量。
                      </span>
                      <TipFormula>
                        深度条百分比 = 当前行累计 / 本侧最大累计 × 100%
                      </TipFormula>
                    </Tip>
                  </div>
                </div>
                <div className="flex min-h-0 flex-1 flex-col overflow-hidden px-2 text-xs">
                  {/* 卖单：始终8行，flex-1均分，空行在顶（unshift），最优卖价靠近中间 */}
                  <div className="flex min-h-0 flex-1 flex-col overflow-hidden">
                    {askRows.map((row, index) => (
                      <div key={`ask-${index}`} className="min-h-0 flex-1">
                        {renderBookRow(row, "ask")}
                      </div>
                    ))}
                  </div>
                  {/* 中间最新价 */}
                  <div className="my-0.5 flex flex-shrink-0 items-center justify-center rounded-md border border-[#243244] bg-[#0d1422] px-2 py-1 text-center">
                    <div className="flex items-center justify-center">
                      <span
                        className={`text-base font-semibold ${num(priceInfo.changeRate) >= 0 ? "text-green-400" : "text-red-400"}`}
                      >
                        {fmt(
                          priceInfo.lastPrice || priceInfo.markPrice,
                          contract.pricePrecision,
                        )}
                      </span>
                      <span className="ml-2 inline-flex items-center gap-1 text-xs text-slate-500">
                        最新价
                        <Tip>
                          最新价：最近一笔实际成交价格，可能和买一、卖一不同。
                        </Tip>
                      </span>
                    </div>
                  </div>
                  {/* 买单：始终8行，flex-1均分，空行在底（push），最优买价靠近中间 */}
                  <div className="flex min-h-0 flex-1 flex-col overflow-hidden">
                    {bidRows.map((row, index) => (
                      <div key={`bid-${index}`} className="min-h-0 flex-1">
                        {renderBookRow(row, "bid")}
                      </div>
                    ))}
                  </div>
                </div>
              </div>

              <div className="min-h-0 overflow-hidden rounded-xl border border-[#243244] bg-[#151d2f]">
                <div className="flex h-12 items-center border-b border-[#243244] px-4">
                  <h3 className="inline-flex items-center gap-1 text-sm font-semibold">
                    最新成交
                    <Tip>
                      最新成交展示当前合约已经撮合成功的最近成交记录，会随实时成交推送更新。
                    </Tip>
                  </h3>
                </div>
                <div className="grid grid-cols-3 px-2 py-1.5 text-xs text-slate-500">
                  <div className="flex items-center justify-center gap-1">
                    时间
                    <Tip>成交时间：该笔成交发生的本地时间。</Tip>
                  </div>
                  <div className="flex items-center justify-center gap-1">
                    价格
                    <Tip>成交价格：买卖双方实际撮合成交的价格。</Tip>
                  </div>
                  <div className="flex items-center justify-center gap-1">
                    数量
                    <Tip>成交数量：该笔成交的合约数量。</Tip>
                  </div>
                </div>
                <div className="h-[calc(100%-72px)] overflow-y-auto px-2 text-xs">
                  {trades.length > 0 ? (
                    trades.slice(0, 15).map((item) => (
                      <div
                        key={item.id}
                        className="grid grid-cols-3 items-center py-1.5"
                      >
                        <div className="text-center tabular-nums text-slate-500">
                          {formatTime(item.time, false, true)}
                        </div>
                        <div
                          className={`text-center tabular-nums ${item.side === "sell" ? "text-red-400" : "text-green-400"}`}
                        >
                          {fmt(item.price, contract.pricePrecision)}
                        </div>
                        <div className="text-center tabular-nums text-slate-300">
                          {fmt(item.amount, contract.amountPrecision)}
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
          </aside>

          <aside className="flex min-h-0 flex-col overflow-hidden rounded-xl border border-[#243244] bg-[#151d2f] xl:col-span-3">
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
            <div className="flex min-h-0 flex-1 flex-col overflow-y-auto overscroll-contain px-3 py-2 text-xs">
              <div className="flex-shrink-0">
                <SectionTitle>账户状态</SectionTitle>
                <div className="rounded-lg border border-[#243244] bg-[#0d1422] px-3 py-1">
                  <div className="flex items-center justify-between">
                    <span className="text-slate-500">可用保证金</span>
                    <div className="flex items-center gap-2">
                      <span className="truncate text-sm font-semibold text-slate-100">
                        {fmt(availableMargin, 2)}
                        <span className="ml-1 text-xs font-normal text-slate-500">
                          USDT
                        </span>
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

              <div className="mt-1.5 flex-shrink-0">
                <SectionTitle>杠杆设置</SectionTitle>
                <div className="rounded-lg border border-[#243244] bg-[#0d1422] px-3 py-1">
                  <div className="flex items-center justify-between">
                    <span className="text-slate-400">当前倍数</span>
                    <span
                      className={
                        leverage >= 50
                          ? "font-semibold text-red-300"
                          : leverage >= 10
                            ? "font-semibold text-yellow-300"
                            : "font-semibold text-slate-300"
                      }
                    >
                      {leverage}x
                    </span>
                  </div>
                  <input
                    type="range"
                    min="1"
                    max="100"
                    value={leverage}
                    onChange={(e) => setLeverage(num(e.target.value, 1))}
                    className="mt-1 w-full accent-green-500"
                  />
                  <div className="mt-1 grid grid-cols-6 gap-1">
                    {LEVERAGE_PRESETS.map((item) => (
                      <button
                        key={item}
                        type="button"
                        onClick={() => setLeverage(item)}
                        className={`h-6 rounded-md border text-[11px] transition ${leverage === item ? "border-green-500/40 bg-green-500/15 text-green-300" : "border-[#243244] bg-[#111a2b] text-slate-400 hover:text-slate-200"}`}
                      >
                        {item}x
                      </button>
                    ))}
                  </div>
                  <p
                    className={`mt-1 truncate text-[11px] ${leverage >= 50 ? "text-red-300" : leverage >= 10 ? "text-yellow-300" : "text-slate-500"}`}
                  >
                    {leverage >= 50
                      ? "高杠杆：价格小幅反向波动也可能触发强平"
                      : leverage >= 10
                        ? "中高杠杆：注意控制仓位和止损位置"
                        : "低杠杆：保证金占用较高，强平风险更低"}
                  </p>
                </div>
              </div>

              <div className="mt-1.5 flex-shrink-0">
                <SectionTitle>委托信息</SectionTitle>
                <div className="grid grid-cols-2 gap-3">
                  <div className="text-slate-400">
                    <span className="flex items-center justify-between">
                      <InfoLabel
                        label="委托价格"
                        required
                        formula="限价单按该价格挂单；市价单按盘口最优价格成交。"
                      >
                        你希望订单成交的价格。限价单必须填写，市价单不需要填写。当前为单向持仓：同一合约只保留一个净方向，反向下单会优先减少或平掉已有仓位，超过部分再反向开仓。
                      </InfoLabel>
                      {errors.price && (
                        <span className="text-red-400">{errors.price}</span>
                      )}
                    </span>
                    <UnitInput
                      disabled={orderType === "market"}
                      value={orderType === "market" ? "最优市价" : price}
                      onChange={(next) => {
                          setPriceTouched(true);
                          setPrice(next);
                        }}
                      placeholder={fmt(
                        referenceOrderPrice,
                        contract.pricePrecision,
                      )}
                      unit={`${contract.quoteCoin}/${contract.baseCoin}`}
                    />
                  </div>
                  <div className="text-slate-400">
                    <span className="flex items-center justify-between">
                      <InfoLabel
                        label="数量"
                        required
                        formula="名义价值 = 委托价格 × 数量"
                      >
                        本次下单的合约数量，不能小于合约最小下单数量。
                      </InfoLabel>
                      <label className="inline-flex items-center gap-1 text-slate-500">
                        <input
                          type="checkbox"
                          checked={reduceOnly}
                          onChange={(e) => setReduceOnly(e.target.checked)}
                          className="accent-green-500"
                        />
                        <span>只减仓</span>
                        <Tip>
                          只减仓：订单只能减少或平掉已有仓位，不能增加仓位，也不能在平完后反向开仓。开多方向勾选后会提交平空，开空方向勾选后会提交平多。
                        </Tip>
                      </label>
                    </span>
                    <UnitInput
                      value={amount}
                      onChange={setAmount}
                      placeholder="请输入数量"
                      unit={contract.baseCoin}
                    />
                    {errors.amount && (
                      <span className="text-red-400">{errors.amount}</span>
                    )}
                  </div>
                </div>
              </div>

              <div className="mt-1.5 flex-shrink-0">
                <SectionTitle>止盈止损</SectionTitle>
                <div className="grid grid-cols-2 gap-3">
                  <div className="text-slate-400">
                    <span className="flex items-center justify-between">
                      <InfoLabel
                        label="止盈价"
                        formula="开多止盈价 > 开仓价；开空止盈价 < 开仓价。"
                      >
                        达到预期盈利位置时触发平仓的价格。
                      </InfoLabel>
                      <small className="text-slate-500">
                        {orderSide === "long" ? "高于开仓" : "低于开仓"}
                      </small>
                    </span>
                    <UnitInput
                      value={takeProfitPrice}
                      onChange={setTakeProfitPrice}
                      placeholder="可选"
                      unit={contract.quoteCoin}
                    />
                    {errors.takeProfitPrice && (
                      <span className="text-red-400">
                        {errors.takeProfitPrice}
                      </span>
                    )}
                  </div>
                  <div className="text-slate-400">
                    <span className="flex items-center justify-between">
                      <InfoLabel
                        label="止损价"
                        formula="开多止损价 < 开仓价；开空止损价 > 开仓价。"
                      >
                        达到亏损控制位置时触发平仓的价格。
                      </InfoLabel>
                      <small className="text-slate-500">
                        {orderSide === "long" ? "低于开仓" : "高于开仓"}
                      </small>
                    </span>
                    <UnitInput
                      value={stopLossPrice}
                      onChange={setStopLossPrice}
                      placeholder="可选"
                      unit={contract.quoteCoin}
                    />
                    {errors.stopLossPrice && (
                      <span className="text-red-400">
                        {errors.stopLossPrice}
                      </span>
                    )}
                  </div>
                </div>
              </div>

              <div className="mt-1.5 flex flex-shrink-0 flex-col">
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
                  <InfoLabel
                    label="下单测算"
                    formula="限价单按委托价测算；市价单按当前标记价 / 最新价测算。真实成交后以后端成交均价为准。"
                  >
                    根据当前输入的价格、数量和杠杆，计算本次委托的名义价值、所需保证金、手续费和提交后的可用保证金。市价单因成交价不确定，只能按当前行情测算。
                  </InfoLabel>
                </SectionTitle>
                <div
                  className="space-y-1.5"
                  title={
                    insufficient
                      ? "所需保证金 + 手续费测算 已超过可用保证金"
                      : ""
                  }
                >
                  <div className="grid grid-cols-2 gap-1.5">
                    <ResultCard
                      label="名义价值"
                      value={fmt(estimate.notional, 2)}
                      unit="USDT"
                      tip={
                        <Tip>
                          名义价值是这笔合约委托对应的仓位规模。
                          <TipFormula>
                            名义价值 = 下单价格 × 数量
                          </TipFormula>
                        </Tip>
                      }
                    />
                    <ResultCard
                      label="所需保证金"
                      value={fmt(estimate.margin, 2)}
                      unit="USDT"
                      tone={insufficient ? "danger" : "default"}
                      tip={
                        <Tip>
                          所需保证金是提交这笔委托需要冻结的保证金。
                          <TipFormula>
                            所需保证金 = 名义价值 / 杠杆倍数
                          </TipFormula>
                        </Tip>
                      }
                    />
                    <ResultCard
                      label="手续费"
                      value={fmt(estimate.fee, 2)}
                      unit="USDT"
                      tip={
                        <Tip>
                          按 taker 费率 0.04% 计算，用于下单前资金校验。
                          <TipFormula>
                            手续费 = 名义价值 × 0.04%
                          </TipFormula>
                        </Tip>
                      }
                    />
                    <ResultCard
                      label="提交后可用"
                      value={fmt(estimate.remain, 2)}
                      unit="USDT"
                      tone={estimate.remain < 0 ? "danger" : "success"}
                      tip={
                        <Tip>
                          提交后可用用于判断下单后账户还剩多少可用保证金。
                          <TipFormula>
                            提交后可用 = 当前可用保证金 - 所需保证金 - 手续费
                          </TipFormula>
                        </Tip>
                      }
                    />
                  </div>

                  <div className="grid grid-cols-3 gap-1 text-[11px]">
                    <div className={RISK_CARD_CLASS}>
                      <div className="flex items-center gap-1 truncate text-slate-500">
                        强平价参考
                        <Tip>
                          这是下单前的风险参考，不是最终强平价。成交后后台会按成交均价、保证金、维持保证金率和仓位变化重新计算真实强平价。
                          <TipFormula>
                            多仓估算 = 开仓价 × (1 - (1 - 维持保证金率) / 杠杆)；空仓估算 = 开仓价 × (1 + (1 - 维持保证金率) / 杠杆)
                          </TipFormula>
                        </Tip>
                      </div>
                      <div className="mt-0.5 truncate text-right font-semibold text-slate-300">
                        {estimate.liq > 0
                          ? fmt(estimate.liq, contract.pricePrecision)
                          : "无"}
                      </div>
                    </div>
                    <div className={RISK_CARD_CLASS}>
                      <div className="flex items-center gap-1 truncate text-slate-500">
                        强平距离
                        <Tip>
                          当前标记价距离强平参考价的百分比，会随着标记价变化而变化。
                          <TipFormula>
                            强平距离 = |当前标记价 - 强平参考价| / 当前标记价 × 100%
                          </TipFormula>
                        </Tip>
                      </div>
                      <div className="mt-0.5 truncate text-right font-semibold text-slate-300">
                        {estimate.liq > 0 ? `${fmt(estimate.distance, 2)}%` : "-"}
                      </div>
                    </div>
                    <div className={RISK_CARD_CLASS}>
                      <div className="flex items-center gap-1 truncate text-slate-500">
                        风险等级
                        <Tip>
                          风险等级根据强平距离分档显示，便于快速识别仓位是否离强平过近。
                          <TipFormula>
                            距离越小，风险等级越高。
                          </TipFormula>
                        </Tip>
                      </div>
                      <div
                        className={`mt-0.5 truncate text-right font-semibold ${estimate.risk >= 90 ? "text-red-300" : estimate.risk >= 70 ? "text-orange-300" : estimate.risk >= 50 ? "text-yellow-300" : "text-green-300"}`}
                      >
                        {estimate.riskLevel}
                      </div>
                    </div>
                  </div>

                  <div className={`${RISK_CARD_CLASS} py-1`}>
                    <div className="mb-1 truncate text-[11px] text-slate-500">
                      <span className="min-w-0 truncate">
                        {estimate.liq > 0
                          ? `反向波动 ≥ ${fmt(estimate.distance, 2)}% 可能触发强平`
                          : "1x 或低风险仓位暂不显示强平价"}
                      </span>
                    </div>
                    <div className="flex min-w-0 items-center">
                      <div className="h-1 flex-1 overflow-hidden rounded-full bg-[#263244]">
                        <div
                          className={
                            estimate.risk >= 90
                              ? "h-full rounded-full bg-red-500"
                              : estimate.risk >= 70
                                ? "h-full rounded-full bg-orange-400"
                                : estimate.risk >= 50
                                  ? "h-full rounded-full bg-yellow-400"
                                  : "h-full rounded-full bg-green-400"
                          }
                          style={{ width: `${estimate.risk}%` }}
                        />
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <div className="min-h-0 flex-1" />

            </div>
            <div className="flex-shrink-0 border-t border-[#243244] bg-[#151d2f] px-3 py-2">
              {formWarning && (
                <div className="mb-2 flex items-start gap-2 rounded-lg border border-red-500/30 bg-red-500/10 px-3 py-1.5 text-xs leading-5 text-red-100">
                  <FiAlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-red-300" />
                  <span className="min-w-0 flex-1">{formWarning}</span>
                </div>
              )}
              <button
                type="button"
                disabled={!isLoggedIn}
                aria-disabled={!isLoggedIn || submitDisabled}
                onClick={submitOrder}
                className={`h-10 w-full rounded-lg text-sm font-medium transition ${
                  !isLoggedIn || submitDisabled
                    ? "cursor-not-allowed bg-slate-700 text-slate-300"
                    : orderSide === "long"
                      ? "bg-green-500 text-white hover:bg-green-400"
                      : "bg-red-500 text-white hover:bg-red-400"
                }`}
              >
                {!isLoggedIn
                  ? "登录后下单"
                  : `确认${sideText(orderSide, reduceOnly)}（${orderType === "limit" ? "限价" : "市价"}）`}
              </button>
            </div>
          </aside>
        </main>
        {confirmOrder && (
          <div className="fixed inset-0 z-[9999] flex items-center justify-center bg-black/60 px-4">
            <div className="w-full max-w-lg overflow-hidden rounded-xl border border-[#2f3b52] bg-[#101827] shadow-2xl">
              <div className="border-b border-[#243244] px-5 py-4">
                <div className="text-base font-semibold text-white">
                  确认合约委托
                </div>
                <div className="mt-1 text-xs text-slate-500">
                  请确认杠杆、保证金测算和强平参考，提交后进入撮合流程。
                </div>
              </div>
              <div className="grid grid-cols-2 gap-3 px-5 py-4 text-xs text-slate-400">
                <div>
                  <div>合约</div>
                  <div className="mt-1 font-semibold text-slate-100">
                    {confirmOrder.symbol}
                  </div>
                </div>
                <div>
                  <div>方向</div>
                  <div
                    className={`mt-1 font-semibold ${confirmOrder.orderSide === "long" ? "text-green-300" : "text-red-300"}`}
                  >
                    {sideText(confirmOrder.orderSide, confirmOrder.reduceOnly)}
                  </div>
                </div>
                <div>
                  <div>类型 / 模式</div>
                  <div className="mt-1 text-slate-100">
                    {confirmOrder.orderType === "limit" ? "限价" : "市价"} ·{" "}
                    {confirmOrder.marginMode === "isolated" ? "逐仓" : "全仓"}
                  </div>
                </div>
                <div>
                  <div>杠杆</div>
                  <div className="mt-1 text-slate-100">
                    {confirmOrder.leverage}x
                  </div>
                </div>
                <div>
                  <div>价格</div>
                  <div className="mt-1 text-slate-100 tabular-nums">
                    {confirmOrder.orderType === "market"
                      ? "最优市价"
                      : fmt(confirmOrder.price, contract.pricePrecision)}
                  </div>
                </div>
                <div>
                  <div>数量</div>
                  <div className="mt-1 text-slate-100 tabular-nums">
                    {fmt(confirmOrder.amount, contract.amountPrecision)}{" "}
                    {contract.baseCoin}
                  </div>
                </div>
                <div>
                  <div>所需保证金</div>
                  <div className="mt-1 text-slate-100 tabular-nums">
                    {fmt(confirmOrder.estimate.margin, 2)} USDT
                  </div>
                </div>
                <div>
                  <div>强平参考</div>
                  <div className="mt-1 text-slate-100 tabular-nums">
                    {confirmOrder.estimate.liq > 0
                      ? fmt(confirmOrder.estimate.liq, contract.pricePrecision)
                      : "无"}
                  </div>
                </div>
              </div>
              <div className="flex justify-end gap-3 border-t border-[#243244] px-5 py-4">
                <button
                  type="button"
                  onClick={() => setConfirmOrder(null)}
                  className="rounded-md border border-[#2f3b52] px-4 py-2 text-xs text-slate-300 transition hover:border-slate-500 hover:text-white"
                >
                  取消
                </button>
                <button
                  type="button"
                  onClick={submitConfirmedOrder}
                  className={`rounded-md px-4 py-2 text-xs font-semibold text-white transition ${confirmOrder.orderSide === "long" ? "bg-green-500 hover:bg-green-400" : "bg-red-500 hover:bg-red-400"}`}
                >
                  确认提交
                </button>
              </div>
            </div>
          </div>
        )}
        {showTransferModal && (
          <div className="fixed inset-0 z-[9999] flex items-center justify-center bg-black/55 px-4">
            <div className="w-full max-w-md overflow-hidden rounded-lg border border-[#2f3b52] bg-[#101827] shadow-2xl">
              <div className="flex h-12 items-center justify-between border-b border-[#243244] px-4">
                <div className="text-sm font-semibold text-white">
                  保证金划转
                </div>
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
                    <div
                      className={`rounded-md border px-3 py-2 ${transferDirection === "in" ? "border-green-500/30 bg-green-500/10" : "border-[#243244] bg-[#0b1220]"}`}
                    >
                      <div className="text-[11px] text-slate-400">
                        {transferDirection === "in" ? "现货账户" : "合约账户"}
                      </div>
                      <div className="mt-0.5 text-[11px] text-slate-500">
                        {transferDirection === "in" ? "可划入" : "可划出"}
                      </div>
                      <div
                        className="mt-1 truncate text-sm font-semibold text-white"
                        title={`${fmt(transferDirection === "in" ? spotAvailable : availableMargin, 2)} ${settleCoin}`}
                      >
                        {fmt(
                          transferDirection === "in"
                            ? spotAvailable
                            : availableMargin,
                          2,
                        )}{" "}
                        <span className="text-xs font-normal text-slate-500">
                          {settleCoin}
                        </span>
                      </div>
                    </div>
                    <div className="flex items-center text-slate-500">→</div>
                    <div
                      className={`rounded-md border px-3 py-2 ${transferDirection === "out" ? "border-green-500/30 bg-green-500/10" : "border-[#243244] bg-[#0b1220]"}`}
                    >
                      <div className="text-[11px] text-slate-400">
                        {transferDirection === "in" ? "合约账户" : "现货账户"}
                      </div>
                      <div className="mt-0.5 text-[11px] text-slate-500">
                        {transferDirection === "in" ? "可划出" : "可划入"}
                      </div>
                      <div
                        className="mt-1 truncate text-sm font-semibold text-white"
                        title={`${fmt(transferDirection === "in" ? availableMargin : spotAvailable, 2)} ${settleCoin}`}
                      >
                        {fmt(
                          transferDirection === "in"
                            ? availableMargin
                            : spotAvailable,
                          2,
                        )}{" "}
                        <span className="text-xs font-normal text-slate-500">
                          {settleCoin}
                        </span>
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
                      onChange={(event) =>
                        setTransferAmount(event.target.value)
                      }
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
                  disabled={
                    transferLoading ||
                    num(transferAmount) <= 0 ||
                    num(transferAmount) > transferAvailable
                  }
                  className="rounded-md bg-green-500 px-4 py-2 text-xs font-semibold text-white transition hover:bg-green-400 disabled:cursor-not-allowed disabled:bg-slate-600"
                >
                  {transferLoading
                    ? "处理中"
                    : transferDirection === "in"
                      ? "确认划入"
                      : "确认划出"}
                </button>
              </div>
            </div>
          </div>
        )}

        {closeTarget && (
          <div className="fixed inset-0 z-[9999] flex items-center justify-center bg-black/55 px-4">
            <div className="w-full max-w-md overflow-hidden rounded-lg border border-[#2f3b52] bg-[#101827] shadow-2xl">
              <div className="flex h-12 items-center justify-between border-b border-[#243244] px-4">
                <div className="text-sm font-semibold text-white">
                  平仓 · {closeTarget.symbol}{" "}
                  <span
                    className={
                      closeTarget.side === "short"
                        ? "text-red-400"
                        : "text-green-400"
                    }
                  >
                    {closeTarget.side === "short" ? "空仓" : "多仓"}
                  </span>
                </div>
                <button
                  type="button"
                  onClick={() => setCloseTarget(null)}
                  className="text-lg leading-none text-slate-400 transition hover:text-white"
                >
                  x
                </button>
              </div>
              <div className="space-y-3 p-4 text-xs">
                <div className="grid grid-cols-2 gap-y-2 rounded-lg border border-[#243244] bg-[#0d1422]/80 p-3">
                  <div>
                    <div className="text-[11px] text-slate-400">持仓数量</div>
                    <div className="mt-0.5 text-sm font-semibold text-white">
                      {fmt(closeTarget.amount, closeContract.amountPrecision)}{" "}
                      {closeContract.baseCoin}
                    </div>
                  </div>
                  <div>
                    <div className="text-[11px] text-slate-400">开仓均价</div>
                    <div className="mt-0.5 text-sm font-semibold text-white">
                      {fmt(
                        closeTarget.entryPrice,
                        closeContract.pricePrecision,
                      )}
                    </div>
                  </div>
                  <div>
                    <div className="text-[11px] text-slate-400">标记价格</div>
                    <div className="mt-0.5 text-sm font-semibold text-white">
                      {fmt(
                        priceInfo.markPrice ||
                          priceInfo.lastPrice ||
                          closeTarget.markPrice,
                        closeContract.pricePrecision,
                      )}
                    </div>
                  </div>
                  <div>
                    <div className="text-[11px] text-slate-400">未实现盈亏</div>
                    <div
                      className={`mt-0.5 text-sm font-semibold ${closeTarget.unrealizedPnl >= 0 ? "text-green-400" : "text-red-400"}`}
                    >
                      {fmt(closeTarget.unrealizedPnl, 2)}{" "}
                      {closeContract.quoteCoin}
                    </div>
                  </div>
                </div>

                <div className="grid grid-cols-2 gap-2 rounded-md border border-[#243244] bg-[#0d1422] p-1">
                  {[
                    ["market", "市价"],
                    ["limit", "限价"],
                  ].map(([key, label]) => (
                    <button
                      key={key}
                      type="button"
                      onClick={() => setCloseType(key)}
                      className={`rounded py-2 font-semibold transition ${
                        closeType === key
                          ? "bg-green-500/15 text-green-300"
                          : "text-slate-400 hover:text-slate-200"
                      }`}
                    >
                      {label}
                    </button>
                  ))}
                </div>

                {closeType === "limit" && (
                  <div>
                    <div className="mb-1 text-slate-400">委托价格</div>
                    <div className="relative">
                      <input
                        type="number"
                        min="0"
                        value={closePrice}
                        onChange={(event) => setClosePrice(event.target.value)}
                        placeholder="请输入平仓价格"
                        className="h-10 w-full rounded-md border border-[#243244] bg-[#0b1220] px-3 pr-16 text-sm text-white outline-none transition placeholder:text-slate-600 focus:border-green-400/60"
                      />
                      <span className="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-xs text-slate-500">
                        {closeContract.quoteCoin}
                      </span>
                    </div>
                  </div>
                )}

                <div>
                  <div className="mb-1 flex items-center justify-between">
                    <span className="text-slate-400">平仓数量</span>
                    <span className="text-slate-500">
                      可平{" "}
                      {fmt(closeTarget.amount, closeContract.amountPrecision)}{" "}
                      {closeContract.baseCoin}
                    </span>
                  </div>
                  <div className="relative">
                    <input
                      type="number"
                      min="0"
                      max={closeTarget.amount}
                      value={closeAmount}
                      onChange={(event) => setCloseAmount(event.target.value)}
                      placeholder="请输入平仓数量"
                      className="h-10 w-full rounded-md border border-[#243244] bg-[#0b1220] px-3 pr-16 text-sm text-white outline-none transition placeholder:text-slate-600 focus:border-green-400/60"
                    />
                    <span className="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-xs text-slate-500">
                      {closeContract.baseCoin}
                    </span>
                  </div>
                  <div className="mt-2 grid grid-cols-4 gap-2">
                    {[0.25, 0.5, 0.75, 1].map((item) => (
                      <button
                        key={item}
                        type="button"
                        onClick={() => fillClosePercent(item)}
                        className="h-8 rounded-md border border-[#243244] bg-[#111a2b] text-slate-300 transition hover:border-green-500/40 hover:bg-green-500/10 hover:text-green-300"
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
                  onClick={() => setCloseTarget(null)}
                  className="rounded-md border border-[#2f3b52] px-4 py-2 text-xs text-slate-300 transition hover:border-slate-500 hover:text-white"
                >
                  取消
                </button>
                <button
                  type="button"
                  onClick={submitClose}
                  disabled={
                    closeLoading ||
                    num(closeAmount) <= 0 ||
                    num(closeAmount) > closeTarget.amount + 1e-9 ||
                    (closeType === "limit" && num(closePrice) <= 0)
                  }
                  className="rounded-md bg-red-500 px-4 py-2 text-xs font-semibold text-white transition hover:bg-red-400 disabled:cursor-not-allowed disabled:bg-slate-600"
                >
                  {closeLoading
                    ? "处理中"
                    : closeType === "market"
                      ? "市价平仓"
                      : "限价平仓"}
                </button>
              </div>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
