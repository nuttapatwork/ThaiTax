export function formatBaht(amount, opts = {}) {
  const n = Number(amount) || 0;
  return n.toLocaleString("th-TH", {
    minimumFractionDigits: opts.decimals ?? 0,
    maximumFractionDigits: opts.decimals ?? 0,
  });
}

export function formatBahtFull(amount) {
  return `฿${formatBaht(amount, { decimals: 2 })}`;
}

export function formatThaiDate(isoDate) {
  if (!isoDate) return "-";
  const d = new Date(isoDate);
  return d.toLocaleDateString("th-TH-u-ca-buddhist", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
}

export function toBuddhistYear(gregorianYear) {
  return gregorianYear + 543;
}
