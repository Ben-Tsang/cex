import React, { useMemo, useState, useEffect } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import rechargeApi from "@/js/api/rechargeApi";
import coinApi from "@/js/api/coinApi"; // 引入币种接口
import userBalanceApi from "@/js/api/userBalanceApi";

const MOCK_ADDRESS = {
  USDT: {
    ERC20: "0xUSDT-ERC20-ADDRESS",
    TRC20: "T-USDT-TRC20",
    BEP20: "0xUSDT-BEP20-ADDR",
  },
  BTC: { BTC: "bc1qBTCADDRESS0000000" },
  ETH: { ERC20: "0xETH-ADDRESS-ERC20" },
};

const QUICK_RECHARGE_AMOUNTS = [500, 1000, 3000, 5000, 10000, 30000, 50000, 100000];

function formatAmount(value) {
  const num = Number(value || 0);
  if (!Number.isFinite(num)) return "0.00";
  return num.toLocaleString("en-US", {
    minimumFractionDigits: 2,
    maximumFractionDigits: 8,
  });
}

function formatShortAmount(value) {
  const num = Number(value || 0);
  if (!Number.isFinite(num)) return "0.00";
  return num.toLocaleString("en-US", {
    minimumFractionDigits: 2,
    maximumFractionDigits: Math.abs(num) >= 100000 ? 4 : 8,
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

export default function Deposit() {
  const navigate = useNavigate();
  const location = useLocation();
  const params = new URLSearchParams(location.search);

  const initialSymbol = (params.get("symbol") || "USDT").toUpperCase();
  const [symbol] = useState(initialSymbol === "USDT" ? "USDT" : "USDT");
  const [network, setNetwork] = useState("TRC20");
  const [copyText, setCopyText] = useState("复制地址");
  const [loading, setLoading] = useState(false);
  const [activeAmount, setActiveAmount] = useState(null);
  const [toast, setToast] = useState(null);
  const [records, setRecords] = useState([]);
  const [recordLoading, setRecordLoading] = useState(false);
  const [recordModalOpen, setRecordModalOpen] = useState(false);
  const [allRecords, setAllRecords] = useState([]);
  const [allRecordLoading, setAllRecordLoading] = useState(false);
  const [recordPage, setRecordPage] = useState(1);
  const [recordTotalPage, setRecordTotalPage] = useState(1);
  const [recordTotal, setRecordTotal] = useState(0);
  const [minAmountFilter, setMinAmountFilter] = useState("");
  const [currentBalance, setCurrentBalance] = useState({
    available: 0,
    frozen: 0,
  });

  // 接口获取：可充值币种
  const [depositCoins, setDepositCoins] = useState([]);

  // ====================== 加载后台可充值币种 ======================
  const loadDepositCoins = async () => {
    try {
      const res = await coinApi.listQuoteDeposit();
      setDepositCoins(res.data || []);
    } catch (err) {
      console.error("加载充值币种失败", err);
    }
  };

  useEffect(() => {
    loadDepositCoins();
  }, []);

  const showToast = (message, type = "success") => {
    setToast({ message, type, id: Date.now() });
  };

  useEffect(() => {
    if (!toast) return undefined;
    const timer = setTimeout(() => setToast(null), 2600);
    return () => clearTimeout(timer);
  }, [toast]);

  // ====================== 从接口获取当前币种信息 ======================
  const coinInfo = useMemo(() => {
    const c = depositCoins.find((x) => x.coinCode === symbol);
    if (!c)
      return { fullName: symbol, color: "text-white", networks: ["TRC20"] };

    // 接口币种 → 映射到你原有页面结构
    return {
      fullName: c.coinName || c.coinCode,
      color:
        symbol === "USDT"
          ? "text-green-400"
          : symbol === "BTC"
            ? "text-orange-400"
            : "text-blue-400",
      networks: ["TRC20", "ERC20", "BEP20"], // 这里先固定主流3条链，不报错
    };
  }, [symbol, depositCoins]);

  const address = MOCK_ADDRESS[symbol]?.[network] || "无地址";

  const normalizeRecordPage = (data) => {
    if (Array.isArray(data)) {
      return {
        records: data,
        total: data.length,
        pages: 1,
        current: 1,
      };
    }
    return {
      records: Array.isArray(data?.records) ? data.records : [],
      total: Number(data?.total || 0),
      pages: Math.max(1, Number(data?.pages || 1)),
      current: Number(data?.current || 1),
    };
  };

  const loadRechargeRecords = async () => {
    try {
      setRecordLoading(true);
      const res = await rechargeApi.recordList(
        { symbol, pageNo: 1, pageSize: 5 },
        { skipErrorAlert: true },
      );
      const pageData = normalizeRecordPage(res?.data);
      setRecords(pageData.records);
    } catch (err) {
      console.error("加载充值记录失败", err);
      setRecords([]);
    } finally {
      setRecordLoading(false);
    }
  };

  const loadAllRechargeRecords = async (page = recordPage) => {
    try {
      setAllRecordLoading(true);
      const minAmount = Number(minAmountFilter || 0);
      const res = await rechargeApi.recordList(
        {
          symbol,
          pageNo: page,
          pageSize: 10,
          minAmount: Number.isFinite(minAmount) ? minAmount : 0,
        },
        { skipErrorAlert: true },
      );
      const pageData = normalizeRecordPage(res?.data);
      setAllRecords(pageData.records);
      setRecordPage(pageData.current || page);
      setRecordTotalPage(pageData.pages);
      setRecordTotal(pageData.total);
    } catch (err) {
      console.error("加载完整充值记录失败", err);
      setAllRecords([]);
      setRecordTotal(0);
      setRecordTotalPage(1);
    } finally {
      setAllRecordLoading(false);
    }
  };

  const loadCurrentBalance = async () => {
    try {
      const res = await userBalanceApi.list(undefined, { skipErrorAlert: true });
      const list = Array.isArray(res?.data) ? res.data : [];
      const item = list.find((row) => row.symbol === symbol) || {};
      setCurrentBalance({
        available: Number(item.available || 0),
        frozen: Number(item.frozen || 0),
      });
    } catch (err) {
      console.error("加载当前币种余额失败", err);
      setCurrentBalance({ available: 0, frozen: 0 });
    }
  };

  useEffect(() => {
    if (!symbol) return;
    loadRechargeRecords();
    loadCurrentBalance();
  }, [symbol]);

  const copyAddr = async () => {
    try {
      await navigator.clipboard.writeText(address);
      setCopyText("复制成功");
      setTimeout(() => setCopyText("复制地址"), 1500);
    } catch {
      setCopyText("复制失败");
      setTimeout(() => setCopyText("复制地址"), 1500);
    }
  };

  const handleManualRecharge = async (amount) => {
    try {
      setLoading(true);
      setActiveAmount(amount);
      const res = await rechargeApi.manualRecharge(
        { symbol: symbol, amount: amount },
        { skipErrorAlert: true },
      );
      showToast(`充值成功，${amount.toLocaleString("en-US")} ${symbol} 已到账`, "success");
      if (res?.data?.id) {
        setRecords((prev) => [res.data, ...prev.filter((item) => item.id !== res.data.id)].slice(0, 5));
      }
      loadRechargeRecords();
      loadCurrentBalance();
      if (recordModalOpen) loadAllRechargeRecords(1);
    } catch (err) {
      showToast(`充值失败：${err.message || "系统异常"}`, "error");
    } finally {
      setLoading(false);
      setActiveAmount(null);
    }
  };

  // ====================== 加载中 ======================
  if (depositCoins.length === 0) {
    return (
      <div className="min-h-full bg-[#0b1020] text-white flex items-center justify-center">
        加载中...
      </div>
    );
  }

  return (
    <div className="h-full overflow-hidden bg-[#0b1020] px-4 py-4 text-white">
      {toast && (
        <div className="fixed left-1/2 top-[76px] z-[100000] -translate-x-1/2 rounded-xl border border-slate-700 bg-[#111827]/95 px-5 py-3 text-sm text-white shadow-2xl backdrop-blur">
          <div className="flex items-center gap-2">
            <span
              className={`h-2 w-2 rounded-full ${
                toast.type === "error" ? "bg-red-400" : "bg-emerald-400"
              }`}
            />
            <span
              className={
                toast.type === "error" ? "text-red-200" : "text-emerald-200"
              }
            >
              {toast.message}
            </span>
          </div>
        </div>
      )}
      <div className="mx-auto flex h-full max-w-6xl flex-col gap-4">
        <div className="flex shrink-0 items-center justify-between">
          <button
            onClick={() => navigate("/assets")}
            className="flex items-center gap-2 text-sm text-slate-400 hover:text-white transition"
          >
            ← 返回资产中心
          </button>
          <div className="text-xs text-slate-500">
            资产中心 / 充值 / {symbol}
          </div>
        </div>

        <div className="grid min-h-0 flex-1 grid-cols-1 items-stretch gap-6 lg:grid-cols-[2.5fr_1fr]">
          <div className="min-h-0">
            <div className="h-full overflow-hidden rounded-2xl bg-gradient-to-r from-[#0f172a] via-[#111827] to-[#0f172a] p-5 shadow-lg shadow-black/20">
              <div className="flex flex-col gap-4 md:flex-row md:items-start md:justify-between">
                <div>
                  <h1 className="text-2xl font-bold tracking-tight">
                    {symbol} 充值
                  </h1>
                  <p className="mt-1 text-sm text-slate-400">
                    先选择币种和网络，复制地址用于真实充值；测试环境可直接使用快捷金额模拟到账。
                  </p>
                </div>
              </div>

              {/* 网络 */}
              <div className="mt-3">
                <label className="mb-2 block text-sm text-slate-300">
                  网络类型
                </label>
                <select
                  value={network}
                  onChange={(e) => setNetwork(e.target.value)}
                  className="w-full rounded-xl border border-slate-700 bg-[#0d1322] px-4 py-3 text-sm text-white outline-none"
                >
                  {coinInfo.networks.map((n) => (
                    <option key={n} value={n}>
                      {n}
                    </option>
                  ))}
                </select>
              </div>

              {/* 测试充值快捷金额 */}
              <div className="mt-3 rounded-2xl border border-slate-800 bg-[#0d1322] p-4">
                <div className="mb-3 flex items-center justify-between">
                  <div>
                    <div className="text-sm font-medium text-white">测试充值</div>
                    <div className="mt-1 text-xs text-slate-500">
                      点击后立即写入真实余额和充值流水，用于测试合约保证金划入
                    </div>
                  </div>
                  {loading ? (
                    <span className="text-xs text-emerald-300">充值处理中...</span>
                  ) : null}
                </div>
                <div className="grid grid-cols-2 gap-2 md:grid-cols-4">
                  {QUICK_RECHARGE_AMOUNTS.map((item, index) => (
                    <button
                      key={item}
                      disabled={loading}
                      onClick={() => handleManualRecharge(item)}
                      className={`rounded-xl border px-3 py-2.5 text-sm font-medium transition disabled:cursor-not-allowed disabled:opacity-60 ${
                        activeAmount === item
                          ? "border-emerald-300 bg-emerald-500 text-white shadow-lg shadow-emerald-500/20"
                          : index < 3
                            ? "border-emerald-500/30 bg-emerald-500/15 text-emerald-200 hover:bg-emerald-500/25"
                            : index < 6
                              ? "border-blue-500/30 bg-blue-500/15 text-blue-200 hover:bg-blue-500/25"
                              : "border-amber-500/30 bg-amber-500/15 text-amber-200 hover:bg-amber-500/25"
                      }`}
                    >
                      {item.toLocaleString("en-US")} {symbol}
                    </button>
                  ))}
                </div>
              </div>

              {/* 地址卡片 */}
              <div className="mt-4 grid grid-cols-1 gap-4 md:grid-cols-[200px_1fr]">
                <div className="flex items-center justify-center rounded-2xl border border-dashed border-slate-700 bg-[#0d1322] p-5">
                  <div className="flex h-[160px] w-[160px] items-center justify-center rounded-xl bg-white text-slate-900">
                    QR CODE
                  </div>
                </div>
                <div className="flex flex-col justify-between rounded-2xl border border-slate-800 bg-[#0d1322] p-4">
                  <div>
                    <div className="mb-2 text-sm text-slate-400">
                      {symbol} - {network} 充值地址
                    </div>
                    <div
                      className={`rounded-xl bg-[#090d18] p-4 font-mono ${coinInfo.color}`}
                    >
                      {address}
                    </div>
                    <div className="mt-3 flex gap-2">
                      <button
                        onClick={copyAddr}
                        className="rounded-xl bg-blue-600 px-4 py-2 text-sm text-white"
                      >
                        {copyText}
                      </button>
                    </div>
                  </div>
                  <div className="mt-4 flex flex-col gap-1 text-xs text-slate-400">
                    <div>
                      最小充值: <strong>1 {symbol}</strong>
                    </div>
                    <div>
                      到账确认数: <strong>3</strong>
                    </div>
                    <div className="text-red-400">
                      请勿向此地址充值非 {symbol} 资产
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          {/* 右侧记录 */}
          <div className="flex min-h-0 flex-col gap-4 lg:h-full">
            <div className="overflow-hidden rounded-2xl border border-emerald-500/20 bg-[#12182a] p-4 shadow-lg shadow-black/20">
              <div className="mb-3 flex items-center justify-between gap-3">
                <div>
                  <div className="text-sm font-semibold text-white">当前余额</div>
                  <div className="mt-1 text-xs text-slate-500">
                    冻结来自未完成订单或资产锁定
                  </div>
                </div>
              </div>
              <div className="rounded-2xl border border-emerald-500/10 bg-gradient-to-br from-emerald-500/20 via-[#0d1322] to-blue-500/10 p-3.5">
                <div className="text-xs text-slate-400">可用</div>
                <div
                  className="mt-1 truncate whitespace-nowrap text-[clamp(22px,1.9vw,30px)] font-semibold leading-tight text-white"
                  title={formatAmount(currentBalance.available)}
                >
                  {formatShortAmount(currentBalance.available)}
                </div>
              </div>
              <div className="mt-2 grid grid-cols-2 gap-2 text-xs">
                <div className="min-w-0 rounded-xl border border-slate-800 bg-[#0d1322] px-3 py-2">
                  <div className="text-slate-500">冻结</div>
                  <div className="mt-1 truncate whitespace-nowrap text-slate-200" title={formatAmount(currentBalance.frozen)}>
                    {formatShortAmount(currentBalance.frozen)}
                  </div>
                </div>
                <div className="min-w-0 rounded-xl border border-slate-800 bg-[#0d1322] px-3 py-2">
                  <div className="text-slate-500">合计</div>
                  <div className="mt-1 truncate whitespace-nowrap text-slate-200" title={formatAmount(currentBalance.available + currentBalance.frozen)}>
                    {formatShortAmount(currentBalance.available + currentBalance.frozen)}
                  </div>
                </div>
              </div>
            </div>
            <div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-2xl border border-slate-800 bg-[#12182a] p-4 shadow-lg shadow-black/20">
              <div className="mb-3 flex items-center justify-between gap-3">
                <h2 className="text-base font-semibold">最近充值记录</h2>
                <div className="flex shrink-0 items-center gap-2">
                  <button
                    onClick={loadRechargeRecords}
                    className="rounded-lg border border-slate-700 px-2.5 py-1.5 text-xs text-slate-300 hover:bg-slate-800"
                  >
                    刷新
                  </button>
                  <button
                    onClick={() => {
                      setRecordModalOpen(true);
                      loadAllRechargeRecords(1);
                    }}
                    className="rounded-lg bg-emerald-500/15 px-2.5 py-1.5 text-xs text-emerald-300 hover:bg-emerald-500/25"
                  >
                    全部记录
                  </button>
                </div>
              </div>
              {recordLoading ? (
                <div className="flex flex-1 items-center justify-center rounded-xl border border-slate-800 bg-[#0d1322] text-sm text-slate-400">
                  记录加载中...
                </div>
              ) : records.length === 0 ? (
                <div className="flex flex-1 flex-col items-center justify-center rounded-xl border border-slate-800 bg-[#0d1322] px-4 text-center text-sm text-slate-400">
                  <div className="text-slate-300">暂无充值记录</div>
                  <div className="mt-2 text-xs text-slate-500">
                    使用左侧测试充值后，这里会显示真实到账流水
                  </div>
                </div>
              ) : (
                <div className="min-h-0 flex-1 overflow-hidden rounded-xl border border-slate-800 bg-[#0d1322]">
                  {records.slice(0, 4).map((item) => (
                    <div
                      key={item.id}
                      className="border-b border-slate-800/80 px-3 py-2.5 last:border-b-0"
                    >
                      <div className="flex items-start justify-between gap-3 text-sm">
                        <div className="min-w-0 flex-1 space-y-1">
                          <div className={`truncate whitespace-nowrap font-medium ${coinInfo.color}`} title={`+${formatAmount(item.amount)} ${item.symbol}`}>
                            +{formatAmount(item.amount)} {item.symbol}
                          </div>
                          <div
                            className="truncate whitespace-nowrap text-xs text-slate-400"
                            title={`余额 ${formatAmount(item.before)} → ${formatAmount(item.after)}`}
                          >
                            余额 {formatShortAmount(item.before)} → {formatShortAmount(item.after)}
                          </div>
                          <div className="truncate whitespace-nowrap text-xs text-slate-500">
                            {formatTime(item.createdAt)} · {item.remark || "充值"}
                          </div>
                        </div>
                        <span className="shrink-0 rounded-lg bg-emerald-500/10 px-2 py-1 text-xs text-emerald-300">
                          成功
                        </span>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </div>
        </div>
      </div>
      {recordModalOpen && (
        <div className="fixed inset-0 z-[99999] flex items-center justify-center bg-black/60 px-4 backdrop-blur-sm">
          <div className="flex h-[78vh] w-full max-w-4xl flex-col overflow-hidden rounded-2xl border border-slate-700 bg-[#111827] shadow-2xl">
            <div className="flex items-center justify-between border-b border-slate-800 px-5 py-4">
              <div>
                <h3 className="text-lg font-semibold text-white">充值记录</h3>
                <p className="mt-1 text-xs text-slate-500">
                  共 {recordTotal} 条，可按充值金额筛选
                </p>
              </div>
              <button
                onClick={() => setRecordModalOpen(false)}
                className="text-xl text-slate-400 hover:text-white"
              >
                x
              </button>
            </div>
            <div className="flex flex-wrap items-end gap-3 border-b border-slate-800 px-5 py-4">
              <div>
                <label className="mb-1 block text-xs text-slate-400">
                  最小充值额
                </label>
                <input
                  value={minAmountFilter}
                  onChange={(event) => setMinAmountFilter(event.target.value)}
                  placeholder="例如 10000"
                  className="h-10 w-44 rounded-lg border border-slate-700 bg-[#0d1322] px-3 text-sm text-white outline-none focus:border-emerald-400"
                />
              </div>
              <button
                onClick={() => loadAllRechargeRecords(1)}
                className="h-10 rounded-lg bg-emerald-500 px-4 text-sm font-medium text-white hover:bg-emerald-400"
              >
                查询
              </button>
              <button
                onClick={() => {
                  setMinAmountFilter("");
                  setTimeout(() => loadAllRechargeRecords(1), 0);
                }}
                className="h-10 rounded-lg border border-slate-700 px-4 text-sm text-slate-300 hover:bg-slate-800"
              >
                重置
              </button>
            </div>
            <div className="min-h-0 flex-1 overflow-auto px-5 py-4">
              {allRecordLoading ? (
                <div className="flex h-full items-center justify-center text-sm text-slate-400">
                  记录加载中...
                </div>
              ) : allRecords.length === 0 ? (
                <div className="flex h-full items-center justify-center text-sm text-slate-400">
                  暂无符合条件的充值记录
                </div>
              ) : (
                <table className="w-full text-sm">
                  <thead className="sticky top-0 bg-[#111827] text-xs text-slate-500">
                    <tr>
                      <th className="px-3 py-3 text-left">时间</th>
                      <th className="px-3 py-3 text-left">币种</th>
                      <th className="px-3 py-3 text-right">金额</th>
                      <th className="px-3 py-3 text-right">变动前</th>
                      <th className="px-3 py-3 text-right">变动后</th>
                      <th className="px-3 py-3 text-center">状态</th>
                    </tr>
                  </thead>
                  <tbody>
                    {allRecords.map((item) => (
                      <tr key={item.id} className="border-t border-slate-800">
                        <td className="px-3 py-3 text-slate-400">
                          {formatTime(item.createdAt)}
                        </td>
                        <td className="px-3 py-3 text-slate-200">{item.symbol}</td>
                        <td className="px-3 py-3 text-right text-emerald-300">
                          +{formatAmount(item.amount)}
                        </td>
                        <td className="px-3 py-3 text-right text-slate-400">
                          {formatAmount(item.before)}
                        </td>
                        <td className="px-3 py-3 text-right text-slate-200">
                          {formatAmount(item.after)}
                        </td>
                        <td className="px-3 py-3 text-center">
                          <span className="rounded-lg bg-emerald-500/10 px-2 py-1 text-xs text-emerald-300">
                            成功
                          </span>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              )}
            </div>
            <div className="flex items-center justify-between border-t border-slate-800 px-5 py-4 text-sm text-slate-400">
              <span>
                第 {recordPage} / {recordTotalPage} 页
              </span>
              <div className="flex gap-2">
                <button
                  disabled={recordPage <= 1}
                  onClick={() => loadAllRechargeRecords(recordPage - 1)}
                  className="rounded-lg border border-slate-700 px-3 py-1.5 disabled:cursor-not-allowed disabled:opacity-40"
                >
                  上一页
                </button>
                <button
                  disabled={recordPage >= recordTotalPage}
                  onClick={() => loadAllRechargeRecords(recordPage + 1)}
                  className="rounded-lg border border-slate-700 px-3 py-1.5 disabled:cursor-not-allowed disabled:opacity-40"
                >
                  下一页
                </button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
