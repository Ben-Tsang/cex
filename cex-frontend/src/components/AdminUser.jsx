import React, { useEffect, useMemo, useState } from "react";
import { useSearchParams } from "react-router-dom";
import adminUserApi from "@/js/api/adminUserApi";

const DEFAULT_FORM = {
  username: "",
  email: "",
  password: "12345678",
  confirmPassword: "12345678",
};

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

export default function AdminUser() {
  const [searchParams, setSearchParams] = useSearchParams();
  const pageNo = parseInt(searchParams.get("pageNo") || "1", 10);
  const pageSize = parseInt(searchParams.get("pageSize") || "10", 10);
  const keyword = searchParams.get("keyword") || "";

  const [list, setList] = useState([]);
  const [total, setTotal] = useState(0);
  const [searchKeyword, setSearchKeyword] = useState(keyword);
  const [modalVisible, setModalVisible] = useState(false);
  const [formData, setFormData] = useState(DEFAULT_FORM);
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);
  const [removingId, setRemovingId] = useState("");
  const [toast, setToast] = useState(null);

  const totalPage = useMemo(
    () => Math.max(1, Math.ceil(total / pageSize)),
    [total, pageSize],
  );

  const showToast = (message, type = "success") => {
    setToast({ message, type, id: Date.now() });
  };

  useEffect(() => {
    if (!toast) return undefined;
    const timer = setTimeout(() => setToast(null), 2400);
    return () => clearTimeout(timer);
  }, [toast]);

  useEffect(() => {
    setSearchKeyword(keyword);
  }, [keyword]);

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

  const loadList = async () => {
    try {
      setLoading(true);
      const res = await adminUserApi.list({ pageNo, pageSize, keyword });
      const pageData = res?.data || {};
      setList(Array.isArray(pageData.records) ? pageData.records : []);
      setTotal(Number(pageData.total || 0));
    } catch (err) {
      console.error("加载管理员列表失败", err);
      setList([]);
      setTotal(0);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadList();
  }, [pageNo, pageSize, keyword]);

  const handleInput = (e) => {
    const { name, value } = e.target;
    setFormData((prev) => ({ ...prev, [name]: value }));
  };

  const validateForm = () => {
    if (!formData.username.trim()) {
      showToast("请输入用户名", "error");
      return false;
    }
    if (!formData.password || formData.password.length < 8) {
      showToast("密码长度至少8位", "error");
      return false;
    }
    if (formData.password !== formData.confirmPassword) {
      showToast("两次输入的密码不一致", "error");
      return false;
    }
    return true;
  };

  const handleCreate = async () => {
    if (!validateForm()) return;
    try {
      setSaving(true);
      await adminUserApi.create({
        username: formData.username.trim(),
        email: formData.email.trim(),
        password: formData.password,
        confirmPassword: formData.confirmPassword,
      });
      showToast("管理员创建成功");
      setModalVisible(false);
      setFormData(DEFAULT_FORM);
      loadList();
    } catch (err) {
      showToast(err?.message || "创建失败", "error");
    } finally {
      setSaving(false);
    }
  };

  const handleRemove = async (item) => {
    if (item.username === "admin") {
      showToast("默认admin账号不能移除", "error");
      return;
    }
    try {
      setRemovingId(item.id);
      await adminUserApi.delete({ id: item.id });
      showToast("已移除管理员权限");
      loadList();
    } catch (err) {
      showToast(err?.message || "移除失败", "error");
    } finally {
      setRemovingId("");
    }
  };

  return (
    <div className="min-h-full bg-[#0b0f17] px-4 py-4 text-slate-200">
      {toast && (
        <div className="fixed left-1/2 top-[76px] z-[100000] -translate-x-1/2 rounded-lg border border-[#334155] bg-[#151d2f] px-5 py-2.5 text-sm shadow-xl">
          <span
            className={
              toast.type === "error" ? "text-red-400" : "text-emerald-400"
            }
          >
            {toast.message}
          </span>
        </div>
      )}

      <div className="mx-auto max-w-6xl rounded-lg border border-[#243244] bg-[#111827]">
        <div className="flex items-center justify-between border-b border-[#243244] px-5 py-4">
          <div>
            <h2 className="text-lg font-semibold text-white">管理员管理</h2>
            <p className="mt-1 text-xs text-slate-500">
              只有默认 admin 账号可以创建或移除管理员权限
            </p>
          </div>
          <div className="flex items-center gap-3">
            <div className="rounded-lg border border-[#243244] bg-[#0d1422] px-4 py-2 text-center">
              <div className="text-xs text-slate-500">管理员数量</div>
              <div className="text-base font-semibold text-white">{total}</div>
            </div>
            <button
              onClick={() => setModalVisible(true)}
              className="rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-500"
            >
              新增
            </button>
          </div>
        </div>

        <div className="flex items-center justify-between gap-3 border-b border-[#243244] px-5 py-3">
          <input
            value={searchKeyword}
            onChange={(e) => setSearchKeyword(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") {
                updateQueryParams({ keyword: searchKeyword.trim(), pageNo: 1 });
              }
            }}
            placeholder="搜索用户名 / 邮箱"
            className="h-10 w-72 rounded-lg border border-[#243244] bg-[#0d1422] px-3 text-sm text-white outline-none focus:border-blue-500"
          />
          <div className="flex gap-2">
            <button
              onClick={() =>
                updateQueryParams({ keyword: searchKeyword.trim(), pageNo: 1 })
              }
              className="rounded-lg border border-[#334155] px-4 py-2 text-sm text-slate-200 hover:bg-[#1b2435]"
            >
              搜索
            </button>
            <button
              onClick={() => {
                setSearchKeyword("");
                updateQueryParams({ keyword: "", pageNo: 1 });
              }}
              className="rounded-lg border border-[#334155] px-4 py-2 text-sm text-slate-400 hover:bg-[#1b2435] hover:text-white"
            >
              重置
            </button>
          </div>
        </div>

        <div className="overflow-hidden">
          <table className="w-full table-fixed text-sm">
            <thead className="bg-[#151d2f] text-xs text-slate-400">
              <tr>
                <th className="w-20 px-4 py-3 text-center">序号</th>
                <th className="px-4 py-3 text-left">用户名</th>
                <th className="px-4 py-3 text-left">邮箱</th>
                <th className="w-28 px-4 py-3 text-center">角色</th>
                <th className="w-44 px-4 py-3 text-center">创建时间</th>
                <th className="w-32 px-4 py-3 text-center">操作</th>
              </tr>
            </thead>
            <tbody>
              {loading ? (
                <tr>
                  <td colSpan={6} className="py-12 text-center text-slate-500">
                    加载中...
                  </td>
                </tr>
              ) : list.length === 0 ? (
                <tr>
                  <td colSpan={6} className="py-12 text-center text-slate-500">
                    暂无管理员账号
                  </td>
                </tr>
              ) : (
                list.map((item, index) => (
                  <tr
                    key={item.id}
                    className="border-t border-[#243244] hover:bg-[#151d2f]/50"
                  >
                    <td className="px-4 py-3 text-center text-slate-400">
                      {(pageNo - 1) * pageSize + index + 1}
                    </td>
                    <td className="px-4 py-3 font-medium text-white">
                      {item.username}
                    </td>
                    <td className="px-4 py-3 text-slate-300">
                      {item.email || "--"}
                    </td>
                    <td className="px-4 py-3 text-center">
                      <span className="rounded-md border border-emerald-500/20 bg-emerald-500/10 px-2 py-1 text-xs text-emerald-400">
                        管理员
                      </span>
                    </td>
                    <td className="px-4 py-3 text-center text-slate-400">
                      {formatTime(item.created_at)}
                    </td>
                    <td className="px-4 py-3 text-center">
                      <button
                        disabled={item.username === "admin" || removingId === item.id}
                        onClick={() => handleRemove(item)}
                        className={`rounded-md px-3 py-1.5 text-xs ${
                          item.username === "admin"
                            ? "cursor-not-allowed bg-slate-700/40 text-slate-500"
                            : "border border-red-500/30 bg-red-500/10 text-red-300 hover:bg-red-500/20"
                        }`}
                      >
                        {removingId === item.id ? "处理中" : "移除"}
                      </button>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        <div className="flex items-center justify-between border-t border-[#243244] px-5 py-3 text-sm text-slate-400">
          <span>
            共 {total} 条，第 {pageNo} / {totalPage} 页
          </span>
          <div className="flex gap-2">
            <button
              disabled={pageNo <= 1}
              onClick={() => updateQueryParams({ pageNo: pageNo - 1 })}
              className="rounded-md border border-[#334155] px-3 py-1.5 disabled:cursor-not-allowed disabled:opacity-40"
            >
              上一页
            </button>
            <button
              disabled={pageNo >= totalPage}
              onClick={() => updateQueryParams({ pageNo: pageNo + 1 })}
              className="rounded-md border border-[#334155] px-3 py-1.5 disabled:cursor-not-allowed disabled:opacity-40"
            >
              下一页
            </button>
          </div>
        </div>
      </div>

      {modalVisible && (
        <div className="fixed inset-0 z-[99999] flex items-center justify-center px-4">
          <div
            className="absolute inset-0 bg-black/60 backdrop-blur-sm"
            onClick={() => setModalVisible(false)}
          />
          <div className="relative z-10 w-full max-w-md overflow-hidden rounded-xl border border-[#334155] bg-[#151d2f] text-white shadow-2xl">
            <div className="flex items-center justify-between border-b border-[#334155] px-5 py-4">
              <h3 className="text-base font-semibold">新增管理员</h3>
              <button
                onClick={() => setModalVisible(false)}
                className="text-xl text-slate-400 hover:text-white"
              >
                x
              </button>
            </div>
            <div className="space-y-4 px-5 py-5">
              <div>
                <label className="mb-1 block text-sm text-slate-300">
                  用户名
                </label>
                <input
                  name="username"
                  value={formData.username}
                  onChange={handleInput}
                  className="w-full rounded-lg border border-[#243244] bg-[#0d1422] p-3 text-white outline-none focus:border-blue-500"
                />
              </div>
              <div>
                <label className="mb-1 block text-sm text-slate-300">
                  邮箱
                </label>
                <input
                  name="email"
                  value={formData.email}
                  onChange={handleInput}
                  className="w-full rounded-lg border border-[#243244] bg-[#0d1422] p-3 text-white outline-none focus:border-blue-500"
                />
              </div>
              <div>
                <label className="mb-1 block text-sm text-slate-300">
                  登录密码
                </label>
                <input
                  type="password"
                  name="password"
                  value={formData.password}
                  onChange={handleInput}
                  className="w-full rounded-lg border border-[#243244] bg-[#0d1422] p-3 text-white outline-none focus:border-blue-500"
                />
              </div>
              <div>
                <label className="mb-1 block text-sm text-slate-300">
                  确认密码
                </label>
                <input
                  type="password"
                  name="confirmPassword"
                  value={formData.confirmPassword}
                  onChange={handleInput}
                  className="w-full rounded-lg border border-[#243244] bg-[#0d1422] p-3 text-white outline-none focus:border-blue-500"
                />
              </div>
            </div>
            <div className="flex justify-end gap-3 border-t border-[#334155] px-5 py-4">
              <button
                onClick={() => setModalVisible(false)}
                className="rounded-lg border border-[#334155] px-4 py-2 text-sm text-slate-300 hover:bg-[#1b2435]"
              >
                取消
              </button>
              <button
                disabled={saving}
                onClick={handleCreate}
                className="rounded-lg bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-500 disabled:cursor-not-allowed disabled:opacity-60"
              >
                {saving ? "保存中" : "确认"}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
