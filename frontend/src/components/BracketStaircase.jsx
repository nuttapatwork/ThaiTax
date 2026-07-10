import { formatBaht } from "../utils/format";

// The staircase is this app's signature visual: each step is one Thai PIT
// bracket, step height encodes the marginal rate, and a marker shows where
// the user's current net income actually falls — turning an abstract tax
// table into a legible "how far until the next rate" picture.
export default function BracketStaircase({ brackets = [], netIncome = 0 }) {
  if (!brackets.length) return null;

  const maxRate = Math.max(...brackets.map((b) => b.rate), 1);

  // find current bracket index
  let currentIdx = 0;
  brackets.forEach((b, i) => {
    const upper = b.max_income ?? Infinity;
    if (netIncome >= b.min_income && netIncome < upper) currentIdx = i;
    if (b.max_income == null && netIncome >= b.min_income) currentIdx = i;
  });

  return (
    <div className="w-full">
      <div className="relative h-40 flex items-end gap-1">
        {brackets.map((b, i) => {
          const heightPct = 12 + (b.rate / maxRate) * 88;
          const isCurrent = i === currentIdx;
          const isPast = i < currentIdx;
          return (
            <div key={i} className="relative flex-1 h-full flex items-end group">
              <div
                className={`w-full rounded-t-md transition-all duration-300 ${
                  isCurrent
                    ? "bg-gold shadow-[0_0_0_2px_rgba(212,160,23,0.35)]"
                    : isPast
                    ? "bg-brand-300 dark:bg-brand-600"
                    : "bg-brand-100 dark:bg-brand-800"
                }`}
                style={{ height: `${heightPct}%` }}
              />
              {isCurrent && (
                <div className="absolute -top-7 left-1/2 -translate-x-1/2 whitespace-nowrap">
                  <span className="px-2 py-0.5 rounded-full bg-brand-900 text-white text-[11px] font-mono">
                    คุณอยู่ที่นี่
                  </span>
                </div>
              )}
              <div className="absolute bottom-full mb-1 left-1/2 -translate-x-1/2 opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-10">
                <div className="bg-brand-900 text-white text-[11px] rounded px-2 py-1 whitespace-nowrap font-mono">
                  {formatBaht(b.min_income)}
                  {b.max_income ? `–${formatBaht(b.max_income)}` : "+"} บาท: {b.rate}%
                </div>
              </div>
            </div>
          );
        })}
      </div>
      <div className="flex gap-1 mt-2">
        {brackets.map((b, i) => (
          <div key={i} className="flex-1 text-center">
            <span className="text-[11px] font-mono text-muted-light dark:text-muted-dark">{b.rate}%</span>
          </div>
        ))}
      </div>
    </div>
  );
}
