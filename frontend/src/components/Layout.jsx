import { useState } from "react";
import { NavLink, useNavigate } from "react-router-dom";
import {
  LayoutDashboard,
  Receipt,
  Wallet,
  ShieldCheck,
  Calculator,
  Download,
  Settings as SettingsIcon,
  Menu,
  X,
  Sun,
  Moon,
  LogOut,
  Coins,
} from "lucide-react";
import { useAuth } from "../context/AuthContext";
import { useTheme } from "../context/ThemeContext";
import { useTaxYear } from "../context/TaxYearContext";
import { toBuddhistYear } from "../utils/format";

const NAV_ITEMS = [
  { to: "/", label: "แดชบอร์ด", icon: LayoutDashboard, end: true },
  { to: "/transactions", label: "รายรับ-รายจ่าย", icon: Receipt },
  { to: "/wallets", label: "กระเป๋าเงิน", icon: Wallet },
  { to: "/deductions", label: "ค่าลดหย่อน", icon: ShieldCheck },
  { to: "/tax-calculator", label: "คำนวณภาษี", icon: Calculator },
  { to: "/export", label: "ส่งออกข้อมูล", icon: Download },
  { to: "/settings", label: "ตั้งค่า", icon: SettingsIcon },
];

function YearSwitcher() {
  const { taxYear, setTaxYear, currentGregorianYear } = useTaxYear();
  const years = Array.from({ length: 5 }, (_, i) => currentGregorianYear - i);
  return (
    <select
      value={taxYear}
      onChange={(e) => setTaxYear(Number(e.target.value))}
      className="text-sm font-mono bg-brand-50 dark:bg-brand-800/40 border border-brand-100 dark:border-brand-700 rounded-lg px-2.5 py-1.5 text-brand-700 dark:text-brand-100 outline-none"
      aria-label="เลือกปีภาษี"
    >
      {years.map((y) => (
        <option key={y} value={y}>
          ปีภาษี {toBuddhistYear(y)}
        </option>
      ))}
    </select>
  );
}

function SidebarContent({ onNavigate }) {
  const { logout, user } = useAuth();
  const navigate = useNavigate();

  return (
    <div className="flex flex-col h-full">
      <div className="flex items-center gap-2 px-5 py-6">
        <div className="w-9 h-9 rounded-lg bg-brand flex items-center justify-center">
          <Coins size={18} className="text-gold" />
        </div>
        <div>
          <p className="font-display font-semibold leading-none">ภาษีของฉัน</p>
          <p className="text-[11px] text-muted-light dark:text-muted-dark mt-0.5">Personal Tax Tracker</p>
        </div>
      </div>

      <nav className="flex-1 px-3 space-y-1 overflow-y-auto">
        {NAV_ITEMS.map(({ to, label, icon: Icon, end }) => (
          <NavLink
            key={to}
            to={to}
            end={end}
            onClick={onNavigate}
            className={({ isActive }) =>
              `flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium transition-colors ${
                isActive
                  ? "bg-brand text-white"
                  : "text-muted-light dark:text-muted-dark hover:bg-brand-50 dark:hover:bg-brand-800/40"
              }`
            }
          >
            <Icon size={18} />
            {label}
          </NavLink>
        ))}
      </nav>

      <div className="px-3 pb-5 pt-3 border-t border-brand-50 dark:border-brand-800">
        <div className="px-3 py-2 mb-1">
          <p className="text-sm font-medium truncate">{user?.full_name}</p>
          <p className="text-xs text-muted-light dark:text-muted-dark truncate">{user?.email}</p>
        </div>
        <button
          onClick={() => {
            logout();
            navigate("/login");
          }}
          className="w-full flex items-center gap-3 px-3 py-2.5 rounded-lg text-sm font-medium text-expense hover:bg-expense/10 transition-colors"
        >
          <LogOut size={18} />
          ออกจากระบบ
        </button>
      </div>
    </div>
  );
}

export default function Layout({ children, title }) {
  const [mobileOpen, setMobileOpen] = useState(false);
  const { dark, toggle } = useTheme();

  return (
    <div className="min-h-screen flex">
      {/* Desktop sidebar */}
      <aside className="hidden md:flex md:w-64 flex-shrink-0 border-r border-brand-50 dark:border-brand-800 bg-surface-light dark:bg-surface-dark">
        <SidebarContent />
      </aside>

      {/* Mobile sidebar drawer */}
      {mobileOpen && (
        <div className="fixed inset-0 z-40 md:hidden">
          <div className="absolute inset-0 bg-brand-900/50" onClick={() => setMobileOpen(false)} />
          <aside className="relative w-72 h-full bg-surface-light dark:bg-surface-dark shadow-xl">
            <button
              className="absolute top-5 right-4 p-1"
              onClick={() => setMobileOpen(false)}
              aria-label="ปิดเมนู"
            >
              <X size={20} />
            </button>
            <SidebarContent onNavigate={() => setMobileOpen(false)} />
          </aside>
        </div>
      )}

      <div className="flex-1 flex flex-col min-w-0">
        <header className="sticky top-0 z-30 flex items-center justify-between gap-3 px-4 md:px-8 py-4 bg-canvas-light/80 dark:bg-canvas-dark/80 backdrop-blur border-b border-brand-50 dark:border-brand-800">
          <div className="flex items-center gap-3 min-w-0">
            <button className="md:hidden p-2 -ml-2" onClick={() => setMobileOpen(true)} aria-label="เปิดเมนู">
              <Menu size={20} />
            </button>
            <h1 className="font-display text-lg md:text-xl font-semibold truncate">{title}</h1>
          </div>
          <div className="flex items-center gap-2 md:gap-3 flex-shrink-0">
            <YearSwitcher />
            <button
              onClick={toggle}
              className="p-2 rounded-lg hover:bg-brand-50 dark:hover:bg-brand-800/40"
              aria-label="สลับโหมดมืด/สว่าง"
            >
              {dark ? <Sun size={18} /> : <Moon size={18} />}
            </button>
          </div>
        </header>

        <main className="flex-1 px-4 md:px-8 py-6 max-w-7xl w-full mx-auto">{children}</main>
      </div>
    </div>
  );
}
