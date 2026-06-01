import React, { useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import userBalanceApi from "@/js/api/userBalanceApi";
import coinApi from "@/js/api/coinApi"; // 引入
import perpetualApi from "@/js/api/perpetualApi";

function num(value) {
  const n = Number(value || 0);
  return Number.isFinite(n) ? n : 0;
}

export default function Assets() {
  const navigate = useNavigate();
  const [list, setList] = useState([]);
  const [loading, setLoading] = useState(false);
  const [toast, setToast] = useState(null);
  const [perpetualAccount, setPerpetualAccount] = useState(null);
  const [transferOpen, setTransferOpen] = useState(false);
  const [transferDirection, setTransferDirection] = useState("in");
  const [transferAmount, setTransferAmount] = useState("");
  const [transferLoading, setTransferLoading] = useState(false);

  // 充值币种列表（从接口获取）
  const [depositCoins, setDepositCoins] = useState([]);

  // 加载资产
  const loadAssets = async () => {
    try {
      setLoading(true);
      const res = await userBalanceApi.list();
      setList(res.data || []);
    } catch (err) {
      console.error("加载资产失败", err);
      setList([]);
    } finally {
      setLoading(false);
    }
  };

  // ==============================================
  // ✅ 加载可充值计价币（接口动态获取）
  // ==============================================
  const loadDepositCoins = async () => {
    try {
      const res = await coinApi.listQuoteDeposit();
      setDepositCoins(res.data || []);
    } catch (err) {
      console.error("加载充值币种失败", err);
      setDepositCoins([]);
    }
  };

  const loadPerpetualAccount = async () => {
    try {
      const res = await perpetualApi.getAccount({ skipErrorAlert: true });
      setPerpetualAccount(res.data || null);
    } catch (err) {
      console.error("加载合约账户失败", err);
      setPerpetualAccount(null);
    }
  };

  useEffect(() => {
    loadAssets();
    loadDepositCoins(); // 同时加载充值币种
    loadPerpetualAccount();
  }, []);

  const refreshAll = () => {
    loadAssets();
    loadDepositCoins();
    loadPerpetualAccount();
  };

  // 总资产折合 USDT
  const totalUSDT = useMemo(() => {
    return list.reduce((sum, item) => {
      const a = parseFloat(item.available || 0);
      const f = parseFloat(item.frozen || 0);
      if (item.usdtValue != null && !isNaN(item.usdtValue)) {
        return sum + parseFloat(item.usdtValue);
      }
      if (item.symbol === "USDT") return sum + a + f;
      return sum;
    }, 0);
  }, [list]);

  const goDeposit = (symbol) => {
    const canDeposit = depositCoins.some((coin) => coin.coinCode === symbol);
    if (!canDeposit) {
      showToast(`${symbol} 当前未开放充值`, "warning");
      return;
    }
    navigate(`/assets/deposit?symbol=${encodeURIComponent(symbol)}`);
  };

  const showToast = (text, type = "info") => {
    setToast({ text, type });
    window.setTimeout(() => setToast(null), 2200);
  };

  const spotUSDT = useMemo(
    () => list.find((item) => item.symbol === "USDT") || { available: 0 },
    [list],
  );
  const contractAvailable = num(perpetualAccount?.availableMargin);
  const transferAvailable =
    transferDirection === "in" ? num(spotUSDT.available) : contractAvailable;

  const openTransfer = (symbol) => {
    if (symbol !== "USDT") {
      showToast("当前合约保证金账户仅支持 USDT 划转", "warning");
      return;
    }
    setTransferDirection("in");
    setTransferAmount("");
    setTransferOpen(true);
  };

  const fillTransferPercent = (percent) => {
    const value = Math.max(0, transferAvailable * percent);
    setTransferAmount(value > 0 ? value.toFixed(2) : "");
  };

  const submitTransfer = async () => {
    const amount = num(transferAmount);
    if (amount <= 0) {
      showToast("请输入有效划转金额", "warning");
      return;
    }
    if (amount > transferAvailable) {
      showToast("划转金额不能超过当前可用余额", "warning");
      return;
    }
    try {
      setTransferLoading(true);
      const payload = { settleCoin: "USDT", amount };
      if (transferDirection === "in") {
        await perpetualApi.transferIn(payload, { skipErrorAlert: true });
      } else {
        await perpetualApi.transferOut(payload, { skipErrorAlert: true });
      }
      setTransferOpen(false);
      setTransferAmount("");
      await Promise.all([loadAssets(), loadPerpetualAccount()]);
      showToast(
        `已${transferDirection === "in" ? "划入" : "划出"} ${amount.toFixed(2)} USDT`,
        "success",
      );
    } catch (err) {
      showToast(err?.message || "划转失败", "error");
    } finally {
      setTransferLoading(false);
    }
  };

  return (
    <div className="w-full h-full min-h-0 bg-[#0b1020] px-4 py-6 text-white overflow-y-auto">
      {toast && (
        <div
          className={`fixed left-1/2 top-5 z-50 -translate-x-1/2 rounded-xl border px-4 py-2 text-sm shadow-xl ${
            toast.type === "success"
              ? "border-emerald-400/30 bg-emerald-950/90 text-emerald-100"
              : toast.type === "error"
                ? "border-red-400/30 bg-red-950/90 text-red-100"
                : "border-sky-400/30 bg-slate-950/95 text-sky-100"
          }`}
        >
          {toast.text}
        </div>
      )}
      <div className="mx-auto max-w-7xl space-y-6">
        <div className="rounded-2xl border border-slate-800 bg-[#12182a] p-6 shadow-lg shadow-black/10">
          <div className="mb-6 flex flex-col gap-3 md:flex-row md:items-end md:justify-between">
            <div>
              <h2 className="text-2xl font-bold">资产中心</h2>
              <p className="mt-1 text-sm text-slate-400">
                查看现货资产余额，并进行充值、提现、划转操作
              </p>
            </div>

            <button
              onClick={refreshAll}
              className="rounded-xl border border-slate-700 bg-slate-800 px-4 py-2 text-sm text-slate-200 transition hover:bg-slate-700"
            >
              刷新资产
            </button>
          </div>

          {/* 总资产 */}
          <div className="mb-6 rounded-2xl bg-gradient-to-r from-green-500/20 via-emerald-500/10 to-blue-500/20 p-6">
            <p className="text-sm text-slate-300">总资产估值</p>
            <p className="mt-2 text-3xl font-bold">
              {totalUSDT.toFixed(2)} USDT
            </p>
            <p className="mt-2 text-xs text-slate-400">
              演示版：USDT 直接统计，其他币种需对接汇率
            </p>
          </div>

          {/* ✅ 充值中心：接口动态渲染 */}
          <div className="mb-6 rounded-2xl border border-slate-800 bg-[#0d1322] p-5">
            <div className="mb-4 flex flex-col gap-2 md:flex-row md:items-end md:justify-between">
              <div>
                <h3 className="text-lg font-semibold text-white">充值中心</h3>
                <p className="mt-1 text-sm text-slate-400">
                  仅展示平台允许充值的计价币，后台可配置
                </p>
              </div>
            </div>

            <div className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-5">
              {depositCoins.map((coin) => (
                <div
                  key={coin.coinCode}
                  className="rounded-2xl border border-slate-800 bg-[#12182a] p-4 transition hover:border-slate-700 hover:bg-[#151d2f]"
                >
                  <div className="flex items-start justify-between gap-3">
                    <div>
                      <div className="text-base font-semibold text-white">
                        {coin.coinCode}
                      </div>
                      <div className="mt-1 text-xs text-slate-500">
                        {coin.coinName}
                      </div>
                    </div>

                    <span className="rounded-lg bg-blue-500/10 px-2 py-1 text-[10px] text-blue-300">
                      可充值
                    </span>
                  </div>

                  <div className="mt-4 space-y-2">
                    <div>
                      <div className="text-xs text-slate-500">精度</div>
                      <div className="mt-1 text-sm text-slate-200">
                        {coin.precision} 位小数
                      </div>
                    </div>
                  </div>

                  <button
                    onClick={() => goDeposit(coin.coinCode)}
                    className="mt-4 w-full rounded-xl bg-emerald-500 px-3 py-2 text-sm font-medium text-white transition hover:bg-emerald-400"
                  >
                    进入充值
                  </button>
                </div>
              ))}

              {depositCoins.length === 0 && (
                <div className="col-span-full py-6 text-center text-slate-400 text-sm">
                  暂无可用充值币种，请在后台配置【计价币 + 可充值】
                </div>
              )}
            </div>
          </div>

          {/* 资产列表 */}
          <div className="overflow-hidden rounded-2xl border border-slate-800">
            <div className="hidden grid-cols-[1.2fr_1fr_1fr_1fr_1.4fr] bg-[#0d1322] px-5 py-4 text-sm text-slate-400 md:grid">
              <div>币种</div>
              <div>可用</div>
              <div>冻结</div>
              <div>估值(USDT)</div>
              <div className="text-right">操作</div>
            </div>

            {loading ? (
              <div className="py-12 text-center text-sm text-slate-400">
                资产加载中...
              </div>
            ) : list.length === 0 ? (
              <div className="py-12 text-center text-sm text-slate-400">
                暂无资产，可先从上方充值中心进入充值页
              </div>
            ) : (
              <div>
                {list.map((item) => {
                  const available = parseFloat(item.available || 0);
                  const frozen = parseFloat(item.frozen || 0);
                  const usdtValue =
                    item.usdtValue != null && !isNaN(item.usdtValue)
                      ? parseFloat(item.usdtValue)
                      : item.symbol === "USDT"
                        ? available + frozen
                        : 0;

                  return (
                    <div
                      key={item.symbol}
                      className="border-t border-slate-800 first:border-t-0"
                    >
                      <div className="hidden grid-cols-[1.2fr_1fr_1fr_1fr_1.4fr] items-center px-5 py-4 md:grid">
                        <div>
                          <div className="font-semibold text-white">
                            {item.symbol}
                          </div>
                          <div className="mt-1 text-xs text-slate-500">
                            Spot Account
                          </div>
                        </div>

                        <div className="text-sm text-white">
                          {available.toFixed(4)}
                        </div>
                        <div className="text-sm text-slate-300">
                          {frozen.toFixed(4)}
                        </div>
                        <div className="text-sm text-slate-300">
                          {usdtValue.toFixed(2)}
                        </div>

                        <div className="flex justify-end gap-2">
                          <button
                            onClick={() => goDeposit(item.symbol)}
                            disabled={!depositCoins.some((coin) => coin.coinCode === item.symbol)}
                            title={
                              depositCoins.some((coin) => coin.coinCode === item.symbol)
                                ? "进入充值页"
                                : "后台未开放该币种充值"
                            }
                            className={`rounded-lg px-3 py-2 text-xs ${
                              depositCoins.some((coin) => coin.coinCode === item.symbol)
                                ? "bg-emerald-500 text-white hover:bg-emerald-400"
                                : "cursor-not-allowed bg-slate-800 text-slate-500"
                            }`}
                          >
                            充值
                          </button>
                          <button
                            disabled
                            title="提现需要提现单、地址校验和审核流程，当前版本未接入"
                            className="cursor-not-allowed rounded-lg border border-slate-800 bg-slate-900 px-3 py-2 text-xs text-slate-600"
                          >
                            提现
                          </button>
                          <button
                            onClick={() => openTransfer(item.symbol)}
                            disabled={item.symbol !== "USDT"}
                            title={
                              item.symbol === "USDT"
                                ? "现货 USDT 与合约保证金账户互转"
                                : "当前合约保证金账户仅支持 USDT"
                            }
                            className={`rounded-lg border px-3 py-2 text-xs ${
                              item.symbol === "USDT"
                                ? "border-sky-500/30 bg-sky-500/10 text-sky-200 hover:bg-sky-500/20"
                                : "cursor-not-allowed border-slate-800 bg-slate-900 text-slate-600"
                            }`}
                          >
                            划转
                          </button>
                        </div>
                      </div>

                      <div className="space-y-3 px-4 py-4 md:hidden">
                        <div className="flex items-center justify-between">
                          <div className="font-semibold text-white">
                            {item.symbol}
                          </div>
                          <div className="text-sm text-slate-300">
                            ≈ {usdtValue.toFixed(2)} USDT
                          </div>
                        </div>

                        <div className="flex items-center justify-between text-sm">
                          <span className="text-slate-400">可用</span>
                          <span className="text-white">
                            {available.toFixed(4)}
                          </span>
                        </div>
                        <div className="flex items-center justify-between text-sm">
                          <span className="text-slate-400">冻结</span>
                          <span className="text-slate-300">
                            {frozen.toFixed(4)}
                          </span>
                        </div>

                        <div className="flex gap-2 pt-2">
                          <button
                            onClick={() => goDeposit(item.symbol)}
                            disabled={!depositCoins.some((coin) => coin.coinCode === item.symbol)}
                            className={`flex-1 rounded-lg px-3 py-2 text-xs ${
                              depositCoins.some((coin) => coin.coinCode === item.symbol)
                                ? "bg-emerald-500 text-white"
                                : "bg-slate-800 text-slate-500"
                            }`}
                          >
                            充值
                          </button>
                          <button
                            disabled
                            className="flex-1 rounded-lg border border-slate-800 bg-slate-900 px-3 py-2 text-xs text-slate-600"
                          >
                            提现
                          </button>
                          <button
                            onClick={() => openTransfer(item.symbol)}
                            disabled={item.symbol !== "USDT"}
                            className={`flex-1 rounded-lg border px-3 py-2 text-xs ${
                              item.symbol === "USDT"
                                ? "border-sky-500/30 bg-sky-500/10 text-sky-200"
                                : "border-slate-800 bg-slate-900 text-slate-600"
                            }`}
                          >
                            划转
                          </button>
                        </div>
                      </div>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        </div>
      </div>

      {transferOpen && (
        <div className="fixed inset-0 z-40 flex items-center justify-center bg-black/55 px-4">
          <div className="w-full max-w-md rounded-2xl border border-slate-700 bg-[#12182a] p-5 shadow-2xl">
            <div className="mb-4 flex items-center justify-between">
              <div>
                <h3 className="text-lg font-semibold">保证金划转</h3>
                <p className="mt-1 text-xs text-slate-500">
                  现货 USDT 与永续合约保证金账户互转。
                </p>
              </div>
              <button
                onClick={() => setTransferOpen(false)}
                className="rounded-lg px-2 py-1 text-slate-400 hover:bg-slate-800 hover:text-white"
              >
                ×
              </button>
            </div>

            <div className="mb-4 grid grid-cols-2 gap-2 rounded-xl bg-[#0d1322] p-1">
              {[
                ["in", "划入合约"],
                ["out", "划出现货"],
              ].map(([key, label]) => (
                <button
                  key={key}
                  onClick={() => {
                    setTransferDirection(key);
                    setTransferAmount("");
                  }}
                  className={`rounded-lg px-3 py-2 text-sm ${
                    transferDirection === key
                      ? "bg-emerald-500 text-white"
                      : "text-slate-400 hover:text-slate-200"
                  }`}
                >
                  {label}
                </button>
              ))}
            </div>

            <div className="grid grid-cols-2 gap-3 text-sm">
              <div className="rounded-xl border border-slate-800 bg-[#0d1322] p-3">
                <div className="text-xs text-slate-500">现货可用</div>
                <div className="mt-1 font-semibold text-white">
                  {num(spotUSDT.available).toFixed(2)} USDT
                </div>
              </div>
              <div className="rounded-xl border border-slate-800 bg-[#0d1322] p-3">
                <div className="text-xs text-slate-500">合约可用</div>
                <div className="mt-1 font-semibold text-white">
                  {contractAvailable.toFixed(2)} USDT
                </div>
              </div>
            </div>

            <div className="mt-4">
              <div className="mb-1 flex items-center justify-between text-xs">
                <span className="text-slate-400">划转数量</span>
                <span className="text-slate-500">
                  当前最多 {transferAvailable.toFixed(2)} USDT
                </span>
              </div>
              <input
                value={transferAmount}
                onChange={(event) => setTransferAmount(event.target.value)}
                type="number"
                min="0"
                max={transferAvailable}
                placeholder="请输入数量"
                className="h-11 w-full rounded-xl border border-slate-700 bg-[#0d1322] px-3 text-sm text-white outline-none focus:border-emerald-400/70"
              />
              <div className="mt-2 grid grid-cols-4 gap-2">
                {[0.25, 0.5, 0.75, 1].map((item) => (
                  <button
                    key={item}
                    onClick={() => fillTransferPercent(item)}
                    disabled={transferAvailable <= 0}
                    className="rounded-lg border border-slate-700 bg-slate-800 px-2 py-1.5 text-xs text-slate-300 disabled:cursor-not-allowed disabled:text-slate-600"
                  >
                    {Math.round(item * 100)}%
                  </button>
                ))}
              </div>
            </div>

            <div className="mt-5 flex justify-end gap-2">
              <button
                onClick={() => setTransferOpen(false)}
                className="rounded-xl border border-slate-700 px-4 py-2 text-sm text-slate-300 hover:bg-slate-800"
              >
                取消
              </button>
              <button
                onClick={submitTransfer}
                disabled={
                  transferLoading ||
                  num(transferAmount) <= 0 ||
                  num(transferAmount) > transferAvailable
                }
                className="rounded-xl bg-emerald-500 px-4 py-2 text-sm font-medium text-white hover:bg-emerald-400 disabled:cursor-not-allowed disabled:bg-slate-700 disabled:text-slate-400"
              >
                {transferLoading ? "处理中..." : "确认划转"}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
