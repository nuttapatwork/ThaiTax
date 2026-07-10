import { useState } from "react";
import { FileSpreadsheet, FileText, Download } from "lucide-react";
import Layout from "../components/Layout";
import { Card, Button, Select } from "../components/ui/Primitives";
import { useTaxYear } from "../context/TaxYearContext";
import { exportTransactionsCsvPath, exportTaxFilingCsvPath, getTaxFilingSummary } from "../api/endpoints";
import { formatBahtFull, toBuddhistYear } from "../utils/format";
import client from "../api/client";

async function downloadWithAuth(path, filename) {
  const res = await client.get(path, { responseType: "blob" });
  const blobUrl = window.URL.createObjectURL(res.data);
  const a = document.createElement("a");
  a.href = blobUrl;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  a.remove();
  window.URL.revokeObjectURL(blobUrl);
}

export default function Export() {
  const { taxYear } = useTaxYear();
  const [formType, setFormType] = useState("90");
  const [summary, setSummary] = useState(null);
  const [loading, setLoading] = useState(false);

  const loadSummary = async () => {
    setLoading(true);
    const res = await getTaxFilingSummary(taxYear, formType);
    setSummary(res.data);
    setLoading(false);
  };

  return (
    <Layout title="ส่งออกข้อมูล">
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <Card>
          <div className="flex items-center gap-2 mb-4">
            <FileText size={18} className="text-brand" />
            <h2 className="font-display font-semibold">เตรียมข้อมูลยื่นแบบ ภ.ง.ด.</h2>
          </div>
          <div className="space-y-4">
            <Select label="แบบฟอร์ม" value={formType} onChange={(e) => setFormType(e.target.value)}>
              <option value="90">ภ.ง.ด. 90 (มีเงินได้หลายประเภท)</option>
              <option value="91">ภ.ง.ด. 91 (เงินเดือนอย่างเดียว)</option>
            </Select>
            <Button onClick={loadSummary} disabled={loading} className="w-full">
              {loading ? "กำลังสรุปข้อมูล..." : "สรุปข้อมูลสำหรับปีภาษี " + toBuddhistYear(taxYear)}
            </Button>

            {summary && (
              <div className="pt-2 space-y-2">
                {[
                  ["เงินได้รวม", summary.calculation.total_gross_income],
                  ["หักค่าใช้จ่าย", summary.calculation.total_expense_deduction],
                  ["หักค่าลดหย่อน", summary.calculation.total_allowance],
                  ["เงินได้สุทธิ", summary.calculation.net_income],
                  ["ภาษีที่ต้องชำระ", summary.calculation.tax_result.tax_due],
                ].map(([label, value]) => (
                  <div key={label} className="flex justify-between text-sm py-1.5 border-b border-brand-50 dark:border-brand-800">
                    <span className="text-muted-light dark:text-muted-dark">{label}</span>
                    <span className="font-mono font-medium">{formatBahtFull(value)}</span>
                  </div>
                ))}
                <Button
                  variant="outline"
                  className="w-full mt-3"
                  onClick={() => downloadWithAuth(exportTaxFilingCsvPath(taxYear, formType), `tax_filing_${taxYear}_${formType}.csv`)}
                >
                  <Download size={15} />
                  ดาวน์โหลดสรุป (CSV)
                </Button>
              </div>
            )}
          </div>
        </Card>

        <Card>
          <div className="flex items-center gap-2 mb-4">
            <FileSpreadsheet size={18} className="text-gold-600" />
            <h2 className="font-display font-semibold">ส่งออกรายการธุรกรรม</h2>
          </div>
          <p className="text-sm text-muted-light dark:text-muted-dark mb-4">
            ดาวน์โหลดรายรับ-รายจ่ายทั้งหมดของปีภาษี {toBuddhistYear(taxYear)} เป็นไฟล์ CSV เพื่อเปิดใน Excel หรือเก็บเป็นหลักฐาน
          </p>
          <Button
            variant="outline"
            className="w-full"
            onClick={() => downloadWithAuth(exportTransactionsCsvPath(taxYear), `transactions_${taxYear}.csv`)}
          >
            <Download size={15} />
            ดาวน์โหลดรายการธุรกรรม (CSV)
          </Button>
        </Card>
      </div>
    </Layout>
  );
}
