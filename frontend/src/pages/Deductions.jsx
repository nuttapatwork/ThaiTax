import { useEffect, useState, useCallback } from "react";
import { Plus, Trash2, ShieldAlert, ShieldCheck } from "lucide-react";
import Layout from "../components/Layout";
import { Card, Button, Input, Select, Modal, EmptyState } from "../components/ui/Primitives";
import { useTaxYear } from "../context/TaxYearContext";
import { listDeductions, createDeduction, deleteDeduction, getDeductionTypes } from "../api/endpoints";
import { formatBahtFull } from "../utils/format";

const CATEGORY_LABELS = {
  personal: "ส่วนตัว/ครอบครัว",
  insurance: "ประกัน",
  investment: "กองทุน/การลงทุน",
  donation: "เงินบริจาค",
  interest: "ดอกเบี้ย",
  other: "อื่นๆ",
};

const GROUP_LABELS = {
  ssf_rmf_pvd_group: "กลุ่มกองทุนเกษียณ (SSF + RMF + กองทุนสำรองเลี้ยงชีพ)",
  health_life_combined_100k: "กลุ่มประกันชีวิต + ประกันสุขภาพ",
};

const emptyForm = { deduction_type_id: "", amount: "", quantity: 1, note: "" };

export default function Deductions() {
  const { taxYear } = useTaxYear();
  const [entries, setEntries] = useState([]);
  const [types, setTypes] = useState([]);
  const [loading, setLoading] = useState(true);
  const [modalOpen, setModalOpen] = useState(false);
  const [form, setForm] = useState(emptyForm);
  const [violations, setViolations] = useState([]);

  const load = useCallback(async () => {
    setLoading(true);
    const [entriesRes, typesRes] = await Promise.all([listDeductions(taxYear), getDeductionTypes()]);
    setEntries(entriesRes.data || []);
    setTypes(typesRes.data || []);
    setLoading(false);
  }, [taxYear]);

  useEffect(() => {
    load();
  }, [load]);

  const handleSubmit = async (e) => {
    e.preventDefault();
    const res = await createDeduction({
      deduction_type_id: Number(form.deduction_type_id),
      tax_year: taxYear,
      amount: parseFloat(form.amount) || 0,
      quantity: Number(form.quantity) || 1,
      note: form.note,
    });
    if (res.data?.violations?.length) {
      setViolations(res.data.violations);
    }
    setModalOpen(false);
    setForm(emptyForm);
    load();
  };

  const handleDelete = async (id) => {
    if (!confirm("ต้องการลบรายการลดหย่อนนี้ใช่หรือไม่?")) return;
    await deleteDeduction(id);
    load();
  };

  const typeByCode = (code) => types.find((t) => t.code === code);

  return (
    <Layout title="ค่าลดหย่อน">
      {violations.length > 0 && (
        <div className="mb-5 p-4 rounded-xl2 bg-amber-50 dark:bg-amber-900/20 border border-amber-200 dark:border-amber-800">
          <div className="flex items-center gap-2 mb-2">
            <ShieldAlert size={18} className="text-amber-600" />
            <p className="font-medium text-amber-800 dark:text-amber-200 text-sm">ใช้สิทธิ์ลดหย่อนเกินเพดานที่กฎหมายกำหนด</p>
          </div>
          <ul className="text-sm text-amber-700 dark:text-amber-300/80 space-y-1 list-disc list-inside">
            {violations.map((v, i) => (
              <li key={i}>
                {typeByCode(v.type_code)?.name_th || GROUP_LABELS[v.type_code] || v.type_code}: ใช้สิทธิ์ {formatBahtFull(v.claimed_total)} เกินเพดาน {formatBahtFull(v.allowed_max)} (เกิน {formatBahtFull(v.excess)})
              </li>
            ))}
          </ul>
        </div>
      )}

      <div className="flex justify-end mb-5">
        <Button onClick={() => setModalOpen(true)}>
          <Plus size={16} />
          เพิ่มรายการลดหย่อน
        </Button>
      </div>

      <Card className="!p-0 overflow-hidden">
        {loading ? (
          <div className="p-8 animate-pulse space-y-3">
            {[1, 2, 3].map((i) => (
              <div key={i} className="h-12 bg-brand-50 dark:bg-brand-800/30 rounded-lg" />
            ))}
          </div>
        ) : entries.length === 0 ? (
          <EmptyState
            icon={ShieldCheck}
            title="ยังไม่มีรายการลดหย่อน"
            message="เพิ่มรายการต่างๆ เช่น ประกันชีวิต กองทุน SSF/RMF หรือเงินบริจาค เพื่อให้ระบบคำนวณภาษีให้แม่นยำขึ้น"
            action={<Button size="sm" onClick={() => setModalOpen(true)}><Plus size={14} />เพิ่มรายการแรก</Button>}
          />
        ) : (
          <div className="divide-y divide-brand-50 dark:divide-brand-800">
            {entries.map((e) => {
              const t = typeByCode(e.type_code);
              return (
                <div key={e.id} className="flex items-center gap-3 px-5 py-3.5">
                  <div className="min-w-0 flex-1">
                    <p className="text-sm font-medium">{t?.name_th || e.type_code}</p>
                    <p className="text-xs text-muted-light dark:text-muted-dark">
                      {CATEGORY_LABELS[t?.category] || t?.category}
                      {e.quantity > 1 ? ` · ${e.quantity} รายการ` : ""}
                      {e.note ? ` · ${e.note}` : ""}
                    </p>
                  </div>
                  <div className="text-right flex-shrink-0">
                    <p className="font-mono font-semibold text-sm">{formatBahtFull(e.amount * e.quantity)}</p>
                    {e.quantity > 1 && (
                      <p className="text-[11px] text-muted-light dark:text-muted-dark font-mono">
                        {formatBahtFull(e.amount)} × {e.quantity}
                      </p>
                    )}
                  </div>
                  <button onClick={() => handleDelete(e.id)} className="p-1.5 rounded-lg hover:bg-expense/10 text-expense flex-shrink-0" aria-label="ลบ">
                    <Trash2 size={15} />
                  </button>
                </div>
              );
            })}
          </div>
        )}
      </Card>

      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title="เพิ่มรายการลดหย่อน">
        <form onSubmit={handleSubmit} className="space-y-4">
          <Select
            label="ประเภทค่าลดหย่อน"
            required
            value={form.deduction_type_id}
            onChange={(e) => setForm((f) => ({ ...f, deduction_type_id: e.target.value }))}
          >
            <option value="" disabled>เลือกประเภท</option>
            {Object.entries(CATEGORY_LABELS).map(([cat, label]) => (
              <optgroup key={cat} label={label}>
                {types.filter((t) => t.category === cat).map((t) => (
                  <option key={t.id} value={t.id}>{t.name_th}</option>
                ))}
              </optgroup>
            ))}
          </Select>
          <div className="grid grid-cols-2 gap-3">
            <Input label="จำนวนเงินต่อคน/รายการ (บาท)" type="number" step="0.01" min="0" required value={form.amount} onChange={(e) => setForm((f) => ({ ...f, amount: e.target.value }))} />
            <Input label="จำนวน (คน/รายการ)" type="number" min="1" value={form.quantity} onChange={(e) => setForm((f) => ({ ...f, quantity: e.target.value }))} />
          </div>
          <p className="text-xs text-muted-light dark:text-muted-dark -mt-2">
            ระบบจะคำนวณยอดรวม = จำนวนเงิน × จำนวน (เช่น บุตร 2 คน กรอก 30,000 และจำนวน 2 ระบบจะนับให้ 60,000 บาท)
          </p>
          <Input label="หมายเหตุ (ถ้ามี)" value={form.note} onChange={(e) => setForm((f) => ({ ...f, note: e.target.value }))} />
          <div className="flex justify-end gap-2 pt-2">
            <Button type="button" variant="ghost" onClick={() => setModalOpen(false)}>ยกเลิก</Button>
            <Button type="submit">บันทึก</Button>
          </div>
        </form>
      </Modal>
    </Layout>
  );
}
