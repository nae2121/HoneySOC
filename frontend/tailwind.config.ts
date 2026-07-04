import type { Config } from "tailwindcss";

const config: Config = {
  content: [
    "./app/**/*.{ts,tsx}",
    "./components/**/*.{ts,tsx}",
    "./lib/**/*.{ts,tsx}"
  ],
  theme: {
    extend: {
      colors: {
        surface: "#0d0d10",
        panel: "#151518",
        line: "#2a2a31",
        cyber: "#55f0c2",
        signal: "#f6c85f",
        danger: "#ff5c7a",
        cobalt: "#66a3ff"
      },
      boxShadow: {
        glow: "0 0 24px rgba(85, 240, 194, 0.14)"
      }
    }
  },
  plugins: []
};

export default config;
