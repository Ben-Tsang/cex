import React, { useEffect, useMemo, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { FiX } from "react-icons/fi";
import pairApi from "@/js/api/pairApi";
import coinApi from "@/js/api/coinApi";
import perpetualApi from "@/js/api/perpetualApi";

const DEFAULT_FORM = {
  id: "",
  symbol: "",
  name: "",
  baseCoin: "",
  quoteCoin: "",
  pricePrecision: 2,
  amountPrecision: 4,
  minAmount: 0.0001,
  minTotal: 1,
  status: 1,
};

const DEFAULT_CONTRACT_FORM = {
  symbol: "",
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

const INITIAL_CONTRACTS = [
  {
    ...DEFAULT_CONTRACT_FORM,
    symbol: "BTCUSDT",
    baseCoin: "BTC",
    amountPrecision: 4,
    minAmount: 0.001,
    maxLeverage: 100,
  },
  {
    ...DEFAULT_CONTRACT_FORM,
    symbol: "ETHUSDT",
    baseCoin: "ETH",
    amountPrecision: 3,
    minAmount: 0.01,
    maxLeverage: 75,
  },
];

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

function normalizeMarket(item) {
  return {
    ...item,
    id: item.id ?? item.ID ?? "",
    symbol: item.symbol ?? "",
    name: item.name ?? "",
    baseCoin: item.baseCoin ?? "",
    quoteCoin: item.quoteCoin ?? "",
    pricePrecision: Number(item.pricePrecision ?? 2),
    amountPrecision: Number(item.amountPrecision ?? 4),
    minAmount: Number(item.minAmount ?? 0.0001),
    minTotal: Number(item.minTotal ?? 1),
    status: Number(item.status ?? 1),
  };
}

function normalizeContract(item) {
  return {
    ...item,
    id: item.id ?? item.ID ?? "",
    symbol: item.symbol ?? item.Symbol ?? "",
    baseCoin: item.baseCoin ?? item.BaseCoin ?? "",
    quoteCoin: item.quoteCoin ?? item.QuoteCoin ?? "USDT",
    settleCoin: item.settleCoin ?? item.SettleCoin ?? "USDT",
    pricePrecision: Number(item.pricePrecision ?? item.PricePrecision ?? 2),
    amountPrecision: Number(item.amountPrecision ?? item.AmountPrecision ?? 4),
    minAmount: Number(item.minAmount ?? item.MinAmount ?? 0.001),
    minNotional: Number(item.minNotional ?? item.MinNotional ?? 5),
    maxLeverage: Number(item.maxLeverage ?? item.MaxLeverage ?? 100),
    maintenanceMarginRate:
      Number(item.maintenanceMarginRate ?? item.MaintenanceMarginRate ?? 0.005) * 100,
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

export default function AdminPair() {
  const [searchParams, setSearchParams] = useSearchParams();

  const pageNo = parseInt(searchParams.get("pageNo") || "1", 10);
  const pageSize = parseInt(searchParams.get("pageSize") || "10", 10);
  const keyword = searchParams.get("keyword") || "";

  const [pairList, setPairList] = useState([]);
  const [coinOptions, setCoinOptions] = useState([]);
  const [total, setTotal] = useState(0);
  const [marketTab, setMarketTab] = useState("spot");
  const [createPairVisible, setCreatePairVisible] = useState(false);
  const [createContractVisible, setCreateContractVisible] = useState(false);
  const [contractList, setContractList] = useState(INITIAL_CONTRACTS);
  const [contractForm, setContractForm] = useState(DEFAULT_CONTRACT_FORM);

  const [searchKeyword, setSearchKeyword] = useState(keyword);

  const [formData, setFormData] = useState(DEFAULT_FORM);
  const [pairFormErrors, setPairFormErrors] = useState({});
  const [contractFormErrors, setContractFormErrors] = useState({});

  const [editVisible, setEditVisible] = useState(false);
  const [editForm, setEditForm] = useState(DEFAULT_FORM);

  const [listLoading, setListLoading] = useState(false);
  const [contractLoading, setContractLoading] = useState(false);
  const [coinLoading, setCoinLoading] = useState(false);
  const [createLoading, setCreateLoading] = useState(false);
  const [updateLoading, setUpdateLoading] = useState(false);
  const [deleteId, setDeleteId] = useState("");
  const [toast, setToast] = useState(null);

  const totalPage = useMemo(() => {
    return Math.max(1, Math.ceil(total / pageSize));
  }, [total, pageSize]);

  const hasPrev = pageNo > 1;
  const hasNext = pageNo < totalPage;

  const quoteCoinOptions = useMemo(() => {
    return coinOptions.filter((c) => c.isQuote === true);
  }, [coinOptions]);

  useEffect(() => {
    setSearchKeyword(keyword);
  }, [keyword]);

  const showToast = (message, type = "success") => {
    setToast({ message, type, id: Date.now() });
  };

  useEffect(() => {
    if (!toast) return undefined;
    const timer = setTimeout(() => setToast(null), 2400);
    return () => clearTimeout(timer);
  }, [toast]);

  const updateQueryParams = (params) => {
    const next = new URLSearchParams(searchParams);
    Object.entries(params).forEach(([key, value]) => {
      if (value === undefined || value === null || value === "") {
        next.delete(key);
      } else {
        next.set(key, String(value));
      }
    });
    setSearchParams(next);
  };

  const handleInputChange = (setter) => (e) => {
    const { name, value, type } = e.target;
    setPairFormErrors((prev) => ({ ...prev, [name]: "" }));
    setContractFormErrors((prev) => ({ ...prev, [name]: "" }));
    setter((prev) => ({
      ...prev,
      [name]: type === "number" ? Number(value) : value,
    }));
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

  const loadPairList = async () => {
    try {
      setListLoading(true);
      const res = await pairApi.list({ pageNo, pageSize, keyword });
      const pageData = res?.data || {};
      const records = Array.isArray(pageData.records) ? pageData.records : [];
      setPairList(records.map(normalizeMarket));
      setTotal(Number(pageData.total || 0));
    } catch (err) {
      console.error("获取交易对列表失败", err);
      setPairList([]);
      setTotal(0);
    } finally {
      setListLoading(false);
    }
  };

  const loadContractList = async () => {
    try {
      setContractLoading(true);
      const res = await perpetualApi.getContractList({ skipErrorAlert: true });
      const records = Array.isArray(res?.data) ? res.data : [];
      setContractList(records.map(normalizeContract));
    } catch (err) {
      console.error("获取永续合约列表失败", err);
      setContractList([]);
    } finally {
      setContractLoading(false);
    }
  };

  useEffect(() => {
    loadPairList();
  }, [pageNo, pageSize, keyword]);

  useEffect(() => {
    loadCoinList();
  }, []);

  useEffect(() => {
    const base = formData.baseCoin?.trim();
    const quote = formData.quoteCoin?.trim();
    if (base && quote) {
      setFormData((prev) => ({
        ...prev,
        symbol: `${base}${quote}`.toUpperCase(),
        name: `${base}/${quote}`.toUpperCase(),
      }));
    } else {
      setFormData((prev) => ({
        ...prev,
        symbol: "",
        name: "",
      }));
    }
  }, [formData.baseCoin, formData.quoteCoin]);

  useEffect(() => {
    const base = contractForm.baseCoin?.trim();
    const quote = contractForm.quoteCoin?.trim();
    if (base && quote) {
      setContractForm((prev) => ({
        ...prev,
        symbol: `${base}${quote}`.toUpperCase(),
        settleCoin: prev.settleCoin || quote.toUpperCase(),
      }));
    } else {
      setContractForm((prev) => ({
        ...prev,
        symbol: "",
      }));
    }
  }, [contractForm.baseCoin, contractForm.quoteCoin]);

  const validatePairForm = (data, isEdit = false) => {
    const base = data.baseCoin?.trim().toUpperCase();
    const quote = data.quoteCoin?.trim().toUpperCase();
    const errors = {};

    if (!base || !quote) {
      if (!base) errors.baseCoin = "请选择交易币";
      if (!quote) errors.quoteCoin = "请选择计价币";
      setPairFormErrors(errors);
      showToast("请选择交易币和计价币", "error");
      return false;
    }

    if (base === quote) {
      setPairFormErrors({
        baseCoin: "交易币和计价币不能相同",
        quoteCoin: "交易币和计价币不能相同",
      });
      showToast("交易币和计价币不能相同", "error");
      return false;
    }

    const quoteCoin = coinOptions.find(
      (c) => c.coinCode?.toUpperCase() === quote && c.isQuote,
    );
    if (!quoteCoin) {
      setPairFormErrors({ quoteCoin: "请选择已开启计价币属性的币种" });
      showToast("仅允许开启了【是计价币】的币种作为计价币", "error");
      return false;
    }

    if (Number(data.pricePrecision) < 1 || Number(data.amountPrecision) < 1) {
      setPairFormErrors({
        pricePrecision: Number(data.pricePrecision) < 1 ? "价格精度不能小于 1" : "",
        amountPrecision: Number(data.amountPrecision) < 1 ? "数量精度不能小于 1" : "",
      });
      showToast("价格精度、数量精度不能小于 1", "error");
      return false;
    }

    if (Number(data.minAmount) <= 0 || Number(data.minTotal) <= 0) {
      setPairFormErrors({
        minAmount: Number(data.minAmount) <= 0 ? "最小下单数量必须大于 0" : "",
        minTotal: Number(data.minTotal) <= 0 ? "最小交易额必须大于 0" : "",
      });
      showToast("最小下单数量、最小交易额必须大于 0", "error");
      return false;
    }

    if (!isEdit) {
      const exists = pairList.some(
        (m) =>
          m.baseCoin?.toUpperCase() === base &&
          m.quoteCoin?.toUpperCase() === quote,
      );
      if (exists) {
        setPairFormErrors({ baseCoin: "该交易对已存在", quoteCoin: "该交易对已存在" });
        showToast("该交易对已存在", "error");
        return false;
      }
    }

    setPairFormErrors({});
    return true;
  };

  const buildSubmitData = (data) => {
    const base = data.baseCoin?.trim().toUpperCase();
    const quote = data.quoteCoin?.trim().toUpperCase();

    return {
      ...data,
      symbol: `${base}${quote}`.toUpperCase(),
      name: `${base}/${quote}`.toUpperCase(),
      baseCoin: base,
      quoteCoin: quote,
      pricePrecision: Number(data.pricePrecision),
      amountPrecision: Number(data.amountPrecision),
      minAmount: Number(data.minAmount),
      minTotal: Number(data.minTotal),
      status: Number(data.status),
    };
  };

  const handleSearch = () => {
    updateQueryParams({
      keyword: searchKeyword.trim(),
      pageNo: 1,
    });
  };

  const handleResetSearch = () => {
    setSearchKeyword("");
    updateQueryParams({
      keyword: "",
      pageNo: 1,
    });
  };

  const handlePageChange = (newPage) => {
    if (newPage < 1 || newPage > totalPage) return;
    updateQueryParams({ pageNo: newPage });
  };

  const handleOpenEdit = (item) => {
    setEditForm({
      ...DEFAULT_FORM,
      ...normalizeMarket(item),
    });
    setEditVisible(true);
  };

  const handleCloseEdit = () => {
    setEditVisible(false);
    setEditForm(DEFAULT_FORM);
  };

  const handleOpenCreatePair = () => {
    setFormData(DEFAULT_FORM);
    setPairFormErrors({});
    setCreatePairVisible(true);
  };

  const handleCloseCreatePair = () => {
    if (createLoading) return;
    setCreatePairVisible(false);
    setFormData(DEFAULT_FORM);
    setPairFormErrors({});
  };

  const handleOpenCreateContract = () => {
    setContractForm(DEFAULT_CONTRACT_FORM);
    setContractFormErrors({});
    setCreateContractVisible(true);
  };

  const handleCloseCreateContract = () => {
    if (createLoading) return;
    setCreateContractVisible(false);
    setContractForm(DEFAULT_CONTRACT_FORM);
    setContractFormErrors({});
  };

  const handleCreatePair = async () => {
    if (!validatePairForm(formData, false)) return;

    try {
      setCreateLoading(true);
      await pairApi.create(buildSubmitData(formData));
      showToast("创建成功");
      setFormData(DEFAULT_FORM);
      setPairFormErrors({});
      setCreatePairVisible(false);

      if (pageNo !== 1) {
        updateQueryParams({ pageNo: 1 });
      } else {
        loadPairList();
      }
    } catch (err) {
      console.error("创建失败", err);
      const msg = err?.response?.data?.msg || "创建失败";
      showToast(msg, "error");
    } finally {
      setCreateLoading(false);
    }
  };

  const handleUpdatePair = async () => {
    if (!validatePairForm(editForm, true)) return;

    try {
      setUpdateLoading(true);
      await pairApi.update(buildSubmitData(editForm));
      showToast("修改成功");
      setEditVisible(false);
      loadPairList();
    } catch (err) {
      console.error("修改失败", err);
      showToast("修改失败", "error");
    } finally {
      setUpdateLoading(false);
    }
  };

  const handleDeletePair = async (id) => {
    if (!id) {
      showToast("未获取到交易对ID", "error");
      return;
    }

    if (!window.confirm("确定删除该交易对？不可恢复！")) return;

    try {
      setDeleteId(String(id));
      await pairApi.delete({ id });
      showToast("删除成功");

      const isLastItemOnPage = pairList.length === 1 && pageNo > 1;
      if (isLastItemOnPage) {
        updateQueryParams({ pageNo: pageNo - 1 });
      } else {
        loadPairList();
      }
    } catch (err) {
      console.error("删除失败", err);
      showToast("删除失败：" + (err?.message || "参数错误"), "error");
    } finally {
      setDeleteId("");
    }
  };

  const buildContractSubmitData = () => {
    const base = contractForm.baseCoin?.trim().toUpperCase();
    const quote = contractForm.quoteCoin?.trim().toUpperCase();
    const settle = contractForm.settleCoin?.trim().toUpperCase();

    return {
      ...contractForm,
      symbol: `${base}${quote}`,
      baseCoin: base,
      quoteCoin: quote,
      settleCoin: settle,
      pricePrecision: Number(contractForm.pricePrecision),
      amountPrecision: Number(contractForm.amountPrecision),
      minAmount: Number(contractForm.minAmount),
      minNotional: Number(contractForm.minNotional),
      maxLeverage: Number(contractForm.maxLeverage),
      maintenanceMarginRate: Number(contractForm.maintenanceMarginRate) / 100,
      makerFeeRate: Number(contractForm.makerFeeRate) / 100,
      takerFeeRate: Number(contractForm.takerFeeRate) / 100,
      fundingIntervalHours: Number(contractForm.fundingIntervalHours),
      status: Number(contractForm.status),
    };
  };

  const handleCreateContract = async () => {
    const base = contractForm.baseCoin?.trim().toUpperCase();
    const quote = contractForm.quoteCoin?.trim().toUpperCase();
    const settle = contractForm.settleCoin?.trim().toUpperCase();
    const errors = {};

    if (!base || !quote || !settle) {
      if (!base) errors.baseCoin = "请选择标的币";
      if (!quote) errors.quoteCoin = "请选择计价币";
      if (!settle) errors.settleCoin = "请选择保证金币种";
      setContractFormErrors(errors);
      showToast("请选择标的币、计价币和保证金币种", "error");
      return;
    }
    if (base === quote) {
      setContractFormErrors({
        baseCoin: "标的币和计价币不能相同",
        quoteCoin: "标的币和计价币不能相同",
      });
      showToast("标的币和计价币不能相同", "error");
      return;
    }

    const symbol = `${base}${quote}`;
    if (contractList.some((item) => item.symbol === symbol)) {
      setContractFormErrors({ baseCoin: "该永续合约已存在", quoteCoin: "该永续合约已存在" });
      showToast("该永续合约已存在", "error");
      return;
    }

    try {
      await perpetualApi.createContract(buildContractSubmitData());
      showToast("创建成功");
      setContractForm(DEFAULT_CONTRACT_FORM);
      setContractFormErrors({});
      setCreateContractVisible(false);
      loadContractList();
    } catch (err) {
      console.error("创建永续合约失败", err);
      showToast("创建失败：" + (err?.message || "参数错误"), "error");
    }
  };

  const handleDeleteContract = (symbol) => {
    showToast(`后端暂未提供删除永续合约接口：${symbol}`, "error");
  };

  return (
    // 👇 只改了这里：铺满高度 + 页面滚动
    <div className="w-full h-full min-h-0 bg-[#0b1020] p-6 text-white overflow-y-auto">
      <div className="mx-auto max-w-7xl space-y-6">
        {/* 顶部 */}
        <div className="flex flex-col gap-3 md:flex-row md:items-end md:justify-between">
          <div>
            <h1 className="text-2xl font-bold tracking-tight">现货交易对管理</h1>
            <p className="mt-1 text-sm text-slate-400">
              管理现货市场的交易币、计价币、精度、最小下单数量、最小交易额和状态
            </p>
          </div>
          <div className="rounded-2xl border border-slate-800 bg-slate-900/80 px-4 py-3 text-center">
            <div className="text-xs text-slate-400">现货交易对数量</div>
            <div className="mt-1 text-center text-lg font-semibold text-white">
              {total}
            </div>
          </div>
        </div>

        {marketTab === "spot" ? (
          <>
        {/* 新增交易对弹窗 */}
        {createPairVisible && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4 backdrop-blur-sm">
        <div className="max-h-[90vh] w-full max-w-5xl overflow-hidden rounded-2xl border border-slate-700 bg-[#12182a] shadow-2xl shadow-black/40">
          <div className="flex items-center justify-between border-b border-slate-800 px-6 py-4">
            <div>
              <h2 className="text-lg font-semibold">新增交易对</h2>
              <p className="mt-1 text-xs text-slate-400">
                交易币 + 计价币自动生成标识和名称
              </p>
            </div>
            <button
              type="button"
              onClick={handleCloseCreatePair}
              className="flex h-8 w-8 items-center justify-center rounded-lg text-slate-400 transition hover:bg-slate-800 hover:text-white"
              aria-label="关闭弹窗"
            >
              <FiX />
            </button>
          </div>

          <div className="max-h-[calc(90vh-146px)] overflow-y-auto px-6 py-5">
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
            <div>
              <RequiredLabel>交易币</RequiredLabel>
              <select
                name="baseCoin"
                value={formData.baseCoin}
                onChange={handleInputChange(setFormData)}
                className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
              >
                <option value="">
                  {coinLoading ? "币种加载中..." : "请选择交易币"}
                </option>
                {coinOptions.map((c) => (
                  <option key={c.id || c.coinCode} value={c.coinCode}>
                    {c.coinCode} ({c.coinName})
                  </option>
                ))}
              </select>
              <FieldError>{pairFormErrors.baseCoin}</FieldError>
            </div>

            <div>
              <RequiredLabel>计价币</RequiredLabel>
              <select
                name="quoteCoin"
                value={formData.quoteCoin}
                onChange={handleInputChange(setFormData)}
                className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
              >
                <option value="">
                  {coinLoading ? "币种加载中..." : "请选择计价币"}
                </option>
                {quoteCoinOptions.map((c) => (
                  <option key={c.id || c.coinCode} value={c.coinCode}>
                    {c.coinCode} ({c.coinName})
                  </option>
                ))}
              </select>
              <FieldError>{pairFormErrors.quoteCoin}</FieldError>
            </div>

            <div>
              <label className="mb-2 block text-sm text-slate-300">
                标识（自动）
              </label>
              <input
                name="symbol"
                value={formData.symbol}
                readOnly
                className="w-full rounded-xl border border-slate-700 bg-slate-800 px-3 py-2.5 text-gray-300"
              />
            </div>

            <div>
              <label className="mb-2 block text-sm text-slate-300">
                名称（自动）
              </label>
              <input
                name="name"
                value={formData.name}
                readOnly
                className="w-full rounded-xl border border-slate-700 bg-slate-800 px-3 py-2.5 text-gray-300"
              />
            </div>

            <div>
              <RequiredLabel>价格精度</RequiredLabel>
              <input
                type="number"
                min="1"
                name="pricePrecision"
                value={formData.pricePrecision}
                onChange={handleInputChange(setFormData)}
                className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
              />
              <FieldError>{pairFormErrors.pricePrecision}</FieldError>
            </div>

            <div>
              <RequiredLabel>数量精度</RequiredLabel>
              <input
                type="number"
                min="1"
                name="amountPrecision"
                value={formData.amountPrecision}
                onChange={handleInputChange(setFormData)}
                className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
              />
              <FieldError>{pairFormErrors.amountPrecision}</FieldError>
            </div>

            <div>
              <RequiredLabel>最小下单数量</RequiredLabel>
              <input
                type="number"
                step="any"
                min="0"
                name="minAmount"
                value={formData.minAmount}
                onChange={handleInputChange(setFormData)}
                className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
              />
              <FieldError>{pairFormErrors.minAmount}</FieldError>
            </div>

            <div>
              <RequiredLabel>最小交易额</RequiredLabel>
              <input
                type="number"
                step="any"
                min="0"
                name="minTotal"
                value={formData.minTotal}
                onChange={handleInputChange(setFormData)}
                className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
              />
              <FieldError>{pairFormErrors.minTotal}</FieldError>
            </div>

            <div>
              <label className="mb-2 block text-sm text-slate-300">状态</label>
              <select
                name="status"
                value={formData.status}
                onChange={handleInputChange(setFormData)}
                className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
              >
                <option value={1}>启用</option>
                <option value={0}>禁用</option>
              </select>
            </div>
          </div>

          </div>
          <div className="flex justify-end gap-3 border-t border-slate-800 px-6 py-4">
            <button
              onClick={() => {
                setFormData(DEFAULT_FORM);
                setPairFormErrors({});
              }}
              disabled={createLoading}
              className="rounded-xl border border-slate-700 bg-slate-800 px-6 py-2.5 text-sm font-medium text-slate-200 transition hover:bg-slate-700 disabled:cursor-not-allowed disabled:opacity-60"
            >
              重置
            </button>
            <button
              onClick={handleCreatePair}
              disabled={createLoading}
              className="rounded-xl bg-blue-600 px-6 py-2.5 text-sm font-medium text-white transition hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-60"
            >
              {createLoading ? "创建中..." : "创建"}
            </button>
          </div>
        </div>
        </div>
        )}

        {/* 交易对查询与操作 */}
        <div className="rounded-2xl border border-slate-800 bg-[#12182a] p-6 shadow-lg shadow-black/10">
          <div className="mb-5 flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-end">
            <div className="flex w-full flex-col gap-2 sm:w-auto sm:flex-row">
              <input
                value={searchKeyword}
                onChange={(e) => setSearchKeyword(e.target.value)}
                onKeyDown={(e) => e.key === "Enter" && handleSearch()}
                placeholder="搜索标识 / 名称"
                className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-sm text-white outline-none transition focus:border-blue-500 sm:w-64"
              />
              <button
                onClick={handleSearch}
                className="rounded-xl bg-blue-600 px-4 py-2.5 text-sm font-medium text-white hover:bg-blue-700"
              >
                搜索
              </button>
              <button
                onClick={handleResetSearch}
                className="rounded-xl border border-slate-700 bg-slate-800 px-4 py-2.5 text-sm font-medium text-slate-200 hover:bg-slate-700"
              >
                重置
              </button>
              <button
                type="button"
                onClick={handleOpenCreatePair}
                className="rounded-xl bg-blue-600 px-4 py-2.5 text-sm font-medium text-white transition hover:bg-blue-700"
              >
                新增
              </button>
            </div>
          </div>

          <div className="overflow-hidden rounded-2xl border border-slate-800">
            <div className="overflow-x-auto">
              <table className="w-full min-w-[1100px] table-fixed text-sm">
                <thead className="bg-[#0d1322] text-slate-300">
                  <tr className="border-b border-slate-800">
                    <th className="w-[80px] py-3 text-center font-medium">
                      序号
                    </th>
                    <th className="py-3 text-center font-medium">标识</th>
                    <th className="py-3 text-center font-medium">名称</th>
                    <th className="py-3 text-center font-medium">交易币</th>
                    <th className="py-3 text-center font-medium">计价币</th>
                    <th className="w-[100px] py-3 text-center font-medium">
                      价格精度
                    </th>
                    <th className="w-[100px] py-3 text-center font-medium">
                      数量精度
                    </th>
                    <th className="w-[110px] py-3 text-center font-medium">
                      最小数量
                    </th>
                    <th className="w-[110px] py-3 text-center font-medium">
                      最小交易额
                    </th>
                    <th className="w-[100px] py-3 text-center font-medium">
                      状态
                    </th>
                    <th className="w-[170px] py-3 text-center font-medium">
                      操作
                    </th>
                  </tr>
                </thead>

                <tbody>
                  {listLoading ? (
                    <tr>
                      <td
                        colSpan={11}
                        className="py-10 text-center text-slate-400"
                      >
                        加载中...
                      </td>
                    </tr>
                  ) : pairList.length === 0 ? (
                    <tr>
                      <td
                        colSpan={11}
                        className="py-10 text-center text-slate-400"
                      >
                        <div className="flex flex-col items-center gap-3">
                          <div>
                            <div className="text-sm text-slate-300">
                              暂无现货交易对
                            </div>
                            <div className="mt-1 text-xs text-slate-500">
                              创建交易币和计价币后，现货交易页才会展示可交易市场
                            </div>
                          </div>
                          <button
                            type="button"
                            onClick={handleOpenCreatePair}
                            className="rounded-xl bg-blue-600 px-4 py-2 text-sm font-medium text-white transition hover:bg-blue-700"
                          >
                            新增
                          </button>
                        </div>
                      </td>
                    </tr>
                  ) : (
                    pairList.map((item, index) => (
                      <tr
                        key={item.id || `${item.symbol}-${index}`}
                        className="border-b border-slate-800 bg-[#12182a] transition hover:bg-[#182033]"
                      >
                        <td className="py-4 text-center text-slate-300">
                          {(pageNo - 1) * pageSize + index + 1}
                        </td>
                        <td className="py-4 text-center font-semibold text-white">
                          {item.symbol}
                        </td>
                        <td className="py-4 text-center text-slate-200">
                          {item.name}
                        </td>
                        <td className="py-4 text-center text-slate-300">
                          {item.baseCoin}
                        </td>
                        <td className="py-4 text-center text-slate-300">
                          {item.quoteCoin}
                        </td>
                        <td className="py-4 text-center text-slate-300">
                          {item.pricePrecision}
                        </td>
                        <td className="py-4 text-center text-slate-300">
                          {item.amountPrecision}
                        </td>
                        <td className="py-4 text-center text-slate-300">
                          {item.minAmount}
                        </td>
                        <td className="py-4 text-center text-slate-300">
                          {item.minTotal}
                        </td>
                        <td className="py-4 text-center">
                          <span
                            className={`inline-flex min-w-[56px] items-center justify-center rounded-full px-2 py-1 text-xs ${getStatusClass(item.status)}`}
                          >
                            {getStatusText(item.status)}
                          </span>
                        </td>
                        <td className="py-4">
                          <div className="flex items-center justify-center gap-2">
                            <button
                              onClick={() => handleOpenEdit(item)}
                              className="rounded-lg bg-amber-500 px-3 py-1.5 text-xs font-medium text-white transition hover:bg-amber-600"
                            >
                              修改
                            </button>
                            <button
                              onClick={() => handleDeletePair(item.id)}
                              disabled={deleteId === String(item.id)}
                              className="rounded-lg bg-red-600 px-3 py-1.5 text-xs font-medium text-white transition hover:bg-red-700 disabled:cursor-not-allowed disabled:opacity-60"
                            >
                              {deleteId === String(item.id)
                                ? "删除中..."
                                : "删除"}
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

          {/* 分页 */}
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

          </>
        ) : (
          <>
            {createContractVisible && (
            <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4 backdrop-blur-sm">
            <div className="max-h-[90vh] w-full max-w-5xl overflow-y-auto rounded-2xl border border-slate-700 bg-[#12182a] p-6 shadow-2xl shadow-black/40">
              <div className="mb-5 flex items-center justify-between">
                <div>
                  <h2 className="text-lg font-semibold">新增永续合约</h2>
                  <p className="mt-1 text-xs text-slate-400">
                    永续合约复用交易对概念，但单独配置保证金币种、杠杆、维持保证金率和资金费周期
                  </p>
                </div>
                <button
                  type="button"
                  onClick={handleCloseCreateContract}
                  className="flex h-8 w-8 items-center justify-center rounded-lg text-slate-400 transition hover:bg-slate-800 hover:text-white"
                  aria-label="关闭弹窗"
                >
                  <FiX />
                </button>
              </div>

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
                      value={contractForm[name]}
                      onChange={handleInputChange(setContractForm)}
                      className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
                    >
                      <option value="">请选择{label}</option>
                      {(type === "select-base" ? coinOptions : quoteCoinOptions).map((c) => (
                        <option key={`${name}-${c.id || c.coinCode}`} value={c.coinCode}>
                          {c.coinCode} ({c.coinName})
                        </option>
                      ))}
                    </select>
                    <FieldError>{contractFormErrors[name]}</FieldError>
                  </div>
                ))}

                <div>
                  <label className="mb-2 block text-sm text-slate-300">合约标识</label>
                  <input
                    value={contractForm.symbol}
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
                      value={contractForm[name]}
                      onChange={handleInputChange(setContractForm)}
                      className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
                    />
                    <FieldError>{contractFormErrors[name]}</FieldError>
                  </div>
                ))}

                <div>
                  <label className="mb-2 block text-sm text-slate-300">状态</label>
                  <select
                    name="status"
                    value={contractForm.status}
                    onChange={handleInputChange(setContractForm)}
                    className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
                  >
                    <option value={1}>启用</option>
                    <option value={0}>禁用</option>
                  </select>
                </div>
              </div>

              <div className="mt-5 flex flex-wrap gap-3">
                <button
                  type="button"
                  onClick={handleCreateContract}
                  disabled={createLoading}
                  className="rounded-xl bg-blue-600 px-6 py-2.5 text-sm font-medium text-white transition hover:bg-blue-700"
                >
                  {createLoading ? "创建中..." : "创建"}
                </button>
                <button
                  type="button"
                  onClick={() => {
                    setContractForm(DEFAULT_CONTRACT_FORM);
                    setContractFormErrors({});
                  }}
                  disabled={createLoading}
                  className="rounded-xl border border-slate-700 bg-slate-800 px-6 py-2.5 text-sm font-medium text-slate-200 transition hover:bg-slate-700"
                >
                  重置
                </button>
              </div>
            </div>
            </div>
            )}

            <div className="rounded-2xl border border-slate-800 bg-[#12182a] p-6 shadow-lg shadow-black/10">
              <div className="mb-5 flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
                <div>
                  <h2 className="text-lg font-semibold">永续合约列表</h2>
                  <p className="mt-1 text-xs text-slate-400">
                    管理合约标的、保证金币种、杠杆、保证金率、手续费和资金费周期
                  </p>
                </div>
                <button
                  type="button"
                  onClick={handleOpenCreateContract}
                  className="rounded-xl bg-blue-600 px-4 py-2 text-sm font-medium text-white transition hover:bg-blue-700"
                >
                  新增永续合约
                </button>
              </div>

              <div className="overflow-hidden rounded-2xl border border-slate-800">
                <div className="overflow-x-auto">
                  <table className="w-full min-w-[1180px] table-fixed text-sm">
                    <thead className="bg-[#0d1322] text-slate-300">
                      <tr className="border-b border-slate-800">
                        {[
                          "标识",
                          "交易币",
                          "计价币",
                          "保证金",
                          "精度",
                          "最小数量",
                          "最小名义",
                          "最大杠杆",
                          "维持保证金率",
                          "手续费",
                          "资金费周期",
                          "状态",
                          "操作",
                        ].map((title) => (
                          <th key={title} className="py-3 text-center font-medium">
                            {title}
                          </th>
                        ))}
                      </tr>
                    </thead>
                    <tbody>
                      {contractLoading ? (
                        <tr>
                          <td
                            colSpan={12}
                            className="py-10 text-center text-slate-400"
                          >
                            加载中...
                          </td>
                        </tr>
                      ) : contractList.length === 0 ? (
                        <tr>
                          <td
                            colSpan={12}
                            className="py-10 text-center text-slate-400"
                          >
                            <div className="flex flex-col items-center gap-3">
                              <div>
                                <div className="text-sm text-slate-300">
                                  暂无永续合约
                                </div>
                                <div className="mt-1 text-xs text-slate-500">
                                  创建合约配置后，永续合约交易页才会展示可交易市场
                                </div>
                              </div>
                              <button
                                type="button"
                                onClick={handleOpenCreateContract}
                                className="rounded-xl bg-blue-600 px-4 py-2 text-sm font-medium text-white transition hover:bg-blue-700"
                              >
                                新增永续合约
                              </button>
                            </div>
                          </td>
                        </tr>
                      ) : (
                      contractList.map((item) => (
                        <tr
                          key={item.id || item.symbol}
                          className="border-b border-slate-800 bg-[#12182a] transition hover:bg-[#182033]"
                        >
                          <td className="py-4 text-center font-semibold text-white">
                            {item.symbol}
                          </td>
                          <td className="py-4 text-center text-slate-300">
                            {item.baseCoin}
                          </td>
                          <td className="py-4 text-center text-slate-300">
                            {item.quoteCoin}
                          </td>
                          <td className="py-4 text-center text-slate-300">
                            {item.settleCoin}
                          </td>
                          <td className="py-4 text-center text-slate-300">
                            {item.pricePrecision}/{item.amountPrecision}
                          </td>
                          <td className="py-4 text-center text-slate-300">{item.minAmount}</td>
                          <td className="py-4 text-center text-slate-300">{item.minNotional} USDT</td>
                          <td className="py-4 text-center text-slate-300">{item.maxLeverage}x</td>
                          <td className="py-4 text-center text-slate-300">
                            {item.maintenanceMarginRate}%
                          </td>
                          <td className="py-4 text-center text-slate-300">
                            {item.makerFeeRate}% / {item.takerFeeRate}%
                          </td>
                          <td className="py-4 text-center text-slate-300">
                            {item.fundingIntervalHours}小时
                          </td>
                          <td className="py-4 text-center">
                            <span
                              className={`inline-flex min-w-[56px] items-center justify-center rounded-full px-2 py-1 text-xs ${getStatusClass(item.status)}`}
                            >
                              {getStatusText(item.status)}
                            </span>
                          </td>
                          <td className="py-4 text-center">
                            <button
                              type="button"
                              onClick={() => handleDeleteContract(item.symbol)}
                              className="rounded-lg bg-red-600 px-3 py-1.5 text-xs font-medium text-white transition hover:bg-red-700"
                            >
                              删除
                            </button>
                          </td>
                        </tr>
                      ))
                      )}
                    </tbody>
                  </table>
                </div>
              </div>
            </div>
          </>
        )}

        {/* 修改弹窗 */}
        {editVisible && (
          <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 px-4">
            <div className="w-full max-w-3xl overflow-hidden rounded-2xl border border-slate-800 bg-[#12182a] shadow-2xl shadow-black/40">
              <div className="flex items-center justify-between border-b border-slate-800 px-6 py-4">
                <h3 className="text-xl font-bold">修改交易对</h3>
                <button
                  onClick={handleCloseEdit}
                  className="flex h-8 w-8 items-center justify-center rounded-lg border border-slate-700 bg-slate-800 text-lg leading-none text-slate-300 hover:bg-slate-700 hover:text-white"
                  aria-label="关闭弹窗"
                >
                  ×
                </button>
              </div>

              <div className="grid grid-cols-1 gap-4 px-6 py-5 md:grid-cols-2">
                <div>
                  <label className="mb-2 block text-sm text-slate-300">
                    交易币
                  </label>
                  <select
                    name="baseCoin"
                    value={editForm.baseCoin}
                    onChange={handleInputChange(setEditForm)}
                    className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
                  >
                    <option value="">请选择交易币</option>
                    {coinOptions.map((c) => (
                      <option key={c.id || c.coinCode} value={c.coinCode}>
                        {c.coinCode} ({c.coinName})
                      </option>
                    ))}
                  </select>
                </div>

                <div>
                  <label className="mb-2 block text-sm text-slate-300">
                    计价币
                  </label>
                  <select
                    name="quoteCoin"
                    value={editForm.quoteCoin}
                    onChange={handleInputChange(setEditForm)}
                    className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
                  >
                    <option value="">请选择计价币</option>
                    {quoteCoinOptions.map((c) => (
                      <option key={c.id || c.coinCode} value={c.coinCode}>
                        {c.coinCode} ({c.coinName})
                      </option>
                    ))}
                  </select>
                </div>

                <div>
                  <label className="mb-2 block text-sm text-slate-300">
                    标识（自动）
                  </label>
                  <input
                    name="symbol"
                    value={`${(editForm.baseCoin || "").toUpperCase()}${(editForm.quoteCoin || "").toUpperCase()}`}
                    readOnly
                    className="w-full rounded-xl border border-slate-700 bg-slate-800 px-3 py-2.5 text-gray-300"
                  />
                </div>

                <div>
                  <label className="mb-2 block text-sm text-slate-300">
                    名称（自动）
                  </label>
                  <input
                    name="name"
                    value={
                      editForm.baseCoin && editForm.quoteCoin
                        ? `${editForm.baseCoin}/${editForm.quoteCoin}`.toUpperCase()
                        : ""
                    }
                    readOnly
                    className="w-full rounded-xl border border-slate-700 bg-slate-800 px-3 py-2.5 text-gray-300"
                  />
                </div>

                <div>
                  <label className="mb-2 block text-sm text-slate-300">
                    价格精度
                  </label>
                  <input
                    type="number"
                    min="1"
                    name="pricePrecision"
                    value={editForm.pricePrecision}
                    onChange={handleInputChange(setEditForm)}
                    className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
                  />
                </div>

                <div>
                  <label className="mb-2 block text-sm text-slate-300">
                    数量精度
                  </label>
                  <input
                    type="number"
                    min="1"
                    name="amountPrecision"
                    value={editForm.amountPrecision}
                    onChange={handleInputChange(setEditForm)}
                    className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
                  />
                </div>

                <div>
                  <label className="mb-2 block text-sm text-slate-300">
                    最小下单数量
                  </label>
                  <input
                    type="number"
                    step="any"
                    min="0"
                    name="minAmount"
                    value={editForm.minAmount}
                    onChange={handleInputChange(setEditForm)}
                    className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
                  />
                </div>

                <div>
                  <label className="mb-2 block text-sm text-slate-300">
                    最小交易额
                  </label>
                  <input
                    type="number"
                    step="any"
                    min="0"
                    name="minTotal"
                    value={editForm.minTotal}
                    onChange={handleInputChange(setEditForm)}
                    className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
                  />
                </div>

                <div>
                  <label className="mb-2 block text-sm text-slate-300">
                    状态
                  </label>
                  <select
                    name="status"
                    value={editForm.status}
                    onChange={handleInputChange(setEditForm)}
                    className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
                  >
                    <option value={1}>启用</option>
                    <option value={0}>禁用</option>
                  </select>
                </div>
              </div>

              <div className="flex justify-end gap-3 border-t border-slate-800 px-6 py-4">
                <button
                  onClick={handleCloseEdit}
                  disabled={updateLoading}
                  className="rounded-xl border border-slate-700 bg-slate-800 px-5 py-2.5 text-sm font-medium text-slate-200 transition hover:bg-slate-700 disabled:cursor-not-allowed disabled:opacity-60"
                >
                  取消
                </button>
                <button
                  onClick={handleUpdatePair}
                  disabled={updateLoading}
                  className="rounded-xl bg-amber-500 px-5 py-2.5 text-sm font-medium text-white transition hover:bg-amber-600 disabled:cursor-not-allowed disabled:opacity-60"
                >
                  {updateLoading ? "保存中..." : "确认修改"}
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
    </div>
  );
}
