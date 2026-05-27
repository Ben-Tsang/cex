import React, { useState, useEffect } from "react";
import { useLocation, useNavigate } from "react-router-dom";
function Main() {
  // ==============================
  // 1. 变量定义（状态/普通变量）
  // ==============================
  const [count, setCount] = useState(0); // 可修改的状态变量
  const [name, setName] = useState("Alice");
  const [showPage, setShowPage] = useState(true); // 控制页面显示切换
  const navigate = useNavigate();
  const { pathname } = useLocation();
  let tempVar = "我是普通变量"; // 不会触发渲染
  const linkTo = (path) => {
    navigate(path);
  };
  // ==============================
  // 2. 初始化方法 & 事件绑定
  // ==============================
  useEffect(() => {
    console.log("组件初始化，只执行一次");

    // 绑定窗口大小变化事件
    const handleResize = () => {
      console.log("窗口大小变化:", window.innerWidth);
    };
    window.addEventListener("resize", handleResize);

    // 模拟初始化数据
    setCount(5);
    setName("Bob");

    // 返回清理函数，组件卸载时触发
    return () => {
      console.log("组件卸载，解绑事件");
      window.removeEventListener("resize", handleResize);
    };
  }, []); // 空依赖 → 只执行一次

  // ==============================
  // 3. 每次状态变化触发
  // ==============================
  useEffect(() => {
    console.log("count 变化了:", count);
  }, [count]);

  // ==============================
  // 4. 事件绑定（按钮点击）
  // ==============================
  const handleIncrement = () => {
    setCount(count + 1);
  };

  const handleTogglePage = () => {
    setShowPage(!showPage);
  };

  // ==============================
  // 5. JSX 返回
  // ==============================
  return <div className="w-full h-50 overflow-auto flex-col"></div>;
}

export default Main;
