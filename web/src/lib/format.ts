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
