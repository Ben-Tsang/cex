import React, { useEffect, useState } from "react";
import { FiRefreshCw } from "react-icons/fi";
import perpetualApi from "@/js/api/perpetualApi";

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
    },
    events: Array.isArray(events) ? events.map(normalizeEvent) : [],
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

export default function AdminRiskCenter() {
  const [overview, setOverview] = useState(() => normalizeDashboard({}).overview);
  const [events, setEvents] = useState([]);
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

  const cards = [
    {
      label: "今日强平事件",
      value: overview.liquidationsToday,
      sub: "强平/保险基金兜底相关",
      tone: overview.liquidationsToday > 0 ? "text-red-300" : "text-emerald-300",
    },
    {
      label: "保险基金余额",
      value: `${formatNum(overview.insuranceBalance, 4)} USDT`,
      sub: overview.insuranceDeficit ? "当前赤字，需要注资或ADL" : "余额正常",
      tone: overview.insuranceDeficit ? "text-red-300" : "text-emerald-300",
    },
    {
      label: "今日保险基金支出",
      value: `${formatNum(overview.insuranceExpenseToday, 4)} USDT`,
      sub: "强平穿仓兜底支出",
      tone: overview.insuranceExpenseToday > 0 ? "text-amber-300" : "text-slate-200",
    },
    {
      label: "ADL高风险持仓",
      value: overview.highAdlPositions,
      sub: `当前持仓 ${overview.activePositions} 个`,
      tone: overview.highAdlPositions > 0 ? "text-amber-300" : "text-emerald-300",
    },
    {
      label: "今日资金费结算",
      value: overview.fundingSettlesToday,
      sub: "资金费收付流水",
      tone: "text-slate-200",
    },
  ];

  return (
    <div className="min-h-full bg-[#0b0f17] px-4 py-4 text-slate-200">
      {toast && (
        <div className="fixed left-1/2 top-[76px] z-[100000] -translate-x-1/2 rounded-lg border border-[#334155] bg-[#151d2f] px-5 py-2.5 text-sm shadow-xl">
          <span className={toast.type === "error" ? "text-red-400" : "text-emerald-400"}>
            {toast.message}
          </span>
        </div>
      )}

      <div className="mx-auto flex max-w-6xl flex-col gap-4">
        <div className="rounded-lg border border-[#243244] bg-[#111827]">
          <div className="flex items-center justify-between border-b border-[#243244] px-5 py-4">
            <div>
              <h1 className="text-xl font-semibold text-white">风控中心</h1>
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

          <div className="grid grid-cols-5 gap-3 p-5">
            {cards.map((card) => (
              <div key={card.label} className="rounded-lg border border-[#243244] bg-[#0d1422] p-4">
                <div className="text-xs text-slate-500">{card.label}</div>
                <div className={`mt-3 truncate text-xl font-semibold ${card.tone}`}>
                  {card.value}
                </div>
                <div className="mt-2 truncate text-xs text-slate-500">{card.sub}</div>
              </div>
            ))}
          </div>
        </div>

        {overview.insuranceDeficit && (
          <div className="rounded-lg border border-red-500/30 bg-red-500/10 px-5 py-3 text-sm text-red-200">
            保险基金当前为赤字状态，需要尽快注资；真实平台后续会进入 ADL 自动减仓兜底流程。
          </div>
        )}

        <div className="rounded-lg border border-[#243244] bg-[#111827]">
          <div className="flex items-center justify-between border-b border-[#243244] px-5 py-4">
            <div>
              <h2 className="text-base font-semibold text-white">最近风控事件</h2>
              <p className="mt-1 text-xs text-slate-500">最近 {events.length} 条记录</p>
            </div>
          </div>

          <div className="grid grid-cols-[1fr_0.8fr_1fr_1fr_1fr_2fr] border-b border-[#243244] px-5 py-3 text-center text-xs font-medium text-slate-400">
            <div>时间</div>
            <div>级别</div>
            <div>类型</div>
            <div>交易对</div>
            <div>金额</div>
            <div>说明</div>
          </div>

          <div className="max-h-[440px] overflow-y-auto">
            {loading ? (
              <div className="py-16 text-center text-sm text-slate-500">加载中...</div>
            ) : events.length === 0 ? (
              <div className="py-16 text-center text-sm text-slate-500">暂无风控事件</div>
            ) : (
              events.map((item, index) => (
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
                  <div className="min-w-0 text-left">
                    <div className="truncate text-slate-300">{item.description || "--"}</div>
                    <div className="mt-1 truncate text-xs text-slate-500">
                      {item.refType || "--"} {item.refId ? `#${item.refId}` : ""}
                    </div>
                  </div>
                </div>
              ))
            )}
          </div>
        </div>
      </div>
    </div>
  );
}
