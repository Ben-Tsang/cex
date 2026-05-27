import React, { useState } from "react";

export default function Futures() {
  const [side, setSide] = useState("long");
  const [tab, setTab] = useState("position");

  return (
    <div className="h-screen bg-[#0F1118] text-white p-2">
      <div className="grid h-full grid-cols-1 xl:grid-cols-12 gap-2">
        {/* 左：K线 + 持仓 */}
        <div className="xl:col-span-7 grid grid-rows-[minmax(0,1fr)_260px] gap-2">
          {/* K线 */}
          <div className="bg-[#151d2f] rounded-xl border border-[#243244] flex flex-col">
            <div className="px-4 py-3 border-b border-[#243244] flex justify-between">
              <div>BTC/USDT 永续</div>
              <div className="text-green-400">56328.4 +2.3%</div>
            </div>

            <div className="flex-1 flex items-center justify-center text-gray-500">
              K线图（接入 lightweight-charts）
            </div>
          </div>

          {/* 持仓/委托 */}
          <div className="bg-[#151d2f] rounded-xl border border-[#243244] flex flex-col">
            <div className="flex gap-6 px-4 py-3 border-b border-[#243244]">
              <button
                onClick={() => setTab("position")}
                className={
                  tab === "position" ? "text-green-400" : "text-gray-400"
                }
              >
                当前持仓
              </button>
              <button
                onClick={() => setTab("order")}
                className={tab === "order" ? "text-green-400" : "text-gray-400"}
              >
                当前委托
              </button>
              <button
                onClick={() => setTab("history")}
                className={
                  tab === "history" ? "text-green-400" : "text-gray-400"
                }
              >
                历史记录
              </button>
            </div>

            <div className="flex-1 flex items-center justify-center text-gray-500">
              {tab === "position" && "暂无持仓"}
              {tab === "order" && "暂无委托"}
              {tab === "history" && "暂无历史"}
            </div>
          </div>
        </div>

        {/* 中：订单簿 */}
        <div className="xl:col-span-2 flex flex-col gap-2">
          <div className="bg-[#151d2f] rounded-xl border border-[#243244] flex flex-col flex-1">
            <div className="px-4 py-3 border-b border-[#243244]">订单簿</div>

            <div className="flex-1 flex items-center justify-center text-gray-500">
              买卖盘口
            </div>
          </div>

          <div className="bg-[#151d2f] rounded-xl border border-[#243244] flex flex-col flex-1">
            <div className="px-4 py-3 border-b border-[#243244]">最新成交</div>

            <div className="flex-1 flex items-center justify-center text-gray-500">
              成交记录
            </div>
          </div>
        </div>

        {/* 右：交易 */}
        <div className="xl:col-span-3 bg-[#151d2f] rounded-xl border border-[#243244] flex flex-col">
          {/* 模式 */}
          <div className="px-4 py-3 border-b border-[#243244] flex justify-between items-center">
            <div className="text-sm">逐仓 20x</div>
            <div className="text-xs text-gray-400">资金费率 0.01%</div>
          </div>

          {/* 开多开空 */}
          <div className="flex gap-2 px-4 py-3 border-b border-[#243244]">
            <button
              onClick={() => setSide("long")}
              className={`flex-1 py-2 rounded-lg ${
                side === "long"
                  ? "bg-green-500"
                  : "bg-green-500/10 text-green-400"
              }`}
            >
              开多
            </button>

            <button
              onClick={() => setSide("short")}
              className={`flex-1 py-2 rounded-lg ${
                side === "short" ? "bg-red-500" : "bg-red-500/10 text-red-400"
              }`}
            >
              开空
            </button>
          </div>

          {/* 表单 */}
          <div className="flex-1 px-4 py-4 flex flex-col justify-between space-y-3">
            <input
              placeholder="价格"
              className="w-full p-3 bg-[#0d1422] rounded-lg border border-[#243244]"
            />

            <input
              placeholder="数量"
              className="w-full p-3 bg-[#0d1422] rounded-lg border border-[#243244]"
            />

            <div className="grid grid-cols-4 gap-2">
              {[25, 50, 75, 100].map((p) => (
                <button key={p} className="bg-[#0d1422] py-2 rounded text-xs">
                  {p}%
                </button>
              ))}
            </div>

            <button
              className={`w-full py-3 rounded-lg ${
                side === "long" ? "bg-green-500" : "bg-red-500"
              }`}
            >
              {side === "long" ? "开多" : "开空"}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
