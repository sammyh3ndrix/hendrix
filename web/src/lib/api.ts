import { createClient, type SupabaseClient } from "@supabase/supabase-js";

export type Range = { low: number; likely: number; high: number };

export type Assumptions = {
  currency: string;
  months: number;
  price: Range;
  new_customers_per_month: Range;
  monthly_churn: Range;
  variable_cost_per_customer: Range;
  fixed_costs_per_month: Range;
  startup_cost: Range;
};

/** Amounts are in cents. Index 0 of `cash` is the day you open. */
export type Result = {
  months: number;
  runs: number;
  cash: { p10: number; p50: number; p90: number }[];
  payback_odds: number;
  payback_month: number | null;
  cash_needed_typical: number;
  cash_needed_bad_case: number;
};

export type Run = { id: string; assumptions: Assumptions; result: Result };
export type Message = { id: string; role: "user" | "assistant"; content: string };
export type Idea = { id: string; title: string; updated_at: string };
export type IdeaDetail = Idea & { messages: Message[]; run: Run | null };

/** An error whose message is safe to show. */
export class ApiError extends Error {
  constructor(
    message: string,
    readonly code: string,
  ) {
    super(message);
  }
}

type Connection = { apiUrl: string; supabase: SupabaseClient };

let connecting: Promise<Connection> | undefined;

function connect(): Promise<Connection> {
  connecting ??= (async () => {
    const res = await fetch("/config");
    const config = await res.json();
    if (!config.supabaseUrl || !config.supabaseAnonKey) {
      throw new ApiError("The site isn't set up: SUPABASE_URL and SUPABASE_ANON_KEY are missing.", "config");
    }
    return {
      apiUrl: config.apiUrl,
      supabase: createClient(config.supabaseUrl, config.supabaseAnonKey),
    };
  })().catch((error) => {
    connecting = undefined; // let the next call try again
    throw error;
  });
  return connecting;
}

let signingIn: Promise<string> | undefined;

/** The access token, starting a guest session first if there isn't one. */
async function token(): Promise<string> {
  const { supabase } = await connect();
  const { data } = await supabase.auth.getSession();
  if (data.session) return data.session.access_token;
  signingIn ??= supabase.auth
    .signInAnonymously()
    .then(({ data, error }) => {
      if (error || !data.session) throw new ApiError("Couldn't start a guest session. Please try again.", "sign_in");
      return data.session.access_token;
    })
    .finally(() => {
      signingIn = undefined;
    });
  return signingIn;
}

async function request(path: string, init?: { body?: unknown; signal?: AbortSignal }): Promise<Response> {
  const [{ apiUrl }, accessToken] = [await connect(), await token()];
  const res = await fetch(`${apiUrl}/api/v1${path}`, {
    method: init?.body ? "POST" : "GET",
    headers: { Authorization: `Bearer ${accessToken}`, "Content-Type": "application/json" },
    body: init?.body ? JSON.stringify(init.body) : undefined,
    signal: init?.signal,
  });
  if (!res.ok) {
    const problem = await res.json().catch(() => null);
    throw new ApiError(problem?.error ?? "The server didn't answer properly. Please try again.", problem?.code ?? "http");
  }
  return res;
}

/** Saved ideas. New visitors have none, so this doesn't create a guest account just to find out. */
export async function listIdeas(): Promise<Idea[]> {
  const { supabase } = await connect();
  const { data } = await supabase.auth.getSession();
  if (!data.session) return [];
  return (await (await request("/ideas")).json()).ideas ?? [];
}

export async function createIdea(title: string): Promise<Idea> {
  return (await request("/ideas", { body: { title } })).json();
}

export async function getIdea(id: string): Promise<IdeaDetail> {
  const detail = await (await request(`/ideas/${id}`)).json();
  return { ...detail, messages: detail.messages ?? [] };
}

/** True when no AI is connected and every number is a sample. */
export async function isDemo(): Promise<boolean> {
  const { apiUrl } = await connect();
  const res = await fetch(`${apiUrl}/api/v1/health`);
  return (await res.json()).ai === "demo";
}

export type TurnHandlers = {
  onText: (text: string) => void;
  onStatus: (label: string) => void;
  onRun: (run: Run) => void;
};

/** Sends a message and reports the reply as it streams in. Resolves once the reply is saved. */
export async function sendMessage(id: string, text: string, on: TurnHandlers, signal: AbortSignal): Promise<void> {
  const res = await request(`/ideas/${id}/messages`, { body: { text }, signal });
  const reader = res.body!.pipeThrough(new TextDecoderStream()).getReader();
  let buffer = "";
  for (;;) {
    const { done, value } = await reader.read();
    if (done) break;
    buffer += value;
    const events = buffer.split("\n\n");
    buffer = events.pop()!; // the last piece may be incomplete
    for (const event of events) {
      const name = /^event: (.*)$/m.exec(event)?.[1];
      const data = JSON.parse(/^data: (.*)$/m.exec(event)?.[1] ?? "{}");
      if (name === "text.delta") on.onText(data.text);
      else if (name === "tool.status") on.onStatus(data.label);
      else if (name === "canvas.patch") on.onRun(data.run);
      else if (name === "turn.done") return;
      else if (name === "error") throw new ApiError(data.error, data.code);
    }
  }
  throw new ApiError("The connection dropped before the reply finished.", "dropped");
}

/** What to show for any failure. */
export function messageFor(error: unknown): string {
  return error instanceof ApiError ? error.message : "Couldn't reach Hendrix. Check your connection and try again.";
}

// The first message travels from the home page to the workspace in memory, so reloading the
// workspace never sends it twice.
const firstMessages = new Map<string, string>();

export function leaveFirstMessage(id: string, text: string) {
  firstMessages.set(id, text);
}

export function takeFirstMessage(id: string): string | undefined {
  const text = firstMessages.get(id);
  firstMessages.delete(id);
  return text;
}
