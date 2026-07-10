import { useEffect, useState } from "react";
import { Plus, Archive, Wallet as WalletIcon, Banknote, CreditCard, Smartphone } from "lucide-react";
import Layout from "../components/Layout";
import { Card, Button, Input, Select, Modal, EmptyState } from "../components/ui/Primitives";
import { listWallets, createWallet, archiveWallet } from "../api/endpoints";
import { formatBahtFull } from "../utils/format";

const WALLET_ICONS = { bank: Banknote, cash: WalletIcon, ewallet: Smartphone, credit_card: CreditCard, other: WalletIcon };
const COLOR_OPTIONS = ["#0B4F6C", "#D4A017", "#1B8A5A", "#C0392B", "#3F92AF", "#8CA0AF"];

const emptyForm = { name: "", wallet_type: "bank", color: COLOR_OPTIONS[0], opening_balance: "" };

export default function Wallets() {
  const [wallets, setWallets] = useState([]);
  const [loading, setLoading] = useState(true);
  const [modalOpen, setModalOpen] = useState(false);
  const [form, setForm] = useState(emptyForm);

  const load = async () => {
    setLoading(true);
    const res = await listWallets();
    setWallets(res.data || []);
    setLoading(false);
  };

  useEffect(() => {
    load();
  }, []);

  const handleSubmit = async (e) => {
    e.preventDefault();
    await createWallet({ ...form, opening_balance: parseFloat(form.opening_balance) || 0 });
    setModalOpen(false);
    setForm(emptyForm);
    load();
  };

  const handleArchive = async (id) => {
    if (!confirm("เก็บกระเป๋านี้เข้าคลัง (ประวัติเดิมจะยังอยู่)?")) return;
    await archiveWallet(id);
    load();
  };

  return (
    <Layout title="กระเป๋าเงิน">
      <div className="flex justify-end mb-5">
        <Button onClick={() => setModalOpen(true)}>
          <Plus size={16} />
          เพิ่มกระเป๋าเงิน
        </Button>
      </div>

      {loading ? (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 animate-pulse">
          {[1, 2, 3].map((i) => (
            <div key={i} className="h-28 bg-brand-50 dark:bg-brand-800/30 rounded-xl2" />
          ))}
        </div>
      ) : wallets.length === 0 ? (
        <Card>
          <EmptyState
            icon={WalletIcon}
            title="ยังไม่มีกระเป๋าเงิน"
            message="สร้างกระเป๋าเงินแรก เช่น บัญชีเงินเดือน หรือเงินสด เพื่อเริ่มแยกบันทึกยอดเงิน"
            action={<Button size="sm" onClick={() => setModalOpen(true)}><Plus size={14} />เพิ่มกระเป๋าเงิน</Button>}
          />
        </Card>
      ) : (
        <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
          {wallets.map((w) => {
            const Icon = WALLET_ICONS[w.wallet_type] || WalletIcon;
            return (
              <Card key={w.id} className="relative">
                <div className="flex items-start justify-between mb-4">
                  <div className="w-11 h-11 rounded-xl flex items-center justify-center" style={{ backgroundColor: `${w.color}1A` }}>
                    <Icon size={20} style={{ color: w.color }} />
                  </div>
                  <button onClick={() => handleArchive(w.id)} className="p-1.5 rounded-lg hover:bg-brand-50 dark:hover:bg-brand-800/40" aria-label="เก็บเข้าคลัง">
                    <Archive size={15} className="text-muted-light dark:text-muted-dark" />
                  </button>
                </div>
                <p className="font-display font-semibold">{w.name}</p>
                <p className="font-mono text-2xl font-semibold mt-1">{formatBahtFull(w.current_balance)}</p>
              </Card>
            );
          })}
        </div>
      )}

      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title="เพิ่มกระเป๋าเงินใหม่">
        <form onSubmit={handleSubmit} className="space-y-4">
          <Input label="ชื่อกระเป๋าเงิน" required value={form.name} onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))} placeholder="เช่น บัญชีเงินเดือน" />
          <Select label="ประเภท" value={form.wallet_type} onChange={(e) => setForm((f) => ({ ...f, wallet_type: e.target.value }))}>
            <option value="bank">บัญชีธนาคาร</option>
            <option value="cash">เงินสด</option>
            <option value="ewallet">e-Wallet</option>
            <option value="credit_card">บัตรเครดิต</option>
            <option value="other">อื่นๆ</option>
          </Select>
          <Input label="ยอดเงินตั้งต้น (บาท)" type="number" step="0.01" value={form.opening_balance} onChange={(e) => setForm((f) => ({ ...f, opening_balance: e.target.value }))} />
          <div>
            <span className="block text-sm font-medium text-muted-light dark:text-muted-dark mb-1">สี</span>
            <div className="flex gap-2">
              {COLOR_OPTIONS.map((c) => (
                <button
                  key={c}
                  type="button"
                  onClick={() => setForm((f) => ({ ...f, color: c }))}
                  className={`w-8 h-8 rounded-full ${form.color === c ? "ring-2 ring-offset-2 ring-brand dark:ring-offset-surface-dark" : ""}`}
                  style={{ backgroundColor: c }}
                  aria-label={`เลือกสี ${c}`}
                />
              ))}
            </div>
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
