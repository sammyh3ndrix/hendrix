"use client";

import type { Assumptions, Range, Run } from "@/lib/api";
import { count, money, percent, price } from "@/lib/format";
import { CashChart } from "./cash-chart";

export function Canvas({ run, loading }: { run: Run | null; loading: boolean }) {
  if (!run) {
    return (
      <div className="grid h-full place-items-center p-6 text-center text-sm text-muted">
        {loading ? "" : "Your model appears here once you describe the idea."}
      </div>
    );
  }
  const { assumptions: a, result: r } = run;
  return (
    <div className="mx-auto max-w-5xl space-y-6 p-4 sm:p-6">
      <dl className="grid grid-cols-1 gap-px overflow-hidden rounded-lg border border-line bg-line sm:grid-cols-3">
        <Tile
          label="Odds of earning the money back"
          value={odds(r.payback_odds)}
          note={`within ${r.months} months`}
        />
        <Tile
          label="Typical payback"
          value={r.payback_month === null ? "Not reached" : `Month ${r.payback_month}`}
          note={r.payback_month === null ? "in at least half the simulations" : "when half the simulations have paid back"}
        />
        <Tile
          label="Cash you'd need"
          value={money(r.cash_needed_typical, a.currency)}
          note={`${money(r.cash_needed_bad_case, a.currency)} in a bad case (1 in 10)`}
        />
      </dl>

      <CashChart result={r} currency={a.currency} />
      <AssumptionsTable a={a} />
    </div>
  );
}

/** 10,000 simulations can't prove that something is certain or impossible. */
function odds(share: number) {
  if (share < 0.01) return "Under 1%";
  if (share > 0.99) return "Over 99%";
  return `${Math.round(share * 100)}%`;
}

function Tile({ label, value, note }: { label: string; value: string; note: string }) {
  return (
    <div className="bg-surface p-4">
      <dt className="text-sm text-muted">{label}</dt>
      <dd className="mt-1 text-2xl font-semibold tracking-tight">{value}</dd>
      <dd className="mt-1 text-xs text-muted">{note}</dd>
    </div>
  );
}

function AssumptionsTable({ a }: { a: Assumptions }) {
  const cash = (n: number) => price(n, a.currency);
  const oneOff = a.monthly_churn.low === 1; // nobody stays, so every month's customers are new
  const rows: [string, Range, (n: number) => string][] = [
    [oneOff ? "Average order" : "Price per month", a.price, cash],
    [oneOff ? "Orders per month" : "New customers per month", a.new_customers_per_month, count],
    ...(oneOff ? [] : [["Customers who leave each month", a.monthly_churn, percent] as [string, Range, typeof percent]]),
    [oneOff ? "Cost per order" : "Cost to serve one customer", a.variable_cost_per_customer, cash],
    ["Fixed costs per month", a.fixed_costs_per_month, cash],
    ["Start-up cost", a.startup_cost, cash],
  ];
  return (
    <section aria-labelledby="assumptions" className="rounded-lg border border-line bg-surface">
      <div className="p-4 pb-2">
        <h2 id="assumptions" className="font-medium">
          Assumptions
        </h2>
        <p className="text-sm text-muted">Estimates. Tell the chat what you know and the model updates.</p>
      </div>
      <div className="overflow-x-auto">
        <table className="w-full text-sm">
          <thead className="text-muted">
            <tr className="border-b border-line">
              <th scope="col" className="px-4 py-2 text-left font-normal">
                <span className="sr-only">Assumption</span>
              </th>
              {["Low", "Most likely", "High"].map((h) => (
                <th key={h} scope="col" className="px-4 py-2 text-right font-normal">
                  {h}
                </th>
              ))}
            </tr>
          </thead>
          <tbody className="divide-y divide-line">
            {rows.map(([label, range, format]) => (
              <tr key={label}>
                <th scope="row" className="px-4 py-2 text-left font-normal">
                  {label}
                </th>
                <td className="px-4 py-2 text-right text-muted tabular-nums">{format(range.low)}</td>
                <td className="px-4 py-2 text-right tabular-nums">{format(range.likely)}</td>
                <td className="px-4 py-2 text-right text-muted tabular-nums">{format(range.high)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}
