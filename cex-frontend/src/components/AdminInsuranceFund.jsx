import React, { useEffect, useMemo, useState } from "react";
import { FiRefreshCw, FiX } from "react-icons/fi";
import perpetualApi from "@/js/api/perpetualApi";

const DEFAULT_INJECT_FORM = {
  amount: "",
  remark: "后台手动注资",
};

function formatAmount(value, digits = 4) {
  const num = Number(value || 0);
  return num.toLocaleString("zh-CN", {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  });
}

function formatTime(value) {
  if (!value) return "--";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return "--";
  return date.toLocaleString("zh-CN", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  });
}

function normalizeFund(data) {
  const item = data || {};
  return {
    settleCoin: item.settleCoin ?? item.SettleCoin ?? "USDT",
    balance: Number(item.balance ?? item.Balance ?? 0),
    totalIncome: Number(item.totalIncome ?? item.TotalIncome ?? 0),
    totalExpense: Number(item.totalExpense ?? item.TotalExpense ?? 0),
    updatedAt: item.updatedAt ?? item.UpdatedAt ?? item.createdAt ?? item.CreatedAt,
  };
}

function normalizeFlow(item) {
  return {
    id: item.id ?? item.ID ?? "",
    settleCoin: item.settleCoin ?? item.SettleCoin ?? "USDT",
    symbol: item.symbol ?? item.Symbol ?? "--",
    flowType: item.flowType ?? item.FlowType ?? "",
    amount: Number(item.amount ?? item.Amount ?? 0),
    beforeBalance: Number(item.beforeBalance ?? item.BeforeBalance ?? 0),
    afterBalance: Number(item.afterBalance ?? item.AfterBalance ?? 0),
    refType: item.refType ?? item.RefType ?? "",
    refId: item.refId ?? item.RefID ?? "",
    remark: item.remark ?? item.Remark ?? "",
    createdAt: item.createdAt ?? item.CreatedAt,
  };
}

function flowTypeText(type) {
  if (type === "income") return "收入";
  if (type === "expense") return "支出";
  return type || "--";
}

function flowTypeClass(type) {
  if (type === "income") return "border-emerald-500/25 bg-emerald-500/10 text-emerald-300";
  if (type === "expense") return "border-red-500/25 bg-red-500/10 text-red-300";
  return "border-slate-500/20 bg-slate-500/10 text-slate-300";
}

export default function AdminInsuranceFund() {
  const [fund, setFund] = useState(() => normalizeFund({}));
  const [flows, setFlows] = useState([]);
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [injectOpen, setInjectOpen] = useState(false);
  const [injectForm, setInjectForm] = useState(DEFAULT_INJECT_FORM);
  const [toast, setToast] = useState(null);

  const netAmount = useMemo(
    () => fund.totalIncome - fund.totalExpense,
    [fund.totalIncome, fund.totalExpense],
  );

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
      const [detailRes, flowsRes] = await Promise.all([
        perpetualApi.getInsuranceFundDetail(
          { settleCoin: "USDT" },
          { skipErrorAlert: true },
        ),
        perpetualApi.getInsuranceFundFlows(
          { settleCoin: "USDT", limit: 80 },
          { skipErrorAlert: true },
        ),
      ]);
      setFund(normalizeFund(detailRes?.data));
      setFlows(Array.isArray(flowsRes?.data) ? flowsRes.data.map(normalizeFlow) : []);
    } catch (err) {
      console.error("加载保险基金失败", err);
      showToast(err?.message || "加载保险基金失败", "error");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadData();
  }, []);

  const openInjectModal = () => {
    setInjectForm(DEFAULT_INJECT_FORM);
    setInjectOpen(true);
  };

  const submitInject = async () => {
    const amount = Number(injectForm.amount);
    if (!Number.isFinite(amount) || amount <= 0) {
      showToast("请输入大于 0 的注资金额", "error");
      return;
    }
    try {
      setSaving(true);
      await perpetualApi.injectInsuranceFund(
        {
          settleCoin: "USDT",
          amount,
          remark: injectForm.remark.trim() || "后台手动注资",
        },
        { skipErrorAlert: true },
      );
      showToast("保险基金注资成功");
      setInjectOpen(false);
      setInjectForm(DEFAULT_INJECT_FORM);
      await loadData();
    } catch (err) {
      showToast(err?.message || "保险基金注资失败", "error");
    } finally {
      setSaving(false);
    }
  };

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
              <h1 className="text-xl font-semibold text-white">保险基金</h1>
              <p className="mt-1 text-xs text-slate-500">
                查看强平穿仓兜底资金余额、收支流水和后台注资记录
              </p>
            </div>
            <div className="flex items-center gap-2">
              <button
                onClick={openInjectModal}
                className="h-9 rounded-lg bg-emerald-600 px-4 text-sm font-medium text-white hover:bg-emerald-500"
              >
                注资
              </button>
              <button
                onClick={loadData}
                disabled={loading}
                className="inline-flex h-9 items-center gap-2 rounded-lg border border-[#334155] bg-[#0d1422] px-4 text-sm text-slate-200 hover:border-blue-500 hover:text-white disabled:cursor-not-allowed disabled:opacity-60"
              >
                <FiRefreshCw className={loading ? "animate-spin" : ""} />
                刷新
              </button>
            </div>
          </div>

          <div className="grid grid-cols-4 gap-3 p-5">
            <div className="rounded-lg border border-emerald-500/20 bg-gradient-to-br from-emerald-500/15 to-[#0d1422] p-4">
              <div className="flex items-center justify-between text-xs text-slate-400">
                <span>当前余额</span>
                <span className="rounded-md bg-emerald-500/10 px-2 py-0.5 text-emerald-300">
                  {fund.settleCoin}
                </span>
              </div>
              <div className="mt-3 truncate text-2xl font-bold text-white">
                {formatAmount(fund.balance)}
              </div>
            </div>
            <div className="rounded-lg border border-[#243244] bg-[#0d1422] p-4">
              <div className="text-xs text-slate-500">累计收入</div>
              <div className="mt-3 truncate text-xl font-semibold text-emerald-300">
                {formatAmount(fund.totalIncome)}
              </div>
            </div>
            <div className="rounded-lg border border-[#243244] bg-[#0d1422] p-4">
              <div className="text-xs text-slate-500">累计支出</div>
              <div className="mt-3 truncate text-xl font-semibold text-red-300">
                {formatAmount(fund.totalExpense)}
              </div>
            </div>
            <div className="rounded-lg border border-[#243244] bg-[#0d1422] p-4">
              <div className="text-xs text-slate-500">收支净额</div>
              <div
                className={`mt-3 truncate text-xl font-semibold ${
                  netAmount >= 0 ? "text-emerald-300" : "text-red-300"
                }`}
              >
                {formatAmount(netAmount)}
              </div>
            </div>
          </div>
        </div>

        {fund.balance < 0 && (
          <div className="rounded-lg border border-red-500/30 bg-red-500/10 px-5 py-3 text-sm text-red-200">
            保险基金当前为赤字状态，需要后台注资；真实交易所还会在保险基金不足时进入 ADL 自动减仓队列。
          </div>
        )}

        <div className="rounded-lg border border-[#243244] bg-[#111827]">
          <div className="flex items-center justify-between border-b border-[#243244] px-5 py-4">
            <div>
              <h2 className="text-base font-semibold text-white">保险基金流水</h2>
              <p className="mt-1 text-xs text-slate-500">最近 {flows.length} 条记录</p>
            </div>
            <div className="text-xs text-slate-500">更新时间 {formatTime(fund.updatedAt)}</div>
          </div>

          <div className="grid grid-cols-[1.1fr_0.8fr_0.9fr_1fr_1fr_1fr_1.5fr] border-b border-[#243244] px-5 py-3 text-center text-xs font-medium text-slate-400">
            <div>时间</div>
            <div>类型</div>
            <div>交易对</div>
            <div>金额</div>
            <div>变动前</div>
            <div>变动后</div>
            <div>关联 / 备注</div>
          </div>

          <div className="max-h-[430px] overflow-y-auto">
            {loading ? (
              <div className="py-16 text-center text-sm text-slate-500">加载中...</div>
            ) : flows.length === 0 ? (
              <div className="py-16 text-center text-sm text-slate-500">
                暂无保险基金流水
              </div>
            ) : (
              flows.map((item) => (
                <div
                  key={item.id}
                  className="grid grid-cols-[1.1fr_0.8fr_0.9fr_1fr_1fr_1fr_1.5fr] items-center border-b border-[#1d293a] px-5 py-3 text-center text-sm last:border-b-0 hover:bg-[#162033]"
                >
                  <div className="text-slate-400">{formatTime(item.createdAt)}</div>
                  <div>
                    <span
                      className={`inline-flex rounded-md border px-2.5 py-1 text-xs ${flowTypeClass(
                        item.flowType,
                      )}`}
                    >
                      {flowTypeText(item.flowType)}
                    </span>
                  </div>
                  <div className="font-medium text-slate-200">{item.symbol || "--"}</div>
                  <div
                    className={
                      item.flowType === "expense"
                        ? "font-semibold text-red-300"
                        : "font-semibold text-emerald-300"
                    }
                  >
                    {formatAmount(item.amount)}
                  </div>
                  <div className="text-slate-300">{formatAmount(item.beforeBalance)}</div>
                  <div className="text-slate-300">{formatAmount(item.afterBalance)}</div>
                  <div className="mx-auto flex min-w-0 max-w-[220px] flex-col items-center text-center">
                    <div className="max-w-full truncate text-slate-300">
                      {item.refType || "--"} {item.refId ? `#${item.refId}` : ""}
                    </div>
                    <div className="mt-1 max-w-full truncate text-xs text-slate-500">
                      {item.remark || "--"}
                    </div>
                  </div>
                </div>
              ))
            )}
          </div>
        </div>
      </div>

      {injectOpen && (
        <div className="fixed inset-0 z-[99999] flex items-center justify-center bg-black/60 px-4">
          <div className="w-full max-w-md overflow-hidden rounded-lg border border-[#2a3a52] bg-[#111827] text-slate-200 shadow-2xl">
            <div className="flex items-center justify-between border-b border-[#243244] px-5 py-4">
              <h3 className="text-base font-semibold text-white">保险基金注资</h3>
              <button
                onClick={() => setInjectOpen(false)}
                className="rounded-md p-1 text-slate-400 hover:bg-[#1b2435] hover:text-white"
              >
                <FiX />
              </button>
            </div>
            <div className="space-y-4 px-5 py-5">
              <label className="block">
                <div className="mb-2 text-sm text-slate-400">注资金额</div>
                <div className="flex h-11 items-center rounded-lg border border-[#334155] bg-[#0d1422] px-3 focus-within:border-emerald-500">
                  <input
                    type="number"
                    min="0"
                    value={injectForm.amount}
                    onChange={(e) =>
                      setInjectForm((prev) => ({ ...prev, amount: e.target.value }))
                    }
                    className="h-full min-w-0 flex-1 bg-transparent text-sm text-white outline-none"
                    placeholder="请输入金额"
                  />
                  <span className="ml-2 text-xs text-slate-500">USDT</span>
                </div>
              </label>
              <label className="block">
                <div className="mb-2 text-sm text-slate-400">备注</div>
                <textarea
                  value={injectForm.remark}
                  onChange={(e) =>
                    setInjectForm((prev) => ({ ...prev, remark: e.target.value }))
                  }
                  rows={3}
                  className="w-full resize-none rounded-lg border border-[#334155] bg-[#0d1422] px-3 py-2 text-sm text-white outline-none focus:border-emerald-500"
                  placeholder="请输入备注"
                />
              </label>
            </div>
            <div className="flex items-center justify-end gap-3 border-t border-[#243244] px-5 py-4">
              <button
                onClick={() => setInjectOpen(false)}
                className="rounded-lg border border-[#334155] px-4 py-2 text-sm text-slate-300 hover:bg-[#1b2435] hover:text-white"
              >
                取消
              </button>
              <button
                onClick={submitInject}
                disabled={saving}
                className="rounded-lg bg-emerald-600 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-500 disabled:cursor-not-allowed disabled:opacity-60"
              >
                {saving ? "提交中..." : "确认注资"}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
