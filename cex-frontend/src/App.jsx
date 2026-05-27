import { BrowserRouter, Routes, Route } from "react-router-dom";
import { useState } from "react";
import "./App.css";
import "./index.css";
import Header from "@/components/Header";
import Footer from "@/components/Footer";
import Spot from "@/components/Spot";
import Perpetual from "@/components/Perpetual";
import Assets from "@/components/Assets";
import Deposit from "@/components/Deposit";
import Orders from "@/components/Orders";

// 👉 新增后台页面
import AdminCoin from "@/components/AdminCoin";
import AdminPair from "@/components/AdminPair";
import AdminPerpetualPair from "@/components/AdminPerpetualPair";
import AdminUser from "@/components/AdminUser";
import AdminInsuranceFund from "@/components/AdminInsuranceFund";
import AdminRiskCenter from "@/components/AdminRiskCenter";
import TokenManager from "@/js/utils/token";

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
  const [count, setCount] = useState(0);

  return (
    <BrowserRouter>
      <div className="w-full h-screen flex flex-col bg-dark text-text">
        <Header />
        <div className="flex-1 min-h-0">
          <Routes>
            {/* 前台页面 */}
            <Route path="/" element={<Spot />} />
            <Route path="/spot" element={<Spot />} />
            <Route path="/perpetual" element={<Perpetual />} />
            <Route path="/assets" element={<Assets />} />
            <Route path="/assets/deposit" element={<Deposit />} />
            <Route path="/orders" element={<Orders />} />

            {/* 🔥 后台管理页面 */}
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
          </Routes>
        </div>
        <Footer />
      </div>
    </BrowserRouter>
  );
}

export default App;
