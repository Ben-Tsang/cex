import { BrowserRouter, Navigate, Route, Routes } from "react-router-dom";
import { useEffect, useState } from "react";
import "./App.css";
import "./index.css";
import Header from "@/components/Header";
import Footer from "@/components/Footer";
import Spot from "@/components/Spot";
import Perpetual from "@/components/Perpetual";
import Assets from "@/components/Assets";
import Deposit from "@/components/Deposit";
import Orders from "@/components/Orders";
import AdminCoin from "@/components/AdminCoin";
import AdminPair from "@/components/AdminPair";
import AdminPerpetualPair from "@/components/AdminPerpetualPair";
import AdminUser from "@/components/AdminUser";
import AdminInsuranceFund from "@/components/AdminInsuranceFund";
import AdminRiskCenter from "@/components/AdminRiskCenter";
import TokenManager from "@/js/utils/token";

function LoginRequired({
  title = "请先登录",
  description = "登录后可以查看账户相关信息。",
}) {
  return (
    <div className="flex h-full min-h-0 flex-col items-center justify-center bg-[#0b0f17] px-4 text-center">
      <div className="text-sm font-medium text-slate-400">{title}</div>
      {description && (
        <div className="mt-1 text-xs text-slate-600">{description}</div>
      )}
    </div>
  );
}

function UserGuard({ children, title, description }) {
  if (!TokenManager.isLogin()) {
    return <LoginRequired title={title} description={description} />;
  }
  return children;
}

function AdminGuard({ children, superAdmin = false }) {
  const user = TokenManager.getUser();
  const isAdmin = Number(user?.role) === 2 || user?.username === "admin";
  const isSuperAdmin = isAdmin && user?.username === "admin";
  if (!isAdmin || (superAdmin && !isSuperAdmin)) {
    return (
      <div className="flex h-full items-center justify-center bg-[#0b0f17] text-slate-400">
        无管理权限
      </div>
    );
  }
  return children;
}

function App() {
  const [authVersion, setAuthVersion] = useState(0);

  useEffect(() => {
    const refreshAuth = () => setAuthVersion((prev) => prev + 1);
    window.addEventListener("cex:auth-changed", refreshAuth);
    return () => window.removeEventListener("cex:auth-changed", refreshAuth);
  }, []);

  return (
    <BrowserRouter>
      <div className="flex h-screen w-full flex-col bg-dark text-text">
        <Header />
        <div className="min-h-0 flex-1">
          <Routes>
            <Route path="/" element={<Navigate to="/spot" replace />} />
            <Route path="/spot" element={<Spot />} />
            <Route path="/perpetual" element={<Perpetual />} />
            <Route
              path="/assets"
              element={
                <UserGuard
                  key={`assets-${authVersion}`}
                  title="登录后查看资产中心"
                  description="登录后可查看资产余额、充值提现和合约划转记录。"
                >
                  <Assets />
                </UserGuard>
              }
            />
            <Route
              path="/assets/deposit"
              element={
                <UserGuard
                  key={`deposit-${authVersion}`}
                  title="登录后进行充值"
                  description="登录后可进入充值页面并写入账户资产流水。"
                >
                  <Deposit />
                </UserGuard>
              }
            />
            <Route
              path="/orders"
              element={
                <UserGuard
                  key={`orders-${authVersion}`}
                  title="登录后查看订单"
                  description="登录后可查看当前委托、历史委托和撤单记录。"
                >
                  <Orders />
                </UserGuard>
              }
            />
            <Route path="/login" element={<Navigate to="/spot" replace />} />

            <Route
              path="/admin/coin"
              element={
                <AdminGuard>
                  <AdminCoin />
                </AdminGuard>
              }
            />
            <Route
              path="/admin/pair"
              element={
                <AdminGuard>
                  <AdminPair />
                </AdminGuard>
              }
            />
            <Route
              path="/admin/perpetual-pair"
              element={
                <AdminGuard>
                  <AdminPerpetualPair />
                </AdminGuard>
              }
            />
            <Route
              path="/admin/insurance-fund"
              element={
                <AdminGuard>
                  <AdminInsuranceFund />
                </AdminGuard>
              }
            />
            <Route
              path="/admin/risk-center"
              element={
                <AdminGuard>
                  <AdminRiskCenter />
                </AdminGuard>
              }
            />
            <Route
              path="/admin/user"
              element={
                <AdminGuard superAdmin>
                  <AdminUser />
                </AdminGuard>
              }
            />
            <Route path="*" element={<Navigate to="/spot" replace />} />
          </Routes>
        </div>
        <Footer />
      </div>
    </BrowserRouter>
  );
}

export default App;
