import React, { useEffect, useMemo, useRef, useState } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import { FaBell, FaChevronDown, FaUser } from "react-icons/fa";
import authApi from "@/js/api/auth";
import notificationApi from "@/js/api/notificationApi";
import spotApi from "@/js/api/spotApi";
import TokenManager from "@/js/utils/token";
import { privateWS, publicWS } from "@/js/websocket/wsManager";

function pickNumber(source, keys, fallback = 0) {
  for (const key of keys) {
    const value = source?.[key];
    if (value !== undefined && value !== null && value !== "") {
      const num = Number(value);
      if (Number.isFinite(num)) return num;
    }
  }
  return fallback;
}

function formatNum(value, precision = 2) {
  const num = Number(value || 0);
  if (!Number.isFinite(num)) return "--";
  return num.toFixed(precision);
}

function formatPercent(value) {
  const num = Number(value || 0);
  if (!Number.isFinite(num)) return "0.00";
  return num.toFixed(2);
}

function formatSymbolName(symbol) {
  const text = String(symbol || "BTCUSDT");
  if (text.includes("/")) return text;
  if (text.endsWith("USDT")) return `${text.slice(0, -4)}/USDT`;
  return text;
}

function normalizeMarketPair(item) {
  const symbol = item?.symbol ?? item?.Symbol ?? "BTCUSDT";
  return {
    symbol,
    name: item?.name ?? item?.Name ?? formatSymbolName(symbol),
    pricePrecision: Number(item?.pricePrecision ?? item?.PricePrecision ?? 2),
  };
}

function normalizeTicker(data) {
  const last = pickNumber(
    data,
    ["lastPrice", "last_price", "last", "close", "Close"],
    undefined,
  );
  const open = pickNumber(data, ["open24h", "open", "Open"], undefined);
  const changeRate = pickNumber(
    data,
    ["changeRate", "change_percent", "changePercent"],
    undefined,
  );

  return {
    symbol: data?.symbol ?? data?.Symbol ?? "",
    last,
    changeRate:
      changeRate ?? (open && last ? ((last - open) / open) * 100 : undefined),
    high: pickNumber(data, ["high24h", "high", "High"], undefined),
    low: pickNumber(data, ["low24h", "low", "Low"], undefined),
  };
}

function mergeTicker(prev, next) {
  const merged = { ...prev };
  ["last", "high", "low"].forEach((key) => {
    const value = Number(next?.[key]);
    if (Number.isFinite(value) && value > 0) {
      merged[key] = value;
    }
  });
  const changeRate = Number(next?.changeRate);
  if (Number.isFinite(changeRate)) {
    merged.changeRate = changeRate;
  }
  return merged;
}

function normalizeMessage(item) {
  const createdAt = item?.createdAt ?? item?.CreatedAt ?? new Date().toISOString();
  return {
    id: item?.id ?? item?.ID ?? Date.now(),
    type: item?.type ?? item?.Type ?? "SYSTEM",
    level: item?.level ?? item?.Level ?? "info",
    title: item?.title ?? item?.Title ?? "系统消息",
    content: item?.content ?? item?.Content ?? "",
    read: Boolean(item?.readStatus ?? item?.ReadStatus),
    time: new Date(createdAt).toLocaleString(),
  };
}

const MESSAGE_TYPE_META = {
  ORDER: { text: "订单", className: "border-blue-500/40 bg-blue-500/10 text-blue-300" },
  TRADE: { text: "成交", className: "border-green-500/40 bg-green-500/10 text-green-300" },
  ASSET: { text: "资产", className: "border-cyan-500/40 bg-cyan-500/10 text-cyan-300" },
  RISK: { text: "风险", className: "border-amber-500/40 bg-amber-500/10 text-amber-300" },
  SYSTEM: { text: "系统", className: "border-slate-500/40 bg-slate-500/10 text-slate-300" },
};

function messageTypeMeta(type) {
  return MESSAGE_TYPE_META[type] || MESSAGE_TYPE_META.SYSTEM;
}

function Header() {
  const navigate = useNavigate();
  const { pathname, search } = useLocation();

  const [loginModal, setLoginModal] = useState(false);
  const [registerModal, setRegisterModal] = useState(false);
  const [adminMenuOpen, setAdminMenuOpen] = useState(false);
  const [orderMenuOpen, setOrderMenuOpen] = useState(false);
  const [messageCenterOpen, setMessageCenterOpen] = useState(false);
  const [messageList, setMessageList] = useState([]);
  const [messageLoading, setMessageLoading] = useState(false);
  const [historyOpen, setHistoryOpen] = useState(false);
  const [historyList, setHistoryList] = useState([]);
  const [historyPage, setHistoryPage] = useState(1);
  const [historyTotal, setHistoryTotal] = useState(0);
  const [historyLoading, setHistoryLoading] = useState(false);
  const adminMenuRef = useRef(null);
  const orderMenuRef = useRef(null);
  const messageCenterRef = useRef(null);

  const [userInfo, setUserInfo] = useState(TokenManager.getUser());
  const isLogin = TokenManager.isLogin();
  const isAdminUser = Number(userInfo?.role) === 2 || userInfo?.username === "admin";
  const isSuperAdmin = isAdminUser && userInfo?.username === "admin";

  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [regUsername, setRegUsername] = useState("");
  const [regEmail, setRegEmail] = useState("");
  const [regPwd, setRegPwd] = useState("");
  const [regPwdConfirm, setRegPwdConfirm] = useState("");
  const [agreement, setAgreement] = useState(false);
  const [toast, setToast] = useState({ show: false, message: "", type: "success" });
  const [publicStatus, setPublicStatus] = useState(false);
  const [privateStatus, setPrivateStatus] = useState(false);
  const [unreadCount, setUnreadCount] = useState(0);
  const [marketPair, setMarketPair] = useState(() =>
    normalizeMarketPair({ symbol: "BTCUSDT", name: "BTC/USDT" }),
  );
  const [marketTicker, setMarketTicker] = useState({
    last: 0,
    changeRate: 0,
    high: 0,
    low: 0,
  });
  const messageTotal = messageList.length;

  const tradeMenus = useMemo(
    () => [
      { name: "现货交易", path: "/spot" },
      { name: "永续合约", path: "/perpetual" },
      { name: "资产中心", path: "/assets" },
    ],
    [],
  );

  const orderMenus = useMemo(
    () => [
      { name: "现货订单", path: "/orders?type=spot" },
      { name: "永续合约订单", path: "/orders?type=perpetual" },
    ],
    [],
  );

  const adminMenus = useMemo(() => {
    if (!isAdminUser) return [];
    const list = [
      { name: "币种管理", path: "/admin/coin" },
      { name: "现货交易对管理", path: "/admin/pair" },
      { name: "永续合约管理", path: "/admin/perpetual-pair" },
      { name: "保险基金", path: "/admin/insurance-fund" },
      { name: "风控中心", path: "/admin/risk-center" },
    ];
    if (isSuperAdmin) list.push({ name: "管理员管理", path: "/admin/user" });
    return list;
  }, [isAdminUser, isSuperAdmin]);

  const showToast = (message, type = "success") => {
    setToast({ show: true, message, type });
    setTimeout(() => setToast({ show: false, message: "", type: "success" }), 2500);
  };

  const updateStatus = () => {
    setPublicStatus(publicWS.ws?.readyState === 1);
    setPrivateStatus(privateWS.ws?.readyState === 1);
  };

  const applyHeaderTicker = (rawData) => {
    const ticker = normalizeTicker(rawData?.data ?? rawData);
    if (ticker.symbol && ticker.symbol !== marketPair.symbol) return;
    setMarketTicker((prev) => mergeTicker(prev, ticker));
  };

  const loadAllUnreadMessages = async () => {
    const pageSize = 100;
    let page = 1;
    let total = 0;
    const result = [];

    do {
      const res = await notificationApi.list(
        { page, pageSize, unread: 1 },
        { skipErrorAlert: true },
      );
      const data = res?.data || {};
      const list = Array.isArray(data.list) ? data.list : [];
      total = data.total || list.length;
      result.push(...list);
      page += 1;
    } while (result.length < total);

    return result;
  };

  const loadMessages = async () => {
    if (!TokenManager.isLogin()) {
      setMessageList([]);
      setUnreadCount(0);
      return;
    }
    try {
      setMessageLoading(true);
      const [unreadRes, unreadList, recentRes] = await Promise.all([
        notificationApi.unread({ skipErrorAlert: true }),
        loadAllUnreadMessages(),
        notificationApi.list({ page: 1, pageSize: 30 }, { skipErrorAlert: true }),
      ]);
      const recentList = Array.isArray(recentRes?.data?.list) ? recentRes.data.list : [];
      const merged = [...unreadList, ...recentList]
        .filter((item, index, arr) => arr.findIndex((next) => (next.id ?? next.ID) === (item.id ?? item.ID)) === index);
      setUnreadCount(unreadRes?.data?.unread || 0);
      setMessageList(merged.map(normalizeMessage));
    } catch (err) {
      console.error("加载消息失败", err);
    } finally {
      setMessageLoading(false);
    }
  };

  const loadHistoryMessages = async (page = 1) => {
    if (!TokenManager.isLogin()) return;
    try {
      setHistoryLoading(true);
      const res = await notificationApi.list(
        { page, pageSize: 10, history: 1 },
        { skipErrorAlert: true },
      );
      const data = res?.data || {};
      setHistoryList((Array.isArray(data.list) ? data.list : []).map(normalizeMessage));
      setHistoryPage(data.page || page);
      setHistoryTotal(data.total || 0);
    } catch (err) {
      console.error("加载历史消息失败", err);
    } finally {
      setHistoryLoading(false);
    }
  };

  const markAllRead = async () => {
    setMessageList((prev) => prev.map((item) => ({ ...item, read: true })));
    setUnreadCount(0);
    try {
      await notificationApi.markAllRead({ skipErrorAlert: true });
    } catch (err) {
      console.error("全部已读失败", err);
    }
  };

  const handleSingleRead = async (id) => {
    const target = messageList.find((item) => item.id === id);
    setMessageList((prev) =>
      prev.map((item) => (item.id === id ? { ...item, read: true } : item)),
    );
    if (target && !target.read) {
      setUnreadCount((prev) => Math.max(0, prev - 1));
    }
    try {
      await notificationApi.markRead(id, { skipErrorAlert: true });
    } catch (err) {
      console.error("标记已读失败", err);
    }
  };

  const openRegisterModal = () => {
    setRegUsername("");
    setRegEmail("");
    setRegPwd("");
    setRegPwdConfirm("");
    setAgreement(false);
    setRegisterModal(true);
  };

  const isMenuActive = (path) => {
    if (pathname === "/" && path === "/spot") return true;
    return pathname === path || pathname.startsWith(`${path}/`);
  };

  const handleLogin = async () => {
    try {
      if (!username || !password) {
        showToast("请输入用户名和密码", "error");
        return;
      }
      const rsp = await authApi.login({ username: username.trim(), password: password.trim() });
      if (!rsp?.data?.token || !rsp?.data?.user) {
        showToast("登录失败：用户名或密码错误", "error");
        return;
      }
      TokenManager.setToken(rsp.data.token);
      TokenManager.setUser(rsp.data.user);
      setUserInfo(rsp.data.user);
      setLoginModal(false);
      setUsername("");
      setPassword("");
      privateWS.connect();
      loadMessages();
      window.dispatchEvent(new Event("cex:auth-changed"));
      showToast("登录成功");
    } catch (error) {
      showToast("登录失败，请检查账号密码", "error");
    }
  };

  const handleRegister = async () => {
    try {
      if (!regUsername.trim()) return showToast("请输入用户名", "error");
      if (!regEmail.trim()) return showToast("请输入邮箱", "error");
      if (!regPwd || regPwd.length < 8) return showToast("密码长度至少8位", "error");
      if (regPwd !== regPwdConfirm) return showToast("两次输入的密码不一致", "error");
      if (!agreement) return showToast("请阅读并同意用户协议", "error");
      const rsp = await authApi.register({
        username: regUsername.trim(),
        email: regEmail.trim(),
        password: regPwd.trim(),
        confirmPassword: regPwdConfirm.trim(),
      });
      if (!rsp?.data?.token || !rsp?.data?.user) {
        showToast(rsp?.msg || "注册失败", "error");
        return;
      }
      TokenManager.setToken(rsp.data.token);
      TokenManager.setUser(rsp.data.user);
      setUserInfo(rsp.data.user);
      setRegisterModal(false);
      setLoginModal(false);
      setRegUsername("");
      setRegEmail("");
      setRegPwd("");
      setRegPwdConfirm("");
      setAgreement(false);
      privateWS.connect();
      loadMessages();
      window.dispatchEvent(new Event("cex:auth-changed"));
      showToast("注册成功，已登录");
    } catch (error) {
      showToast(error?.message || "注册失败，请稍后重试", "error");
    }
  };

  const handleLogout = () => {
    TokenManager.clear();
    setUserInfo(null);
    setMessageList([]);
    setUnreadCount(0);
    setAdminMenuOpen(false);
    privateWS.close();
    window.dispatchEvent(new Event("cex:auth-changed"));
    showToast("已退出登录");
  };

  useEffect(() => {
    publicWS.connect();
    if (isLogin) privateWS.connect();
    const timer = setInterval(updateStatus, 500);
    updateStatus();
    return () => clearInterval(timer);
  }, []);

  useEffect(() => {
    let alive = true;
    spotApi
      .getPairList()
      .then((res) => {
        if (!alive) return;
        const list = Array.isArray(res?.data) ? res.data : [];
        const enabledList = list
          .map(normalizeMarketPair)
          .filter((item) => item.symbol);
        const btcPair =
          enabledList.find((item) => item.symbol === "BTCUSDT") ||
          enabledList.find((item) => item.name === "BTC/USDT") ||
          enabledList[0];
        if (btcPair) setMarketPair(btcPair);
      })
      .catch(() => {});

    const handleMarketPairChange = (event) => {
      const detail = event?.detail || {};
      if (detail.market && detail.market !== "spot") return;
      setMarketPair(normalizeMarketPair(detail));
    };

    const handleSpotMarketTicker = (event) => {
      const detail = event?.detail || {};
      if (detail.symbol) {
        setMarketPair((prev) => ({
          ...prev,
          ...normalizeMarketPair(detail),
        }));
      }
      setMarketTicker((prev) => mergeTicker(prev, normalizeTicker(detail)));
    };

    window.addEventListener("cex:market-pair-change", handleMarketPairChange);
    window.addEventListener("cex:spot-market-ticker", handleSpotMarketTicker);
    return () => {
      alive = false;
      window.removeEventListener(
        "cex:market-pair-change",
        handleMarketPairChange,
      );
      window.removeEventListener(
        "cex:spot-market-ticker",
        handleSpotMarketTicker,
      );
    };
  }, []);

  useEffect(() => {
    if (!marketPair.symbol) return undefined;
    let alive = true;
    const symbol = marketPair.symbol;

    setMarketTicker((prev) => {
      if (prev.symbol === symbol) return prev;
      return {
        symbol,
        last: prev.last || 0,
        changeRate: 0,
        high: prev.high || 0,
        low: prev.low || 0,
      };
    });

    publicWS.connect();
    publicWS.send("subscribe", { op: "subscribe", topics: [`ticker:${symbol}`] });

    spotApi
      .getTicker24h({ symbol })
      .then((res) => {
        if (!alive) return;
        setMarketTicker((prev) => mergeTicker(prev, normalizeTicker(res?.data)));
      })
      .catch(() => {});

    const offTicker = publicWS.on("ticker", applyHeaderTicker);
    const offTicker24h = publicWS.on("ticker24h", applyHeaderTicker);
    const offSymbolTicker = publicWS.on(`ticker:${symbol}`, applyHeaderTicker);

    return () => {
      alive = false;
      offTicker();
      offTicker24h();
      offSymbolTicker();
      publicWS.send("subscribe", {
        op: "unsubscribe",
        topics: [`ticker:${symbol}`],
      });
    };
  }, [marketPair.symbol]);

  useEffect(() => {
    setUserInfo(TokenManager.getUser());
    if (isLogin) {
      privateWS.connect();
      loadMessages();
    } else {
      privateWS.close();
      setMessageList([]);
      setUnreadCount(0);
    }
    updateStatus();
  }, [isLogin]);

  useEffect(() => {
    const handleAuthRequired = () => {
      setRegisterModal(false);
      setLoginModal(true);
      showToast("请先登录", "error");
    };
    window.addEventListener("cex:auth-required", handleAuthRequired);
    return () => window.removeEventListener("cex:auth-required", handleAuthRequired);
  }, []);

  useEffect(() => {
    const offNotification = privateWS.on("notification", (data) => {
      const msg = normalizeMessage(data?.message ?? data);
      setMessageList((prev) => [msg, ...prev.filter((item) => item.id !== msg.id)].slice(0, 30));
      if (!msg.read) {
        setUnreadCount((prev) => prev + 1);
      }
    });
    return () => offNotification();
  }, []);

  useEffect(() => {
    setAdminMenuOpen(false);
    setOrderMenuOpen(false);
    setMessageCenterOpen(false);
  }, [pathname]);

  useEffect(() => {
    if (historyOpen) loadHistoryMessages(1);
  }, [historyOpen]);

  useEffect(() => {
    if (!adminMenuOpen && !orderMenuOpen && !messageCenterOpen) return undefined;
    const handleClickOutside = (event) => {
      if (!adminMenuRef.current?.contains(event.target)) setAdminMenuOpen(false);
      if (!orderMenuRef.current?.contains(event.target)) setOrderMenuOpen(false);
      if (!messageCenterRef.current?.contains(event.target)) setMessageCenterOpen(false);
    };
    document.addEventListener("mousedown", handleClickOutside);
    return () => document.removeEventListener("mousedown", handleClickOutside);
  }, [adminMenuOpen, orderMenuOpen, messageCenterOpen]);

  return (
    <>
      <header className="sticky top-0 z-40 border-b border-[#243244] bg-[#111827]/90 backdrop-blur-md">
        <div className="mx-auto px-4">
          <div className="flex h-16 items-center justify-between gap-4">
            <div className="flex min-w-0 items-center gap-6">
              <div onClick={() => navigate("/spot")} className="cursor-pointer">
                <span className="bg-gradient-to-r from-blue-500 to-cyan-400 bg-clip-text text-2xl font-bold text-transparent">
                  CEX PRO
                </span>
              </div>

              <nav className="flex items-center gap-1">
                {tradeMenus.map((item) => (
                  <button
                    key={item.path}
                    onClick={() => navigate(item.path)}
                    className={`rounded-lg px-3 py-2 text-sm font-medium transition ${
                      isMenuActive(item.path)
                        ? "bg-[#1b2435] text-white"
                        : "text-slate-400 hover:bg-[#151d2f] hover:text-white"
                    }`}
                  >
                    {item.name}
                  </button>
                ))}

                <div ref={orderMenuRef} className="relative">
                  <button
                    onClick={() => setOrderMenuOpen((prev) => !prev)}
                    className={`flex items-center gap-2 rounded-lg px-3 py-2 text-sm font-medium transition ${
                      pathname === "/orders" || orderMenuOpen
                        ? "bg-[#1b2435] text-white"
                        : "text-slate-400 hover:bg-[#151d2f] hover:text-white"
                    }`}
                  >
                    订单管理
                    <FaChevronDown className="text-[10px]" />
                  </button>
                  {orderMenuOpen && (
                    <div className="absolute left-0 top-11 z-50 w-44 rounded-xl border border-[#243244] bg-[#151d2f] p-2 shadow-2xl">
                      {orderMenus.map((item) => {
                        const active = `${pathname}${search || "?type=spot"}` === item.path;
                        return (
                          <button
                            key={item.path}
                            onClick={() => {
                              navigate(item.path);
                              setOrderMenuOpen(false);
                            }}
                            className={`mb-1 w-full rounded-lg px-3 py-2 text-left text-sm transition ${
                              active ? "bg-[#0d1422] text-white" : "text-slate-300 hover:bg-[#0d1422]"
                            }`}
                          >
                            {item.name}
                          </button>
                        );
                      })}
                    </div>
                  )}
                </div>

                {isAdminUser && (
                  <div ref={adminMenuRef} className="relative ml-2">
                    <button
                      onClick={() => setAdminMenuOpen((prev) => !prev)}
                      className={`flex items-center gap-2 rounded-lg px-3 py-2 text-sm font-medium transition ${
                        adminMenuOpen || adminMenus.some((item) => isMenuActive(item.path))
                          ? "bg-[#1b2435] text-white"
                          : "text-slate-400 hover:bg-[#151d2f] hover:text-white"
                      }`}
                    >
                      管理台
                      <FaChevronDown className="text-[10px]" />
                    </button>
                    {adminMenuOpen && (
                      <div className="absolute left-0 top-11 z-50 w-52 rounded-xl border border-[#243244] bg-[#151d2f] p-2 shadow-2xl">
                        {adminMenus.map((item) => (
                          <button
                            key={item.path}
                            onClick={() => {
                              navigate(item.path);
                              setAdminMenuOpen(false);
                            }}
                            className={`mb-1 w-full rounded-lg px-3 py-2 text-left text-sm transition ${
                              isMenuActive(item.path)
                                ? "bg-[#0d1422] text-white"
                                : "text-slate-300 hover:bg-[#0d1422]"
                            }`}
                          >
                            {item.name}
                          </button>
                        ))}
                      </div>
                    )}
                  </div>
                )}
              </nav>
            </div>

            <div className="hidden min-w-0 flex-1 items-center justify-center xl:flex">
              <div className="flex items-center gap-3 rounded-xl border border-[#243244] bg-[#151d2f] px-4 py-2">
                <span className="font-semibold text-white">
                  {marketPair.name}
                </span>
                <span className="text-sm font-semibold text-white tabular-nums">
                  {formatNum(marketTicker.last, marketPair.pricePrecision)}
                </span>
                <span
                  className={`rounded-md px-2 py-0.5 text-xs tabular-nums ${
                    marketTicker.changeRate >= 0
                      ? "bg-green-500/10 text-green-400"
                      : "bg-red-500/10 text-red-400"
                  }`}
                >
                  {marketTicker.changeRate >= 0 ? "+" : ""}
                  {formatPercent(marketTicker.changeRate)}%
                </span>
                <span className="whitespace-nowrap text-xs text-slate-500 tabular-nums">
                  24H 高{" "}
                  {formatNum(marketTicker.high, marketPair.pricePrecision)}
                </span>
                <span className="whitespace-nowrap text-xs text-slate-500 tabular-nums">
                  24H 低{" "}
                  {formatNum(marketTicker.low, marketPair.pricePrecision)}
                </span>
              </div>
            </div>

            <div className="flex items-center gap-3">
              <div className="flex items-center gap-2 rounded-lg border border-[#243444] bg-[#151d2f] px-3 py-1.5">
                <div className="flex items-center gap-1.5">
                  <div className={`h-2 w-2 rounded-full ${publicStatus ? "bg-green-400" : "bg-red-400"}`} />
                  <span className="text-xs text-slate-300">行情</span>
                </div>
                <div className="h-3 w-px bg-[#243444]" />
                <div className="flex items-center gap-1.5">
                  <div className={`h-2 w-2 rounded-full ${privateStatus ? "bg-green-400" : "bg-red-400"}`} />
                  <span className="text-xs text-slate-300">账户</span>
                </div>
              </div>

              <div ref={messageCenterRef} className="relative">
                <button
                  onClick={() => setMessageCenterOpen((prev) => !prev)}
                  className="relative flex h-10 w-10 items-center justify-center rounded-lg border border-[#243244] bg-[#151d2f] text-slate-300 hover:bg-[#1e293b] hover:text-white"
                >
                  <FaBell />
                  {unreadCount > 0 && (
                    <div className="absolute -right-1 -top-1 flex h-4 min-w-4 items-center justify-center rounded-full bg-red-500 px-1 text-[10px] text-white shadow-md">
                      {unreadCount > 99 ? "99+" : unreadCount}
                    </div>
                  )}
                </button>

                {messageCenterOpen && (
                  <div className="absolute -right-4 top-14 z-[200] h-[540px] w-[420px] overflow-visible rounded-xl border border-[#4b5f82]/80 bg-[#162033] shadow-[0_24px_80px_rgba(0,0,0,0.65)] ring-1 ring-blue-400/10">
                    <div className="absolute -top-2 right-7 h-4 w-4 rotate-45 border-l border-t border-[#4b5f82]/80 bg-[#1b263b]" />
                    <div className="relative h-full overflow-hidden rounded-xl">
                    <div className="flex items-center justify-between border-b border-[#40536f] bg-[#1b263b] p-4">
                      <div className="flex items-center gap-3">
                        <div className="text-sm font-medium text-white">消息中心</div>
                        <div className="flex items-center gap-2 text-[11px] text-slate-400">
                          <span>全部 {messageTotal}</span>
                          <span className="h-1 w-1 rounded-full bg-slate-600" />
                          <span className={unreadCount > 0 ? "text-red-300" : "text-slate-500"}>
                            未读 {unreadCount}
                          </span>
                        </div>
                      </div>
                      <div className="flex items-center gap-3">
                        <button
                          onClick={() => setHistoryOpen(true)}
                          className="text-xs text-slate-400 hover:text-white"
                        >
                          历史
                        </button>
                        <button onClick={markAllRead} className="text-xs text-slate-400 hover:text-white">
                          全部已读
                        </button>
                      </div>
                    </div>
                    <div className="h-[476px] overflow-y-auto bg-[#162033] p-4">
                      {messageLoading ? (
                        <div className="flex h-full items-center justify-center text-xs text-slate-500">
                          加载中...
                        </div>
                      ) : messageList.length === 0 ? (
                        <div className="flex h-full items-center justify-center text-xs text-slate-500">
                          暂无消息
                        </div>
                      ) : (
                        messageList.map((msg) => (
                          <div
                            key={msg.id}
                            onClick={() => handleSingleRead(msg.id)}
                            className={`mb-3 cursor-pointer rounded-lg border p-3 transition hover:border-blue-400/70 hover:bg-[#24324a] ${
                              msg.read ? "border-[#344760] bg-[#1b2638]" : "border-blue-400/70 bg-[#22314c]"
                            }`}
                          >
                            <div className="mb-1.5 flex items-center justify-between gap-2">
                              <div className="flex min-w-0 items-center gap-2">
                                <span className={`shrink-0 rounded border px-1.5 py-0.5 text-[10px] ${messageTypeMeta(msg.type).className}`}>
                                  {messageTypeMeta(msg.type).text}
                                </span>
                                <div className={`truncate text-sm font-medium ${msg.read ? "text-slate-400" : "text-white"}`}>
                                  {msg.title}
                                </div>
                              </div>
                              {!msg.read && <div className="h-1.5 w-1.5 rounded-full bg-blue-400" />}
                            </div>
                            <div className={`mb-2 text-xs leading-5 ${msg.read ? "text-slate-500" : "text-slate-300"}`}>
                              {msg.content}
                            </div>
                            <div className="text-[10px] text-slate-500">{msg.time}</div>
                          </div>
                        ))
                      )}
                    </div>
                    </div>
                  </div>
                )}
              </div>

              {!isLogin ? (
                <div className="flex items-center gap-3">
                  <button onClick={() => setLoginModal(true)} className="rounded-lg border border-blue-500 px-4 py-2 text-sm text-blue-400 hover:bg-blue-500/10">
                    登录
                  </button>
                  <button onClick={openRegisterModal} className="rounded-lg bg-blue-600 px-4 py-2 text-sm text-white hover:bg-blue-700">
                    注册
                  </button>
                </div>
              ) : (
                <div className="flex items-center gap-3">
                  <div className="text-right">
                    <div className="max-w-[120px] truncate text-sm font-medium text-white">
                      {userInfo?.username || userInfo?.email || "用户"}
                    </div>
                    <div className="text-xs text-slate-400">已登录</div>
                  </div>
                  <div className="flex h-10 w-10 items-center justify-center rounded-full bg-blue-500/10 text-blue-400">
                    <FaUser />
                  </div>
                  <button onClick={handleLogout} className="text-sm text-slate-400 hover:text-red-400">
                    退出
                  </button>
                </div>
              )}
            </div>
          </div>
        </div>
      </header>

      {toast.show && (
        <div className="fixed left-1/2 top-[70px] z-[100000] flex max-w-[90%] -translate-x-1/2 items-center gap-2 rounded-lg border border-[#334155] bg-[#1a1f2e] px-5 py-2.5 text-sm text-white shadow-lg">
          <span className={`h-1.5 w-1.5 rounded-full ${toast.type === "success" ? "bg-green-400" : "bg-red-400"}`} />
          {toast.message}
        </div>
      )}

      {historyOpen && (
        <div className="fixed inset-0 z-[9999] flex items-center justify-center px-4">
          <div className="absolute inset-0 bg-black/60 backdrop-blur-sm" onClick={() => setHistoryOpen(false)} />
          <div className="relative z-10 flex h-[620px] w-full max-w-2xl flex-col overflow-hidden rounded-2xl border border-[#334155] bg-[#111827] text-white shadow-2xl">
            <div className="flex h-14 items-center justify-between border-b border-[#334155] px-5">
              <div>
                <div className="text-base font-semibold">历史消息</div>
                <div className="text-xs text-slate-500">共 {historyTotal} 条</div>
              </div>
              <button onClick={() => setHistoryOpen(false)} className="text-xl text-slate-400 hover:text-white">
                x
              </button>
            </div>
            <div className="flex-1 overflow-y-auto p-4">
              {historyLoading ? (
                <div className="flex h-full items-center justify-center text-sm text-slate-500">加载中...</div>
              ) : historyList.length === 0 ? (
                <div className="flex h-full items-center justify-center text-sm text-slate-500">暂无历史消息</div>
              ) : (
                historyList.map((msg) => (
                  <div key={msg.id} className="mb-3 rounded-lg border border-[#26364d] bg-[#151d2f] p-3">
                    <div className="mb-1 flex items-center justify-between gap-3">
                      <div className="flex min-w-0 items-center gap-2">
                        <span className={`shrink-0 rounded border px-1.5 py-0.5 text-[10px] ${messageTypeMeta(msg.type).className}`}>
                          {messageTypeMeta(msg.type).text}
                        </span>
                        <div className="truncate text-sm font-medium text-white">{msg.title}</div>
                      </div>
                      <div className="shrink-0 text-[11px] text-slate-500">{msg.time}</div>
                    </div>
                    <div className="text-xs leading-5 text-slate-300">{msg.content}</div>
                  </div>
                ))
              )}
            </div>
            <div className="flex h-14 items-center justify-between border-t border-[#334155] px-5">
              <button
                disabled={historyPage <= 1 || historyLoading}
                onClick={() => loadHistoryMessages(historyPage - 1)}
                className="rounded-lg border border-[#2b3a50] px-3 py-1.5 text-xs text-slate-300 disabled:cursor-not-allowed disabled:opacity-40"
              >
                上一页
              </button>
              <div className="text-xs text-slate-500">
                第 {historyPage} / {Math.max(1, Math.ceil(historyTotal / 10))} 页
              </div>
              <button
                disabled={historyPage >= Math.ceil(historyTotal / 10) || historyLoading}
                onClick={() => loadHistoryMessages(historyPage + 1)}
                className="rounded-lg border border-[#2b3a50] px-3 py-1.5 text-xs text-slate-300 disabled:cursor-not-allowed disabled:opacity-40"
              >
                下一页
              </button>
            </div>
          </div>
        </div>
      )}

      {loginModal && (
        <AuthModal title="账户登录" onClose={() => setLoginModal(false)}>
          <FormInput label="用户名" value={username} onChange={setUsername} />
          <FormInput label="登录密码" type="password" value={password} onChange={setPassword} />
          <button className="w-full rounded-lg bg-blue-600 p-3 font-medium text-white hover:bg-blue-700" onClick={handleLogin}>
            登录
          </button>
          <p className="text-center text-sm text-slate-400">
            没有账户？
            <button
              onClick={() => {
                setLoginModal(false);
                openRegisterModal();
              }}
              className="ml-1 text-blue-400 hover:underline"
            >
              立即注册
            </button>
          </p>
        </AuthModal>
      )}

      {registerModal && (
        <AuthModal title="用户注册" onClose={() => setRegisterModal(false)}>
          <FormInput
            label="用户名"
            value={regUsername}
            onChange={setRegUsername}
            autoComplete="off"
          />
          <FormInput
            label="邮箱"
            type="email"
            value={regEmail}
            onChange={setRegEmail}
            autoComplete="off"
          />
          <FormInput
            label="登录密码"
            type="password"
            value={regPwd}
            onChange={setRegPwd}
            autoComplete="new-password"
          />
          <FormInput
            label="确认密码"
            type="password"
            value={regPwdConfirm}
            onChange={setRegPwdConfirm}
            autoComplete="new-password"
          />
          <label className="flex items-center text-sm text-slate-400">
            <input type="checkbox" className="mr-2" checked={agreement} onChange={() => setAgreement((prev) => !prev)} />
            我已阅读并同意用户协议和隐私政策
          </label>
          <button className="w-full rounded-lg bg-blue-600 p-3 font-medium text-white hover:bg-blue-700" onClick={handleRegister}>
            注册
          </button>
        </AuthModal>
      )}
    </>
  );
}

function AuthModal({ title, children, onClose }) {
  return (
    <div className="fixed inset-0 z-[9999] flex items-center justify-center px-4">
      <div className="absolute inset-0 bg-black/60 backdrop-blur-sm" onClick={onClose} />
      <div className="relative z-10 w-full max-w-md rounded-2xl border border-[#334155] bg-[#151d2f] p-6 text-white shadow-xl">
        <div className="mb-4 flex items-center justify-between border-b border-[#334155] pb-4">
          <h3 className="text-xl font-bold">{title}</h3>
          <button onClick={onClose} className="text-xl text-slate-400 hover:text-white">
            x
          </button>
        </div>
        <div className="space-y-4">{children}</div>
      </div>
    </div>
  );
}

function FormInput({ label, value, onChange, type = "text", autoComplete }) {
  return (
    <div>
      <label className="mb-1 block text-sm text-slate-300">{label}</label>
      <input
        type={type}
        autoComplete={autoComplete}
        className="w-full rounded-lg border border-[#243244] bg-[#0d1422] p-3 text-white outline-none focus:border-blue-500"
        value={value}
        onChange={(event) => onChange(event.target.value)}
      />
    </div>
  );
}

export default Header;
