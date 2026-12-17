/** Formats cents as money without decimals, or short ($12K) when `compact`. */
export function money(cents: number, currency: string, compact = false) {
  return new Intl.NumberFormat("en", {
    style: "currency",
    currency,
    maximumFractionDigits: compact ? 1 : 0,
    ...(compact && { notation: "compact" }),
  }).format(cents / 100);
}

/** Formats a price people typed or the AI chose: decimals only when there are some. */
export function price(amount: number, currency: string) {
  const whole = Number.isInteger(amount);
  return new Intl.NumberFormat("en", {
    style: "currency",
    currency,
    minimumFractionDigits: whole ? 0 : 2,
    maximumFractionDigits: whole ? 0 : 2,
  }).format(amount);
}

export function percent(share: number) {
  return new Intl.NumberFormat("en", { style: "percent", maximumFractionDigits: 1 }).format(share);
}

export function count(n: number) {
  return new Intl.NumberFormat("en", { maximumFractionDigits: 1 }).format(n);
}

/** The date a number of months after opening day, as "Mar 2027". */
export function monthLabel(start: string, months: number) {
  const [y, m, d] = start.split("-").map(Number);
  const date = new Date(Date.UTC(y, m - 1 + months, Math.min(d, 28)));
  return new Intl.DateTimeFormat("en", { month: "short", year: "numeric", timeZone: "UTC" }).format(date);
}

/** The date a number of days after opening day, as "3 Mar 2027". */
export function dayLabel(start: string, days: number) {
  const [y, m, d] = start.split("-").map(Number);
  const date = new Date(Date.UTC(y, m - 1, d + days));
  return new Intl.DateTimeFormat("en", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" }).format(date);
}

/** "units_per_month" becomes "Units per month". */
export function humanize(name: string) {
  const words = name.replaceAll("_", " ");
  return words.charAt(0).toUpperCase() + words.slice(1);
}

/** 10,000 simulations can't prove that something is certain or impossible. */
export function odds(share: number) {
  if (share < 0.01) return "Under 1%";
  if (share > 0.99) return "Over 99%";
  return `${Math.round(share * 100)}%`;
}
