/** @type {import('tailwindcss').Config} */
export default {
  content: ["./index.html", "./src/**/*.{js,jsx}"],
  darkMode: "class",
  theme: {
    extend: {
      colors: {
        brand: {
          DEFAULT: "#0B4F6C",
          50: "#EAF3F6",
          100: "#CFE4EB",
          200: "#9FC9D7",
          300: "#6FADC3",
          400: "#3F92AF",
          500: "#0B4F6C",
          600: "#094057",
          700: "#073241",
          800: "#05232D",
          900: "#031519",
        },
        gold: {
          DEFAULT: "#D4A017",
          50: "#FBF3DE",
          100: "#F6E7BC",
          400: "#E0B23F",
          500: "#D4A017",
          600: "#AC8012",
        },
        income: "#1B8A5A",
        expense: "#C0392B",
        surface: {
          light: "#FFFFFF",
          dark: "#17212C",
        },
        canvas: {
          light: "#F7F8FA",
          dark: "#0F1720",
        },
        ink: {
          light: "#16212B",
          dark: "#E7EDF2",
        },
        muted: {
          light: "#5B6B79",
          dark: "#8CA0AF",
        },
      },
      fontFamily: {
        display: ["Kanit", "sans-serif"],
        body: ["Sarabun", "sans-serif"],
        mono: ["'IBM Plex Mono'", "monospace"],
      },
      boxShadow: {
        card: "0 1px 3px rgba(11,79,108,0.08), 0 1px 2px rgba(11,79,108,0.06)",
      },
      borderRadius: {
        xl2: "1.25rem",
      },
    },
  },
  plugins: [],
}


