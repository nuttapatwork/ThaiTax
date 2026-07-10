import { useEffect, useState, useCallback } from "react";
import { Plus, Trash2, Pencil, Paperclip, ArrowUpCircle, ArrowDownCircle, Receipt as ReceiptIcon } from "lucide-react";
import Layout from "../components/Layout";
import { Card, Button, Input, Select, Modal, EmptyState } from "../components/ui/Primitives";
import { useTaxYear } from "../context/TaxYearContext";
import {
  listTransactions,
  createTransaction,
  updateTransaction,
  deleteTransaction,
  listWallets,
  getIncomeCategories,
  getExpenseCategories,
  uploadReceipt,
} from "../api/endpoints";
import { formatBahtFull, formatThaiDate } from "../utils/format";

const emptyForm = {
  wallet_id: "",
  transaction_type: "expense",
  amount: "",
  tx_date: new Date().toISOString().slice(0, 10),
  note: "",
  income_category_id: "",
  expense_category_id: "",
  receipt_id: null,
};

export default function Transactions() {
  const { taxYear } = useTaxYear();
  const [transactions, setTransactions] = useState([]);
  const [wallets, setWallets] = useState([]);
  const [incomeCats, setIncomeCats] = useState([]);
  const [expenseCats, setExpenseCats] = useState([]);
  const [loading, setLoading] = useState(true);
  const [modalOpen, setModalOpen] = useState(false);
  const [editingId, setEditingId] = useState(null);
  const [form, setForm] = useState(emptyForm);
  const [filterType, setFilterType] = useState("");
  const [ocrHint, setOcrHint] = useState(null);
  const [uploading, setUploading] = useState(false);

  const loadAll = useCallback(async () => {
    setLoading(true);
    const [txRes, walletRes, incomeRes, expenseRes] = await Promise.all([
      listTransactions({ tax_year: taxYear, transaction_type: filterType || undefined, limit: 100 }),
      listWallets(),
      getIncomeCategories(),
      getExpenseCategories(),
    ]);
    setTransactions(txRes.data || []);
    setWallets(walletRes.data || []);
    setIncomeCats(incomeRes.data || []);
    setExpenseCats(expenseRes.data || []);
    setLoading(false);
  }, [taxYear, filterType]);

  useEffect(() => {
    loadAll();
  }, [loadAll]);

  const openCreate = () => {
    setEditingId(null);
    setForm({ ...emptyForm, wallet_id: wallets[0]?.id || "" });
    setOcrHint(null);
    setModalOpen(true);
  };

  const openEdit = (t) => {
    setEditingId(t.id);
    setForm({
      wallet_id: t.wallet_id,
      transaction_type: t.transaction_type,
      amount: t.amount,
      tx_date: t.tx_date,
      note: t.note || "",
      income_category_id: t.income_category_id || "",
      expense_category_id: t.expense_category_id || "",
      receipt_id: t.receipt_id || null,
    });
    setOcrHint(null);
    setModalOpen(true);
  };

  const handleFileChange = async (e) => {
    const file = e.target.files?.[0];
    if (!file) return;
    setUploading(true);
    try {
      const res = await uploadReceipt(file);
      setForm((f) => ({ ...f, receipt_id: res.data.id, amount: res.data.ocr_amount || f.amount, tx_date: res.data.ocr_date || f.tx_date }));
      setOcrHint(res.data);
    } catch {
      setOcrHint({ error: true });
    } finally {
      setUploading(false);
    }
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    const payload = {
      wallet_id: form.wallet_id,
      transaction_type: form.transaction_type,
      amount: parseFloat(form.amount) || 0,
      tx_date: form.tx_date,
      note: form.note,
      income_category_id: form.transaction_type === "income" ? Number(form.income_category_id) : null,
      expense_category_id: form.transaction_type === "expense" ? Number(form.expense_category_id) : null,
      receipt_id: form.receipt_id,
    };
    if (editingId) {
      await updateTransaction(editingId, payload);
    } else {
      await createTransaction(payload);
    }
    setModalOpen(false);
    loadAll();
  };

  const handleDelete = async (id) => {
    if (!confirm("ต้องการลบรายการนี้ใช่หรือไม่?")) return;
    await deleteTransaction(id);
    loadAll();
  };

  const categoryLabel = (t) => {
    if (t.transaction_type === "income") {
      return incomeCats.find((c) => c.id === t.income_category_id)?.name_th || "-";
    }
    return expenseCats.find((c) => c.id === t.expense_category_id)?.name_th || "-";
  };

  const walletLabel = (id) => wallets.find((w) => w.id === id)?.name || "-";

  return (
    <Layout title="รายรับ-รายจ่าย">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 mb-5">
        <div className="flex gap-2">
          {["", "income", "expense"].map((t) => (
            <button
              key={t}
              onClick={() => setFilterType(t)}
              className={`px-3 py-1.5 rounded-lg text-sm font-medium transition-colors ${
                filterType === t
                  ? "bg-brand text-white"
                  : "bg-brand-50 dark:bg-brand-800/40 text-muted-light dark:text-muted-dark"
              }`}
            >
              {t === "" ? "ทั้งหมด" : t === "income" ? "รายรับ" : "รายจ่าย"}
            </button>
          ))}
        </div>
        <Button onClick={openCreate}>
          <Plus size={16} />
          บันทึกรายการ
        </Button>
      </div>

      <Card className="!p-0 overflow-hidden">
        {loading ? (
          <div className="p-8 animate-pulse space-y-3">
            {[1, 2, 3, 4].map((i) => (
              <div key={i} className="h-12 bg-brand-50 dark:bg-brand-800/30 rounded-lg" />
            ))}
          </div>
        ) : transactions.length === 0 ? (
          <EmptyState
            icon={ReceiptIcon}
            title="ยังไม่มีรายการ"
            message="เริ่มบันทึกรายรับหรือรายจ่ายแรกของคุณ เพื่อให้ระบบเริ่มคำนวณภาษีให้อัตโนมัติ"
            action={
              <Button onClick={openCreate} size="sm">
                <Plus size={14} />
                บันทึกรายการแรก
              </Button>
            }
          />
        ) : (
          <div className="divide-y divide-brand-50 dark:divide-brand-800">
            {transactions.map((t) => (
              <div key={t.id} className="flex items-center gap-3 px-5 py-3.5 hover:bg-brand-50/40 dark:hover:bg-brand-800/20">
                {t.transaction_type === "income" ? (
                  <ArrowUpCircle size={20} className="text-income flex-shrink-0" />
                ) : (
                  <ArrowDownCircle size={20} className="text-expense flex-shrink-0" />
                )}
                <div className="min-w-0 flex-1">
                  <p className="text-sm font-medium truncate">{categoryLabel(t)}</p>
                  <p className="text-xs text-muted-light dark:text-muted-dark truncate">
                    {formatThaiDate(t.tx_date)} · {walletLabel(t.wallet_id)}
                    {t.note ? ` · ${t.note}` : ""}
                    {t.receipt_id && " · 📎"}
                  </p>
                </div>
                <p className={`font-mono font-semibold text-sm flex-shrink-0 ${t.transaction_type === "income" ? "text-income" : "text-expense"}`}>
                  {t.transaction_type === "income" ? "+" : "-"}
                  {formatBahtFull(t.amount)}
                </p>
                <div className="flex gap-1 flex-shrink-0">
                  <button onClick={() => openEdit(t)} className="p-1.5 rounded-lg hover:bg-brand-50 dark:hover:bg-brand-800/40" aria-label="แก้ไข">
                    <Pencil size={15} />
                  </button>
                  <button onClick={() => handleDelete(t.id)} className="p-1.5 rounded-lg hover:bg-expense/10 text-expense" aria-label="ลบ">
                    <Trash2 size={15} />
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}
      </Card>

      <Modal
        open={modalOpen}
        onClose={() => setModalOpen(false)}
        title={editingId ? "แก้ไขรายการ" : "บันทึกรายการใหม่"}
      >
        <form onSubmit={handleSubmit} className="space-y-4">
          <div className="grid grid-cols-2 gap-3">
            <button
              type="button"
              onClick={() => setForm((f) => ({ ...f, transaction_type: "income" }))}
              className={`py-2.5 rounded-lg text-sm font-medium border ${
                form.transaction_type === "income" ? "bg-income/10 border-income text-income" : "border-brand-100 dark:border-brand-800"
              }`}
            >
              รายรับ
            </button>
            <button
              type="button"
              onClick={() => setForm((f) => ({ ...f, transaction_type: "expense" }))}
              className={`py-2.5 rounded-lg text-sm font-medium border ${
                form.transaction_type === "expense" ? "bg-expense/10 border-expense text-expense" : "border-brand-100 dark:border-brand-800"
              }`}
            >
              รายจ่าย
            </button>
          </div>

          <Select label="กระเป๋าเงิน" required value={form.wallet_id} onChange={(e) => setForm((f) => ({ ...f, wallet_id: e.target.value }))}>
            <option value="" disabled>เลือกกระเป๋าเงิน</option>
            {wallets.map((w) => (
              <option key={w.id} value={w.id}>{w.name}</option>
            ))}
          </Select>

          {form.transaction_type === "income" ? (
            <Select
              label="ประเภทเงินได้ (มาตรา 40)"
              required
              value={form.income_category_id}
              onChange={(e) => setForm((f) => ({ ...f, income_category_id: e.target.value }))}
            >
              <option value="" disabled>เลือกประเภทเงินได้</option>
              {incomeCats.map((c) => (
                <option key={c.id} value={c.id}>{c.name_th}</option>
              ))}
            </Select>
          ) : (
            <Select
              label="หมวดรายจ่าย"
              required
              value={form.expense_category_id}
              onChange={(e) => setForm((f) => ({ ...f, expense_category_id: e.target.value }))}
            >
              <option value="" disabled>เลือกหมวดรายจ่าย</option>
              {expenseCats.map((c) => (
                <option key={c.id} value={c.id}>{c.name_th}</option>
              ))}
            </Select>
          )}

          <div className="grid grid-cols-2 gap-3">
            <Input
              label="จำนวนเงิน (บาท)"
              type="number"
              step="0.01"
              min="0"
              required
              value={form.amount}
              onChange={(e) => setForm((f) => ({ ...f, amount: e.target.value }))}
            />
            <Input
              label="วันที่"
              type="date"
              required
              value={form.tx_date}
              onChange={(e) => setForm((f) => ({ ...f, tx_date: e.target.value }))}
            />
          </div>

          <Input label="หมายเหตุ (ถ้ามี)" value={form.note} onChange={(e) => setForm((f) => ({ ...f, note: e.target.value }))} />

          <div>
            <span className="block text-sm font-medium text-muted-light dark:text-muted-dark mb-1">แนบสลิป/ใบเสร็จ (OCR อัตโนมัติ)</span>
            <label className="flex items-center gap-2 px-3 py-2.5 rounded-lg border border-dashed border-brand-200 dark:border-brand-700 cursor-pointer text-sm text-muted-light dark:text-muted-dark hover:bg-brand-50 dark:hover:bg-brand-800/30">
              <Paperclip size={16} />
              {uploading ? "กำลังอ่านสลิป..." : "เลือกไฟล์ภาพสลิป"}
              <input type="file" accept="image/*" className="hidden" onChange={handleFileChange} disabled={uploading} />
            </label>
            {ocrHint && !ocrHint.error && (
              <p className="text-xs text-income mt-1.5">
                อ่านสลิปสำเร็จ — ระบบกรอกจำนวนเงิน/วันที่ให้อัตโนมัติแล้ว กรุณาตรวจสอบความถูกต้องอีกครั้ง
              </p>
            )}
            {ocrHint?.error && <p className="text-xs text-expense mt-1.5">อัปโหลดไม่สำเร็จ กรุณาลองใหม่</p>}
          </div>

          <div className="flex justify-end gap-2 pt-2">
            <Button type="button" variant="ghost" onClick={() => setModalOpen(false)}>ยกเลิก</Button>
            <Button type="submit">บันทึก</Button>
          </div>
        </form>
      </Modal>
    </Layout>
  );
}
