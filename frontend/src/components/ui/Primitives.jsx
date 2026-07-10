import { useEffect } from "react";
import { X } from "lucide-react";

export function Card({ children, className = "" }) {
  return (
    <div className={`bg-surface-light dark:bg-surface-dark rounded-xl2 shadow-card p-5 ${className}`}>
      {children}
    </div>
  );
}

export function Button({ children, variant = "primary", size = "md", className = "", ...props }) {
  const base = "inline-flex items-center justify-center gap-2 font-medium rounded-lg transition-colors disabled:opacity-50 disabled:cursor-not-allowed";
  const sizes = {
    sm: "px-3 py-1.5 text-sm",
    md: "px-4 py-2.5 text-sm",
    lg: "px-6 py-3 text-base",
  };
  const variants = {
    primary: "bg-brand text-white hover:bg-brand-600",
    gold: "bg-gold text-brand-900 hover:bg-gold-600",
    outline: "border border-brand-200 dark:border-brand-700 text-brand dark:text-brand-200 hover:bg-brand-50 dark:hover:bg-brand-800/40",
    ghost: "text-muted-light dark:text-muted-dark hover:bg-brand-50 dark:hover:bg-brand-800/40",
    danger: "bg-expense text-white hover:opacity-90",
  };
  return (
    <button className={`${base} ${sizes[size]} ${variants[variant]} ${className}`} {...props}>
      {children}
    </button>
  );
}

export function Input({ label, error, className = "", ...props }) {
  return (
    <label className="block">
      {label && <span className="block text-sm font-medium text-muted-light dark:text-muted-dark mb-1">{label}</span>}
      <input
        className={`w-full rounded-lg border border-brand-100 dark:border-brand-800 bg-white dark:bg-surface-dark px-3 py-2.5 text-sm text-ink-light dark:text-ink-dark placeholder:text-muted-light/60 focus:border-brand focus:ring-1 focus:ring-brand outline-none ${className}`}
        {...props}
      />
      {error && <span className="block text-xs text-expense mt-1">{error}</span>}
    </label>
  );
}

export function Select({ label, children, className = "", ...props }) {
  return (
    <label className="block">
      {label && <span className="block text-sm font-medium text-muted-light dark:text-muted-dark mb-1">{label}</span>}
      <select
        className={`w-full rounded-lg border border-brand-100 dark:border-brand-800 bg-white dark:bg-surface-dark px-3 py-2.5 text-sm text-ink-light dark:text-ink-dark focus:border-brand focus:ring-1 focus:ring-brand outline-none ${className}`}
        {...props}
      >
        {children}
      </select>
    </label>
  );
}

export function Badge({ children, tone = "brand" }) {
  const tones = {
    brand: "bg-brand-50 text-brand-600 dark:bg-brand-800/40 dark:text-brand-200",
    gold: "bg-gold-50 text-gold-600 dark:bg-gold-400/20 dark:text-gold-100",
    income: "bg-income/10 text-income",
    expense: "bg-expense/10 text-expense",
    warning: "bg-amber-100 text-amber-700 dark:bg-amber-900/40 dark:text-amber-200",
  };
  return (
    <span className={`inline-flex items-center px-2.5 py-1 rounded-full text-xs font-medium ${tones[tone]}`}>
      {children}
    </span>
  );
}

export function Modal({ open, onClose, title, children, footer }) {
  useEffect(() => {
    const onKey = (e) => e.key === "Escape" && onClose?.();
    if (open) document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [open, onClose]);

  if (!open) return null;
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4">
      <div className="absolute inset-0 bg-brand-900/40 backdrop-blur-sm" onClick={onClose} />
      <div className="relative w-full max-w-lg bg-surface-light dark:bg-surface-dark rounded-xl2 shadow-xl p-6 max-h-[90vh] overflow-y-auto">
        <div className="flex items-center justify-between mb-4">
          <h3 className="font-display text-lg font-semibold">{title}</h3>
          <button onClick={onClose} className="p-1 rounded-lg hover:bg-brand-50 dark:hover:bg-brand-800/40" aria-label="ปิด">
            <X size={18} />
          </button>
        </div>
        <div>{children}</div>
        {footer && <div className="mt-6 flex justify-end gap-2">{footer}</div>}
      </div>
    </div>
  );
}

export function EmptyState({ icon: Icon, title, message, action }) {
  return (
    <div className="flex flex-col items-center justify-center text-center py-14 px-4">
      {Icon && (
        <div className="w-12 h-12 rounded-full bg-brand-50 dark:bg-brand-800/40 flex items-center justify-center mb-4">
          <Icon size={22} className="text-brand dark:text-brand-200" />
        </div>
      )}
      <p className="font-display font-medium text-ink-light dark:text-ink-dark mb-1">{title}</p>
      <p className="text-sm text-muted-light dark:text-muted-dark max-w-sm mb-4">{message}</p>
      {action}
    </div>
  );
}
