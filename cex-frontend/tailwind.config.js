/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{js,ts,jsx,tsx}", // 让插件和编译器能扫描这些文件
  ],
  theme: {
    extend: {
      colors: {
        primary: "#165DFF",
        secondary: "#7B61FF",
        success: "#00B42A",
        danger: "#F53F3F",
        warning: "#FF7D00",
        dark: "#0D0F14",
        darker: "#080A0D",
        card: "#151923",
        hover: "#1E2330",
        text: "#E5E7EB", // 正常文字颜色
        textdark: "#86909C", // 灰色文字
      },
    },
  },
  plugins: [require("daisyui")],
};
