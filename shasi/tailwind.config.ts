import type { Config } from "tailwindcss";
import tailwindcssAnimate from "tailwindcss-animate";

export default {
  darkMode: ["class"],
  content: ["./pages/**/*.{ts,tsx}", "./components/**/*.{ts,tsx}", "./app/**/*.{ts,tsx}", "./src/**/*.{ts,tsx}"],
  prefix: "",
  theme: {
    container: {
      center: true,
      padding: "2rem",
      screens: {
        "2xl": "1400px",
      },
    },
    extend: {
      colors: {
        border: "hsl(var(--border))",
        input: "hsl(var(--input))",
        ring: "hsl(var(--ring))",
        background: "hsl(var(--background))",
        foreground: "hsl(var(--foreground))",
        primary: {
          DEFAULT: "hsl(var(--primary))",
          foreground: "hsl(var(--primary-foreground))",
        },
        secondary: {
          DEFAULT: "hsl(var(--secondary))",
          foreground: "hsl(var(--secondary-foreground))",
        },
        destructive: {
          DEFAULT: "hsl(var(--destructive))",
          foreground: "hsl(var(--destructive-foreground))",
        },
        success: {
          DEFAULT: "hsl(var(--success))",
          foreground: "hsl(var(--success-foreground))",
        },
        warning: {
          DEFAULT: "hsl(var(--warning))",
          foreground: "hsl(var(--warning-foreground))",
        },
        muted: {
          DEFAULT: "hsl(var(--muted))",
          foreground: "hsl(var(--muted-foreground))",
        },
        accent: {
          DEFAULT: "hsl(var(--accent))",
          foreground: "hsl(var(--accent-foreground))",
        },
        popover: {
          DEFAULT: "hsl(var(--popover))",
          foreground: "hsl(var(--popover-foreground))",
        },
        card: {
          DEFAULT: "hsl(var(--card))",
          foreground: "hsl(var(--card-foreground))",
        },
        sidebar: {
          DEFAULT: "hsl(var(--sidebar-background))",
          foreground: "hsl(var(--sidebar-foreground))",
          primary: "hsl(var(--sidebar-primary))",
          "primary-foreground": "hsl(var(--sidebar-primary-foreground))",
          accent: "hsl(var(--sidebar-accent))",
          "accent-foreground": "hsl(var(--sidebar-accent-foreground))",
          border: "hsl(var(--sidebar-border))",
          ring: "hsl(var(--sidebar-ring))",
        },
        clinic: {
          maroon: "hsl(var(--clinic-maroon))",
          "maroon-light": "hsl(var(--clinic-maroon-light))",
          "maroon-dark": "hsl(var(--clinic-maroon-dark))",
          cream: "hsl(var(--clinic-cream))",
          gold: "hsl(var(--clinic-gold))",
          "gold-light": "hsl(var(--clinic-gold-light))",
          "gold-pale": "hsl(var(--clinic-gold-pale))",
        },
        burgundy: {
          950: "#240307",
          900: "#32050B",
          800: "#4A0A12",
          700: "#69121D",
          600: "#881B28",
        },
        cream: {
          50: "#FDFBF7",
          100: "#FAF6F0",
          200: "#F2EAE0",
          300: "#E5D8C5",
        },
        gold: {
          300: "#F0D994",
          400: "#E5C158",
          500: "#D4AF37",
          600: "#B58F22",
          700: "#8C6C14",
        },
      },
      boxShadow: {
        luxury: "0 24px 60px -15px rgba(36, 3, 7, 0.16)",
        "gold-glow": "0 12px 35px -6px rgba(212, 175, 55, 0.42)",
      },
      borderRadius: {
        lg: "var(--radius)",
        md: "calc(var(--radius) - 2px)",
        sm: "calc(var(--radius) - 4px)",
      },
      fontFamily: {
        sans: ['"Plus Jakarta Sans"', "Inter", "system-ui", "sans-serif"],
        serif: ['"Cormorant Garamond"', "Georgia", "serif"],
        display: ['"Cormorant Garamond"', "Inter", "system-ui", "sans-serif"],
      },
      keyframes: {
        "accordion-down": {
          from: { height: "0" },
          to: { height: "var(--radix-accordion-content-height)" },
        },
        "accordion-up": {
          from: { height: "var(--radix-accordion-content-height)" },
          to: { height: "0" },
        },
        "fade-in": {
          from: { opacity: "0", transform: "translateY(10px)" },
          to: { opacity: "1", transform: "translateY(0)" },
        },
        "slide-in-right": {
          from: { opacity: "0", transform: "translateX(20px)" },
          to: { opacity: "1", transform: "translateX(0)" },
        },
        twinkle: {
          "0%, 100%": { opacity: "0", transform: "scale(0.5)" },
          "50%": { opacity: "1", transform: "scale(1)" },
        },
        "float-up": {
          "0%": { opacity: "0", transform: "translateY(0) scale(0.8)" },
          "50%": { opacity: "1" },
          "100%": { opacity: "0", transform: "translateY(-60px) scale(1.1)" },
        },
        "glow-pulse": {
          "0%, 100%": { opacity: "0.6", boxShadow: "0 0 6px 2px rgba(253,186,210,0.4)" },
          "50%": { opacity: "1", boxShadow: "0 0 14px 5px rgba(253,186,210,0.8)" },
        },
      },
      animation: {
        "accordion-down": "accordion-down 0.2s ease-out",
        "accordion-up": "accordion-up 0.2s ease-out",
        "fade-in": "fade-in 0.3s ease-out",
        "slide-in-right": "slide-in-right 0.3s ease-out",
        twinkle: "twinkle var(--twinkle-duration, 3s) ease-in-out infinite var(--twinkle-delay, 0s)",
        "float-up": "float-up var(--float-duration, 6s) ease-in-out infinite var(--float-delay, 0s)",
        "glow-pulse": "glow-pulse var(--glow-duration, 4s) ease-in-out infinite var(--glow-delay, 0s)",
      },
    },
  },
  plugins: [tailwindcssAnimate],
} satisfies Config;
