import type { Config } from "tailwindcss";

const config: Config = {
  content: [
    "./src/app/**/*.{ts,tsx}",
    "./src/components/**/*.{ts,tsx}",
    "./src/features/**/*.{ts,tsx}",
  ],
  theme: {
    extend: {
      colors: {
        background: "hsl(var(--background))",
        foreground: "hsl(var(--foreground))",
        border: "hsl(var(--border))",
        muted: "hsl(var(--muted))",
        "muted-foreground": "hsl(var(--muted-foreground))",
        primary: "hsl(var(--primary))",
        "primary-foreground": "hsl(var(--primary-foreground))",
        danger: "hsl(var(--danger))",
        success: "hsl(var(--success))",
        panel: "hsl(var(--panel))",
        "panel-bright": "hsl(var(--panel-bright))",
        secondary: "hsl(var(--secondary))",
        tertiary: "hsl(var(--tertiary))",
      },
      boxShadow: {
        glow: "0 0 36px hsl(var(--primary) / 0.16)",
        "glow-cyan": "0 0 42px hsl(var(--tertiary) / 0.12)",
      },
    },
  },
  plugins: [],
};

export default config;
