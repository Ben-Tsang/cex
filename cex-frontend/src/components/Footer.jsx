import React from "react";

function Footer() {
  return (
    <footer className="bg-[#111827]/90 border-t border-hover py-4">
      <div className="container mx-auto px-4">
        <div className="flex flex-col md:flex-row justify-center items-center gap-2 text-sm text-textdark">
          {/* 左侧版权 */}
          <span>© 2026 CEX PRO</span>

          {/* 中间分隔点 */}
          <span className="hidden md:inline">•</span>

          {/* 右侧链接（极简） */}
          <div className="flex items-center gap-4">
            <a href="#" className="hover:text-primary transition">
              服务条款
            </a>
            <a href="#" className="hover:text-primary transition">
              隐私政策
            </a>
          </div>
        </div>
      </div>
    </footer>
  );
}

export default Footer;
