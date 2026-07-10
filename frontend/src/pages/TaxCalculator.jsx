import { useEffect, useState } from "react";
import { Calculator, Sparkles, Plus, X } from "lucide-react";
import Layout from "../components/Layout";
import BracketStaircase from "../components/BracketStaircase";
import { Card, Button, Input, Select } from "../components/ui/Primitives";
import { useTaxYear } from "../context/TaxYearContext";
import { calculateTax, getTaxBrackets, getIncomeCategories, getDeductionTypes, whatIfTax } from "../api/endpoints";
import { formatBahtFull } from "../utils/format";

function ResultBlock({ result, brackets }) {
  if (!result) return null;
  return (
    <div className="space-y-4">
      <BracketStaircase brackets={brackets} netIncome={result.net_income} />
      <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
        {[
          ["เงินได้รวม", result.total_gross_income],
          ["หักค่าใช้จ่าย", result.total_expense_deduction],
          ["หักค่าลดหย่อน", result.total_allowance],
          ["เงินได้สุทธิ", result.net_income],
        ].map(([label, value]) => (
          <div key={label} className="p-3 rounded-lg bg-brand-50/60 dark:bg-brand-800/30">
            <p className="text-xs text-muted-light dark:text-muted-dark">{label}</p>
            <p className="font-mono font-semibold text-sm mt-0.5">{formatBahtFull(value)}</p>
          </div>
        ))}
      </div>
      <div className="p-4 rounded-lg bg-brand text-white flex items-center justify-between">
        <span className="text-sm">ภาษีที่ต้องชำระโดยประมาณ</span>
        <span className="font-mono text-xl font-semibold">{formatBahtFull(result.tax_result?.tax_due)}</span>
      </div>
    </div>
  );
}

export default function TaxCalculator() {
  const { taxYear } = useTaxYear();
  const [real, setReal] = useState(null);
  const [brackets, setBrackets] = useState([]);
  const [incomeCats, setIncomeCats] = useState([]);
  const [deductionTypes, setDeductionTypes] = useState([]);
  const [loading, setLoading] = useState(true);

  const [extraIncomeRows, setExtraIncomeRows] = useState([]);
  const [extraDeductionRows, setExtraDeductionRows] = useState([]);
  const [whatIfResult, setWhatIfResult] = useState(null);
  const [simLoading, setSimLoading] = useState(false);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    Promise.all([calculateTax(taxYear), getTaxBrackets(taxYear), getIncomeCategories(), getDeductionTypes()]).then(
      ([r, b, ic, dt]) => {
        if (cancelled) return;
        setReal(r.data);
        setBrackets(b.data || []);
        setIncomeCats(ic.data || []);
        setDeductionTypes(dt.data || []);
        setLoading(false);
      }
    );
    return () => {
      cancelled = true;
    };
  }, [taxYear]);

  const addIncomeRow = () => setExtraIncomeRows((r) => [...r, { category_code: incomeCats[0]?.code || "", amount: "" }]);
  const addDeductionRow = () => setExtraDeductionRows((r) => [...r, { type_code: deductionTypes[0]?.code || "", amount: "" }]);

  const runWhatIf = async () => {
    setSimLoading(true);
    const extra_income = {};
    extraIncomeRows.forEach((r) => {
      if (r.category_code && r.amount) extra_income[r.category_code] = (extra_income[r.category_code] || 0) + parseFloat(r.amount);
    });
    const extra_deductions = {};
    extraDeductionRows.forEach((r) => {
      if (r.type_code && r.amount) extra_deductions[r.type_code] = (extra_deductions[r.type_code] || 0) + parseFloat(r.amount);
    });
    const res = await whatIfTax({ tax_year: taxYear, extra_income, extra_deductions });
    setWhatIfResult(res.data);
    setSimLoading(false);
  };

  if (loading) {
    return (
      <Layout title="คำนวณภาษี">
        <div className="h-96 bg-brand-50 dark:bg-brand-800/30 rounded-xl2 animate-pulse" />
      </Layout>
    );
  }

  return (
    <Layout title="คำนวณภาษี">
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <Card>
          <div className="flex items-center gap-2 mb-4">
            <Calculator size={18} className="text-brand" />
            <h2 className="font-display font-semibold">คำนวณภาษี Real-time</h2>
          </div>
          <ResultBlock result={real} brackets={brackets} />
        </Card>

        <Card>
          <div className="flex items-center gap-2 mb-4">
            <Sparkles size={18} className="text-gold-600" />
            <h2 className="font-display font-semibold">จำลองแผนภาษี (What-If)</h2>
          </div>

          <div className="space-y-4">
            <div>
              <div className="flex items-center justify-between mb-2">
                <span className="text-sm font-medium">เงินได้เพิ่มเติม (สมมติ)</span>
                <button onClick={addIncomeRow} className="text-xs text-brand dark:text-brand-200 flex items-center gap-1">
                  <Plus size={13} /> เพิ่ม
                </button>
              </div>
              {extraIncomeRows.map((row, i) => (
                <div key={i} className="flex gap-2 mb-2">
                  <Select
                    className="!py-2 text-xs"
                    value={row.category_code}
                    onChange={(e) => {
                      const v = [...extraIncomeRows];
                      v[i].category_code = e.target.value;
                      setExtraIncomeRows(v);
                    }}
                  >
                    {incomeCats.map((c) => (
                      <option key={c.code} value={c.code}>{c.name_th}</option>
                    ))}
                  </Select>
                  <Input
                    type="number"
                    placeholder="บาท"
                    className="!py-2 text-xs"
                    value={row.amount}
                    onChange={(e) => {
                      const v = [...extraIncomeRows];
                      v[i].amount = e.target.value;
                      setExtraIncomeRows(v);
                    }}
                  />
                  <button onClick={() => setExtraIncomeRows((r) => r.filter((_, idx) => idx !== i))} className="p-2 text-muted-light dark:text-muted-dark">
                    <X size={15} />
                  </button>
                </div>
              ))}
            </div>

            <div>
              <div className="flex items-center justify-between mb-2">
                <span className="text-sm font-medium">ค่าลดหย่อนเพิ่มเติม (สมมติ)</span>
                <button onClick={addDeductionRow} className="text-xs text-brand dark:text-brand-200 flex items-center gap-1">
                  <Plus size={13} /> เพิ่ม
                </button>
              </div>
              {extraDeductionRows.map((row, i) => (
                <div key={i} className="flex gap-2 mb-2">
                  <Select
                    className="!py-2 text-xs"
                    value={row.type_code}
                    onChange={(e) => {
                      const v = [...extraDeductionRows];
                      v[i].type_code = e.target.value;
                      setExtraDeductionRows(v);
                    }}
                  >
                    {deductionTypes.map((t) => (
                      <option key={t.code} value={t.code}>{t.name_th}</option>
                    ))}
                  </Select>
                  <Input
                    type="number"
                    placeholder="บาท"
                    className="!py-2 text-xs"
                    value={row.amount}
                    onChange={(e) => {
                      const v = [...extraDeductionRows];
                      v[i].amount = e.target.value;
                      setExtraDeductionRows(v);
                    }}
                  />
                  <button onClick={() => setExtraDeductionRows((r) => r.filter((_, idx) => idx !== i))} className="p-2 text-muted-light dark:text-muted-dark">
                    <X size={15} />
                  </button>
                </div>
              ))}
            </div>

            <Button onClick={runWhatIf} disabled={simLoading} className="w-full" variant="gold">
              {simLoading ? "กำลังคำนวณ..." : "จำลองผลลัพธ์"}
            </Button>

            {whatIfResult && (
              <div className="pt-2 space-y-3">
                <div
                  className={`p-3 rounded-lg text-sm font-medium flex items-center justify-between ${
                    whatIfResult.tax_difference > 0 ? "bg-expense/10 text-expense" : "bg-income/10 text-income"
                  }`}
                >
                  <span>ภาษีเปลี่ยนแปลง</span>
                  <span className="font-mono">
                    {whatIfResult.tax_difference > 0 ? "+" : ""}
                    {formatBahtFull(whatIfResult.tax_difference)}
                  </span>
                </div>
                <ResultBlock result={whatIfResult.simulated} brackets={brackets} />
              </div>
            )}
          </div>
        </Card>
      </div>
    </Layout>
  );
}
