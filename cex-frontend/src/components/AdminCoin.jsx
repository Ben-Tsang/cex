import React, { useEffect, useMemo, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { FiX } from "react-icons/fi";
import coinApi from "@/js/api/coinApi";

const DEFAULT_FORM = {
  id: "",
  coinCode: "",
  coinName: "",
  precision: 8,
  canDeposit: true,
  canWithdraw: true,
  isQuote: false,
  status: 1,
};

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
    precision: Number(item.precision ?? 8),
    canDeposit: normalizeBoolean(item.canDeposit),
    canWithdraw: normalizeBoolean(item.canWithdraw),
    isQuote: normalizeBoolean(item.isQuote),
    status: Number(item.status ?? 1),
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

function SwitchField({ checked, onChange, label, highlight = false }) {
  return (
    <label className="inline-flex items-center gap-2 text-sm cursor-pointer select-none">
      <input
        type="checkbox"
        checked={checked}
        onChange={onChange}
        className="h-4 w-4 rounded border-slate-600 bg-[#0f121b]"
      />
      <span className={highlight ? "text-yellow-300" : "text-slate-200"}>
        {label}
      </span>
    </label>
  );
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

function getCoinFormErrors(data) {
  const errors = {};
  if (!data.coinCode?.trim()) errors.coinCode = "请输入币种代码";
  if (!data.coinName?.trim()) errors.coinName = "请输入币种名称";
  if (Number.isNaN(Number(data.precision)) || Number(data.precision) < 0) {
    errors.precision = "小数精度必须大于等于 0";
  }
  return errors;
}

export default function AdminCoin() {
  const [searchParams, setSearchParams] = useSearchParams();

  const pageNo = parseInt(searchParams.get("pageNo") || "1", 10);
  const pageSize = parseInt(searchParams.get("pageSize") || "10", 10);
  const keyword = searchParams.get("keyword") || "";

  const [coinList, setCoinList] = useState([]);
  const [total, setTotal] = useState(0);

  const [searchKeyword, setSearchKeyword] = useState(keyword);

  const [formData, setFormData] = useState(DEFAULT_FORM);
  const [formErrors, setFormErrors] = useState({});
  const [createVisible, setCreateVisible] = useState(false);

  const [editVisible, setEditVisible] = useState(false);
  const [editForm, setEditForm] = useState(DEFAULT_FORM);

  const [listLoading, setListLoading] = useState(false);
  const [createLoading, setCreateLoading] = useState(false);
  const [updateLoading, setUpdateLoading] = useState(false);
  const [deleteId, setDeleteId] = useState("");
  const [toast, setToast] = useState(null);

  const totalPage = useMemo(() => {
    return Math.max(1, Math.ceil(total / pageSize));
  }, [total, pageSize]);

  const hasPrev = pageNo > 1;
  const hasNext = pageNo < totalPage;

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

  const validateForm = (data) => {
    const errors = getCoinFormErrors(data);
    setFormErrors(errors);
    if (Object.keys(errors).length > 0) {
      showToast("请检查表单必填项", "error");
      return false;
    }
    return true;
  };

  const buildSubmitData = (data) => {
    return {
      ...data,
      coinCode: data.coinCode.trim().toUpperCase(),
      coinName: data.coinName.trim(),
      precision: Number(data.precision),
      canDeposit: !!data.canDeposit,
      canWithdraw: !!data.canWithdraw,
      isQuote: !!data.isQuote,
      status: Number(data.status),
    };
  };

  const loadList = async () => {
    try {
      setListLoading(true);
      const res = await coinApi.list({ pageNo, pageSize, keyword });
      const pageData = res?.data || {};
      const records = Array.isArray(pageData.records) ? pageData.records : [];
      setCoinList(records.map(normalizeCoin));
      setTotal(Number(pageData.total || 0));
    } catch (err) {
      console.error("加载币种列表失败", err);
      setCoinList([]);
      setTotal(0);
    } finally {
      setListLoading(false);
    }
  };

  useEffect(() => {
    loadList();
  }, [pageNo, pageSize, keyword]);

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

  const handleInputChange = (setter) => (e) => {
    const { name, value, type, checked } = e.target;
    setFormErrors((prev) => ({ ...prev, [name]: "" }));
    setter((prev) => ({
      ...prev,
      [name]:
        type === "checkbox"
          ? checked
          : type === "number"
            ? Number(value)
            : value,
    }));
  };

  const handleOpenCreate = () => {
    setFormData(DEFAULT_FORM);
    setFormErrors({});
    setCreateVisible(true);
  };

  const handleCloseCreate = () => {
    if (createLoading) return;
    setCreateVisible(false);
    setFormData(DEFAULT_FORM);
    setFormErrors({});
  };

  const handleOpenEdit = (item) => {
    setEditForm({
      ...DEFAULT_FORM,
      ...normalizeCoin(item),
    });
    setEditVisible(true);
  };

  const handleCloseEdit = () => {
    setEditVisible(false);
    setEditForm(DEFAULT_FORM);
  };

  const handleCreateCoin = async () => {
    if (!validateForm(formData)) return;

    try {
      setCreateLoading(true);
      await coinApi.create(buildSubmitData(formData));
      showToast("创建成功");
      setFormData(DEFAULT_FORM);
      setFormErrors({});
      setCreateVisible(false);

      if (pageNo !== 1) {
        updateQueryParams({ pageNo: 1 });
      } else {
        loadList();
      }
    } catch (err) {
      console.error("创建失败", err);
      showToast("创建失败", "error");
    } finally {
      setCreateLoading(false);
    }
  };

  const handleUpdateCoin = async () => {
    if (!validateForm(editForm)) return;

    try {
      setUpdateLoading(true);
      await coinApi.update(buildSubmitData(editForm));
      showToast("修改成功");
      setEditVisible(false);
      loadList();
    } catch (err) {
      console.error("修改失败", err);
      showToast("修改失败", "error");
    } finally {
      setUpdateLoading(false);
    }
  };

  const handleDeleteCoin = async (id) => {
    if (!id) {
      showToast("未获取到币种ID", "error");
      return;
    }

    if (!window.confirm("确定要删除该币种吗？删除后不可恢复！")) {
      return;
    }

    try {
      setDeleteId(String(id));
      await coinApi.delete({ id });
      showToast("删除成功");

      const isLastItemOnPage = coinList.length === 1 && pageNo > 1;
      if (isLastItemOnPage) {
        updateQueryParams({ pageNo: pageNo - 1 });
      } else {
        loadList();
      }
    } catch (err) {
      console.error("删除失败", err);
      showToast("删除失败", "error");
    } finally {
      setDeleteId("");
    }
  };

  return (
    // 👇 只改了这里：铺满高度 + 页面滚动
    <div className="w-full h-full min-h-0 bg-[#0b1020] p-6 text-white overflow-y-auto">
      <div className="mx-auto max-w-7xl space-y-6">
        {/* 👇 下面所有代码完全没动 */}
        {/* 顶部 */}
        <div className="flex flex-col gap-3 md:flex-row md:items-end md:justify-between">
          <div>
            <h1 className="text-2xl font-bold tracking-tight">币种管理</h1>
            <p className="mt-1 text-sm text-slate-400">
              管理平台支持的交易币种、充值提现开关、计价币属性和状态
            </p>
          </div>
          <div className="rounded-2xl border border-slate-800 bg-slate-900/80 px-4 py-3 text-center">
            <div className="text-xs text-slate-400">币种数量</div>
            <div className="mt-1 text-center text-lg font-semibold text-white">
              {total}
            </div>
          </div>
        </div>

        {/* 新增币种弹窗 */}
        {createVisible && (
          <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4 backdrop-blur-sm">
            <div className="max-h-[90vh] w-full max-w-4xl overflow-hidden rounded-2xl border border-slate-700 bg-[#12182a] shadow-2xl shadow-black/40">
              <div className="flex items-center justify-between border-b border-slate-800 px-6 py-4">
                <div>
                  <h2 className="text-lg font-semibold">新增币种</h2>
                  <p className="mt-1 text-xs text-slate-400">
                    创建后将出现在币种列表中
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
                <div className="grid grid-cols-1 gap-4 md:grid-cols-4">
            <div>
              <RequiredLabel>币种代码</RequiredLabel>
              <input
                name="coinCode"
                value={formData.coinCode}
                onChange={handleInputChange(setFormData)}
                placeholder="如 BTC / ETH / USDT"
                className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
              />
              <FieldError>{formErrors.coinCode}</FieldError>
            </div>

            <div>
              <RequiredLabel>币种名称</RequiredLabel>
              <input
                name="coinName"
                value={formData.coinName}
                onChange={handleInputChange(setFormData)}
                placeholder="如 Bitcoin"
                className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
              />
              <FieldError>{formErrors.coinName}</FieldError>
            </div>

            <div>
              <RequiredLabel>小数精度</RequiredLabel>
              <input
                type="number"
                name="precision"
                min="0"
                value={formData.precision}
                onChange={handleInputChange(setFormData)}
                className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
              />
              <FieldError>{formErrors.precision}</FieldError>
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

                <div className="mt-5 flex flex-wrap gap-6 rounded-2xl border border-slate-800 bg-[#0f121b] px-4 py-4">
            <SwitchField
              checked={formData.canDeposit}
              onChange={(e) =>
                setFormData((prev) => ({
                  ...prev,
                  canDeposit: e.target.checked,
                }))
              }
              label="允许充值"
            />
            <SwitchField
              checked={formData.canWithdraw}
              onChange={(e) =>
                setFormData((prev) => ({
                  ...prev,
                  canWithdraw: e.target.checked,
                }))
              }
              label="允许提现"
            />
            <SwitchField
              checked={formData.isQuote}
              onChange={(e) =>
                setFormData((prev) => ({ ...prev, isQuote: e.target.checked }))
              }
              label="设为计价币"
              highlight
            />
          </div>
              </div>

              <div className="flex justify-end gap-3 border-t border-slate-800 px-6 py-4">
            <button
              onClick={() => {
                setFormData(DEFAULT_FORM);
                setFormErrors({});
              }}
              disabled={createLoading}
              className="rounded-xl border border-slate-700 bg-slate-800 px-6 py-2.5 text-sm font-medium text-slate-200 transition hover:bg-slate-700 disabled:cursor-not-allowed disabled:opacity-60"
            >
              重置
            </button>
                <button
                  onClick={handleCreateCoin}
                  disabled={createLoading}
                  className="rounded-xl bg-blue-600 px-6 py-2.5 text-sm font-medium text-white transition hover:bg-blue-700 disabled:cursor-not-allowed disabled:opacity-60"
                >
                  {createLoading ? "创建中..." : "创建"}
                </button>
              </div>
            </div>
          </div>
        )}

        {/* 列表 */}
        <div className="rounded-2xl border border-slate-800 bg-[#12182a] p-6 shadow-lg shadow-black/10">
          <div className="mb-5 flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
            <div className="flex items-center gap-3">
              <h2 className="text-lg font-semibold">币种列表</h2>
            </div>

            <div className="flex flex-col gap-2 sm:flex-row">
              <input
                value={searchKeyword}
                onChange={(e) => setSearchKeyword(e.target.value)}
                onKeyDown={(e) => e.key === "Enter" && handleSearch()}
                placeholder="搜索币种代码 / 名称"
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
                onClick={handleOpenCreate}
                className="rounded-xl bg-blue-600 px-4 py-2.5 text-sm font-medium text-white transition hover:bg-blue-700"
              >
                新增
              </button>
            </div>
          </div>

          <div className="overflow-hidden rounded-2xl border border-slate-800">
            <div className="overflow-x-auto">
              <table className="w-full min-w-[980px] table-fixed text-sm">
                <thead className="bg-[#0d1322] text-slate-300">
                  <tr className="border-b border-slate-800">
                    <th className="w-[70px] py-3 text-center font-medium">
                      序号
                    </th>
                    <th className="py-3 text-center font-medium">代码</th>
                    <th className="py-3 text-center font-medium">名称</th>
                    <th className="w-[90px] py-3 text-center font-medium">
                      精度
                    </th>
                    <th className="w-[100px] py-3 text-center font-medium">
                      充值
                    </th>
                    <th className="w-[100px] py-3 text-center font-medium">
                      提现
                    </th>
                    <th className="w-[100px] py-3 text-center font-medium">
                      计价币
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
                        colSpan={9}
                        className="py-10 text-center text-slate-400"
                      >
                        加载中...
                      </td>
                    </tr>
                  ) : coinList.length > 0 ? (
                    coinList.map((item, index) => (
                      <tr
                        key={item.id || `${item.coinCode}-${index}`}
                        className="border-b border-slate-800 bg-[#12182a] transition hover:bg-[#182033]"
                      >
                        <td className="py-4 text-center text-slate-300">
                          {(pageNo - 1) * pageSize + index + 1}
                        </td>
                        <td className="py-4 text-center font-semibold text-white">
                          {item.coinCode}
                        </td>
                        <td className="py-4 text-center text-slate-200">
                          {item.coinName}
                        </td>
                        <td className="py-4 text-center text-slate-300">
                          {item.precision}
                        </td>
                        <td className="py-4 text-center">
                          <span
                            className={
                              item.canDeposit
                                ? "text-emerald-400"
                                : "text-slate-500"
                            }
                          >
                            {item.canDeposit ? "开启" : "关闭"}
                          </span>
                        </td>
                        <td className="py-4 text-center">
                          <span
                            className={
                              item.canWithdraw
                                ? "text-emerald-400"
                                : "text-slate-500"
                            }
                          >
                            {item.canWithdraw ? "开启" : "关闭"}
                          </span>
                        </td>
                        <td className="py-4 text-center">
                          {item.isQuote ? (
                            <span className="text-yellow-300">是</span>
                          ) : (
                            <span className="text-slate-500">否</span>
                          )}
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
                              onClick={() => handleDeleteCoin(item.id)}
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
                  ) : (
                    <tr>
                      <td
                        colSpan={9}
                        className="py-10 text-center text-slate-400"
                      >
                        暂无数据
                      </td>
                    </tr>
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

        {/* 修改弹窗 */}
        {editVisible && (
          <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 px-4">
            <div className="w-full max-w-2xl overflow-hidden rounded-2xl border border-slate-800 bg-[#12182a] shadow-2xl shadow-black/40">
              <div className="flex items-center justify-between border-b border-slate-800 px-6 py-4">
                <h3 className="text-xl font-bold">修改币种</h3>
                <button
                  onClick={handleCloseEdit}
                  className="flex h-8 w-8 items-center justify-center rounded-lg border border-slate-700 bg-slate-800 text-lg leading-none text-slate-300 transition hover:bg-slate-700 hover:text-white"
                  aria-label="关闭弹窗"
                >
                  ×
                </button>
              </div>

              <div className="px-6 py-5">
              <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
                <div>
                  <label className="mb-2 block text-sm text-slate-300">
                    币种代码
                  </label>
                  <input
                    name="coinCode"
                    value={editForm.coinCode}
                    onChange={handleInputChange(setEditForm)}
                    className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
                  />
                </div>

                <div>
                  <label className="mb-2 block text-sm text-slate-300">
                    币种名称
                  </label>
                  <input
                    name="coinName"
                    value={editForm.coinName}
                    onChange={handleInputChange(setEditForm)}
                    className="w-full rounded-xl border border-slate-700 bg-[#0f121b] px-3 py-2.5 text-white outline-none transition focus:border-blue-500"
                  />
                </div>

                <div>
                  <label className="mb-2 block text-sm text-slate-300">
                    小数精度
                  </label>
                  <input
                    type="number"
                    min="0"
                    name="precision"
                    value={editForm.precision}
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

              <div className="mt-5 flex flex-wrap gap-6 rounded-2xl border border-slate-800 bg-[#0f121b] px-4 py-4">
                <SwitchField
                  checked={editForm.canDeposit}
                  onChange={(e) =>
                    setEditForm((prev) => ({
                      ...prev,
                      canDeposit: e.target.checked,
                    }))
                  }
                  label="允许充值"
                />
                <SwitchField
                  checked={editForm.canWithdraw}
                  onChange={(e) =>
                    setEditForm((prev) => ({
                      ...prev,
                      canWithdraw: e.target.checked,
                    }))
                  }
                  label="允许提现"
                />
                <SwitchField
                  checked={editForm.isQuote}
                  onChange={(e) =>
                    setEditForm((prev) => ({
                      ...prev,
                      isQuote: e.target.checked,
                    }))
                  }
                  label="设为计价币"
                  highlight
                />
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
                  onClick={handleUpdateCoin}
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
