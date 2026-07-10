import client from "./client";

// ---- Auth ----
export const register = (data) => client.post("/auth/register", data);
export const login = (data) => client.post("/auth/login", data);
export const me = () => client.get("/auth/me");

// ---- Reference data ----
export const getIncomeCategories = () => client.get("/reference/income-categories");
export const getExpenseCategories = () => client.get("/reference/expense-categories");
export const getDeductionTypes = () => client.get("/reference/deduction-types");
export const getTaxBrackets = (year) => client.get("/reference/tax-brackets", { params: { year } });

// ---- Wallets ----
export const listWallets = () => client.get("/wallets");
export const createWallet = (data) => client.post("/wallets", data);
export const updateWallet = (id, data) => client.put(`/wallets/${id}`, data);
export const archiveWallet = (id) => client.delete(`/wallets/${id}`);

// ---- Transactions ----
export const listTransactions = (params) => client.get("/transactions", { params });
export const createTransaction = (data) => client.post("/transactions", data);
export const updateTransaction = (id, data) => client.put(`/transactions/${id}`, data);
export const deleteTransaction = (id) => client.delete(`/transactions/${id}`);

// ---- Deductions ----
export const listDeductions = (taxYear) => client.get("/deductions", { params: { tax_year: taxYear } });
export const createDeduction = (data) => client.post("/deductions", data);
export const updateDeduction = (id, data) => client.put(`/deductions/${id}`, data);
export const deleteDeduction = (id) => client.delete(`/deductions/${id}`);
export const checkDeductionLimits = (taxYear) =>
  client.get("/deductions/limits-check", { params: { tax_year: taxYear } });

// ---- Tax engine ----
export const calculateTax = (taxYear) => client.get("/tax/calculate", { params: { tax_year: taxYear } });
export const whatIfTax = (data) => client.post("/tax/whatif", data);
export const bracketAlert = (taxYear) => client.get("/tax/bracket-alert", { params: { tax_year: taxYear } });

// ---- Dashboard ----
export const dashboardSummary = (taxYear) => client.get("/dashboard/summary", { params: { tax_year: taxYear } });

// ---- Export ----
export const exportTransactionsCsvPath = (taxYear) => `/export/transactions.csv?tax_year=${taxYear}`;
export const getTaxFilingSummary = (taxYear, formType) =>
  client.get("/export/tax-filing", { params: { tax_year: taxYear, form_type: formType } });
export const exportTaxFilingCsvPath = (taxYear, formType) =>
  `/export/tax-filing?tax_year=${taxYear}&form_type=${formType}&format=csv`;

// ---- Receipts / OCR ----
export const uploadReceipt = (file) => {
  const form = new FormData();
  form.append("file", file);
  return client.post("/receipts/upload", form, {
    headers: { "Content-Type": "multipart/form-data" },
  });
};
export const getReceipt = (id) => client.get(`/receipts/${id}`);

// ---- Recurring ----
export const listRecurring = () => client.get("/recurring");
export const createRecurring = (data) => client.post("/recurring", data);
export const deactivateRecurring = (id) => client.delete(`/recurring/${id}`);
export const runDueRecurring = () => client.post("/recurring/run-due");

// ---- Alerts ----
export const listAlerts = () => client.get("/alerts");
export const markAlertRead = (id) => client.patch(`/alerts/${id}/read`);
