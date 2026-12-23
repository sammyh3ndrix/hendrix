"use client";

import { useEffect, useState } from "react";
import { engineKinds, type Block, type Field, type Insight, type Kind, type Model, type Run } from "@/lib/api";
import { count, humanize, money, monthLabel, odds, percent, price } from "@/lib/format";
import { CashChart } from "./cash-chart";
import { Drivers } from "./drivers";
import { Insights } from "./insights";
import { SimilarBusinesses } from "./similar-businesses";

export function Canvas({ run, insights, loading }: { run: Run | null; insights: Insight[]; loading: boolean }) {
  const kinds = useKinds();
  if (!run) {
    return (
      <div className="grid h-full place-items-center p-6 text-center text-sm text-muted">
        {loading ? "" : "Your model appears here once you describe the idea."}
      </div>
    );
  }
  const { assumptions: m, result: r } = run;
  const format = formatter(m, kinds);
  const feature = r.npv !== undefined;
  return (
    <div className="mx-auto max-w-5xl space-y-6 p-4 sm:p-6">
      <dl className="grid grid-cols-1 gap-px overflow-hidden rounded-lg border border-line bg-line sm:grid-cols-2 xl:grid-cols-4">
        <Tile
          label={feature ? "Odds the feature pays for itself" : "Odds of earning the money back"}
          value={odds(r.payback_odds)}
          note={`by ${monthLabel(m.start, r.months)}`}
        />
        <Tile
          label="Typical payback"
          value={r.payback_month === null ? "Not reached" : monthLabel(m.start, r.payback_month)}
          note={r.payback_month === null ? "in at least half the simulations" : `month ${r.payback_month}, when half the simulations have`}
        />
        <Tile
          label={feature ? "Spent before it pays" : "Cash you'd need"}
          value={money(r.cash_needed_typical, m.currency)}
          note={`${money(r.cash_needed_bad_case, m.currency)} in a bad case (1 in 10)`}
        />
        {r.npv ? (
          <Tile label="Net present value" value={money(r.npv.p50, m.currency)} note="typical, at today's money" />
        ) : r.time?.hourly_pay ? (
          <Tile
            label="Pay per hour"
            value={money(r.time.hourly_pay.p50, m.currency)}
            note={`for about ${Math.round(r.time.per_week.p50)} hours a week`}
          />
        ) : r.ran_out ? (
          <Tile
            label="Odds your savings run out"
            value={odds(r.ran_out.odds)}
            note={r.ran_out.month ? `typically by ${monthLabel(m.start, r.ran_out.month)}` : "in none of the simulations"}
          />
        ) : (
          <Tile label="Cash at the end" value={money(r.cash_end.p50, m.currency)} note="typical" />
        )}
      </dl>

      {r.time?.over_odds !== undefined && r.time.over_odds >= 0.2 && (
        <p className="rounded-lg border border-line bg-surface p-4 text-sm">
          In {odds(r.time.over_odds)} of simulations the busiest month needs more hours than you have: about{" "}
          {Math.round(r.time.busiest_week.p50)} a week.
        </p>
      )}

      <CashChart result={r} currency={m.currency} start={m.start} />
      <Drivers result={r} model={m} format={format} />
      {insights.length > 0 && <Insights insights={insights} model={m} format={format} />}
      {r.updates && r.updates.length > 0 && <Updates run={run} format={format} />}
      {m.similar && r.similar && <SimilarBusinesses business={m.similar} risk={r.similar} />}
      <Assumptions model={m} format={format} />
    </div>
  );
}

function useKinds() {
  const [kinds, setKinds] = useState<Kind[]>([]);
  useEffect(() => {
    engineKinds().then(setKinds, () => {});
  }, []);
  return kinds;
}

/** Formats one number of the model, by what kind of number it is. */
export type Format = { label: (target: string) => string; value: (target: string, n: number) => string };

function formatter(m: Model, kinds: Kind[]): Format {
  const find = (target: string): [Block | undefined, Field | undefined] => {
    const [id, name] = target.split(".");
    const block = m.blocks.find((b) => b.id === id);
    const field = kinds.find((k) => k.name === block?.kind)?.fields.find((f) => f.name === name);
    return [block, field];
  };
  return {
    label: (target) => {
      const [block] = find(target);
      return `${block?.label ?? target.split(".")[0]}: ${humanize(target.split(".")[1]).toLowerCase()}`;
    },
    value: (target, n) => {
      const [block, field] = find(target);
      if (field?.money) return price(round(n), block?.currency || m.currency);
      if (field && field.min >= 0 && field.max === 1) return percent(n);
      return count(n);
    },
  };
}

/** Rounds to what a person would say: 23.4 stays, 1234.56 becomes 1235. */
function round(n: number) {
  return Math.abs(n) >= 100 ? Math.round(n) : Math.round(n * 100) / 100;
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

function Updates({ run, format }: { run: Run; format: Format }) {
  return (
    <section aria-labelledby="updates" className="rounded-lg border border-line bg-surface p-4">
      <h2 id="updates" className="font-medium">
        Changed by real results
      </h2>
      <p className="text-sm text-muted">Where 8 in 10 simulations land, before and after what happened.</p>
      <ul className="mt-3 space-y-1 text-sm">
        {run.result.updates!.map((u) => (
          <li key={u.target} className="flex flex-wrap justify-between gap-x-4">
            <span>{format.label(u.target)}</span>
            <span className="tabular-nums text-muted">
              {format.value(u.target, u.before.low)}–{format.value(u.target, u.before.high)} →{" "}
              <span className="text-foreground">
                {format.value(u.target, u.after.low)}–{format.value(u.target, u.after.high)}
              </span>
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}

function Assumptions({ model, format }: { model: Model; format: Format }) {
  const sourced = model.blocks.some((b) => b.values.some((v) => v.source));
  return (
    <section aria-labelledby="assumptions" className="rounded-lg border border-line bg-surface">
      <div className="p-4 pb-2">
        <h2 id="assumptions" className="font-medium">
          Assumptions
        </h2>
        <p className="text-sm text-muted">
          Estimates. Tell the chat what you know and the model updates.
          {sourced && " Numbers marked with an ID come from real businesses; 8 in 10 fall between their low and high."}
        </p>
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
          {model.blocks.map((b) => (
            <tbody key={b.id} className="border-b border-line last:border-0">
              <tr>
                <th scope="rowgroup" colSpan={4} className="px-4 pt-3 pb-1 text-left font-medium">
                  {b.label}{" "}
                  <span className="font-normal text-muted">
                    {b.currency && b.currency !== model.currency && `in ${b.currency}`}
                    {b.season && (b.currency && b.currency !== model.currency ? ", seasonal" : "seasonal")}
                  </span>
                </th>
              </tr>
              {b.values.map((v) => {
                const target = `${b.id}.${v.name}`;
                return (
                  <tr key={v.name}>
                    <th scope="row" className="px-4 py-1.5 pl-6 text-left font-normal">
                      {humanize(v.name)}
                      {v.source && (
                        <span className="ml-2 rounded border border-line px-1 text-xs text-muted" title="From real businesses">
                          {v.source}
                        </span>
                      )}
                    </th>
                    <td className="px-4 py-1.5 text-right text-muted tabular-nums">{format.value(target, v.low)}</td>
                    <td className="px-4 py-1.5 text-right tabular-nums">{format.value(target, v.likely)}</td>
                    <td className="px-4 py-1.5 text-right text-muted tabular-nums">{format.value(target, v.high)}</td>
                  </tr>
                );
              })}
            </tbody>
          ))}
        </table>
      </div>
    </section>
  );
}
