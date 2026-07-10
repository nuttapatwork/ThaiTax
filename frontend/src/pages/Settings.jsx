import { useEffect, useState } from "react";
import { Moon, Sun, RefreshCcw, Trash2 } from "lucide-react";
import Layout from "../components/Layout";
import { Card, Button } from "../components/ui/Primitives";
import { useTheme } from "../context/ThemeContext";
import { useAuth } from "../context/AuthContext";
import { listRecurring, deactivateRecurring, runDueRecurring } from "../api/endpoints";
import { formatBahtFull, formatThaiDate } from "../utils/format";

const FREQ_LABELS = { daily: "ทุกวัน", weekly: "ทุกสัปดาห์", monthly: "ทุกเดือน", yearly: "ทุกปี" };

export default function Settings() {
  const { dark, toggle } = useTheme();
  const { user } = useAuth();
  const [rules, setRules] = useState([]);
  const [running, setRunning] = useState(false);

  const load = async () => {
    const res = await listRecurring();
    setRules(res.data || []);
  };

  useEffect(() => {
    load();
  }, []);

  const handleRunDue = async () => {
    setRunning(true);
    const res = await runDueRecurring();
    alert(`สร้างรายการอัตโนมัติแล้ว ${res.data.transactions_created} รายการ`);
    setRunning(false);
    load();
  };

  const handleDeactivate = async (id) => {
    await deactivateRecurring(id);
    load();
  };

  return (
    <Layout title="ตั้งค่า">
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <Card>
          <h2 className="font-display font-semibold mb-4">โปรไฟล์</h2>
          <div className="space-y-2 text-sm">
            <div className="flex justify-between py-2 border-b border-brand-50 dark:border-brand-800">
              <span className="text-muted-light dark:text-muted-dark">ชื่อ</span>
              <span className="font-medium">{user?.full_name}</span>
            </div>
            <div className="flex justify-between py-2">
              <span className="text-muted-light dark:text-muted-dark">อีเมล</span>
              <span className="font-medium">{user?.email}</span>
            </div>
          </div>

          <div className="mt-5 pt-5 border-t border-brand-50 dark:border-brand-800 flex items-center justify-between">
            <div>
              <p className="text-sm font-medium">โหมดมืด (Dark Mode)</p>
              <p className="text-xs text-muted-light dark:text-muted-dark">สลับธีมเพื่อความสบายตา</p>
            </div>
            <button
              onClick={toggle}
              className={`w-14 h-8 rounded-full flex items-center px-1 transition-colors ${dark ? "bg-brand justify-end" : "bg-brand-100 justify-start"}`}
              aria-label="สลับโหมดมืด/สว่าง"
            >
              <span className="w-6 h-6 rounded-full bg-white flex items-center justify-center shadow">
                {dark ? <Moon size={13} className="text-brand" /> : <Sun size={13} className="text-gold-600" />}
              </span>
            </button>
          </div>
        </Card>

        <Card>
          <div className="flex items-center justify-between mb-4">
            <h2 className="font-display font-semibold">รายการประจำ (Recurring)</h2>
            <Button size="sm" variant="outline" onClick={handleRunDue} disabled={running}>
              <RefreshCcw size={14} />
              {running ? "กำลังรัน..." : "รันรายการที่ครบกำหนด"}
            </Button>
          </div>
          {rules.length === 0 ? (
            <p className="text-sm text-muted-light dark:text-muted-dark py-4 text-center">
              ยังไม่มีรายการประจำ — เพิ่มได้ผ่าน API /api/recurring (เช่น เงินเดือน ค่าเช่า)
            </p>
          ) : (
            <div className="divide-y divide-brand-50 dark:divide-brand-800">
              {rules.map((r) => (
                <div key={r.id} className="flex items-center gap-3 py-3">
                  <div className="min-w-0 flex-1">
                    <p className="text-sm font-medium">{r.note || (r.transaction_type === "income" ? "รายรับประจำ" : "รายจ่ายประจำ")}</p>
                    <p className="text-xs text-muted-light dark:text-muted-dark">
                      {FREQ_LABELS[r.frequency]} · ครั้งถัดไป {formatThaiDate(r.next_run_date)}
                    </p>
                  </div>
                  <p className="font-mono text-sm font-semibold">{formatBahtFull(r.amount)}</p>
                  <button onClick={() => handleDeactivate(r.id)} className="p-1.5 rounded-lg hover:bg-expense/10 text-expense" aria-label="ปิดใช้งาน">
                    <Trash2 size={15} />
                  </button>
                </div>
              ))}
            </div>
          )}
        </Card>
      </div>
    </Layout>
  );
}
