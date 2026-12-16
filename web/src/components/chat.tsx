"use client";

import { useEffect, useRef, useState } from "react";
import type { Message } from "@/lib/api";

/** `live` marks a reply that arrived while the page was open, which types itself out. */
export type ChatMessage = Message & { live?: boolean };

type Props = {
  messages: ChatMessage[];
  /** null: idle. "": writing. Anything else: what is happening right now. */
  status: string | null;
  error: string;
  draft: string;
  onDraft: (text: string) => void;
  onSend: (text: string) => void;
  onStop: () => void;
};

export function Chat({ messages, status, error, draft, onDraft, onSend, onStop }: Props) {
  const busy = status !== null;
  const scroller = useRef<HTMLDivElement>(null);
  const content = useRef<HTMLDivElement>(null);
  const following = useRef(true);

  // Follow new text unless the reader has scrolled up.
  useEffect(() => {
    const observer = new ResizeObserver(() => {
      if (following.current) scroller.current?.scrollTo({ top: scroller.current.scrollHeight });
    });
    if (content.current) observer.observe(content.current);
    return () => observer.disconnect();
  }, []);

  function submit() {
    const text = draft.trim();
    if (!text || busy) return;
    following.current = true;
    onDraft("");
    onSend(text);
  }

  return (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col">
      <div
        ref={scroller}
        onScroll={(e) => {
          const el = e.currentTarget;
          following.current = el.scrollHeight - el.scrollTop - el.clientHeight < 40;
        }}
        className="min-h-0 flex-1 overflow-y-auto p-4"
      >
        <div ref={content} className="space-y-5 text-[0.9375rem] leading-relaxed">
          {messages.map((m) =>
            m.role === "user" ? (
              <p key={m.id} className="ml-8 rounded-lg bg-background px-3 py-2 wrap-anywhere whitespace-pre-wrap">
                {m.content}
              </p>
            ) : (
              <Reply key={m.id} text={m.content} live={m.live ?? false} writing={busy && (m.live ?? false)} />
            ),
          )}
          {status && <Thinking label={status} />}
          {error && (
            <p role="alert" className="text-sm text-critical">
              {error}
            </p>
          )}
        </div>
      </div>

      <form
        onSubmit={(e) => {
          e.preventDefault();
          submit();
        }}
        className="space-y-2 border-t border-line p-4"
      >
        <label htmlFor="message" className="sr-only">
          Message
        </label>
        <textarea
          id="message"
          value={draft}
          onChange={(e) => onDraft(e.target.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
              e.preventDefault();
              submit();
            }
          }}
          rows={2}
          maxLength={8000}
          placeholder="Add a detail or change a number…"
          className="w-full resize-none rounded-lg border border-line bg-background p-3 text-sm placeholder:text-muted"
        />
        <div className="flex items-center justify-between gap-3">
          <p className="text-xs text-muted">Estimates, not financial advice.</p>
          {busy ? (
            <button type="button" onClick={onStop} className="rounded-lg border border-line px-3 py-1.5 text-sm">
              Stop
            </button>
          ) : (
            <button
              type="submit"
              disabled={!draft.trim()}
              className="rounded-lg bg-foreground px-3 py-1.5 text-sm font-medium text-background disabled:opacity-40"
            >
              Send
            </button>
          )}
        </div>
      </form>
    </div>
  );
}

function Reply({ text, live, writing }: { text: string; live: boolean; writing: boolean }) {
  const shown = useTypewriter(text, live);
  if (!shown) return null;
  const typing = writing || shown.length < text.length;
  return <p className={`wrap-anywhere whitespace-pre-wrap ${typing ? "caret" : ""}`}>{shown}</p>;
}

/** Reveals text at a steady pace, however unevenly it arrives, and speeds up when it falls behind. */
function useTypewriter(text: string, live: boolean) {
  const [count, setCount] = useState(0);
  const behind = live && count < text.length;
  useEffect(() => {
    if (!behind) return;
    const frame = requestAnimationFrame(() => {
      const still = matchMedia("(prefers-reduced-motion: reduce)").matches;
      setCount((n) => (still ? text.length : n + Math.max(1, Math.ceil((text.length - n) / 30))));
    });
    return () => cancelAnimationFrame(frame);
  }, [behind, count, text]);
  return live ? text.slice(0, count) : text;
}

function Thinking({ label }: { label: string }) {
  const [seconds, setSeconds] = useState(0);
  useEffect(() => {
    const timer = setInterval(() => setSeconds((s) => s + 1), 1000);
    return () => clearInterval(timer);
  }, []);
  return (
    <p className="flex items-center gap-2 text-sm text-muted">
      <span aria-hidden className="pulse-dot size-2 rounded-full bg-foreground" />
      <span role="status">{label}</span>
      {seconds > 0 && <span className="tabular-nums">· {seconds}s</span>}
    </p>
  );
}
