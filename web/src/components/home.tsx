"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState, type FormEvent } from "react";
import { createIdea, leaveFirstMessage, listIdeas, messageFor, type Idea } from "@/lib/api";

const MAX_TITLE = 80;

function titleFrom(text: string) {
  const line = text.trim().split("\n")[0];
  return line.length > MAX_TITLE ? `${line.slice(0, MAX_TITLE - 1).trimEnd()}…` : line;
}

export function Home() {
  const router = useRouter();
  const [text, setText] = useState("");
  const [ideas, setIdeas] = useState<Idea[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    listIdeas().then(setIdeas, (e) => setError(messageFor(e)));
  }, []);

  async function start(event: FormEvent) {
    event.preventDefault();
    if (!text.trim() || busy) return;
    setBusy(true);
    setError("");
    try {
      const idea = await createIdea(titleFrom(text));
      leaveFirstMessage(idea.id, text.trim());
      router.push(`/ideas/${idea.id}`);
    } catch (e) {
      setError(messageFor(e));
      setBusy(false);
    }
  }

  return (
    <main className="mx-auto flex w-full max-w-2xl flex-1 flex-col justify-center gap-8 px-6 py-16">
      <div className="space-y-3">
        <p className="font-medium">Hendrix</p>
        <h1 className="text-3xl font-semibold tracking-tight text-balance sm:text-4xl">
          Test a business idea before you spend money on it.
        </h1>
        <p className="text-muted">
          Describe it in your own words. You get a model of the cash it could make or lose, and the assumptions behind it.
        </p>
      </div>

      <form onSubmit={start} className="space-y-3">
        <label htmlFor="idea" className="sr-only">
          Your idea
        </label>
        <textarea
          id="idea"
          value={text}
          onChange={(e) => setText(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
              e.preventDefault();
              e.currentTarget.form?.requestSubmit();
            }
          }}
          rows={4}
          maxLength={8000}
          placeholder="I want to sell custom phone cases at weekend markets in Atlanta…"
          className="w-full resize-none rounded-lg border border-line bg-surface p-4 placeholder:text-muted"
        />
        <div className="flex items-center justify-between gap-4">
          <p role="alert" className="text-sm text-critical">
            {error}
          </p>
          <button
            type="submit"
            disabled={busy || !text.trim()}
            className="shrink-0 rounded-lg bg-foreground px-4 py-2 text-sm font-medium text-background disabled:opacity-40"
          >
            {busy ? "Starting…" : "Build the model"}
          </button>
        </div>
      </form>

      {ideas.length > 0 && (
        <section aria-labelledby="saved" className="space-y-2">
          <h2 id="saved" className="text-sm text-muted">
            Your ideas
          </h2>
          <ul className="divide-y divide-line rounded-lg border border-line bg-surface">
            {ideas.map((idea) => (
              <li key={idea.id}>
                <Link href={`/ideas/${idea.id}`} className="block truncate px-4 py-3 text-sm hover:bg-background">
                  {idea.title}
                </Link>
              </li>
            ))}
          </ul>
        </section>
      )}
    </main>
  );
}
