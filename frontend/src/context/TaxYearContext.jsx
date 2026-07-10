import { createContext, useContext, useState } from "react";

const TaxYearContext = createContext(null);

const currentGregorianYear = new Date().getFullYear();

export function TaxYearProvider({ children }) {
  const [taxYear, setTaxYear] = useState(currentGregorianYear);
  return (
    <TaxYearContext.Provider value={{ taxYear, setTaxYear, currentGregorianYear }}>
      {children}
    </TaxYearContext.Provider>
  );
}

export function useTaxYear() {
  const ctx = useContext(TaxYearContext);
  if (!ctx) throw new Error("useTaxYear must be used within TaxYearProvider");
  return ctx;
}
