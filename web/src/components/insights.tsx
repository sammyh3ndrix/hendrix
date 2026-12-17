"use client";

import type { Insight, Model, Summary } from "@/lib/api";
import { money, monthLabel, odds } from "@/lib/format";
import type { Format } from "./canvas";

const metricLabel: Record<string, string> = {
  monthly_profit: "monthly profit",
  paid_back: "earning everything back",
  hourly_pay: "pay per hour",
  cash_needed: "cash needed",
};

export function Insights({ insights, model, format }: { insights: Insight[]; model: Model; format: Format }) {
  return (
    <>
      {insights.map((insight) =>
        insight.kind === "stress" ? (
          <section key="stress" aria-labelledby="stress" className="rounded-lg border border-line bg-surface p-4">
            <h2 id="stress" className="font-medium">
              Stress tests
            </h2>
            <p className="text-sm text-muted">The same simulations, with one thing going wrong at a time.</p>
            <div className="mt-3 overflow-x-auto">
              <table className="w-full text-sm tabular-nums">
                <thead className="text-muted">
                  <tr className="border-b border-line">
                    <th scope="col" className="py-1.5 text-left font-normal">If</th>
                    <th scope="col" className="py-1.5 text-right font-normal">Odds of earning it back</th>
                    <th scope="col" className="py-1.5 text-right font-normal">Cash needed</th>
                    <th scope="col" className="py-1.5 text-right font-normal">Cash at the end</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-line">
                  <Row label="As planned" s={insight.data.normal} currency={model.currency} strong />
                  {insight.data.shocks.map((s) => (
                    <Row key={s.name} label={s.label} s={s} currency={model.currency} />
                  ))}
                </tbody>
              </table>
            </div>
          </section>
        ) : (
          <section key="goal" aria-labelledby="goal" className="rounded-lg border border-line bg-surface p-4">
            <h2 id="goal" className="font-medium">
              What would have to be true
            </h2>
            {insight.data[0] && (
              <p className="text-sm text-muted">
                For {metricLabel[insight.data[0].goal.metric] ?? insight.data[0].goal.metric}
                {goalTarget(insight.data[0].goal, model)}, in {odds(insight.data[0].goal.odds)} of simulations. Each
                answer changes one number and keeps the rest as planned.
              </p>
            )}
            <ul className="mt-3 divide-y divide-line text-sm">
              {insight.data.map((a) => (
                <li key={a.goal.vary} className="flex flex-wrap justify-between gap-x-4 py-1.5">
                  <span>{format.label(a.goal.vary)}</span>
                  <span className="tabular-nums">
                    <span className="text-muted">{format.value(a.goal.vary, a.now)} now → </span>
                    {a.need === null ? (
                      <span>
                        no value reaches it (best {odds(a.best_odds ?? 0)} at {format.value(a.goal.vary, a.best_at ?? 0)})
                      </span>
                    ) : (
                      <span className="font-medium">{format.value(a.goal.vary, a.need)}</span>
                    )}
                  </span>
                </li>
              ))}
            </ul>
          </section>
        ),
      )}
    </>
  );
}

function goalTarget(g: { metric: string; target: number; by_month: number }, m: Model) {
  const by = g.by_month ? ` by ${monthLabel(m.start, g.by_month)}` : "";
  if (g.metric === "paid_back") return by;
  if (g.metric === "hourly_pay") return ` of at least ${money(g.target * 100, m.currency)}`;
  if (g.metric === "cash_needed") return ` of at most ${money(g.target * 100, m.currency)}`;
  return ` of at least ${money(g.target * 100, m.currency)}${by}`;
}

function Row({ label, s, currency, strong }: { label: string; s: Summary; currency: string; strong?: boolean }) {
  return (
    <tr className={strong ? "font-medium" : undefined}>
      <th scope="row" className="py-1.5 text-left font-[inherit]">{label}</th>
      <td className="py-1.5 text-right">{odds(s.payback_odds)}</td>
      <td className="py-1.5 text-right">{money(s.cash_needed_typical, currency)}</td>
      <td className="py-1.5 text-right">{money(s.cash_end.p50, currency)}</td>
    </tr>
  );
}
