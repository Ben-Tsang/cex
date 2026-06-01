import React, { useEffect, useMemo, useState } from "react";
import { FiRefreshCw } from "react-icons/fi";
import perpetualApi from "@/js/api/perpetualApi";
import { publicWS } from "@/js/websocket/wsManager";

function formatNum(value, digits = 2) {
  return Number(value || 0).toLocaleString("zh-CN", {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  });
}

function formatTime(value) {
  if (!value) return "--";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "--";
  return date.toLocaleString("zh-CN", {
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  });
}

function normalizeDashboard(data) {
  const overview = data?.overview ?? data?.Overview ?? {};
  const events = data?.events ?? data?.Events ?? [];
  const positions = data?.positions ?? data?.Positions ?? [];
  return {
    overview: {
      liquidationsToday: Number(overview.liquidationsToday ?? overview.LiquidationsToday ?? 0),
      fundingSettlesToday: Number(overview.fundingSettlesToday ?? overview.FundingSettlesToday ?? 0),
      insuranceBalance: Number(overview.insuranceBalance ?? overview.InsuranceBalance ?? 0),
      insuranceExpenseToday: Number(overview.insuranceExpenseToday ?? overview.InsuranceExpenseToday ?? 0),
      highAdlPositions: Number(overview.highAdlPositions ?? overview.HighADLPositions ?? 0),
      activePositions: Number(overview.activePositions ?? overview.ActivePositions ?? 0),
      insuranceDeficit: Boolean(overview.insuranceDeficit ?? overview.InsuranceDeficit),
      insuranceTotalIncome: Number(overview.insuranceTotalIncome ?? overview.InsuranceTotalIncome ?? 0),
      insuranceTotalExpense: Number(overview.insuranceTotalExpense ?? overview.InsuranceTotalExpense ?? 0),
      atRiskPositions: Number(overview.atRiskPositions ?? overview.AtRiskPositions ?? 0),
    },
    events: Array.isArray(events) ? events.map(normalizeEvent) : [],
    positions: Array.isArray(positions) ? positions.map(normalizeRiskPosition) : [],
  };
}

function normalizeEvent(item) {
  return {
    time: item.time ?? item.Time,
    type: item.type ?? item.Type ?? "",
    level: item.level ?? item.Level ?? "info",
    title: item.title ?? item.Title ?? "--",
    symbol: item.symbol ?? item.Symbol ?? "--",
    amount: Number(item.amount ?? item.Amount ?? 0),
    description: item.description ?? item.Description ?? "--",
    refType: item.refType ?? item.RefType ?? "",
    refId: item.refId ?? item.RefID ?? "",
  };
}

function normalizeRiskPosition(item) {
  return {
    userId: item.userId ?? item.UserID ?? "",
    symbol: item.symbol ?? item.Symbol ?? "--",
    positionSide: item.positionSide ?? item.PositionSide ?? "",
    leverage: Number(item.leverage ?? item.Leverage ?? 0),
    amount: Number(item.amount ?? item.Amount ?? 0),
    entryPrice: Number(item.entryPrice ?? item.EntryPrice ?? 0),
    markPrice: Number(item.markPrice ?? item.MarkPrice ?? 0),
    liquidationPrice: Number(item.liquidationPrice ?? item.LiquidationPrice ?? 0),
    liquidationDistance: Number(item.liquidationDistance ?? item.LiquidationDistance ?? 0),
    positionMargin: Number(item.positionMargin ?? item.PositionMargin ?? 0),
    unrealizedPnl: Number(item.unrealizedPnl ?? item.UnrealizedPnl ?? 0),
    adlScore: Number(item.adlScore ?? item.ADLScore ?? 0),
    adlLevel: Number(item.adlLevel ?? item.ADLLevel ?? 0),
    riskLevel: item.riskLevel ?? item.RiskLevel ?? "normal",
    action: item.action ?? item.Action ?? "",
  };
}

function levelClass(level) {
  if (level === "error") return "border-red-500/25 bg-red-500/10 text-red-300";
  if (level === "warning") return "border-amber-500/25 bg-amber-500/10 text-amber-300";
  if (level === "success") return "border-emerald-500/25 bg-emerald-500/10 text-emerald-300";
  return "border-slate-500/20 bg-slate-500/10 text-slate-300";
}

function levelText(level) {
  if (level === "error") return "高危";
  if (level === "warning") return "注意";
  if (level === "success") return "正常";
  return "信息";
}

function riskBadgeClass(level) {
  if (level === "danger") return "border-red-500/30 bg-red-500/10 text-red-300";
  if (level === "warning") return "border-amber-500/30 bg-amber-500/10 text-amber-300";
  if (level === "adl") return "border-sky-500/30 bg-sky-500/10 text-sky-300";
  return "border-emerald-500/25 bg-emerald-500/10 text-emerald-300";
}

function riskText(level) {
  if (level === "danger") return "临近强平";
  if (level === "warning") return "强平预警";
  if (level === "adl") return "ADL靠前";
  return "正常";
}

function sideText(side) {
  return side === "short" ? "空仓" : "多仓";
}

function calcPositionPnl(position, markPrice) {
  const mark = Number(markPrice || position.markPrice || 0);
  const entry = Number(position.entryPrice || 0);
  const amount = Number(position.amount || 0);
  if (mark <= 0 || entry <= 0 || amount <= 0) return Number(position.unrealizedPnl || 0);
  return position.positionSide === "short"
    ? (entry - mark) * amount
    : (mark - entry) * amount;
}

function calcLiquidationDistance(position, markPrice) {
  const mark = Number(markPrice || position.markPrice || 0);
  const liquidationPrice = Number(position.liquidationPrice || 0);
  if (mark <= 0 || liquidationPrice <= 0) return Number(position.liquidationDistance || 0);
  return (Math.abs(mark - liquidationPrice) / mark) * 100;
}

function classifyRiskPosition(distance, adlLevel) {
  if (distance > 0 && distance <= 3) {
    return {
      riskLevel: "danger",
      action: "接近强平价，建议关注保证金、盘口深度和是否触发系统强平。",
    };
  }
  if (distance > 0 && distance <= 8) {
    return {
      riskLevel: "warning",
      action: "强平距离偏近，建议观察标记价波动和用户仓位变化。",
    };
  }
  if (Number(adlLevel || 0) >= 4) {
    return {
      riskLevel: "adl",
      action: "ADL 队列靠前，保险基金赤字时可能优先参与自动减仓。",
    };
  }
  return {
    riskLevel: "normal",
    action: "风险暂可控，持续观察。",
  };
}

function mergeLiveRiskPosition(position, markPrice) {
  const liveMarkPrice = Number(markPrice || 0) > 0 ? Number(markPrice) : position.markPrice;
  const liquidationDistance = calcLiquidationDistance(position, liveMarkPrice);
  const { riskLevel, action } = classifyRiskPosition(liquidationDistance, position.adlLevel);
  return {
    ...position,
    markPrice: liveMarkPrice,
    liquidationDistance,
    unrealizedPnl: calcPositionPnl(position, liveMarkPrice),
    riskLevel,
    action,
  };
}

function adlDotClass(level, index) {
  if (index > level) return "border-slate-600/60 bg-slate-600/15";
  if (level >= 5) return "border-red-300/70 bg-red-400 shadow-[0_0_8px_rgba(248,113,113,0.35)]";
  if (level >= 4) return "border-orange-300/70 bg-orange-400 shadow-[0_0_8px_rgba(251,146,60,0.3)]";
  if (level >= 3) return "border-amber-300/70 bg-amber-400 shadow-[0_0_8px_rgba(251,191,36,0.25)]";
  return "border-emerald-300/70 bg-emerald-400 shadow-[0_0_8px_rgba(52,211,153,0.2)]";
}

function ADLLevelDots({ level }) {
  const safeLevel = Math.min(5, Math.max(0, Number(level) || 0));

  return (
    <div className="flex items-center justify-center gap-1.5" aria-label={`ADL ${safeLevel}档`}>
      {[1, 2, 3, 4, 5].map((index) => (
        <span
          key={index}
          className={`h-2.5 w-2.5 rounded-full border transition ${adlDotClass(safeLevel, index)}`}
        />
      ))}
    </div>
  );
}

function HelpTip({ children, align = "center" }) {
  const alignClass =
    align === "right"
      ? "right-0"
      : align === "left"
        ? "left-0"
        : "left-1/2 -translate-x-1/2";

  return (
    <span className="group/help relative inline-flex h-4 w-4 shrink-0 items-center justify-center">
      <button
        type="button"
        className="inline-flex h-4 w-4 items-center justify-center rounded-full border border-[#334155] bg-[#0d1422] p-0 text-[10px] leading-none text-slate-400 transition hover:border-emerald-400/50 hover:text-emerald-300"
        aria-label="查看说明"
      >
        ?
      </button>
      <span className={`pointer-events-none absolute top-6 z-50 hidden w-max max-w-[260px] rounded-md border border-[#2f3b52] bg-[#101827] p-2.5 text-left text-xs leading-5 text-slate-300 shadow-2xl group-hover/help:block ${alignClass}`}>
        {children}
      </span>
    </span>
  );
}

function HeaderCell({ children, tip, tipAlign = "center" }) {
  return (
    <div className="flex min-w-0 items-center justify-center gap-1">
      <span className="truncate">{children}</span>
      {tip && <HelpTip align={tipAlign}>{tip}</HelpTip>}
    </div>
  );
}

function Pagination({ page, pageSize, total, onChange }) {
  const totalPages = Math.max(1, Math.ceil(total / pageSize));
  const safePage = Math.min(Math.max(page, 1), totalPages);
  const start = total === 0 ? 0 : (safePage - 1) * pageSize + 1;
  const end = Math.min(total, safePage * pageSize);

  return (
    <div className="flex h-12 flex-shrink-0 items-center justify-between border-t border-[#243244] px-5 text-xs text-slate-500">
      <div>
        {total === 0 ? "暂无数据" : `显示 ${start}-${end} / ${total}`}
      </div>
      <div className="flex items-center gap-2">
        <button
          type="button"
          onClick={() => onChange(safePage - 1)}
          disabled={safePage <= 1}
          className="h-7 rounded-md border border-[#334155] px-3 text-slate-300 transition hover:border-slate-500 hover:text-white disabled:cursor-not-allowed disabled:opacity-40"
        >
          上一页
        </button>
        <span className="min-w-[56px] text-center text-slate-400">
          {safePage} / {totalPages}
        </span>
        <button
          type="button"
          onClick={() => onChange(safePage + 1)}
          disabled={safePage >= totalPages}
          className="h-7 rounded-md border border-[#334155] px-3 text-slate-300 transition hover:border-slate-500 hover:text-white disabled:cursor-not-allowed disabled:opacity-40"
        >
          下一页
        </button>
      </div>
    </div>
  );
}

const RISK_PAGE_SIZE = 6;
const EVENT_PAGE_SIZE = 7;

export default function AdminRiskCenter() {
  const [overview, setOverview] = useState(() => normalizeDashboard({}).overview);
  const [events, setEvents] = useState([]);
  const [positions, setPositions] = useState([]);
  const [liveMarkPrices, setLiveMarkPrices] = useState({});
  const [activeTab, setActiveTab] = useState("risk");
  const [riskPage, setRiskPage] = useState(1);
  const [eventPage, setEventPage] = useState(1);
  const [loading, setLoading] = useState(false);
  const [toast, setToast] = useState(null);

  const showToast = (message, type = "success") => {
    setToast({ message, type, id: Date.now() });
  };

  useEffect(() => {
    if (!toast) return undefined;
    const timer = setTimeout(() => setToast(null), 2400);
    return () => clearTimeout(timer);
  }, [toast]);

  const loadData = async () => {
    try {
      setLoading(true);
      const res = await perpetualApi.getRiskDashboard(
        { limit: 80 },
        { skipErrorAlert: true },
      );
      const data = normalizeDashboard(res?.data);
      setOverview(data.overview);
      setEvents(data.events);
      setPositions(data.positions);
    } catch (err) {
      console.error("加载风控中心失败", err);
      showToast(err?.message || "加载风控中心失败", "error");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadData();
  }, []);

  const positionSymbols = useMemo(
    () => Array.from(new Set(positions.map((item) => item.symbol).filter(Boolean))),
    [positions],
  );

  useEffect(() => {
    if (positionSymbols.length === 0) return undefined;

    publicWS.connect();
    const topics = positionSymbols.map((symbol) => `perpetual_ticker:${symbol}`);
    publicWS.send("subscribe", { op: "subscribe", topics });

    const handleTicker = (data) => {
      const payload = data?.data ?? data;
      const symbol = payload?.symbol ?? payload?.Symbol;
      const markPrice = Number(
        payload?.markPrice ??
          payload?.MarkPrice ??
          payload?.lastPrice ??
          payload?.LastPrice ??
          payload?.price ??
          payload?.Price ??
          0,
      );
      if (!symbol || !positionSymbols.includes(symbol) || markPrice <= 0) return;
      setLiveMarkPrices((old) => ({ ...old, [symbol]: markPrice }));
    };

    const offTickerBase = publicWS.on("perpetual_ticker", handleTicker);
    const offTickerList = positionSymbols.map((symbol) =>
      publicWS.on(`perpetual_ticker:${symbol}`, handleTicker),
    );

    return () => {
      publicWS.send("subscribe", { op: "unsubscribe", topics });
      offTickerBase();
      offTickerList.forEach((off) => off());
    };
  }, [positionSymbols]);

  useEffect(() => {
    setRiskPage(1);
  }, [positions.length]);

  useEffect(() => {
    setEventPage(1);
  }, [events.length]);

  const livePositions = useMemo(
    () =>
      positions.map((item) =>
        mergeLiveRiskPosition(item, liveMarkPrices[item.symbol]),
      ),
    [positions, liveMarkPrices],
  );

  const liveOverview = useMemo(() => {
    const atRiskPositions = livePositions.filter(
      (item) => item.riskLevel === "danger" || item.riskLevel === "warning",
    ).length;
    const highAdlPositions = livePositions.filter((item) => item.adlLevel >= 4).length;
    return {
      ...overview,
      atRiskPositions,
      highAdlPositions,
    };
  }, [overview, livePositions]);

  const pagedPositions = useMemo(
    () =>
      livePositions.slice(
        (riskPage - 1) * RISK_PAGE_SIZE,
        riskPage * RISK_PAGE_SIZE,
      ),
    [livePositions, riskPage],
  );

  const pagedEvents = useMemo(
    () =>
      events.slice(
        (eventPage - 1) * EVENT_PAGE_SIZE,
        eventPage * EVENT_PAGE_SIZE,
      ),
    [events, eventPage],
  );

  const cards = [
    {
      label: "今日强平事件",
      value: liveOverview.liquidationsToday,
      sub: "强平/保险基金兜底相关",
      tone: liveOverview.liquidationsToday > 0 ? "text-red-300" : "text-emerald-300",
    },
    {
      label: "保险基金余额",
      value: formatNum(liveOverview.insuranceBalance, 4),
      unit: "USDT",
      sub: liveOverview.insuranceDeficit ? "当前赤字，需要注资或ADL" : "余额正常",
      tone: liveOverview.insuranceDeficit ? "text-red-300" : "text-emerald-300",
    },
    {
      label: "今日保险基金支出",
      value: formatNum(liveOverview.insuranceExpenseToday, 4),
      unit: "USDT",
      sub: "强平穿仓兜底支出",
      tone: liveOverview.insuranceExpenseToday > 0 ? "text-amber-300" : "text-slate-200",
    },
    {
      label: "ADL高风险持仓",
      value: liveOverview.highAdlPositions,
      sub: `当前持仓 ${liveOverview.activePositions} 个`,
      tone: liveOverview.highAdlPositions > 0 ? "text-amber-300" : "text-emerald-300",
    },
    {
      label: "强平预警仓位",
      value: liveOverview.atRiskPositions,
      sub: "距离强平价较近",
      tone: liveOverview.atRiskPositions > 0 ? "text-red-300" : "text-emerald-300",
    },
    {
      label: "今日资金费结算",
      value: liveOverview.fundingSettlesToday,
      sub: "资金费收付流水",
      tone: "text-slate-200",
    },
  ];

  return (
    <div className="flex h-full min-h-0 overflow-hidden bg-[#0b0f17] px-4 py-3 text-slate-200">
      {toast && (
        <div className="fixed left-1/2 top-[76px] z-[100000] -translate-x-1/2 rounded-lg border border-[#334155] bg-[#151d2f] px-5 py-2.5 text-sm shadow-xl">
          <span className={toast.type === "error" ? "text-red-400" : "text-emerald-400"}>
            {toast.message}
          </span>
        </div>
      )}

      <div className="mx-auto flex h-full min-h-0 w-full max-w-6xl flex-col gap-3">
        <div className="flex-shrink-0 rounded-lg border border-[#243244] bg-[#111827]">
          <div className="flex items-center justify-between border-b border-[#243244] px-5 py-3">
            <div>
              <div className="flex items-center gap-2">
                <h1 className="text-xl font-semibold text-white">风控中心</h1>
                <HelpTip>
                  <b className="mb-1 block text-slate-100">保险基金</b>
                  保险基金是合约系统的兜底资金池。强平后如果亏损超过保证金，穿仓缺口由保险基金支出补齐；强平后仍有剩余时，可沉淀为保险基金收入。
                  <b className="mb-1 mt-3 block text-slate-100">风控中心</b>
                  风控中心聚合强平、保险基金、资金费和 ADL 队列，帮助后台判断哪些仓位接近强平，保险基金是否赤字，以及是否需要注资或关注自动减仓风险。
                </HelpTip>
              </div>
              <p className="mt-1 text-xs text-slate-500">
                聚合强平、保险基金、资金费和 ADL 高风险持仓
              </p>
            </div>
            <button
              onClick={loadData}
              disabled={loading}
              className="inline-flex h-9 items-center gap-2 rounded-lg border border-[#334155] bg-[#0d1422] px-4 text-sm text-slate-200 hover:border-blue-500 hover:text-white disabled:cursor-not-allowed disabled:opacity-60"
            >
              <FiRefreshCw className={loading ? "animate-spin" : ""} />
              刷新
            </button>
          </div>

          <div className="grid grid-cols-2 gap-3 p-4 xl:grid-cols-3">
            {cards.map((card) => (
              <div key={card.label} className="rounded-lg border border-[#243244] bg-[#0d1422] px-4 py-3">
                <div className="flex min-w-0 items-center justify-between gap-3">
                  <div className="min-w-0 truncate text-xs text-slate-500">{card.label}</div>
                  <div className="min-w-0 truncate text-right text-xs text-slate-500">{card.sub}</div>
                </div>
                <div
                  className={`mt-2 flex min-w-0 items-baseline gap-1 text-lg font-semibold leading-6 ${card.tone}`}
                  title={card.unit ? `${card.value} ${card.unit}` : String(card.value)}
                >
                  <span className="min-w-0 overflow-hidden text-ellipsis whitespace-nowrap tabular-nums">
                    {card.value}
                  </span>
                  {card.unit && (
                    <span className="flex-shrink-0 whitespace-nowrap text-xs font-medium text-slate-500">
                      {card.unit}
                    </span>
                  )}
                </div>
              </div>
            ))}
          </div>
        </div>

        {liveOverview.insuranceDeficit && (
          <div className="flex-shrink-0 rounded-lg border border-red-500/30 bg-red-500/10 px-5 py-2 text-sm text-red-200">
            保险基金当前为赤字状态，需要尽快注资；真实平台后续会进入 ADL 自动减仓兜底流程。
          </div>
        )}

        <div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-lg border border-[#243244] bg-[#111827]">
          <div className="flex flex-shrink-0 items-center justify-between border-b border-[#243244] px-5 py-3">
            <div>
              <h2 className="text-base font-semibold text-white">风险监控</h2>
              <p className="mt-1 text-xs text-slate-500">风险仓位、ADL 队列和最近风控事件</p>
            </div>
          </div>

          <div className="flex h-11 flex-shrink-0 items-center gap-6 border-b border-[#243244] px-5 text-sm">
            {[
              ["risk", "风险仓位", positions.length],
              ["events", "风控事件", events.length],
            ].map(([key, label, count]) => (
              <button
                key={key}
                type="button"
                onClick={() => setActiveTab(key)}
                className={`relative flex h-full items-center gap-2 transition ${
                  activeTab === key
                    ? "font-semibold text-emerald-300"
                    : "text-slate-400 hover:text-slate-200"
                }`}
              >
                <span>{label}</span>
                <span className={`text-xs ${activeTab === key ? "text-emerald-200" : "text-slate-500"}`}>
                  {count}
                </span>
                {activeTab === key && (
                  <span className="absolute bottom-0 left-0 right-0 h-0.5 rounded-full bg-emerald-400" />
                )}
              </button>
            ))}
          </div>

          {activeTab === "risk" ? (
            <>
              <div className="grid flex-shrink-0 grid-cols-[1fr_0.8fr_0.8fr_1fr_1fr_1fr_1fr_1.4fr] border-b border-[#243244] px-5 py-3 text-center text-xs font-medium text-slate-400">
                <HeaderCell tip="持仓所属用户和合约交易对。">用户/合约</HeaderCell>
                <HeaderCell tip="多仓看涨，空仓看跌。">方向</HeaderCell>
                <HeaderCell tip="杠杆越高，同等价格波动下保证金风险越高。">杠杆</HeaderCell>
                <HeaderCell tip="标记价用于计算盈亏和强平；强平价是保证金不足时触发强制平仓的价格。">标记/强平</HeaderCell>
                <HeaderCell tip="当前标记价距离强平价的百分比，越小越危险。">距离</HeaderCell>
                <HeaderCell tip="按标记价估算的未实现盈亏。">盈亏</HeaderCell>
                <HeaderCell
                  tip={
                    <>
                      <b className="mb-1 block text-slate-100">ADL 自动减仓档位</b>
                      <div>1点：靠后，触发概率很低。</div>
                      <div>2点：较低，正常关注。</div>
                      <div>3点：中等，行情剧烈时需要关注。</div>
                      <div>4点：靠前，高风险队列。</div>
                      <div>5点：最靠前，极端行情下优先自动减仓。</div>
                    </>
                  }
                >
                  ADL
                </HeaderCell>
                <HeaderCell tip="系统根据强平距离、ADL 排名和保险基金状态给出的处理建议。" tipAlign="right">建议</HeaderCell>
              </div>

              <div className="min-h-0 flex-1 overflow-y-auto">
                {loading ? (
                  <div className="py-14 text-center text-sm text-slate-500">加载中...</div>
                ) : positions.length === 0 ? (
                  <div className="py-14 text-center text-sm text-slate-500">暂无风险仓位</div>
                ) : (
                  pagedPositions.map((item, index) => (
                    <div
                      key={`${item.userId}-${item.symbol}-${item.positionSide}-${index}`}
                      className="grid grid-cols-[1fr_0.8fr_0.8fr_1fr_1fr_1fr_1fr_1.4fr] items-center border-b border-[#1d293a] px-5 py-3 text-center text-sm last:border-b-0 hover:bg-[#162033]"
                    >
                      <div className="min-w-0 text-center">
                        <div className="font-medium text-slate-200">{item.symbol}</div>
                        <div className="mt-1 text-xs text-slate-500">UID {item.userId}</div>
                      </div>
                      <div className={item.positionSide === "short" ? "text-red-300" : "text-emerald-300"}>
                        {sideText(item.positionSide)}
                      </div>
                      <div className="text-slate-200">{item.leverage}x</div>
                      <div className="text-xs text-slate-300">
                        <div>{formatNum(item.markPrice, 2)}</div>
                        <div className="mt-1 text-slate-500">{formatNum(item.liquidationPrice, 2)}</div>
                      </div>
                      <div>
                        <span className={`inline-flex rounded-md border px-2 py-1 text-xs ${riskBadgeClass(item.riskLevel)}`}>
                          {formatNum(item.liquidationDistance, 2)}%
                        </span>
                        <div className="mt-1 text-xs text-slate-500">{riskText(item.riskLevel)}</div>
                      </div>
                      <div className={item.unrealizedPnl >= 0 ? "text-emerald-300" : "text-red-300"}>
                        {formatNum(item.unrealizedPnl, 2)}
                      </div>
                      <div>
                        <ADLLevelDots level={item.adlLevel} />
                      </div>
                      <div className="flex min-h-10 items-center justify-center text-center text-xs leading-5 text-slate-400">
                        {item.action}
                      </div>
                    </div>
                  ))
                )}
              </div>
              <Pagination
                page={riskPage}
                pageSize={RISK_PAGE_SIZE}
                total={positions.length}
                onChange={setRiskPage}
              />
            </>
          ) : (
            <>
              <div className="grid flex-shrink-0 grid-cols-[1fr_0.8fr_1fr_1fr_1fr_2fr] border-b border-[#243244] px-5 py-3 text-center text-xs font-medium text-slate-400">
                <HeaderCell tip="事件产生时间。">时间</HeaderCell>
                <HeaderCell tip="高危需要优先处理，注意代表风险变化，信息用于记录普通流水。">级别</HeaderCell>
                <HeaderCell tip="事件类型，例如强平、保险基金收支、资金费结算或 ADL 预警。">类型</HeaderCell>
                <HeaderCell tip="事件关联的合约交易对。">交易对</HeaderCell>
                <HeaderCell tip="事件涉及的 USDT 金额，负数通常代表支出或亏损。" >金额</HeaderCell>
                <HeaderCell tip="事件摘要和关联业务编号，便于回溯后台流水。" tipAlign="right">说明</HeaderCell>
              </div>

              <div className="min-h-0 flex-1 overflow-y-auto">
                {loading ? (
                  <div className="py-16 text-center text-sm text-slate-500">加载中...</div>
                ) : events.length === 0 ? (
                  <div className="py-16 text-center text-sm text-slate-500">暂无风控事件</div>
                ) : (
                  pagedEvents.map((item, index) => (
                    <div
                      key={`${item.type}-${item.refType}-${item.refId}-${index}`}
                      className="grid grid-cols-[1fr_0.8fr_1fr_1fr_1fr_2fr] items-center border-b border-[#1d293a] px-5 py-3 text-center text-sm last:border-b-0 hover:bg-[#162033]"
                    >
                      <div className="text-slate-400">{formatTime(item.time)}</div>
                      <div>
                        <span className={`inline-flex rounded-md border px-2.5 py-1 text-xs ${levelClass(item.level)}`}>
                          {levelText(item.level)}
                        </span>
                      </div>
                      <div className="font-medium text-slate-200">{item.title}</div>
                      <div className="text-slate-300">{item.symbol || "--"}</div>
                      <div className={item.amount < 0 ? "text-red-300" : "text-slate-200"}>
                        {formatNum(item.amount, 4)}
                      </div>
                      <div className="mx-auto flex min-w-0 max-w-full flex-col items-center text-center">
                        <div className="truncate text-slate-300">{item.description || "--"}</div>
                        <div className="mt-1 truncate text-xs text-slate-500">
                          {item.refType || "--"} {item.refId ? `#${item.refId}` : ""}
                        </div>
                      </div>
                    </div>
                  ))
                )}
              </div>
              <Pagination
                page={eventPage}
                pageSize={EVENT_PAGE_SIZE}
                total={events.length}
                onChange={setEventPage}
              />
            </>
          )}
        </div>
      </div>
    </div>
  );
}
