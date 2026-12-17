"use client";

import type { Model, Result } from "@/lib/api";
import { money } from "@/lib/format";
import type { Format } from "./canvas";

/**
 * What matters most: each number moved to a bad and a good case (1 in 10 each way) with the rest
 * at typical values, and what that does to the cash at the end. A tornado chart, largest first.
 */
export function Drivers({ result, model, format }: { result: Result; model: Model; format: Format }) {
  const drivers = result.drivers.slice(0, 6);
  if (drivers.length === 0) return null;
  const middle = result.cash_end.p50;
  const reach = Math.max(...drivers.flatMap((d) => [Math.abs(d.cash_low - middle), Math.abs(d.cash_high - middle)]), 1);
  const at = (cash: number) => 50 + ((cash - middle) / reach) * 50;

  return (
    <section aria-labelledby="drivers" className="rounded-lg border border-line bg-surface p-4">
      <h2 id="drivers" className="font-medium">
        What matters most
      </h2>
      <p className="text-sm text-muted">
        Cash at the end if one number turns out low or high (1 in 10 each way) and everything else is typical. The
        line is the typical {money(middle, model.currency, true)}.
      </p>
      <ul className="mt-4 space-y-3">
        {drivers.map((d) => {
          const [left, right] = [Math.min(at(d.cash_low), at(d.cash_high)), Math.max(at(d.cash_low), at(d.cash_high))];
          return (
            <li key={d.target} className="grid gap-1 sm:grid-cols-[minmax(0,14rem)_1fr] sm:items-center sm:gap-4">
              <span className="text-sm">
                {format.label(d.target)}
                <span className="block text-xs text-muted tabular-nums">
                  {format.value(d.target, d.low)} to {format.value(d.target, d.high)}
                </span>
              </span>
              <span className="relative block h-6" role="img" aria-label={describe(d, model.currency)}>
                <span
                  aria-hidden
                  className="absolute inset-y-1 rounded bg-series"
                  style={{ left: `${left}%`, width: `max(2px, ${right - left}%)` }}
                />
                <span aria-hidden className="absolute -inset-y-1.5 left-1/2 w-px bg-foreground/50" />
              </span>
            </li>
          );
        })}
      </ul>
      <p aria-hidden className="mt-2 grid text-xs text-muted sm:grid-cols-[minmax(0,14rem)_1fr] sm:gap-4">
        <span />
        <span className="flex justify-between">
          <span>← Less cash</span>
          <span>More cash →</span>
        </span>
      </p>
      <details className="mt-3 text-sm">
        <summary className="cursor-pointer text-muted">Show as a table</summary>
        <table className="mt-2 w-full tabular-nums">
          <thead className="text-muted">
            <tr>
              <th scope="col" className="py-1 text-left font-normal">Number</th>
              <th scope="col" className="py-1 text-right font-normal">If low</th>
              <th scope="col" className="py-1 text-right font-normal">If high</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-line">
            {drivers.map((d) => (
              <tr key={d.target}>
                <th scope="row" className="py-1 text-left font-normal">{format.label(d.target)}</th>
                <td className="py-1 text-right">{money(d.cash_low, model.currency)}</td>
                <td className="py-1 text-right">{money(d.cash_high, model.currency)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </details>
    </section>
  );
}

function describe(d: Result["drivers"][number], currency: string) {
  return `Cash at the end: ${money(d.cash_low, currency)} if low, ${money(d.cash_high, currency)} if high`;
}
