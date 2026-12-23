"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useCallback, useEffect, useRef, useState } from "react";
import {
  ApiError,
  getIdea,
  isDemo,
  messageFor,
  sendMessage,
  takeFirstMessage,
  type Insight,
  type Message,
  type Run,
} from "@/lib/api";
import { Canvas } from "./canvas";
import { Chat, type ChatMessage } from "./chat";

export function WorkspaceRoute() {
  const { id } = useParams<{ id: string }>();
  return <Workspace key={id} id={id} />;
}

function Workspace({ id }: { id: string }) {
  const [title, setTitle] = useState("");
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [run, setRun] = useState<Run | null>(null);
  // Stress tests and goals belong to the model they were worked out from.
  const [insights, setInsights] = useState<Insight[]>([]);
  const [demo, setDemo] = useState(false);
  const [loaded, setLoaded] = useState(false);
  const [loadError, setLoadError] = useState("");
  const [status, setStatus] = useState<string | null>(null); // null: not replying
  const [error, setError] = useState("");
  const [draft, setDraft] = useState("");
  const [tab, setTab] = useState<"chat" | "model">("chat");
  const abort = useRef<AbortController | null>(null);

  const send = useCallback(
    async (text: string) => {
      if (abort.current) return;
      const controller = new AbortController();
      abort.current = controller;
      const user: Message = { id: crypto.randomUUID(), role: "user", content: text };
      const reply: ChatMessage = { id: crypto.randomUUID(), role: "assistant", content: "", live: true };
      setMessages((all) => [...all, user, reply]);
      setStatus("Thinking");
      setError("");
      let started = false;
      try {
        await sendMessage(
          id,
          text,
          {
            onText: (piece) => {
              started = true;
              setStatus("");
              setMessages((all) => all.map((m) => (m.id === reply.id ? { ...m, content: m.content + piece } : m)));
            },
            onStatus: (label) => {
              started = true;
              setStatus(label);
            },
            onRun: (next) => {
              setRun(next);
              setInsights([]);
            },
            onInsight: (insight) => setInsights((shown) => [...shown.filter((s) => s.kind !== insight.kind), insight]),
          },
          controller.signal,
        );
      } catch (e) {
        if (!controller.signal.aborted) {
          setError(messageFor(e));
          if (!started && e instanceof ApiError && e.code.endsWith("_limit")) {
            // It was never saved, so give the words back.
            setMessages((all) => all.filter((m) => m.id !== user.id));
            setDraft(text);
          }
        }
      } finally {
        abort.current = null;
        setStatus(null);
        setMessages((all) => all.filter((m) => m.id !== reply.id || m.content));
      }
    },
    [id],
  );

  useEffect(() => {
    let current = true;
    const first = takeFirstMessage(id);
    if (first) queueMicrotask(() => void send(first));
    getIdea(id).then(
      (idea) => {
        if (!current && !first) return;
        setTitle(idea.title);
        if (!first) {
          // After a first message the chat on screen is already ahead of what was loaded.
          setMessages((all) => (all.length ? all : idea.messages));
          setRun((shown) => shown ?? idea.run);
        }
        setLoaded(true);
      },
      (e) => setLoadError(messageFor(e)),
    );
    isDemo().then(setDemo, () => {});
    return () => {
      current = false;
    };
  }, [id, send]);

  if (loadError) {
    return (
      <main className="m-auto space-y-3 p-6 text-center">
        <p role="alert">{loadError}</p>
        <Link href="/" className="underline">
          Back to your ideas
        </Link>
      </main>
    );
  }

  return (
    <div className="flex h-dvh flex-col">
      <header className="flex items-center gap-3 border-b border-line bg-surface px-4 py-3 text-sm">
        <Link href="/" className="font-medium">
          Hendrix
        </Link>
        <span aria-hidden className="text-muted">
          /
        </span>
        <h1 className="min-w-0 flex-1 truncate">{title}</h1>
        {demo && (
          <span className="shrink-0 rounded border border-line px-2 py-0.5 text-xs text-muted">
            Demo mode: sample numbers
          </span>
        )}
      </header>

      <div className="flex border-b border-line bg-surface text-sm lg:hidden">
        {(["chat", "model"] as const).map((name) => (
          <button
            key={name}
            type="button"
            aria-pressed={tab === name}
            onClick={() => setTab(name)}
            className="flex-1 border-b-2 border-transparent py-2 text-muted aria-pressed:border-foreground aria-pressed:text-foreground"
          >
            {name === "chat" ? "Chat" : "Model"}
          </button>
        ))}
      </div>

      <div className="grid min-h-0 flex-1 lg:grid-cols-[minmax(0,1fr)_minmax(22rem,26rem)]">
        <main className={`relative min-h-0 overflow-y-auto lg:block ${tab === "model" ? "" : "hidden"}`}>
          <Canvas run={run} insights={insights} loading={!loaded && !status} />
        </main>
        <aside
          aria-label="Chat"
          className={`min-h-0 border-line bg-surface lg:flex lg:border-l ${tab === "chat" ? "flex" : "hidden"}`}
        >
          <Chat
            messages={messages}
            status={status}
            error={error}
            draft={draft}
            onDraft={setDraft}
            onSend={send}
            onStop={() => abort.current?.abort()}
          />
        </aside>
      </div>
    </div>
  );
}
