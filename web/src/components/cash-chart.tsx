"use client";

import {
  Area,
  CartesianGrid,
  ComposedChart,
  Line,
  ReferenceDot,
  ReferenceLine,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import type { Result } from "@/lib/api";
import { money, monthLabel } from "@/lib/format";

type Point = { month: number; low: number; typical: number; high: number; range: [number, number] };

export function CashChart({ result, currency, start }: { result: Result; currency: string; start: string }) {
  const data: Point[] = result.cash.map((c, month) => ({
    month,
    low: c.p10,
    typical: c.p50,
    high: c.p90,
    range: [c.p10, c.p90],
  }));
  const last = data[data.length - 1];
  const step = result.months <= 12 ? 1 : result.months <= 24 ? 3 : result.months <= 36 ? 6 : 12;
  const ticks = data.filter((d) => d.month % step === 0).map((d) => d.month);

  return (
    <section aria-labelledby="cash" className="rounded-lg border border-line bg-surface p-4">
      <h2 id="cash" className="font-medium">
        Running cash total
      </h2>
      <p className="text-sm text-muted">
        Everything earned minus everything spent, across {result.runs.toLocaleString("en")} simulations
      </p>
      <ul className="mt-3 flex flex-wrap gap-x-5 gap-y-1 text-sm text-muted">
        <li className="flex items-center gap-2">
          <span aria-hidden className="h-0.5 w-4 bg-series" /> Typical
        </li>
        <li className="flex items-center gap-2">
          <span aria-hidden className="h-3 w-4 rounded-sm bg-series/20" /> Where 8 in 10 simulations land
        </li>
      </ul>

      <div className="mt-2 h-72 sm:h-80">
        <ResponsiveContainer width="100%" height="100%">
          <ComposedChart data={data} margin={{ top: 12, right: 64, bottom: 20, left: 0 }}>
            <CartesianGrid vertical={false} stroke="var(--line)" />
            <XAxis
              dataKey="month"
              type="number"
              domain={[0, result.months]}
              ticks={ticks}
              tick={{ fill: "var(--muted)", fontSize: 12 }}
              tickLine={false}
              axisLine={false}
              label={{ value: "Months after opening", position: "bottom", offset: 4, fill: "var(--muted)", fontSize: 12 }}
            />
            <YAxis
              width={60}
              tickFormatter={(v: number) => money(v, currency, true)}
              tick={{ fill: "var(--muted)", fontSize: 12 }}
              tickLine={false}
              axisLine={false}
            />
            <ReferenceLine y={0} stroke="var(--axis)" />
            <Tooltip
              cursor={{ stroke: "var(--axis)" }}
              content={({ active, payload }) => {
                const point = payload?.[0]?.payload as Point | undefined;
                return active && point ? <Readout point={point} currency={currency} start={start} /> : null;
              }}
            />
            <Area dataKey="range" stroke="none" fill="var(--series)" fillOpacity={0.18} activeDot={false} />
            <Line
              dataKey="typical"
              stroke="var(--series)"
              strokeWidth={2}
              strokeLinecap="round"
              dot={false}
              activeDot={{ r: 4, fill: "var(--series)", stroke: "var(--surface)", strokeWidth: 2 }}
            />
            <ReferenceDot
              x={last.month}
              y={last.typical}
              r={4}
              fill="var(--series)"
              stroke="var(--surface)"
              strokeWidth={2}
              label={{
                value: money(last.typical, currency, true),
                position: "right",
                fill: "var(--foreground)",
                fontSize: 13,
              }}
            />
          </ComposedChart>
        </ResponsiveContainer>
      </div>

      <details className="mt-2 text-sm">
        <summary className="cursor-pointer text-muted">Show as a table</summary>
        <div className="mt-2 max-h-72 overflow-auto">
          <table className="w-full tabular-nums">
            <thead className="sticky top-0 bg-surface text-muted">
              <tr>
                <th scope="col" className="py-1 text-left font-normal">Month</th>
                <th scope="col" className="py-1 text-right font-normal">Bad case</th>
                <th scope="col" className="py-1 text-right font-normal">Typical</th>
                <th scope="col" className="py-1 text-right font-normal">Good case</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-line">
              {data.map((d) => (
                <tr key={d.month}>
                  <th scope="row" className="py-1 text-left font-normal">{d.month ? `${d.month} (${monthLabel(start, d.month)})` : "Opening"}</th>
                  <td className="py-1 text-right">{money(d.low, currency)}</td>
                  <td className="py-1 text-right">{money(d.typical, currency)}</td>
                  <td className="py-1 text-right">{money(d.high, currency)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </details>
    </section>
  );
}

function Readout({ point, currency, start }: { point: Point; currency: string; start: string }) {
  const rows = [
    ["Good case (1 in 10)", point.high],
    ["Typical", point.typical],
    ["Bad case (1 in 10)", point.low],
  ] as const;
  return (
    <div className="rounded-md border border-line bg-surface px-3 py-2 text-sm shadow-sm">
      <p className="text-muted">{point.month ? `Month ${point.month}, ${monthLabel(start, point.month)}` : "Opening day"}</p>
      {rows.map(([label, value]) => (
        <p key={label} className="flex justify-between gap-6">
          <span className="text-muted">{label}</span>
          <span className="font-medium tabular-nums">{money(value, currency)}</span>
        </p>
      ))}
    </div>
  );
}
