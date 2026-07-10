import { useEffect, useState } from "react";
import { PieChart, Pie, Cell, Tooltip, ResponsiveContainer, LineChart, Line, XAxis, YAxis, CartesianGrid } from "recharts";
import { TrendingUp, TrendingDown, AlertTriangle, Wallet as WalletIcon } from "lucide-react";
import Layout from "../components/Layout";
import BracketStaircase from "../components/BracketStaircase";
import { Card, Badge, EmptyState } from "../components/ui/Primitives";
import { useTaxYear } from "../context/TaxYearContext";
import { dashboardSummary, calculateTax, getTaxBrackets, bracketAlert } from "../api/endpoints";
import { formatBahtFull, formatBaht, toBuddhistYear } from "../utils/format";

const PIE_COLORS = ["#0B4F6C", "#D4A017", "#1B8A5A", "#3F92AF", "#C0392B", "#8CA0AF"];

function StatCard({ label, value, icon: Icon, tone }) {
  return (
    <Card className="flex items-center gap-4">
      <div
        className={`w-11 h-11 rounded-xl flex items-center justify-center flex-shrink-0 ${
          tone === "income" ? "bg-income/10" : tone === "expense" ? "bg-expense/10" : "bg-gold-50 dark:bg-gold-400/10"
        }`}
      >
        <Icon size={20} className={tone === "income" ? "text-income" : tone === "expense" ? "text-expense" : "text-gold-600"} />
      </div>
      <div className="min-w-0">
        <p className="text-xs text-muted-light dark:text-muted-dark">{label}</p>
        <p className="font-mono font-semibold text-lg truncate">{formatBahtFull(value)}</p>
      </div>
    </Card>
  );
}

export default function Dashboard() {
  const { taxYear } = useTaxYear();
  const [summary, setSummary] = useState(null);
  const [tax, setTax] = useState(null);
  const [brackets, setBrackets] = useState([]);
  const [alert, setAlert] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    Promise.all([
      dashboardSummary(taxYear),
      calculateTax(taxYear),
      getTaxBrackets(taxYear),
      bracketAlert(taxYear),
    ])
      .then(([s, t, b, a]) => {
        if (cancelled) return;
        setSummary(s.data);
        setTax(t.data);
        setBrackets(b.data || []);
        setAlert(a.data);
      })
      .finally(() => !cancelled && setLoading(false));
    return () => {
      cancelled = true;
    };
  }, [taxYear]);

  if (loading) {
    return (
      <Layout title="แดชบอร์ด">
        <div className="animate-pulse space-y-6">
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
            {[1, 2, 3].map((i) => (
              <div key={i} className="h-24 bg-brand-50 dark:bg-brand-800/30 rounded-xl2" />
            ))}
          </div>
          <div className="h-64 bg-brand-50 dark:bg-brand-800/30 rounded-xl2" />
        </div>
      </Layout>
    );
  }

  const hasIncomeData = summary?.income_by_category?.length > 0;
  const hasExpenseData = summary?.expense_by_category?.length > 0;
  const hasTrend = summary?.multi_year_trend?.length > 1;

  return (
    <Layout title={`แดชบอร์ด — ปีภาษี ${toBuddhistYear(taxYear)}`}>
      <div className="space-y-6">
        {alert?.should_warn && (
          <div className="flex items-start gap-3 p-4 rounded-xl2 bg-amber-50 dark:bg-amber-900/20 border border-amber-200 dark:border-amber-800">
            <AlertTriangle size={20} className="text-amber-600 flex-shrink-0 mt-0.5" />
            <div>
              <p className="font-medium text-amber-800 dark:text-amber-200 text-sm">ใกล้ข้ามฐานภาษีแล้ว</p>
              <p className="text-sm text-amber-700 dark:text-amber-300/80">
                เหลืออีก {formatBaht(alert.gap_to_next_bracket)} บาท เงินได้สุทธิของคุณจะข้ามไปฐาน {alert.next_bracket_rate}%
              </p>
            </div>
          </div>
        )}

        <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
          <StatCard label="รายรับรวม" value={summary?.total_income} icon={TrendingUp} tone="income" />
          <StatCard label="รายจ่ายรวม" value={summary?.total_expense} icon={TrendingDown} tone="expense" />
          <StatCard label="เงินได้สุทธิ (หลังหักลดหย่อน)" value={tax?.net_income} icon={WalletIcon} />
        </div>

        <Card>
          <div className="flex items-center justify-between mb-4">
            <h2 className="font-display font-semibold">ตำแหน่งฐานภาษีของคุณ</h2>
            <Badge tone="gold">อัตราภาษีขั้นสูงสุด: {tax?.tax_result?.marginal_rate ?? 0}%</Badge>
          </div>
          <BracketStaircase brackets={brackets} netIncome={tax?.net_income ?? 0} />
          <div className="mt-4 pt-4 border-t border-brand-50 dark:border-brand-800 flex flex-wrap gap-x-8 gap-y-2 text-sm">
            <div>
              <span className="text-muted-light dark:text-muted-dark">ภาษีที่ต้องชำระโดยประมาณ: </span>
              <span className="font-mono font-semibold">{formatBahtFull(tax?.tax_result?.tax_due)}</span>
            </div>
            <div>
              <span className="text-muted-light dark:text-muted-dark">อัตราภาษีเฉลี่ย: </span>
              <span className="font-mono font-semibold">{(tax?.tax_result?.effective_rate ?? 0).toFixed(2)}%</span>
            </div>
          </div>
        </Card>

        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          <Card>
            <h2 className="font-display font-semibold mb-4">สัดส่วนรายได้ตามหมวด</h2>
            {hasIncomeData ? (
              <ResponsiveContainer width="100%" height={220}>
                <PieChart>
                  <Pie
                    data={summary.income_by_category}
                    dataKey="amount"
                    nameKey="label"
                    cx="50%"
                    cy="50%"
                    innerRadius={55}
                    outerRadius={85}
                    paddingAngle={2}
                  >
                    {summary.income_by_category.map((_, i) => (
                      <Cell key={i} fill={PIE_COLORS[i % PIE_COLORS.length]} />
                    ))}
                  </Pie>
                  <Tooltip formatter={(v) => formatBahtFull(v)} />
                </PieChart>
              </ResponsiveContainer>
            ) : (
              <EmptyState title="ยังไม่มีข้อมูลรายรับ" message="เริ่มบันทึกรายรับเพื่อดูสัดส่วนตามหมวดหมู่ที่นี่" />
            )}
          </Card>

          <Card>
            <h2 className="font-display font-semibold mb-4">สัดส่วนรายจ่ายตามหมวด</h2>
            {hasExpenseData ? (
              <ResponsiveContainer width="100%" height={220}>
                <PieChart>
                  <Pie
                    data={summary.expense_by_category}
                    dataKey="amount"
                    nameKey="label"
                    cx="50%"
                    cy="50%"
                    innerRadius={55}
                    outerRadius={85}
                    paddingAngle={2}
                  >
                    {summary.expense_by_category.map((_, i) => (
                      <Cell key={i} fill={PIE_COLORS[(i + 2) % PIE_COLORS.length]} />
                    ))}
                  </Pie>
                  <Tooltip formatter={(v) => formatBahtFull(v)} />
                </PieChart>
              </ResponsiveContainer>
            ) : (
              <EmptyState title="ยังไม่มีข้อมูลรายจ่าย" message="เริ่มบันทึกรายจ่ายเพื่อดูสัดส่วนตามหมวดหมู่ที่นี่" />
            )}
          </Card>
        </div>

        <Card>
          <h2 className="font-display font-semibold mb-4">ความคืบหน้าการใช้สิทธิ์ลดหย่อน</h2>
          <div className="space-y-4">
            {summary?.deduction_progress
              ?.filter((p) => p.max_allowed > 0)
              .map((p) => (
                <div key={p.code}>
                  <div className="flex justify-between text-sm mb-1">
                    <span>{p.name_th}</span>
                    <span className="font-mono text-muted-light dark:text-muted-dark">
                      {formatBaht(p.claimed)} / {formatBaht(p.max_allowed)} บาท
                    </span>
                  </div>
                  <div className="h-2 rounded-full bg-brand-50 dark:bg-brand-800/40 overflow-hidden">
                    <div
                      className={`h-full rounded-full ${p.percent >= 100 ? "bg-expense" : "bg-gold"}`}
                      style={{ width: `${Math.min(p.percent, 100)}%` }}
                    />
                  </div>
                </div>
              ))}
          </div>
        </Card>

        {hasTrend && (
          <Card>
            <h2 className="font-display font-semibold mb-4">แนวโน้มรายได้-รายจ่ายย้อนหลัง</h2>
            <ResponsiveContainer width="100%" height={220}>
              <LineChart data={summary.multi_year_trend.map((t) => ({ ...t, yearLabel: toBuddhistYear(t.year) }))}>
                <CartesianGrid strokeDasharray="3 3" stroke="#E5EEF2" />
                <XAxis dataKey="yearLabel" tick={{ fontSize: 12 }} />
                <YAxis tick={{ fontSize: 12 }} tickFormatter={(v) => formatBaht(v)} />
                <Tooltip formatter={(v) => formatBahtFull(v)} />
                <Line type="monotone" dataKey="total_income" stroke="#1B8A5A" strokeWidth={2} name="รายรับ" />
                <Line type="monotone" dataKey="total_expense" stroke="#C0392B" strokeWidth={2} name="รายจ่าย" />
              </LineChart>
            </ResponsiveContainer>
          </Card>
        )}
      </div>
    </Layout>
  );
}
