import React, { useEffect, useMemo, useState } from "react";
import { FiX } from "react-icons/fi";
import coinApi from "@/js/api/coinApi";
import perpetualApi from "@/js/api/perpetualApi";

const DEFAULT_CONTRACT_FORM = {
  symbol: "",
  name: "",
  baseCoin: "",
  quoteCoin: "USDT",
  settleCoin: "USDT",
  pricePrecision: 2,
  amountPrecision: 4,
  minAmount: 0.001,
  minNotional: 5,
  maxLeverage: 100,
  maintenanceMarginRate: 0.5,
  makerFeeRate: 0.02,
  takerFeeRate: 0.05,
  fundingIntervalHours: 8,
  status: 1,
};

const CONTRACT_PAGE_SIZE = 10;

function normalizeBoolean(value) {
  if (typeof value === "boolean") return value;
  if (value === 1 || value === "1") return true;
  if (value === 0 || value === "0") return false;
  return !!value;
}

function normalizeCoin(item) {
  return {
    ...item,
    id: item.id ?? item.ID ?? "",
    coinCode: item.coinCode ?? "",
    coinName: item.coinName ?? "",
    isQuote: normalizeBoolean(item.isQuote),
    status: Number(item.status ?? 1),
  };
}

function normalizeContract(item) {
  return {
    ...item,
    id: item.id ?? item.ID ?? "",
    symbol: item.symbol ?? item.Symbol ?? "",
    name: item.name ?? item.Name ?? "",
    baseCoin: item.baseCoin ?? item.BaseCoin ?? "",
    quoteCoin: item.quoteCoin ?? item.QuoteCoin ?? "USDT",
    settleCoin: item.settleCoin ?? item.SettleCoin ?? "USDT",
    pricePrecision: Number(item.pricePrecision ?? item.PricePrecision ?? 2),
    amountPrecision: Number(item.amountPrecision ?? item.AmountPrecision ?? 4),
    minAmount: Number(item.minAmount ?? item.MinAmount ?? 0.001),
    minNotional: Number(item.minNotional ?? item.MinNotional ?? 5),
    maxLeverage: Number(item.maxLeverage ?? item.MaxLeverage ?? 100),
    maintenanceMarginRate:
      Number(item.maintenanceMarginRate ?? item.MaintenanceMarginRate ?? 0.005) *
      100,
    makerFeeRate: Number(item.makerFeeRate ?? item.MakerFeeRate ?? 0.0002) * 100,
    takerFeeRate: Number(item.takerFeeRate ?? item.TakerFeeRate ?? 0.0005) * 100,
    fundingIntervalHours: Number(
      item.fundingIntervalHours ?? item.FundingIntervalHours ?? 8,
    ),
    status: Number(item.status ?? item.Status ?? 1),
  };
}

function getStatusText(status) {
  return Number(status) === 1 ? "启用" : "禁用";
}

function getStatusClass(status) {
  return Number(status) === 1
    ? "bg-emerald-500/10 text-emerald-400 border border-emerald-500/20"
    : "bg-slate-500/10 text-slate-300 border border-slate-500/20";
}

function RequiredLabel({ children }) {
  return (
    <label className="mb-2 block text-sm text-slate-300">
      {children}
      <span className="ml-1 text-red-400">*</span>
    </label>
  );
}

function FieldError({ children }) {
  if (!children) return null;
  return <div className="mt-1 text-xs text-red-300">{children}</div>;
}

function ContractFormFields({
  form,
  setForm,
  coinOptions,
  quoteCoinOptions,
  handleInputChange,
  errors = {},
}) {
  return (
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
      {[
        ["baseCoin", "标的币", "select-base"],
        ["quoteCoin", "计价币", "select-quote"],
        ["settleCoin", "保证金币种", "select-settle"],
      ].map(([name, label, type]) => (
        <div key={name}>
          <RequiredLabel>{label}</RequiredLabel>
          <select
            name={name}
            value={form[name]}
            onChange={handleInputChange(setForm)}
            className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
          >
            {(type === "select-base" ? coinOptions : quoteCoinOptions).map((c) => (
              <option key={`${name}-${c.id || c.coinCode}`} value={c.coinCode}>
                {c.coinCode} ({c.coinName})
              </option>
            ))}
          </select>
          <FieldError>{errors[name]}</FieldError>
        </div>
      ))}

      <div>
        <label className="mb-2 block text-sm text-slate-300">合约标识</label>
        <input
          value={form.symbol}
          readOnly
          className="w-full rounded-xl border border-slate-700 bg-slate-800 px-3 py-2.5 text-gray-300"
        />
      </div>

      <div>
        <label className="mb-2 block text-sm text-slate-300">合约名称</label>
        <input
          value={form.name}
          readOnly
          className="w-full rounded-xl border border-slate-700 bg-slate-800 px-3 py-2.5 text-gray-300"
        />
      </div>

      {[
        ["pricePrecision", "价格精度", 1],
        ["amountPrecision", "数量精度", 1],
        ["minAmount", "最小下单数量", "any"],
        ["minNotional", "最小名义价值", "any"],
        ["maxLeverage", "最大杠杆", 1],
        ["maintenanceMarginRate", "维持保证金率(%)", "any"],
        ["makerFeeRate", "Maker手续费(%)", "any"],
        ["takerFeeRate", "Taker手续费(%)", "any"],
        ["fundingIntervalHours", "资金费周期(小时)", 1],
      ].map(([name, label, step]) => (
        <div key={name}>
          <RequiredLabel>{label}</RequiredLabel>
          <input
            type="number"
            step={step}
            min="0"
            name={name}
            value={form[name]}
            onChange={handleInputChange(setForm)}
            className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
          />
          <FieldError>{errors[name]}</FieldError>
        </div>
      ))}

      <div>
        <label className="mb-2 block text-sm text-slate-300">状态</label>
        <select
          name="status"
          value={form.status}
          onChange={handleInputChange(setForm)}
          className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
        >
          <option value={1}>启用</option>
          <option value={0}>禁用</option>
        </select>
      </div>
    </div>
  );
}

export default function AdminPerpetualPair() {
  const [coinOptions, setCoinOptions] = useState([]);
  const [contractList, setContractList] = useState([]);
  const [total, setTotal] = useState(0);
  const [contractForm, setContractForm] = useState(DEFAULT_CONTRACT_FORM);
  const [editForm, setEditForm] = useState(DEFAULT_CONTRACT_FORM);
  const [contractFormErrors, setContractFormErrors] = useState({});
  const [createVisible, setCreateVisible] = useState(false);
  const [editVisible, setEditVisible] = useState(false);
  const [searchKeyword, setSearchKeyword] = useState("");
  const [pageNo, setPageNo] = useState(1);
  const [coinLoading, setCoinLoading] = useState(false);
  const [contractLoading, setContractLoading] = useState(false);
  const [createLoading, setCreateLoading] = useState(false);
  const [updateLoading, setUpdateLoading] = useState(false);
  const [deleteId, setDeleteId] = useState("");
  const [toast, setToast] = useState(null);

  const quoteCoinOptions = useMemo(() => {
    return coinOptions.filter((c) => c.isQuote === true);
  }, [coinOptions]);

  const totalPage = useMemo(() => {
    return Math.max(1, Math.ceil(total / CONTRACT_PAGE_SIZE));
  }, [total]);

  const hasPrev = pageNo > 1;
  const hasNext = pageNo < totalPage;

  const handleInputChange = (setter) => (e) => {
    const { name, value, type } = e.target;
    setContractFormErrors((prev) => ({ ...prev, [name]: "" }));
    setter((prev) => ({
      ...prev,
      [name]: type === "number" ? Number(value) : value,
    }));
  };

  const showToast = (message, type = "success") => {
    setToast({ message, type, id: Date.now() });
  };

  useEffect(() => {
    if (!toast) return undefined;
    const timer = setTimeout(() => setToast(null), 2400);
    return () => clearTimeout(timer);
  }, [toast]);

  useEffect(() => {
    if (pageNo > totalPage) {
      setPageNo(totalPage);
    }
  }, [pageNo, totalPage]);

  const handlePageChange = (nextPage) => {
    if (nextPage < 1 || nextPage > totalPage) return;
    setPageNo(nextPage);
  };

  const handleSearchKeywordChange = (event) => {
    setSearchKeyword(event.target.value);
    setPageNo(1);
  };

  const handleResetSearch = () => {
    setSearchKeyword("");
    setPageNo(1);
  };

  const loadCoinList = async () => {
    try {
      setCoinLoading(true);
      const res = await coinApi.list({ pageNo: 1, pageSize: 100 });
      const records = Array.isArray(res?.data?.records) ? res.data.records : [];
      setCoinOptions(records.map(normalizeCoin));
    } catch (err) {
      console.error("加载币种失败", err);
      setCoinOptions([]);
    } finally {
      setCoinLoading(false);
    }
  };

  const loadContractList = async () => {
    try {
      setContractLoading(true);
      const res = await perpetualApi.getAdminContractList(
        {
          pageNo,
          pageSize: CONTRACT_PAGE_SIZE,
          keyword: searchKeyword.trim(),
        },
        { skipErrorAlert: true },
      );
      const pageData = res?.data || {};
      const records = Array.isArray(pageData.records) ? pageData.records : [];
      setContractList(records.map(normalizeContract));
      setTotal(Number(pageData.total || 0));
    } catch (err) {
      console.error("获取永续合约列表失败", err);
      setContractList([]);
      setTotal(0);
    } finally {
      setContractLoading(false);
    }
  };

  useEffect(() => {
    loadCoinList();
  }, []);

  useEffect(() => {
    loadContractList();
  }, [pageNo, searchKeyword]);

  // 币种列表加载完成后，为新增表单自动选择一个默认币种，减少后台创建时的无效操作。
  useEffect(() => {
    if (coinOptions.length === 0) return;
    setContractForm((prev) => {
      const defaultBase = prev.baseCoin || coinOptions[0]?.coinCode || "";
      const defaultQuote = prev.quoteCoin || quoteCoinOptions[0]?.coinCode || "USDT";
      const defaultSettle = prev.settleCoin || quoteCoinOptions[0]?.coinCode || defaultQuote;
      return {
        ...prev,
        baseCoin: defaultBase,
        quoteCoin: defaultQuote,
        settleCoin: defaultSettle,
      };
    });
  }, [coinOptions, quoteCoinOptions]);

  useEffect(() => {
    const base = contractForm.baseCoin?.trim();
    const quote = contractForm.quoteCoin?.trim();
    if (base && quote) {
      setContractForm((prev) => ({
        ...prev,
        symbol: `${base}${quote}`.toUpperCase(),
        name: `${base}/${quote}`.toUpperCase(),
        settleCoin: prev.settleCoin || quote.toUpperCase(),
      }));
    } else {
      setContractForm((prev) => ({ ...prev, symbol: "", name: "" }));
    }
  }, [contractForm.baseCoin, contractForm.quoteCoin]);

  useEffect(() => {
    const base = editForm.baseCoin?.trim();
    const quote = editForm.quoteCoin?.trim();
    if (base && quote) {
      setEditForm((prev) => ({
        ...prev,
        symbol: `${base}${quote}`.toUpperCase(),
        name: `${base}/${quote}`.toUpperCase(),
        settleCoin: prev.settleCoin || quote.toUpperCase(),
      }));
    } else {
      setEditForm((prev) => ({ ...prev, symbol: "", name: "" }));
    }
  }, [editForm.baseCoin, editForm.quoteCoin]);

  const buildContractSubmitData = (form) => {
    const base = form.baseCoin?.trim().toUpperCase();
    const quote = form.quoteCoin?.trim().toUpperCase();
    const settle = form.settleCoin?.trim().toUpperCase();

    return {
      ...form,
      ID: Number(form.id || form.ID || 0),
      symbol: `${base}${quote}`,
      name: `${base}/${quote}`,
      baseCoin: base,
      quoteCoin: quote,
      settleCoin: settle,
      pricePrecision: Number(form.pricePrecision),
      amountPrecision: Number(form.amountPrecision),
      minAmount: Number(form.minAmount),
      minNotional: Number(form.minNotional),
      maxLeverage: Number(form.maxLeverage),
      maintenanceMarginRate: Number(form.maintenanceMarginRate) / 100,
      makerFeeRate: Number(form.makerFeeRate) / 100,
      takerFeeRate: Number(form.takerFeeRate) / 100,
      fundingIntervalHours: Number(form.fundingIntervalHours),
      status: Number(form.status),
    };
  };

  const validateContractForm = (form, currentId = "") => {
    const base = form.baseCoin?.trim().toUpperCase();
    const quote = form.quoteCoin?.trim().toUpperCase();
    const settle = form.settleCoin?.trim().toUpperCase();
    const errors = {};

    if (!base || !quote || !settle) {
      if (!base) errors.baseCoin = "请选择标的币";
      if (!quote) errors.quoteCoin = "请选择计价币";
      if (!settle) errors.settleCoin = "请选择保证金币种";
      setContractFormErrors(errors);
      showToast("请选择标的币、计价币和保证金币种", "error");
      return false;
    }
    if (base === quote) {
      setContractFormErrors({
        baseCoin: "标的币和计价币不能相同",
        quoteCoin: "标的币和计价币不能相同",
      });
      showToast("标的币和计价币不能相同", "error");
      return false;
    }
    const symbol = `${base}${quote}`;
    if (
      contractList.some(
        (item) => item.symbol === symbol && String(item.id) !== String(currentId),
      )
    ) {
      setContractFormErrors({
        baseCoin: "该永续合约已存在",
        quoteCoin: "该永续合约已存在",
      });
      showToast("该永续合约已存在", "error");
      return false;
    }
    setContractFormErrors({});
    return true;
  };

  const handleCreateContract = async () => {
    if (!validateContractForm(contractForm)) return;

    try {
      setCreateLoading(true);
      await perpetualApi.createContract(buildContractSubmitData(contractForm));
      setCreateVisible(false);
      setContractForm(DEFAULT_CONTRACT_FORM);
      setContractFormErrors({});
      await loadContractList();
      showToast("创建成功");
    } catch (err) {
      console.error("创建永续合约失败", err);
      showToast("创建失败：" + (err?.message || "参数错误"), "error");
    } finally {
      setCreateLoading(false);
    }
  };

  const handleOpenEdit = (item) => {
    setEditForm({ ...DEFAULT_CONTRACT_FORM, ...item });
    setContractFormErrors({});
    setEditVisible(true);
  };

  const handleCloseEdit = () => {
    setEditVisible(false);
    setEditForm(DEFAULT_CONTRACT_FORM);
    setContractFormErrors({});
  };

  const handleOpenCreate = () => {
    setContractForm(DEFAULT_CONTRACT_FORM);
    setContractFormErrors({});
    setCreateVisible(true);
  };

  const handleCloseCreate = () => {
    if (createLoading) return;
    setCreateVisible(false);
    setContractForm(DEFAULT_CONTRACT_FORM);
    setContractFormErrors({});
  };

  const handleUpdateContract = async () => {
    if (!validateContractForm(editForm, editForm.id)) return;

    try {
      setUpdateLoading(true);
      await perpetualApi.updateContract(buildContractSubmitData(editForm));
      handleCloseEdit();
      await loadContractList();
      showToast("修改成功");
    } catch (err) {
      console.error("修改永续合约失败", err);
      showToast("修改失败：" + (err?.message || "参数错误"), "error");
    } finally {
      setUpdateLoading(false);
    }
  };

  const handleDeleteContract = async (item) => {
    if (!item?.id) {
      showToast("未获取到永续合约ID", "error");
      return;
    }
    if (!window.confirm(`确定删除 ${item.symbol} 吗？删除后该合约不会再出现在交易页。`)) {
      return;
    }

    try {
      setDeleteId(String(item.id));
      await perpetualApi.deleteContract({ id: item.id });
      await loadContractList();
      showToast("删除成功");
    } catch (err) {
      console.error("删除永续合约失败", err);
      showToast("删除失败：" + (err?.message || "参数错误"), "error");
    } finally {
      setDeleteId("");
    }
  };

  return (
    <>
    <div className="h-full min-h-0 w-full overflow-y-auto bg-[#0b1020] p-6 text-white">
      <div className="mx-auto max-w-7xl space-y-6">
        <div className="flex flex-col gap-3 md:flex-row md:items-end md:justify-between">
          <div>
            <h1 className="text-2xl font-bold tracking-tight">永续合约管理</h1>
            <p className="mt-1 text-sm text-slate-400">
              管理永续合约交易对、保证金币种、杠杆、保证金率、手续费和资金费周期
            </p>
          </div>
          <div className="rounded-2xl border border-slate-800 bg-slate-900/80 px-4 py-3 text-center">
            <div className="text-xs text-slate-400">永续合约数量</div>
            <div className="mt-1 text-center text-lg font-semibold text-white">
              {total}
            </div>
          </div>
        </div>

        <div className="rounded-2xl border border-slate-800 bg-[#12182a] p-6 shadow-lg shadow-black/10">
          <div className="mb-5 flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-end">
            <div className="flex w-full flex-col gap-2 sm:w-auto sm:flex-row">
              <input
                value={searchKeyword}
                onChange={handleSearchKeywordChange}
                placeholder="搜索名称 / 标识 / 币种"
                className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-sm text-white outline-none transition focus:border-blue-500 sm:w-64"
              />
              <button
                type="button"
                onClick={handleResetSearch}
                className="rounded-xl border border-slate-700 bg-slate-800 px-4 py-2.5 text-sm font-medium text-slate-200 hover:bg-slate-700"
              >
                重置
              </button>
              <button
                type="button"
                onClick={handleOpenCreate}
                className="rounded-xl bg-blue-600 px-4 py-2.5 text-sm font-medium text-white transition hover:bg-blue-700"
              >
                新增
              </button>
            </div>
          </div>

          <div className="overflow-hidden rounded-2xl border border-slate-800">
            <div className="overflow-hidden">
              <table className="w-full table-fixed text-xs xl:text-sm">
                <colgroup>
                  <col className="w-[5%]" />
                  <col className="w-[12%]" />
                  <col className="w-[14%]" />
                  <col className="w-[9%]" />
                  <col className="w-[15%]" />
                  <col className="w-[15%]" />
                  <col className="w-[11%]" />
                  <col className="w-[9%]" />
                  <col className="w-[10%]" />
                </colgroup>
                <thead className="bg-[#0d1322] text-slate-300">
                  <tr className="border-b border-slate-800">
                    {[
                      "序号",
                      "交易对",
                      "保证金",
                      "精度",
                      "下单限制",
                      "风险参数",
                      "手续费",
                      "资金费/状态",
                      "操作",
                    ].map((title) => (
                      <th key={title} className="px-2 py-3 text-center font-medium">
                        {title}
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {contractLoading ? (
                    <tr>
                      <td colSpan={9} className="py-10 text-center text-slate-400">
                        加载中...
                      </td>
                    </tr>
                  ) : contractList.length === 0 ? (
                    <tr>
                      <td colSpan={9} className="py-10 text-center text-slate-400">
                        <div className="flex flex-col items-center gap-3">
                          <div>
                            <div className="text-sm text-slate-300">
                              {searchKeyword ? "未找到匹配的永续合约" : "暂无永续合约"}
                            </div>
                            <div className="mt-1 text-xs text-slate-500">
                              {searchKeyword
                                ? "请调整搜索条件后再试"
                                : "创建合约配置后，永续合约交易页才会展示可交易市场"}
                            </div>
                          </div>
                          {!searchKeyword ? (
                            <button
                              type="button"
                              onClick={handleOpenCreate}
                              className="rounded-xl bg-blue-600 px-4 py-2 text-sm font-medium text-white transition hover:bg-blue-700"
                            >
                              新增
                            </button>
                          ) : null}
                        </div>
                      </td>
                    </tr>
                  ) : (
                    contractList.map((item, index) => (
                      <tr
                        key={item.id || item.symbol}
                        className="border-b border-slate-800 bg-[#12182a] transition hover:bg-[#182033]"
                      >
                        <td className="px-2 py-4 text-center text-slate-300">
                          {(pageNo - 1) * CONTRACT_PAGE_SIZE + index + 1}
                        </td>
                        <td className="px-2 py-4 text-center">
                          <div className="font-semibold text-white">
                            {item.name}
                          </div>
                          <div className="mt-1 text-[11px] text-slate-500">
                            标识 {item.symbol}
                          </div>
                        </td>
                        <td className="px-2 py-4 text-center text-slate-300">
                          {item.settleCoin}
                        </td>
                        <td className="px-2 py-4 text-center text-slate-300">
                          {item.pricePrecision}/{item.amountPrecision}
                        </td>
                        <td className="px-2 py-4 text-center text-slate-300">
                          <div>数量 {item.minAmount}</div>
                          <div className="mt-1 text-[11px] text-slate-500">
                            名义 {item.minNotional} USDT
                          </div>
                        </td>
                        <td className="px-2 py-4 text-center text-slate-300">
                          <div>{item.maxLeverage}x</div>
                          <div className="mt-1 text-[11px] text-slate-500">
                            维持 {item.maintenanceMarginRate}%
                          </div>
                        </td>
                        <td className="px-2 py-4 text-center text-slate-300">
                          <div>Maker {item.makerFeeRate}%</div>
                          <div className="mt-1 text-[11px] text-slate-500">
                            Taker {item.takerFeeRate}%
                          </div>
                        </td>
                        <td className="px-2 py-4 text-center">
                          <div className="mb-1 text-slate-300">
                            {item.fundingIntervalHours}小时
                          </div>
                          <span
                            className={`inline-flex min-w-[56px] items-center justify-center rounded-full px-2 py-1 text-xs ${getStatusClass(item.status)}`}
                          >
                            {getStatusText(item.status)}
                          </span>
                        </td>
                        <td className="px-2 py-4">
                          <div className="flex items-center justify-center gap-1.5">
                            <button
                              type="button"
                              onClick={() => handleOpenEdit(item)}
                              className="rounded-lg bg-amber-500 px-2.5 py-1.5 text-xs font-medium text-white transition hover:bg-amber-600"
                            >
                              修改
                            </button>
                            <button
                              type="button"
                              onClick={() => handleDeleteContract(item)}
                              disabled={deleteId === String(item.id)}
                              className="rounded-lg bg-red-600 px-2.5 py-1.5 text-xs font-medium text-white transition hover:bg-red-700 disabled:cursor-not-allowed disabled:opacity-60"
                            >
                              {deleteId === String(item.id) ? "删除中..." : "删除"}
                            </button>
                          </div>
                        </td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            </div>
          </div>

          <div className="mt-5 flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
            <div className="text-sm text-slate-400">
              共 <span className="text-white">{total}</span> 条，当前第{" "}
              <span className="text-white">{pageNo}</span> /{" "}
              <span className="text-white">{totalPage}</span> 页
            </div>

            <div className="flex items-center gap-3">
              <button
                disabled={!hasPrev}
                onClick={() => handlePageChange(pageNo - 1)}
                className="rounded-lg border border-slate-700 bg-slate-800 px-4 py-2 text-sm text-slate-200 transition hover:bg-slate-700 disabled:cursor-not-allowed disabled:opacity-40"
              >
                上一页
              </button>

              <span className="text-sm text-slate-300">第 {pageNo} 页</span>

              <button
                disabled={!hasNext}
                onClick={() => handlePageChange(pageNo + 1)}
                className="rounded-lg bg-blue-600 px-4 py-2 text-sm text-white transition hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-40"
              >
                下一页
              </button>
            </div>
          </div>
        </div>
      </div>

      {createVisible && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4 backdrop-blur-sm">
          <div className="max-h-[90vh] w-full max-w-5xl overflow-hidden rounded-2xl border border-slate-700 bg-[#12182a] shadow-2xl shadow-black/40">
            <div className="flex items-center justify-between border-b border-slate-800 px-6 py-4">
              <div>
                <h2 className="text-lg font-semibold">新增永续合约</h2>
                <p className="mt-1 text-xs text-slate-400">
                  标的币 + 计价币生成合约标识，保证金币种独立配置
                </p>
              </div>
              <button
                type="button"
                onClick={handleCloseCreate}
                className="flex h-8 w-8 items-center justify-center rounded-lg text-slate-400 transition hover:bg-slate-800 hover:text-white"
                aria-label="关闭弹窗"
              >
                <FiX />
              </button>
            </div>

            <div className="max-h-[calc(90vh-146px)] overflow-y-auto px-6 py-5">
              <ContractFormFields
                form={contractForm}
                setForm={setContractForm}
                coinOptions={coinOptions}
                quoteCoinOptions={quoteCoinOptions}
                handleInputChange={handleInputChange}
                errors={contractFormErrors}
              />
            </div>

            <div className="flex justify-end gap-3 border-t border-slate-800 px-6 py-4">
              <button
                type="button"
                onClick={() => {
                  setContractForm(DEFAULT_CONTRACT_FORM);
                  setContractFormErrors({});
                }}
                disabled={createLoading}
                className="rounded-xl border border-slate-700 bg-slate-800 px-6 py-2.5 text-sm font-medium text-slate-200 transition hover:bg-slate-700 disabled:cursor-not-allowed disabled:opacity-60"
              >
                重置
              </button>
              <button
                type="button"
                onClick={handleCreateContract}
                disabled={createLoading}
                className="rounded-xl bg-blue-600 px-6 py-2.5 text-sm font-medium text-white transition hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-60"
              >
                {createLoading ? "创建中..." : "创建"}
              </button>
            </div>
          </div>
        </div>
      )}

      {editVisible && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4 backdrop-blur-sm">
          <div className="max-h-[90vh] w-full max-w-5xl overflow-hidden rounded-2xl border border-slate-700 bg-[#12182a] shadow-2xl shadow-black/40">
            <div className="flex items-center justify-between border-b border-slate-800 px-6 py-4">
              <div>
                <h2 className="text-lg font-semibold">修改永续合约</h2>
                <p className="mt-1 text-xs text-slate-400">
                  修改精度、最小下单限制、杠杆、费率、资金费周期和启停状态
                </p>
              </div>
              <button
                type="button"
                onClick={handleCloseEdit}
                className="flex h-8 w-8 items-center justify-center rounded-lg border border-slate-700 bg-slate-800 text-lg leading-none text-slate-300 transition hover:bg-slate-700 hover:text-white"
                aria-label="关闭弹窗"
              >
                ×
              </button>
            </div>

            <div className="max-h-[calc(90vh-146px)] overflow-y-auto px-6 py-5">
              <ContractFormFields
                form={editForm}
                setForm={setEditForm}
                coinOptions={coinOptions}
                quoteCoinOptions={quoteCoinOptions}
                handleInputChange={handleInputChange}
                errors={contractFormErrors}
              />
            </div>

            <div className="flex justify-end gap-3 border-t border-slate-800 px-6 py-4">
              <button
                type="button"
                onClick={handleCloseEdit}
                disabled={updateLoading}
                className="rounded-xl border border-slate-700 bg-slate-800 px-6 py-2.5 text-sm font-medium text-slate-200 transition hover:bg-slate-700 disabled:cursor-not-allowed disabled:opacity-60"
              >
                取消
              </button>
              <button
                type="button"
                onClick={handleUpdateContract}
                disabled={updateLoading}
                className="rounded-xl bg-amber-500 px-6 py-2.5 text-sm font-medium text-white transition hover:bg-amber-600 disabled:cursor-not-allowed disabled:opacity-60"
              >
                {updateLoading ? "保存中..." : "保存"}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
      {toast && (
        <div className="fixed left-1/2 top-[76px] z-[100000] -translate-x-1/2 rounded-lg border border-slate-700 bg-[#151d2f] px-5 py-2.5 text-sm text-white shadow-xl">
          <span
            className={`mr-2 inline-block h-1.5 w-1.5 rounded-full ${
              toast.type === "error" ? "bg-red-400" : "bg-emerald-400"
            }`}
          />
          {toast.message}
        </div>
      )}
    </>
  );
}
