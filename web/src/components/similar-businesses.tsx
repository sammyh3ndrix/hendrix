import type { LoanRisk, Similar } from "@/lib/api";
import { count, odds, price } from "@/lib/format";

/** How US businesses like this one did with SBA-backed loans, from the loan records. */
export function SimilarBusinesses({ business: b, risk: r }: { business: Similar; risk: LoanRisk }) {
  const group = b.new ? "new business" : "existing business";
  const rows = [
    { label: "Calm year", note: "1 in 10 years went better", share: r.calm },
    { label: "Typical year", note: `the average ${group}: ${odds(r.average).toLowerCase()}`, share: r.typical },
    { label: "Downturn", note: `as bad as ${r.worst_year}`, share: r.downturn },
  ];
  const lookedAt = [
    r.industry ?? "All industries",
    b.state ? b.state.toUpperCase() : "anywhere in the US",
    `${price(Math.round(b.amount), "USD")} loan`,
    b.franchise ? `${group}, franchise` : group,
  ];

  return (
    <section aria-labelledby="similar" className="rounded-lg border border-line bg-surface p-4">
      <h2 id="similar" className="font-medium">
        How similar businesses did with loans
      </h2>
      <p className="text-sm text-muted">
        Share of businesses like this whose government-backed (SBA) loan was written off within five years. In a typical
        year that&rsquo;s {compare(r.typical, r.average)} the average {group}.
      </p>
      <p className="mt-2 text-sm">{lookedAt.join(" · ")}</p>
      <ul className="mt-4 space-y-3">
        {rows.map((row) => (
          <li key={row.label} className="grid gap-1 sm:grid-cols-[minmax(0,14rem)_1fr] sm:items-center sm:gap-4">
            <span className="text-sm">
              {row.label}
              <span className="block text-xs text-muted">{row.note}</span>
            </span>
            <span className="flex items-center gap-2">
              <span
                aria-hidden
                className="h-4 rounded-r bg-series"
                style={{ width: `max(2px, ${(row.share / r.downturn) * 80}%)` }}
              />
              <span className="text-sm whitespace-nowrap tabular-nums">{odds(row.share)}</span>
            </span>
          </li>
        ))}
      </ul>
      <p className="mt-4 text-xs text-muted">
        Estimated from {count(r.loans)} loans paid out from {r.years[0]} to {r.years[1]}, all to businesses a bank said
        yes to. It isn&rsquo;t the chance that your business fails, and it doesn&rsquo;t say whether you&rsquo;d get a
        loan.
        {Math.round(r.amount_used) !== Math.round(b.amount) &&
          ` Worked out for ${price(Math.round(r.amount_used), "USD")}, the closest amount with enough loans to go on.`}
      </p>
    </section>
  );
}

/** Says "higher" or "lower" only when the numbers on screen show it too. */
function compare(share: number, average: number) {
  if (odds(share) === odds(average)) return "about the same as";
  return share > average ? "higher than" : "lower than";
}
