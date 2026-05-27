import React, { useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import userBalanceApi from "@/js/api/userBalanceApi";
import coinApi from "@/js/api/coinApi"; // 引入

export default function Assets() {
  const navigate = useNavigate();
  const [list, setList] = useState([]);
  const [loading, setLoading] = useState(false);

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

  useEffect(() => {
    loadAssets();
    loadDepositCoins(); // 同时加载充值币种
  }, []);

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
    navigate(`/assets/deposit?symbol=${encodeURIComponent(symbol)}`);
  };

  const goWithdraw = (symbol) => {
    navigate(`/assets/withdraw?symbol=${encodeURIComponent(symbol)}`);
  };

  const goTransfer = (symbol) => {
    navigate(`/assets/transfer?symbol=${encodeURIComponent(symbol)}`);
  };

  return (
    <div className="w-full h-full min-h-0 bg-[#0b1020] px-4 py-6 text-white overflow-y-auto">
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
              onClick={() => {
                loadAssets();
                loadDepositCoins();
              }}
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

          {/* ============================================== */}
          {/* ✅ 充值中心：接口动态渲染 */}
          {/* ============================================== */}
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
                            className="rounded-lg bg-emerald-500 px-3 py-2 text-xs text-white"
                          >
                            充值
                          </button>
                          <button
                            onClick={() => goWithdraw(item.symbol)}
                            className="rounded-lg border border-slate-700 bg-slate-800 px-3 py-2 text-xs text-slate-200"
                          >
                            提现
                          </button>
                          <button
                            onClick={() => goTransfer(item.symbol)}
                            className="rounded-lg border border-slate-700 bg-slate-800 px-3 py-2 text-xs text-slate-200"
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
                            className="flex-1 rounded-lg bg-emerald-500 px-3 py-2 text-xs text-white"
                          >
                            充值
                          </button>
                          <button
                            onClick={() => goWithdraw(item.symbol)}
                            className="flex-1 rounded-lg border border-slate-700 bg-slate-800 px-3 py-2 text-xs text-slate-200"
                          >
                            提现
                          </button>
                          <button
                            onClick={() => goTransfer(item.symbol)}
                            className="flex-1 rounded-lg border border-slate-700 bg-slate-800 px-3 py-2 text-xs text-slate-200"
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
    </div>
  );
}
