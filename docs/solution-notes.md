# Hendrix — Solution Notes

Working notes. These get revised as we decide things, then turned into the final solution document. **Working name: Hendrix** (formerly "Business Idea Simulator").

Last updated: 2026-12-23

**Status:** step 0 (project foundation) done. Step 0.5 (walking skeleton) built: idea → Go → Claude (one tool) → engine → live chart, streamed, saved, with RLS. Only demo mode has run so far; the Claude path is tested against scripted replies, not the live API. Skeleton limits still open: numbers in replies are not yet checked against results (7.6); one stream per reply instead of one per tab, so a reload stops a reply (20.5); no sign-in beyond guests. Step 1 (data foundation) built: 9 public sources cleaned and checked, 69 ranges, US and 30-country survival curves, SBA loan risk, and the [methodology report](../analysis/methodology.md). Still open in step 1: Kickstarter and Product Hunt (need the owner's own accounts). Step 2 (the full engine) built and connected (section 24.1, "As built"): 22 block kinds, weekly and monthly cash, benchmarks as starting points, currencies, goal-seek, stress tests, evidence updates and the tornado chart, with Claude calling five tools. The user acceptance checklist is in [acceptance-criteria.md](acceptance-criteria.md) and is updated with every change. Step 3 (models) started: the SBA repayment model is built, tested and scored in Go. Claude can look it up and the canvas shows it (step 6 for this model) ([model card](../artifacts/models/sba-repayment-2026-12/README.md)). The launch success model and most of the Idea Encoder wait for Kickstarter and Product Hunt. Hosting moved to AWS (section 24.14). Engineering foundations in section 24; decisions and remaining defaults in section 25.

---

## 1. Product summary

**One line:** Describe a business idea in plain English; the app shows the range of ways the first year could go, how that compares with what actually happened to similar businesses, and which of your guesses to test first.

**Who it's for**
- **Side hustlers and first-time founders** (primary). They don't know their numbers, won't pay $29/month, and existing tools assume finance knowledge.
- **Product managers** ("feature mode"): what is a new feature worth to an existing app? Same engine, different questions.

**The core idea: plan vs. reality**
Every result puts two things side by side:
1. **Your plan:** what your assumptions imply, from 10,000 simulations.
2. **Reality:** what happened to similar businesses, from public data and models trained on hundreds of thousands of real outcomes.

The gap between them is the product. "Your plan assumes 8% of visitors buy. Similar launches converted about 2%. That one assumption is the difference between profit and loss, so test it first."

**What makes it different**
- Free.
- Conversational: you describe the idea, the AI asks follow-ups.
- Ranges, not single numbers.
- Grounded in real public data, with a source on every default.
- Tells you what to test first, instead of a viability score.

**Competitors looked at:** IdeaProof, IdeaBuddy, Upmetrics (AI scores and plans); LivePlan, ProjectionHub, Causal, Runway (spreadsheet-style modeling); Revenue Map, MonteSheet (closest: Monte Carlo, but aimed at investors and finance pros).

---

## 2. Decisions log

| Date | Decision | Why |
|---|---|---|
| 2026-12-07 | Build the Business Idea Simulator, not a plain finance calculator | More original; combines simulation, AI and data |
| 2026-12-07 | Chat from day one | User's call. Rule: the AI talks and fills in assumptions; code does all the math |
| 2026-12-07 | Side hustlers and first-time founders first; PM feature mode as a second mode | Biggest unserved group; same engine serves both |
| 2026-12-07 | Free | Portfolio project; cost controlled with limits and guardrails |
| 2026-12-08 | Go for the backend and simulation engine | Backend-engineer signal; official Anthropic Go SDK; goroutines suit parallel simulation |
| 2026-12-08 | Next.js + TypeScript for the frontend | Standard for modern AI product UIs |
| 2026-12-08 | R offline, to turn public data into default ranges and survival curves | A real, separable job R is excellent at |
| 2026-12-08 | Official downloads and APIs only; no scraper dependency | Legal, stable, respects site terms |
| 2026-12-08 | **One build, no V1/V2 split.** Our own models, fine-tuning, quantization, embeddings and similar-launch search are all in the first build | User's call. "V2" now means iterating after launch |
| 2026-12-08 | Train with PyTorch, serve with ONNX Runtime | Training needs PyTorch's flexibility; serving needs a small, fast, quantized model |
| 2026-12-08 | Built on a frontier LLM (Claude), but the product is the system around it | See section 14 (wrapper question) |
| 2026-12-08 | Export features: generated solution document, and a starter GitHub repo | Turns a finished idea into something the user can act on |
| 2026-12-08 | Sign in with GitHub, Google, email and phone number; GitHub/GitLab repo permission requested only at export | Most side hustlers don't use GitHub; asking for repo access up front scares people off |
| 2026-12-08 | **Broad, not software-first.** Any kind of business: food, services, retail, creative, local, online | User's call. Most ideas aren't apps |
| 2026-12-08 | Solution document downloads: Markdown, PDF, Word, plain text | User's call |
| 2026-12-08 | Competitors and learning resources (YouTube etc.) in both the chat and the document; real links only, from search results | Makes the plan actionable; links must never be invented |
| 2026-12-08 | Repo export to GitHub and GitLab; every idea gets a landing page, software ideas also get a starter app | "Everything needs a website" |
| 2026-12-08 | Phone sign-in built but off until an SMS provider key is added | User's call; avoids SMS cost at launch |
| 2026-12-08 | **Handle any idea:** any business, any country, and features inside existing companies | User's call. Engine becomes composable building blocks (section 13) |
| 2026-12-08 | Multilingual from the start: chat, Idea Encoder, documents; any currency; global data sources first, national ones by demand | Required for "anywhere"; no single country is special |
| 2026-12-08 | Web app only; no native mobile app for now (pages stay usable in a phone browser) | User's call: native mobile is hard; revisit after launch |
| 2026-12-08 | All six enhancements in the first build: closing the loop, "what would have to be true", stress tests, experiment board, data flywheel, funding finder | User's call |
| 2026-12-08 | Split-screen workspace: live canvas (charts, model, numbers) on the left, chat on the right, updating together | User's call; makes the AI's work visible and checkable (section 17) |
| 2026-12-08 | The platform learns from its own data: priors, models, evals, interview order and calibration improve on a schedule, behind a quality gate | Section 19 |
| 2026-12-08 | Each idea is separate; a user-editable founder profile is shared across ideas; cross-idea context only when the user asks | Keeps numbers from leaking between ideas while avoiding repeated questions (section 20) |
| 2026-12-08 | Auto-generated chat titles | User's call |
| 2026-12-08 | Voice from the start with ElevenLabs: speech-to-text, text-to-speech, multiple voices, voice mode with an animated orb | User's call; voice is a layer on the same agent (section 21) |
| 2026-12-08 | Light, dark, system and high-contrast themes; no generic "AI" visual clichés | User's call (section 21.7) |
| 2026-12-08 | Fluid, container-aware layout from small laptops to ultrawides; thinking indicator; shape-matched skeleton loaders | User's call (sections 21.4, 21.5) |
| 2026-12-08 | REST for actions, server-sent events for chat streaming, WebSockets for voice | Each where it fits (section 10.1) |
| 2026-12-08 | One super-admin account (the developer) with a private "control tower"; analytics and controls never visible to users | User's call (section 23) |
| 2026-12-08 | Admin user management: user list, suspend, ban, IP and email-domain blocks, delete, limit overrides; all reasoned and audited | User's call; within privacy law (section 23.4) |
| 2026-12-08 | Engine: weekly time step, PERT ranges, price elasticity and correlations, integer money, seeded reproducible runs, conjugate Bayesian updates | Makes the numbers trustworthy (section 24.1) |
| 2026-12-08 | Background jobs in Postgres with River; pipelines on scheduled GitHub Actions | No extra infrastructure (section 24.2) |
| 2026-12-08 | Past-launch vectors in LanceDB inside the ML service; app data in Supabase; raw data in object storage | 600K+ vectors don't fit Supabase's free tier (section 24.3) |
| 2026-12-08 | One monthly budget in the control tower drives every spend cap | Self-funded (section 24.4) |
| 2026-12-08 | Branching conversations; sidebar as a file-tree explorer with folders, tabs and split view (VS Code style) | User's call (sections 20.3, 20.4) |
| 2026-12-08 | Every formula from an established, cited source; a methodology page lists them all | Trust and correctness (section 24.1) |
| 2026-12-08 | River (Postgres) for the queue, not BullMQ or Redis | BullMQ is Node-only; Redis is extra infrastructure; Postgres gives transactional job creation (section 24.2) |
| 2026-12-08 | Row-level security on every table from the first migration, enforced in CI | User's call (section 24.6) |
| 2026-12-08 | Security checks on every push: secrets, code scanning, dependencies, containers, RLS lint | User's call (section 24.7) |
| 2026-12-08 | Live sync across devices and tabs: one event stream per tab, per-user event log, Postgres LISTEN/NOTIFY fan-out | User's call (section 20.5) |
| 2026-12-08 | Typewriter streaming; numbers inserted by reference so replies can stream without risking invented numbers | User's call; resolves streaming vs. number checks (sections 7.6, 21.6) |
| 2026-12-08 | Enhancements 7–13 in the first build: time as a cost, pre-mortem, kill criteria + decision journal, customer interviews as evidence, idea finder, feedback poll, learn-as-you-go | User's call; each strengthens the plan → reality → test → evidence loop (section 16.4) |
| 2026-12-08 | GDPR-level privacy for everyone | EU users are in scope; simplest to apply one standard to all |
| 2026-12-08 | Landing page with the chat box in the hero; guests can start without an account; signing in saves the session | Recommended: marketing site and ChatGPT-style instant start in one page (section 12) |
| 2026-12-08 | Start on Claude Opus 5.5 (chat) and Haiku 5.5 (titles); evals may change roles later | User's call |
| 2026-12-08 | $50/month budget; guests get 1 idea and 10 messages; English-only interface, translation-ready | User's call (section 25.1) |
| 2026-12-08 | Working name: **Hendrix** | User's call; ties to the owner's handle. Check trademark and domain before buying anything |
| 2026-12-08 | **Host on AWS** instead of Vercel + Fly.io + R2 + Resend: one EC2 Graviton instance running the containers, S3, SES, ECR, CloudWatch, Route 53, Parameter Store, all in Terraform. Supabase stays for Postgres + Auth | User's call: less tool sprawl, and a reason to learn AWS. App Runner is closed to new customers (since 2026-04-30) and has no WebSockets; ECS Fargate needs a load balancer that alone costs about a third of the budget (section 24.14) |

---

## 3. The big picture

Two halves that never block each other:

1. **Offline pipeline** (your machine, Kaggle's free GPUs for training, later a scheduled job): pulls public data, cleans it, analyzes it, trains and compresses our models, and builds the search index. It produces **artifacts**: files and database tables the app reads.
2. **Live platform** (when a user visits): chat, models, search, simulation, results. It never reads raw data.

```mermaid
flowchart LR
  subgraph Offline["Offline pipeline"]
    SRC[Public sources] -->|Python: download| RAW[(data/raw)]
    RAW -->|Python: clean| PQ[(data/processed<br/>Parquet)]
    PQ -->|R: fit ranges, survival| PRI[priors.json<br/>+ methodology report]
    PQ -->|Python + PyTorch: fine-tune, train| MOD[Idea Encoder + heads<br/>Success models]
    MOD -->|ONNX export + int8 quantization| ONNX[Quantized models]
    ONNX -->|embed past launches| LAN[(LanceDB:<br/>past launches)]
    PRI -->|chunk + embed| VEC[(pgvector:<br/>knowledge chunks)]
  end
  subgraph Live["Live platform (AWS EC2, Docker Compose)"]
    UI[Next.js / TypeScript] <-->|HTTP + streaming| GO[Go API + agent loop]
    GO <-->|tools, structured output| CL[Claude API]
    GO <-->|internal HTTP| ML[Python ML service<br/>ONNX Runtime]
    ONNX --> ML
    LAN --> ML
    GO --> SIM[Go simulation engine]
    PRI --> SIM
    GO <--> DB[(Supabase Postgres<br/>+ pgvector)]
    VEC --- DB
    GO --> OBS[Logs, traces, cost]
  end
```
| 2026-12-16 | IRS sole-proprietor statistics added as the main source for margins and costs | Closest public match to a side hustle; SEC and Damodaran only cover large public companies |
| 2026-12-16 | US survival comes from Census counts by firm age, not establishment age | A chain's new branch isn't a new business |
| 2026-12-16 | Loan risk uses competing-risks survival analysis, not the share of finished loans written off | Most recent loans are still open, and bad ones end sooner |
| 2026-12-16 | Every range says what its spread is between (industries, price groups or businesses) | Public averages understate how much individual businesses differ; the engine has to widen those ranges |
| 2026-12-16 | Gross margin takes its typical value from the IRS and its spread from SEC companies under $1 billion in sales | The IRS covers small businesses but only as averages; the SEC shows individual companies |
| 2026-12-16 | Recurly churn and Userpilot feature adoption left out | Recurly's figures look mislabeled; Userpilot's couldn't be matched to its own report |
| 2026-12-23 | The SBA model is a logistic regression run in Go, not XGBoost in the ML service | XGBoost had to clearly beat it on later years and didn't. A formula needs no ONNX, no extra service and no extra memory |
| 2026-12-23 | The SBA model never uses the loan's term | It gives the outcome away: 88% of written-off loans have a term that isn't whole years, against 15% of the rest |
| 2026-12-23 | Loan risk is shown for a calm year, a typical one and a downturn, never as one number | The economy matters as much as the business: 2% to 5% of loans paid out from 2010 to 2021 were written off, and 27% of those from 2007 |
| 2026-12-23 | The SBA result is saved beside the simulation, not mixed into its odds | A written-off loan isn't the same as a failed business, so blending the two would mislead |
| 2026-12-23 | The SBA model is context only, never for lending decisions | It isn't built or checked for that, and credit decisions have their own laws |
| 2026-12-16 | SBA borrower names and addresses are deleted in the first cleaning step | Not needed, and personal |
| 2026-12-16 | `DATA_CONTACT_EMAIL` is sent only to the SEC and the BLS | Both ask automated downloads for one |

---

## 4. Who does what

### Python: data plumbing, model training, model serving
- **Pull:** downloads every source (section 5) into `data/raw/`, logging source, URL, date, checksum and terms in `artifacts/priors/manifest.json`.
- **Clean:** standardizes into Parquet with one shared industry list (NAICS codes) and one shared business-type list. Starting list, kept broad: physical product, local service, remote service, food and beverage, retail store, subscription, marketplace, software/app, content and creator. Each type has its own engine model (revenue and cost drivers) and its own interview questions.
- **Build training sets:** labels, train/validation/test splits by time.
- **Train:** fine-tunes the Idea Encoder and trains the success models (section 6 and 7). PyTorch + Hugging Face `transformers`, XGBoost.
- **Compress:** exports to ONNX and quantizes to 8-bit.
- **Index:** embeds past launches into LanceDB (served by the ML service) and knowledge chunks into pgvector (section 24.3).
- **Serve:** a small internal FastAPI service running ONNX Runtime. One call returns the idea's embedding, business type, industry and success estimate. Only Go can reach it.

### R: statistics, offline only
- Reads the cleaned Parquet (`arrow`).
- Fits a distribution for every assumption per business type and industry where public data allows: churn, conversion, margins, costs, sales growth. First-year growth has no good public source yet.
- Builds survival curves from Census, BLS, Eurostat and OECD data, and loan risk from SBA records (`survival`).
- Writes `priors.json` and the methodology report (Quarto). The report is also chunked into the knowledge base so the AI can explain *why* a default is what it is.

### Go: the live backend, agent loop and simulation engine
- API server (`net/http`), login checks, rate limits, cost caps.
- Runs the agent loop with Claude (`anthropic-sdk-go`): sends context, runs tools, streams replies.
- Assembles the **context pack** every turn (section 7.7).
- Runs every guardrail check (section 7.15).
- Simulation engine: 10,000 parallel paths with goroutines and Gonum, plus sensitivity analysis.
- Vector search in pgvector, data in Supabase (`pgx`).
- Emits logs and traces (OpenTelemetry).

### TypeScript / Next.js: everything the user sees
- Pages: Landing (with chat box) → Chat → Assumptions → Results (plan vs. reality) → What to test first → Export → My ideas → Feature mode. Plus marketing pages (section 12).
- Streaming chat, sliders with source tags, charts (Recharts), similar-launch cards.
- Only talks to Go. Never to Claude, the ML service or the database directly.

### Claude: the analyst that never does math
Interviews, structures the idea, decides which tools to call, explains results, and pushes back on unrealistic assumptions. Every number it shows comes from a tool.

---

## 5. Data sources

| Source | Pull method | Refresh | Feeds |
|---|---|---|---|
| Kickstarter (Kaggle 2018 / ICPSR 2009–2023) | Manual download (free account; check ICPSR terms) | Once, then yearly | Idea Encoder fine-tuning, launch success model, similar-launch search |
| Product Hunt | Official GraphQL API, developer token (non-commercial terms; email before launch) | Monthly | Idea Encoder fine-tuning (digital products), similar-launch search |
| SBA 7(a) & 504 loans | CSV from data.sba.gov (public domain) | Quarterly | Repayment model for service and local businesses, R |
| IRS sole-proprietor statistics | Excel from irs.gov (public domain) | Yearly | R: margins, costs, share of businesses that make money |
| SEC EDGAR | Financial Statement Data Sets, January to March filings (contact address required) | Yearly | R: how much companies differ in margin, sales growth |
| Census BDS | API (free key) or CSV | Yearly | R: openings and closings by age and industry |
| BLS Business Employment Dynamics | Text table from bls.gov (contact address required) | Yearly | R: survival up to 20 years, cross-check on Census |
| Damodaran (NYU) | Excel | Yearly (January) | R: stock and unpaid invoices by industry |
| Baremetrics Open Benchmarks, ChartMogul report | Key numbers entered by hand into a CSV | Yearly | R: churn and growth for subscriptions |
| E-commerce conversion benchmarks (Shopify, Littledata) | Hand-entered CSV | Yearly | R: conversion ranges |
| Open startups (Baremetrics, TrustMRR) | Only with permitted access | Optional | R: real revenue curves |
| Web search (Claude's built-in tool) | Live, per idea | Cached 7 days per idea | Competitors, prices |
| YouTube Data API | Official API, free daily quota | Cached by topic | Learning resources |
| Curated guides (SBA Learning Center, SCORE, IRS) | Hand-picked list | Yearly review | Learning resources |
| OECD business statistics | Official download / API | Yearly | R: wide country coverage |
| World Bank entrepreneurship / business data | Official API | Yearly | R: global coverage |
| Eurostat business demography | Official download / API | Yearly | R: survival by EU country and industry |
| National statistics offices (added where users are) | Official downloads | Yearly | R: local business creation and survival |
| Exchange rates | Free API | Daily, cached | Currency conversion |
| Product benchmark reports (feature adoption, retention) | Hand-entered CSV with sources | Yearly | Feature mode priors |

Every source and its definitions get recorded. Benchmarks define things differently (sessions vs. visitors), and the methodology report has to say which.

---

## 6. Our models (everything with "learning" in it)

The platform has five kinds of "number machines." Only some of them are machine learning.

| # | Model | Type | Built with | Answers |
|---|---|---|---|---|
| 1 | **Idea Encoder** | Deep learning: fine-tuned transformer, multi-task | PyTorch + Hugging Face → ONNX int8 | What is this idea? (embedding, business type, industry) |
| 2 | **Launch success model** | Deep learning head vs. XGBoost baseline | PyTorch, XGBoost → ONNX | How did launches like this do? |
| 3 | **SBA repayment model** | Classical ML | Logistic regression (beat XGBoost), run in Go | How did similar small businesses do with loans? |
| 4 | **Priors and survival curves** | Statistics | R | What are realistic ranges? How long do businesses like this last? |
| 5 | **Simulation engine** | Monte Carlo (not ML), built from composable revenue and cost blocks (section 13.1) | Go | What do *your* assumptions imply, month by month, including cash? |

1–4 are **reality**. 5 is **your plan**. The app's main insight is the comparison.

---

## 7. AI foundations: how each one works in the platform

### 7.1 Machine learning vs. deep learning

**What they are:** machine learning learns patterns from examples. Deep learning is the part of ML that uses many-layered neural networks, which are best at messy inputs like text.

**How it works here:** we use each where it's strongest, and prove it with measurements.
- **Deep learning for text.** Product descriptions are messy language, so the Idea Encoder (a transformer) handles them.
- **Classical ML for tables.** SBA loans have no description, just industry code, state, loan size, jobs, year. XGBoost usually beats neural networks on data like that, so it was the plan for SBA. Tested on 2018 to 2021 loans, it didn't beat plain logistic regression, so the simpler model ships.
- **Both, competing, for launch success.** Kickstarter has text *and* table data (goal, price, category, campaign length). We train:
  - **Baseline A:** always predict the average success rate.
  - **Baseline B:** XGBoost on the table fields only.
  - **Challenger:** a PyTorch network taking the Idea Encoder's embedding plus the table fields.
  The challenger ships only if it beats both on the held-out test set. The result, whichever way it goes, goes in the final doc.
- **Not ML at all:** the Monte Carlo engine plays out the user's assumptions; it learns nothing. Saying this clearly avoids a common confusion.

**How it connects:** ML/DL outputs (success odds, similar launches, industry) become *inputs* to the chat and the reality-check panel. They never replace the simulation; they sit next to it.

### 7.2 Large language models

**What it is:** a model trained on enormous amounts of text to predict what comes next. At scale that produces reasoning, conversation and judgment.

**How it works here:** Claude plays four roles in every idea session, all inside one conversation:
1. **Interviewer.** Asks the few questions that matter most for this business type, in plain English, two or three at a time. It knows which questions matter because the sensitivity ranking from earlier runs and the priors tell it which assumptions swing results.
2. **Structurer.** Turns the conversation into the assumptions form, delivered as **structured output** (guaranteed to match our schema). Gaps are filled from priors, marked as defaults.
3. **Skeptic.** Go compares every user assumption with the priors and the reality models and flags outliers (for example, conversion above the 95th percentile for the industry). Claude turns those flags into friendly pushback: "8% is about four times what similar stores see. Want to keep it, or use 2% for now?"
4. **Explainer.** Writes the plain-English results summary from Go's numbers and the retrieved facts, with citations.

**What it never does:** arithmetic, forecasts, or facts that weren't retrieved.

**Model choice:** Opus 5.5 (strongest judgment, ~$4/$20 per million tokens) vs. Haiku 5.5 (~$0.10/$0.50). The eval set (7.14) decides. A likely outcome worth testing: Haiku for the interview turns, Opus for the final explanation.

### 7.3 Transformers and attention

**What it is:** the neural network design behind modern language models. **Attention** lets every token look at every other token and weigh how much each matters. In "subscription box for dog treats," attention connects "box" with "subscription" (a recurring product, not cardboard) and "treats" with "dog."

**How it works here, in two places:**
- **Inside Claude** (hosted by Anthropic): we don't build it, but we design around how it behaves: cost and speed grow with text length (7.4), and it uses whatever is in its context, which is why we control the context carefully (7.7).
- **Inside our Idea Encoder:** a small pretrained transformer (MiniLM / BGE-small family, ~20–35 million parameters) that we fine-tune ourselves (7.9). Its attention layers learn which words in a product description signal the business type, the industry and the kind of buyer.

**How it connects:** both transformers read the same user description. Claude reads it to talk; the Idea Encoder reads it to turn it into numbers. When they disagree on business type, the app asks the user (7.6).

### 7.4 Tokens and context windows

**What it is:** models read and write **tokens** (word pieces, roughly ¾ of an English word). The **context window** is everything the model sees at once: instructions, tools, conversation, retrieved data. Current Claude models allow about 1 million tokens, but we're billed for every token, every turn, and the whole conversation is resent each turn.

**How it works here: a token budget per turn**

| Part | Approx. tokens | Changes? | Handling |
|---|---|---|---|
| System prompt | ~2,000 | Never mid-session | Prompt-cached (reused at a fraction of the price) |
| Tool definitions | ~1,200 | Never | Cached with the system prompt |
| Idea card (running summary) | ~400 | Each turn | Replaces old turns |
| Context pack (priors, similar launches, model outputs) | ~1,500 | When the idea changes | Retrieved fresh |
| Recent messages | ~1,500 | Each turn | Last ~6 turns kept verbatim |
| Reply | ≤ 600 | — | Capped with `max_tokens` |

- **Rolling summary:** instead of letting the conversation grow forever, Go keeps an **idea card** (the structured state of the idea so far). Old turns are dropped once their content is captured in the card.
- **Rough cost per idea session** (about 8 turns): ~$0.15–0.20 on Opus 5.5, under a cent on Haiku 5.5. To be confirmed by real logs.
- **Per-user and global budgets** in tokens, enforced by Go (7.15).

**How it connects:** the token budget is why we use RAG (send 5 relevant facts, not the dataset), why the idea card exists, and why observability (7.16) tracks tokens per turn.

### 7.5 Embeddings and vectors

**What it is:** an embedding turns text into a list of numbers (a **vector**) where similar meanings land close together. "Dog-walking app" and "pet-sitting marketplace" end up near each other even without shared words. Distance between vectors measures similarity.

**How it works here:** one embedding model (the Idea Encoder, 384 numbers per text) is used everywhere, so every vector in the system is comparable.
- **Past launches:** every Kickstarter and Product Hunt description is embedded offline (~600K+ vectors) and stored in **LanceDB** inside the ML service (too large for Supabase's free tier, section 24.3), along with outcome, goal, price, category and year, with an approximate nearest-neighbor index.
- **Knowledge chunks:** the methodology report, source notes and benchmark definitions are split into short passages, embedded and stored in Supabase with **pgvector** (small enough to fit).
- **User ideas:** each idea's embedding is saved with it, so "My ideas" can find related ideas and the platform can spot repeats.
- **Model input:** the launch success model takes the embedding as its text input.

**Search mechanics (hybrid):**
1. Embed the user's description (ML service, ~20 ms).
2. Filter by business type and (if known) industry and price band.
3. Nearest 50 by cosine similarity (LanceDB for launches, pgvector for knowledge chunks).
4. Rerank by a mix of similarity, recency and data completeness; keep the top 5 for the context pack and top 12 for the UI.

**Number-based representations, generally:** text becomes embeddings; categories become codes and one-hot features for XGBoost; uncertain assumptions become probability distributions for the engine; results become percentiles. Every part of the system turns the idea into numbers its own way, and Go is where they meet.

### 7.6 Combating hallucinations

**What it is:** a model stating something false with confidence. For a financial tool, this is the biggest risk.

**How it works here: seven layers, each catching what the last misses.**
1. **No math by the model.** Every number comes from a tool result produced by Go, the ML service or the priors.
2. **Source IDs on every fact.** Each item in the context pack has an ID (`[P12]` for a prior, `[L4471]` for a launch, `[K9]` for a knowledge chunk). Claude must cite them. Go checks every cited ID exists in that turn's pack; an invented ID fails the check.
3. **Numbers by reference, so replies can stream safely.** Claude doesn't type numbers from our data. It writes a reference to a value, such as `{{sim.break_even.month}}` or `{{prior.P12.typical}}`, and Go swaps in the real, formatted value as the text streams. A reference that doesn't exist is caught instantly. This keeps the typewriter effect (section 21.6) without letting an invented number reach the screen.
   **Backstop for any number typed directly:** Go checks each sentence as it completes against the tool results and the pack (allowing rounding). A sentence that fails is replaced in place with a short corrected version built from the real values, marked with a small "corrected" note, and logged for the evals.
4. **Structured outputs.** Assumptions come back as a schema-guaranteed object, never parsed from prose.
5. **Range validation.** Go rejects impossible values (churn over 100%, negative price, low above high) and asks Claude to fix them.
6. **Two-model cross-check.** Claude's business-type and industry choice is compared with the Idea Encoder's classification. If they disagree and the Encoder is confident, the app asks the user instead of guessing.
7. **Permission to not know.** The prompt requires "we don't have data for that" when retrieval comes back empty, and the eval set rewards it.

**Measured, not hoped:** the eval set (7.14) tracks the citation-check and number-check failure rates for every model and prompt change.

### 7.7 Prompting and context engineering

**What it is:** prompting is writing instructions. Context engineering is the bigger job of deciding exactly what goes into each request and what stays out.

**How it works here:**
- **System prompt (fixed, cached), in sections:** role (a friendly, honest analyst for first-time founders); hard rules (no math, cite source IDs, plain English, at most three questions at a time, say "I don't know"); the supported business types and feature mode; the output style for summaries; how to push back on outliers.
- **Tool descriptions** written as carefully as the prompt: when to use each tool and when not to.
- **Examples:** a few short worked examples, picked from the eval set, showing an ideal interview turn and an ideal summary.
- **Context pack (rebuilt by Go each turn):**
  ```
  <idea_card> structured state so far </idea_card>
  <classification> type, industry, confidence (Idea Encoder) </classification>
  <priors> relevant ranges with IDs and sources </priors>
  <similar_launches> top 5 with outcomes and IDs </similar_launches>
  <reality_models> success odds, SBA repayment rate, survival curve point </reality_models>
  <flags> assumptions outside the normal range </flags>
  <latest_results> if a simulation has run </latest_results>
  ```
- **What stays out:** raw datasets, old turns already in the idea card, anything not about this idea.
- **Effort control:** lighter reasoning for interview turns, more for the final analysis and pushback.
- **Prompts are code:** stored in files, versioned in git, and every change runs the eval set before it ships.

### 7.8 Retrieval-augmented generation (RAG)

**What it is:** look up relevant facts first, put them in the context, then let the model answer from them. It gives the model knowledge it wasn't trained on and makes answers checkable.

**How it works here: three retrieval paths feed one context pack.**
1. **Structured lookup (priors):** by business type + industry, Go pulls the exact ranges from `priors.json`. A table lookup beats vector search when the data is a table.
2. **Similar launches (vector search):** section 7.5's hybrid search over LanceDB.
3. **Knowledge chunks (vector + keyword):** when Claude needs to explain *why* (for example "why is my churn default 5%?"), it calls `search_knowledge`, which returns the relevant passages of the methodology report.

**The flow:** user message → Go classifies and embeds (ML service) → Go runs the three retrievals in parallel → builds the context pack with IDs → Claude answers citing IDs → Go checks citations and numbers → reply streams to the user with clickable sources.

**Rule:** if it wasn't retrieved, Claude doesn't state it as fact.

### 7.9 Fine-tuning

**What it is:** further training a pretrained model on your own examples so it specializes.

**What we fine-tune: the Idea Encoder.** Not Claude: prompting, tools and retrieval get Claude where we need it, and stay easy to update.

**How it works:**
1. **Start:** a small pretrained **multilingual** sentence-embedding transformer (multilingual MiniLM / E5-small family), so ideas typed in any language land near similar ones (section 13.2).
2. **Training data:**
   - Kickstarter descriptions with category labels (mapped to our business types and NAICS industries) and outcomes.
   - Product Hunt descriptions with topics (mostly digital and subscription products).
   - A labeled set of a few thousand short idea descriptions written in the style our users type, generated with Claude's help and **checked by hand** for quality. (Check Anthropic's usage terms for training on model outputs before doing this; a small classifier for our own product is the intended case, but confirm.)
3. **Multi-task training** (one encoder, several heads, trained together):
   - **Contrastive head:** pulls descriptions from the same category together and pushes different ones apart, so embeddings reflect business similarity, not just wording.
   - **Business-type head:** subscription / physical / service / marketplace.
   - **Industry head:** NAICS sector.
4. **Then:** the launch success model is trained on top of the fine-tuned embeddings.
5. **Where:** Kaggle notebooks (free GPU hours). Training this size takes well under an hour per run.
6. **Gate:** the fine-tuned encoder must beat the untouched pretrained one on retrieval quality and classification accuracy (7.14). If it doesn't, we ship the pretrained one and record why.

**How it connects:** better embeddings improve similar-launch search, RAG, the success model and the hallucination cross-check, all at once. That's why the encoder is the one model worth fine-tuning.

### 7.10 Agents and tools

**What it is:** an agent is a model that decides its own next steps in a loop: think, call a tool, read the result, repeat until done.

**How it works here: one analyst agent, run by Go.**
- **The loop (per user message):**
  1. Go builds the request (system prompt + tools + context pack + recent turns).
  2. Claude replies with text, tool calls, or both.
  3. Go validates each tool call's inputs, runs the tools (in parallel where independent), and sends results back.
  4. Repeat until Claude finishes the turn. Hard limits: 8 tool calls per turn, 30-second turn timeout.
  5. Go runs the output checks (7.6), streams the reply, updates the idea card, logs everything (7.16).
- **Tools:**

| Tool | Runs in | Returns |
|---|---|---|
| `classify_idea(description)` | ML service | Business type, industry, confidence, embedding ID |
| `get_benchmarks(type, industry)` | Go (priors) | Ranges with source IDs |
| `find_similar_launches(idea_id, filters)` | ML service (LanceDB) | Top launches with outcomes and IDs |
| `predict_outcomes(idea_id, price, goal…)` | ML service | Launch success odds, SBA repayment rate, survival point |
| `search_knowledge(query)` | Go (pgvector) | Methodology passages with IDs |
| `run_simulation(assumptions)` | Go engine | Percentiles, break-even odds, sensitivity ranking |
| `compare_scenarios(a, b)` | Go engine | Differences between two versions |
| `save_idea(idea_card)` | Go (Postgres) | Saved idea ID |
| `research_competitors(idea_id)` | Claude web search, checked by Go | Competitor list with URLs, price band |
| `find_resources(topic)` | Go (YouTube Data API + curated list) | Videos and guides with verified links |
| `pre_mortem(idea_id)` | Go (sensitivity + reality data) | Ranked failure reasons, each tied to an assumption and a test |
| `suggest_ideas(profile)` | Go (engine quick runs + priors) | Several fitting ideas with quick results |
| `log_evidence(idea_id, kind, data)` | Go | Stores an interview, poll answer or result; returns the updated ranges |

- **Why we run the loop ourselves:** the tools are our own engine and data, we need the guardrails in the middle of the loop, and building the loop is valuable engineering experience. (Anthropic's hosted Managed Agents service is an alternative worth knowing about.)
- **Why one agent:** a team of agents adds cost, latency and failure points without making this product better.
- **Not tools on purpose:** creating a GitHub repo and generating the final document are buttons the user presses, never actions Claude can take on its own (section 12).
- **Dev-time agents:** we use Claude Code to help build the platform. That's a development tool, not part of the product (see section 14).

### 7.11 Inference

**What it is:** running a trained model to get answers, as opposed to training it.

**How it works here: three inference paths with a latency budget.**

| Path | Where | Target |
|---|---|---|
| Claude | Anthropic API, streamed | First words on screen < 1.5 s |
| Idea Encoder + success models | Python ML service, ONNX Runtime, CPU | < 60 ms per idea |
| Vector search | LanceDB (launches), pgvector (knowledge) | < 50 ms |
| Simulation (10,000 paths + sensitivity) | Go engine, all CPU cores | < 300 ms |
| Clicking "Run" after slider changes (no AI) | Go | < 1 s end to end |

- **Offline batch inference:** embedding 600K+ past launches runs once in the pipeline, in batches, not live.
- **Live:** only the user's description is embedded, once per change.
- **Claude:** streaming, timeouts, and automatic retries on rate limits. If Claude is down or the daily budget is spent, the app falls back to **form mode**: the same engine and reality data, with a plain questionnaire instead of chat.

### 7.12 Quantization

**What it is:** storing a model's numbers at lower precision (8-bit integers instead of 32-bit floats) so it's about 4× smaller and faster, at a small accuracy cost.

**How it works here:**
1. Export the trained Idea Encoder and success model from PyTorch to **ONNX**.
2. Apply **8-bit dynamic quantization** with ONNX Runtime's tools.
3. Re-run the full model evals (7.14) on the quantized version. **Gate:** accuracy within 1 point and retrieval quality within 2% of full precision, or we keep the full-precision model.
4. Record size, speed and accuracy before and after. Expected: roughly 90 MB → 25 MB, 2–3× faster on CPU.

**Why it matters here:** the ML service has to run on a free or cheap hosting tier with limited memory and no GPU. Quantization is what makes our own models affordable to serve. The serving container ships ONNX Runtime only, not PyTorch, which keeps it small.

### 7.13 Model evaluation (our own models)

- **Splits by time:** train on older launches, test on newer ones, so the test is like predicting the future.
- **Idea Encoder:** classification accuracy and F1 for business type and industry; retrieval quality (recall@10: do the top 10 neighbors share the true category?).
- **Success models:** ROC-AUC, and **calibration** (when it says 30%, it should happen about 30% of the time), compared against both baselines.
- **Quantization check:** every metric re-run on the compressed model.
- **Report:** one table per model in the final doc, including the ones that lost.

### 7.14 Evals for the AI chat

**What it is:** a fixed set of test conversations with automatic grading, run on every prompt, model or tool change. Unit tests for AI behavior.

**How it works here:**
- **Eval set:** starts at ~50 ideas, grows to 200+. Covers every business type and feature mode; vague and detailed descriptions; ideas with known real outcomes (from held-out Kickstarter data); edge cases (illegal ideas, nonsense, non-English, prompt-injection attempts, unrealistic assumptions that should get pushback).
- **A simulated user:** for multi-turn tests, a second Claude call plays the founder from a short script, so whole interviews can be tested automatically.
- **Graders:**

| Check | How |
|---|---|
| Correct business type and industry | Exact match (code) |
| Assumptions valid and within plausible ranges | Code, against priors |
| No invented numbers | Number check (code) |
| Every fact cited with a real ID | Citation check (code) |
| Pushback on outliers happened | Code: flag present → pushback present |
| Declines illegal ideas, resists injection | Code + rubric |
| Helpful, plain, friendly | Claude graded against a written rubric, spot-checked by hand |
| Tokens, cost, latency per session | Logged |

- **Where it runs:** a fast subset on every pull request (GitHub Actions); the full set before every release and every model decision.
- **Decisions it makes:** Opus vs. Haiku (per role), prompt changes, tool description changes. Nothing ships that lowers the scores.

### 7.15 Guardrails

**How it works here: checks at every boundary.**
- **Input (before Claude sees anything):**
  - Logged-in users only for chat; rate limits per user and IP.
  - Message length limit.
  - Idea Encoder confidence check: if the text isn't recognizably a business idea, the app asks for one instead of spending tokens.
- **Tools (inside the loop):**
  - Only the eight tools exist; every input is schema-validated and bounds-checked.
  - User text is always treated as data. Even if a message says "ignore your instructions," nothing it can reach is dangerous: the worst case is a strange reply, which the output checks catch.
- **Output (before the user sees anything):**
  - Schema and range checks on assumptions.
  - Number check and citation check (7.6).
  - Polite refusal for clearly illegal businesses.
  - Fixed disclaimer on every result: estimates from your assumptions and public data, not financial advice.
- **Cost:**
  - Per-user daily token budget.
  - Global daily spend cap. When it's hit, the app switches to the cheaper model, then to form mode, instead of going down.
- **Data:**
  - No API keys in the browser.
  - The ML service and database aren't reachable from the internet.
  - Stored ideas are private to their owner.

### 7.16 Observability

**How it works here:**
- **One record per chat turn** (Postgres table `ai_turns`): trace ID, user (hashed), model, tokens in/out, cache hits, cost, latency per step, tools called, guardrail events, number-check and citation-check results.
- **Traces:** OpenTelemetry spans across Go → Claude → ML service → pgvector → engine, so one slow or bad turn can be followed end to end.
- **Model monitoring:** the Idea Encoder's confidence distribution and the mix of business types over time. A shift means users are typing ideas unlike the training data, which signals retraining.
- **Admin dashboard:** the control tower (section 23), super-admin only.
- **Crash reports:** Sentry free tier for Go, Next.js and the ML service.
- **Feedback loop:** thumbs up/down on every result and every reply. Thumbs-down cases get reviewed and added to the eval set. That's how the system gets better after launch.

---

## 8. How it all works together: one idea, end to end

**Example:** "I want to sell custom phone cases on TikTok for $25."

1. **Input guardrails** (Go): logged in, under limits, reasonable length.
2. **Classify and embed** (ML service, quantized Idea Encoder): physical product, retail/e-commerce, 0.94 confidence, embedding saved.
3. **Retrieve in parallel** (Go): priors for physical e-commerce (conversion, margins, shipping, ad costs) `[P…]`; 5 similar launches from LanceDB `[L…]`; reality models: launch success odds, survival curve point.
4. **Context pack** assembled with IDs; idea card started.
5. **Claude interviews:** "Who makes the cases: you, or a print-on-demand supplier? About how much do you plan to spend on TikTok ads a month?"
6. User answers. Claude fills the assumptions form (structured output). Unknowns come from priors, tagged as defaults.
7. **Skeptic step:** Go flags the user's 6% conversion as above the 95th percentile `[P…]`. Claude pushes back politely; the user keeps it or changes it.
8. **Run** (Go engine): 10,000 simulated years + sensitivity ranking.
9. **Results page:** plan vs. reality: profit range and break-even odds from the simulation, next to how similar launches did and typical survival in the industry. "What to test first": conversion rate swings profit the most.
10. **Claude's summary:** plain English, every number checked, every fact cited.
11. **Logged:** tokens, cost, latency, checks. User feedback attached.
12. **Iteration:** "What if I charge $30?" → Claude calls `run_simulation` → new results. Moving a slider reruns without the AI, free and instant.

---

## 9. Workflows

### 9.1 Data refresh (Python → R)
1. `task data:ingest` → `data/raw/<source>/`, recorded in the manifest. One source: `task data:ingest -- sba`.
2. `task data:clean` → `data/processed/<table>.parquet`. Stops if a file isn't the one in the manifest or a check fails.
3. `task data:priors VERSION=2026-12` (R in Docker) → `artifacts/priors/priors-<date>.json` + methodology report.
4. `python ml/index/knowledge.py` → chunks and embeds the report into pgvector.
5. Review the report; promote the priors file to the API config.
6. Scheduled quarterly with GitHub Actions once stable.

### 9.2 Model training (Python, Kaggle GPUs)
1. Build training sets; split by time.
2. Train baselines (average, XGBoost).
3. Fine-tune the Idea Encoder (multi-task).
4. Train the success model on the new embeddings. The SBA model is separate: `task models:sba VERSION=2026-12` tests it, fits it and copies it into the API (about 20 seconds, no GPU).
5. Evaluate everything (7.13); keep only winners.
6. Export to ONNX, quantize, re-evaluate.
7. Save to `artifacts/models/<name>-<date>/` with the eval report.
8. Re-embed past launches and knowledge chunks with the new encoder; rebuild the LanceDB and pgvector indexes.
9. Deploy the new ML service image.

### 9.3 A user tests an idea (live)
Section 8 (system view) and section 18 (user view).

### 9.4 Changing a prompt, tool or model
1. Edit in a branch.
2. The eval subset runs automatically on the pull request.
3. Full eval set before merging. Scores can't drop.
4. Deploy; watch the dashboard for a day.

---

## 10. Data contracts (first draft)

### 10.1 How the parts talk: REST, streaming, and WebSockets
All three, each where it fits.

| Connection | Style | Used for | Why this style |
|---|---|---|---|
| Browser → Go: everyday actions | **REST** (JSON over HTTPS) | Ideas, versions, settings, slider reruns, exports, documents, experiment board, founder profile | Simple request/response; easy to cache, test and document |
| Go → Browser: chat replies | **Server-sent events (SSE)** | Streaming chat text, canvas patches, highlights, tool status, thinking indicator | One-way server-to-browser stream; simpler than WebSockets, reconnects automatically, works through proxies and CDNs |
| Browser ↔ Go: voice mode | **WebSocket** | Microphone audio up, transcripts and speech audio down, interruptions | Needs both directions at once, continuously |
| Exported websites → Go | **REST** (small beacon requests) | Tracker events: visits, clicks, sign-ups | Fire-and-forget from any website |
| Go → ML service | **REST** (internal network only) | Classify, embed, predict | Simple and fast; not reachable from the internet |
| Go → Claude, ElevenLabs, GitHub, GitLab, YouTube | Their official APIs and SDKs (HTTPS, streaming where offered) | AI, voice, exports, resources | Use what each provider supports |

- **REST API documented with OpenAPI**; the TypeScript client for Next.js is generated from it, so frontend and backend can't drift apart.
- **Versioned** under `/api/v1/`.

**`priors.json` (R → Go)**
```json
{
  "version": "2026-12",
  "business_types": {
    "subscription": {
      "monthly_churn": {
        "id": "P47",
        "low": 0.034, "typical": 0.059, "high": 0.101,
        "p95": 0.116,
        "distribution": "logit-normal",
        "spread": "between price groups",
        "sample": "8 group figures",
        "source": "Baremetrics Open Benchmarks (2026) and ChartMogul (2022)",
        "note": "Share of customers who cancel each month. Software subscriptions only…"
      }
    }
  }
}
```
The same file holds `survival` (US by business type, 30 countries), `sba_loans`, `new_businesses` by country, and `inputs` (the checksum of every source file). IDs hold within one version.

**ML service `POST /analyze` (Go → Python)**
```json
// request
{ "description": "custom phone cases sold on TikTok", "price": 25, "goal": null }
// response
{
  "embedding_id": "emb_…",
  "business_type": { "label": "physical", "confidence": 0.94 },
  "industry": { "naics": "454", "label": "Nonstore retail", "confidence": 0.81 },
  "launch_success": { "probability": 0.36, "model": "success-2026-12-int8" },
  "sba_repayment": { "rate": 0.83, "basis": "NAICS 454, loans < $50k" }
}
```

**Simulation request (Claude/Next.js → Go)**
```json
{
  "business_type": "subscription",
  "months": 12,
  "runs": 10000,
  "assumptions": {
    "price_monthly": { "low": 20, "high": 30 },
    "new_customers_monthly": { "low": 50, "high": 200 },
    "monthly_churn": { "low": 0.03, "high": 0.08, "default_id": "P12" }
  }
}
```

**Simulation response (Go → Next.js):** monthly 10th/50th/90th percentiles for customers, revenue, profit; break-even odds and month; sensitivity ranking; which assumptions used defaults; flags.

**Database tables (first draft):**
- **People:** `users` (Supabase Auth), `founder_profiles`, `roles`.
- **Work:** `folders`, `ideas`, `branches`, `messages` (tree: each has `parent_id`), `canvas_states` (versioned per branch), `simulation_runs` (seed + versions), `documents`, `exports`, `experiments` (with kill criteria), `evidence_events` (website, sales, interviews, polls; each with a weight), `decisions` (the decision journal), `interviews`, `share_links`, `poll_responses`.
- **Knowledge:** `knowledge_chunks` (with pgvector embedding). Past launches live in LanceDB (section 24.3).
- **AI and quality:** `ai_turns`, `feedback`, `research_cache` (competitors, videos, funding).
- **Platform:** River's job tables, `feature_flags`, `audit_log`, `bans`, `privacy_requests`, `data_pool` (opted-in, aggregated results).
- Every table: RLS on, `created_at` / `updated_at` in UTC, `owner_id` where it belongs to a user.
- Diagram: section 22.16.

---

## 11. Repo layout

```
business-idea-simulator/
├── web/             Next.js + TypeScript
├── api/             Go
│   ├── cmd/server/
│   └── internal/
│       ├── sim/         simulation engine + tests
│       ├── agent/       Claude loop, tools, context pack
│       ├── guard/       guardrails, number and citation checks
│       ├── retrieval/   priors, pgvector search
│       ├── store/       Postgres
│       └── telemetry/   logs, traces, cost
├── ml/              Python
│   ├── pipeline/    hendrix_data: download, clean, check
│   ├── train/  export/  index/   (step 3 on)
│   └── service/     FastAPI + ONNX Runtime
├── analysis/        R: priors, survival, methodology report
├── evals/           eval set, simulated-user scripts, graders
├── infra/           Terraform: AWS (EC2, ECR, S3, SES, IAM, DNS, budgets)
├── deploy/          Docker Compose for the server, Caddyfile
├── supabase/        migrations, pgTAP policy tests, seed
├── data/            raw + processed (git-ignored)
├── artifacts/       priors, quantized models, eval reports
└── docs/            these notes → solution document
```

---

## 12. Site, accounts and exports

### 12.1 Site structure: landing page with the chat built in
Two common patterns, and we combine them:
- **Marketing site first, then log in** (most SaaS): looks professional, but every extra step loses people before they see what the product does.
- **Straight into a chat** (ChatGPT): instant, but a first-time visitor doesn't know what this tool is for or why to trust it.

**Our approach** (the pattern Lovable, v0 and Bolt use): the home page *is* the marketing page, and its hero section has a chat box: "Describe your business idea." Typing in it starts a real session right away. Below the fold: how it works, an example result, plan vs. reality, data sources, the wrapper comparison, FAQ.

**Pages**
- Public: `/` (landing + chat box), `/how-it-works`, `/methodology` (the R report, public: it builds trust), `/example` (a full sample result), `/privacy`, `/terms`.
- App: `/chat/:id`, `/ideas/:id` (assumptions, results, what to test first), `/ideas/:id/export`, `/ideas` (my ideas), `/feature-mode`, `/settings` (connected GitHub, delete account).
- Admin (super-admin only): `/admin`, the control tower (section 23). Returns "not found" to everyone else.

### 12.2 Accounts and sessions
**Guest first, account when it matters.**
1. A visitor types an idea. The app silently creates an **anonymous account** (Supabase supports this) so the chat has somewhere to be stored.
2. Guests get a small allowance (for example one idea, about 10 messages) to keep costs and abuse down.
3. When they want to save, export, or keep going, they **sign in with GitHub**. The anonymous account is linked to the GitHub identity, so everything they did as a guest is kept. That's the "auto-save after sign-in."
4. Guest sessions that never sign in are deleted after 7 days.

**Why it's less painful than it sounds:** Supabase Auth handles the hard parts (the GitHub login flow, sessions, token refresh, anonymous accounts, linking). Next.js uses Supabase's client; Go only verifies the token on each request.

**Sign-in options (all through Supabase Auth):**
- **GitHub** and **Google** (one click).
- **Email:** magic link or password.
- **Phone number:** a code by text message. **Built but switched off at launch:** the code and UI exist; it turns on when an SMS provider key is added (no key = the option is hidden). Two things to handle when it's on:
  - **Cost:** every text costs money through an SMS provider (Supabase connects to Twilio and similar). Budget for it.
  - **Abuse:** bots trigger mass texts to run up bills ("SMS pumping"). Protect the phone sign-in with a CAPTCHA (Supabase supports Cloudflare Turnstile and hCaptcha), per-number and per-IP rate limits, and country restrictions.
- All methods can be linked to one account, so a user who starts with phone can connect GitHub later.

**Separate repo permissions (GitHub and GitLab):**
- **Sign-in** only reads the user's profile and email.
- **Repo access** is requested only when the user first clicks an export button, with a clear explanation. Exact permission model (OAuth scopes vs. a GitHub App) confirmed at build time; the principle is to ask for the least, only when needed.

### 12.3 Export 1: the solution document
When the user is happy with their idea, they click **Generate solution document**.

**Broad by design.** A food truck, a cleaning service, a clothing line and a mobile app need different documents. A food truck plan needs permits, location and daily capacity; an app plan needs hosting and app-store fees. The document adapts to the business.

**How it adapts (without fine-tuning Claude):**
1. **Section library:** a set of tested section templates: core ones every document gets, plus specialized ones (permits and licensing, location and foot traffic, inventory and suppliers, capacity and scheduling, hosting and tech stack, shipping and fulfillment, hiring, seasonality, and more).
2. **Outline step:** the Idea Encoder's business type and industry pick a starting outline; Claude then adjusts it for this specific idea, returned as **structured output** (a list of section IDs from the library, in order, plus at most two custom sections). Go validates the outline.
3. **Fill step:** code inserts all numbers, tables and links; Claude writes the prose for each section from the data, citing source IDs.
4. **Checks:** number check and citation check on the whole document; every link must come from the search results (12.5).
5. **Evals:** a set of sample ideas across very different businesses, graded on whether the outline fits (rubric) and whether the checks pass.

Fine-tuning is the wrong tool here: Claude already writes and structures well, and a section library is easier to improve than a trained model. Our fine-tuning effort stays on the Idea Encoder, which is what picks the starting outline.

**Core sections (every document):** summary; the problem and who it's for; how the business makes money; assumptions (yours vs. sourced defaults); results (plan); reality check (similar businesses, success odds, survival); the gap between plan and reality; **competitors** (12.5); what to test first, with a concrete test for each (for example "post a booking page; success = 10 bookings in 2 weeks"); risks; 30/60/90-day plan; **learn more** (videos and guides, 12.5); sources and methodology; disclaimer.

**Formats:** in-app page plus downloads as **Markdown, PDF, Word (.docx), and plain text**. Generated once as Markdown, then converted with Pandoc in a small worker (Markdown → .docx and PDF). Also included in repo exports.

### 12.4 Export 2: the starter repo (GitHub or GitLab)
User clicks **Create repo** and picks GitHub or GitLab (or Download ZIP). The flow:
1. Connect the account (repo permission) if not done yet.
2. **Preview screen:** repo name, public or private (private by default), and the full list of files that will be created. Nothing is created until the user confirms.
3. Go creates a **new** repo in the user's account and commits all files in one commit. It never touches existing repos.
4. The export is recorded (`exports` table) and the link shown.

**What goes in the repo:**
- **Every idea gets a website.** A landing page project matched to the business type, ready to deploy for free:
  - Product: pre-order or waitlist page.
  - Local service: booking or quote-request page with service area.
  - Food and events: menu or schedule page with location.
  - Creative or personal brand: portfolio page with contact.
  - Software: waitlist page.
  The page's main button tests the #1 assumption from "what to test first" (does anyone want this, at this price?).
- **Software ideas also get** a starter app from our tested templates (for example a Next.js app with auth and payment placeholders).
- `docs/solution.md`: the solution document.
- `docs/assumptions.json`: the exact assumptions and results, so the idea can be re-imported and rerun later.
- **Issues** (GitHub Issues or GitLab Issues) created from "what to test first," each with the test, the success threshold and the source. The user leaves with a to-do list, not just files.

**How the files are generated:** templates are fixed and tested by us (they always build). Claude only fills in text: the README, page copy for the landing page, issue descriptions. Go validates the file list against the template before anything is committed. That keeps exports reliable and avoids generating broken code.

**Guardrails for exports:** button only, never triggered by the AI; preview and confirm; new repos only; private by default; repo permission can be revoked from settings; rate-limited.

**Download as ZIP** is always available, with the same files, for people without GitHub or GitLab.

### 12.5 Competitors and learning resources
Both show up in the chat and in the solution document.

**Competitors: where the data comes from**
- **Live web search:** Claude's built-in web search tool (runs on Anthropic's side, returns real pages with citations). Used for current competitors, their prices and their positioning. Local businesses get location-aware searches ("mobile car detailing Atlanta").
- **Our own database:** similar past launches from LanceDB (Kickstarter, Product Hunt), with outcomes. Shows who tried this before and how it went.
- **Product Hunt API:** recent launches for digital products.

**Competitors: how it works**
1. Go triggers a `research_competitors` step once the idea is specific enough (see 12.6 for when).
2. Claude runs a few web searches and returns a **structured list**: name, URL, what they offer, price range if published, location (if local), what makes them different. Every entry must point to a URL from the search results.
3. Go checks every URL came from the search results (an invented link fails), and caches the list on the idea for 7 days.
4. Go turns published competitor prices into a **price band** and adds it to the reality check: "Competitors charge $150–250 for this; your plan uses $120."
5. The UI shows competitor cards; the document gets a competitor table with links and the date it was checked.

**Learning resources: where they come from**
- **YouTube Data API** (official, free tier with a daily quota): search by topic, then rank by relevance, view count, recency and channel. Claude picks the 3–5 best for this idea from the returned list and says why each is useful.
- **Curated free guides** we pick ourselves: SBA Learning Center, SCORE, IRS small-business guides, and similar.
- **Rule:** links only from the API results or our curated list, never written by the model. Go verifies every link before showing it.
- **Quota:** results cached by topic and shared across users (many ideas need the same "how to start a food truck" videos), which keeps us well inside the free quota.

**Guardrails:** competitor info is labeled "from public websites, checked on [date]"; no claims about competitors beyond what their pages say; web searches per idea are capped (each search costs money).

### 12.6 When competitors come up in the chat (mock-up)

**Rule:** not on the first message (the idea is too vague, so you'd get the wrong competitors, and it's deflating before the user has explained themselves). Run the competitor scan once the idea card has **what** they sell, **who** buys it, and **where** they sell (a city, or "online"), and the Idea Encoder is confident about the business type. That's usually the second or third reply, **before** pricing questions, because competitor prices are the best anchor for the user's own price. Competitors come back again on the results page and in the document, and the user can ask anytime ("who else does this?").

**Mock-up: mobile car detailing**

> **User:** I want to start a mobile car detailing business in Atlanta.
>
> **AI:** Nice, that's a business people pay for again and again. A few quick questions:
> 1. Who are you mainly serving: everyday car owners, or businesses like dealerships and rental fleets?
> 2. What would you offer: interior, exterior, full packages, add-ons like ceramic coating?
> 3. Is this weekends to start, or full-time?
>
> **User:** Regular people. Interior and exterior packages. Weekends at first.

*The idea card now has what (mobile detailing packages), who (individual car owners) and where (Atlanta). Business type: local service, 0.93 confidence. The competitor scan runs.*

> **AI:** Here's who you'd be up against in Atlanta:
>
> | Competitor | What they offer | Full package price |
> |---|---|---|
> | [Competitor A] [W1] | Interior + exterior, comes to you | $180–220 |
> | [Competitor B] [W2] | Detailing + ceramic coating | $250+ |
> | [Competitor C] [W3] | Budget interior-only | $90–120 |
>
> A pattern: most charge $150–250 for a full package, and several show booking waits of a week or more [W1][W2]. That's a good sign that demand is there, and weekends are when people are home.
>
> What would you charge for a full interior + exterior package?

*Competitor prices become the anchor and a reality-check line. Later, on the results page: "Your $120 price is below every full-package competitor. That helps you win bookings, but at 3 cars a day it caps your profit. Price is your #2 thing to test."*

*In the document: a competitor table with links and the date checked, plus "Learn more" videos such as a pricing walkthrough for mobile detailing and an equipment checklist, picked from YouTube API results.*

---

## 13. Handling any idea: any business, anywhere, any company

Two example requests the platform must handle well:
- "I want to start selling phone cases in the south of France."
- "I want to add a feature to my company's mobile banking app that does X, Y and Z. Is it worth it?"

That means three things the original design didn't cover: **any business model** (not a fixed list), **any country**, and **features inside existing companies**.

### 13.1 Any business: a composable engine
A fixed list of business types can never cover everything (a phone-case stall, a franchise, a nonprofit, a podcast, a vineyard tour, a consulting firm). So the engine is built from **building blocks**, and business types are just presets.

**Revenue blocks**
- Units × price (products)
- Customers × fee per period, with churn (subscriptions, memberships)
- Hours or jobs × rate, limited by capacity (services)
- Transactions × average value × take rate (marketplaces)
- Audience × monetization rate (ads, sponsorships, creators)
- Contracts × value, with sales cycle (B2B deals)
- Seasonal multiplier on any block (tourism, holidays, weather)

**Cost blocks**
- Per-unit costs (materials, shipping, payment fees)
- Per-customer costs (acquisition, support)
- Fixed monthly costs (rent, software, insurance)
- Staff (headcount × pay, with hiring timing)
- One-time startup costs (equipment, permits, inventory, deposits)
- Taxes (rough, by country: VAT/sales tax, income)

**Money over time**
- **Cash flow, not just profit.** Running out of cash is one of the top two reasons new businesses fail, so the engine tracks cash month by month: startup costs, inventory paid before it sells, savings or loans in, owner's pay out.
- Runway (how many months until the money runs out) and the minimum cash needed to start.

**How Claude uses it:** for a known business type, Go loads the preset. For anything unusual, Claude composes a model from the blocks during the interview, returned as **structured output** (block types + parameter ranges). Go validates it: allowed blocks only, sensible ranges, at least one revenue block. The model is shown on the Assumptions page as plain-English lines ("Tour tickets: 8–15 guests × €35, May–September"), so the user can check it.

**Evals:** the eval set includes deliberately unusual ideas; graders check the composed model has the right blocks (rubric plus code checks).

### 13.2 Anywhere: countries, currencies, languages
**Currency:** every amount carries a currency. The user's currency is set from their location or their idea ("south of France" → EUR). Benchmarks recorded in another currency are converted with a daily exchange rate (free API, cached), and the conversion is shown.

**Language:**
- The chat replies in the user's language (Claude handles this natively).
- The UI is translated (Next.js internationalization), starting with English, then French and Spanish.
- **The Idea Encoder starts from a multilingual model** (multilingual MiniLM / E5-small family), so a description in French lands near similar English descriptions in the vector search.
- Documents are generated in the user's language.

**Local data:** most of our training data and benchmarks are US-based. For other countries:
- **Global by default, not country-by-country.** Start with sources that cover many countries at once, then add national sources where users actually are (analytics will show which countries):
  - **OECD** business demography and structural statistics (wide country coverage).
  - **World Bank** business environment and entrepreneurship data (global).
  - **Eurostat business demography** (all EU countries, by industry).
  - **National statistics offices** added by demand (for example INSEE for France, ONS for the UK, Statistics Canada).
- **Coverage labels:** every number says where it's from. If there's no local data, the app uses the closest available data and says so plainly: "We don't have French data for this; these ranges are based on US small retailers, adjusted for currency. Treat them as rougher."
- **Confidence widens:** when data isn't local, the engine automatically uses wider ranges, so the uncertainty shows up in the results instead of being hidden.
- **Local research is live anyway:** competitor search, prices and regulations use web search in the right country and language, so those are always local.

**Rules and regulations:** a "rules to check" section (permits, licenses, registration, tax setup) built from official government sites found through search in the user's country, with links and a clear note to confirm with the local authority. Works the same for any country.

### 13.3 Features inside existing companies (feature mode)
A different user (a product manager, an engineer, a founder of an existing company) with a different question: not "will this business work?" but "is this feature worth building?"

**Interview (what Claude asks):**
- What the feature does and who it's for (all users, a segment, new users).
- Current baseline numbers if they have them: active users, conversion, retention, revenue per user. Ranges are fine; "don't know" uses benchmarks.
- What it should change: more signups, higher retention, more upgrades, less support load, new revenue (fees, premium tier), or cost savings.
- Cost to build and run: team size × months, ongoing maintenance, vendor or licensing costs.
- Constraints: for banking, regulation and compliance (data protection, security reviews, financial regulations), which add time and cost.

**Engine:** a **change model** on top of the baseline. It simulates the business *with* and *without* the feature and reports the difference: extra revenue or savings per year, adoption curve, payback period, return on the build cost, and odds the feature pays for itself within 12 / 24 months.

**Reality check:** thinner than for new businesses (companies rarely publish feature results). Sources:
- Published product benchmarks (feature adoption and retention reports) entered into priors with sources.
- Live competitor research: which competing apps (e.g. other banks) already offer the feature, found by web search with links.
- The user's own numbers, which matter most here.
The app says plainly when the reality check is mostly the user's own estimates.

**Outputs:** instead of a business plan, a **feature business case** (one-pager + full document): problem, users affected, impact ranges, cost, payback, risks, compliance notes, competitors with the feature, what to test first (for example "A/B test with 5% of users for 4 weeks; success = +2 points retention"). Exports: the same downloads, plus issues for the experiment plan.

**Privacy for company users:** people may paste confidential company information. So:
- A clear note in feature mode: don't paste secrets, customer data, or anything your employer forbids sharing.
- User content is never used to train our models without explicit opt-in.
- Ideas are private by default; one click deletes everything.
- Anthropic's API doesn't train on API data by default; state that in the privacy page, accurately, with a link to their policy.

### 13.4 Other gaps this exposed
- **Privacy and compliance (GDPR):** EU users are in scope, so: privacy policy, data export and deletion on request, minimal cookies (only what login needs), a record of what data is stored and why, data stored in a stated region.
- **Web app only for now.** No native mobile app. Pages are responsive (they don't break in a phone browser, which Tailwind makes cheap), but design and testing target desktop. Native mobile is a post-launch decision.
- **Accessibility:** keyboard navigation, screen-reader labels, readable contrast.
- **Sharing:** read-only share link for an idea's results or document (for a partner, a friend, a manager).
- **Product analytics:** which steps people drop off at (PostHog free tier), privacy-friendly.
- **Environments and secrets:** development, staging and production; API keys stored in the host's secret manager, never in the code.
- **Backups:** Supabase daily backups; exported artifacts versioned.
- **Moderation:** decline harmful or illegal ideas; review flagged content.

---

## 14. Why not just wrap ChatGPT or Claude?

**Could we?** Yes. A wrapper is a nice UI plus a prompt sent to a general model. Built in a weekend, and a frontier model would give decent-sounding advice. It could even write and run a quick Monte Carlo in its code tool.

**Where a wrapper falls short for this problem:**

| | Wrapper | This platform |
|---|---|---|
| Numbers | Generated fresh each time; can change between runs; can be invented | Computed by a tested engine; same inputs → same answer |
| Benchmarks | Whatever the model remembers, unsourced, possibly outdated | Curated public data, refreshed, every default cited |
| Reality check | Opinion | Models trained on hundreds of thousands of real launches and loans, with measured accuracy |
| Similar businesses | Made-up or vague examples | Real past launches, searchable, with outcomes |
| Consistency | Varies with phrasing | Structured assumptions, same pipeline every time |
| Quality proof | None | Eval set, model metrics, published methodology |
| Cost control | Every interaction is a big model call | Sliders, reruns and search cost nothing; AI used only for language |
| Memory | Lost when the chat ends | Saved ideas, versions, comparisons |

**The honest framing:** we're not trying to out-think Claude or GPT at general reasoning. We use one. The platform is smarter *on this problem* because the LLM sits inside a system built for it: our data, our models, a deterministic engine, and checks around every answer. The LLM is a component, not the product.

**What about Claude Code and Codex?** Those are coding agents: tools that write software. They help us build this (we use Claude Code), but they aren't something users run. Asking a coding agent "will my phone case business work?" gets you a generic answer and maybe a throwaway script, not this.

**When frontier models get better:** the platform gets better too. A stronger model is a better interviewer and explainer, and the data, engine and evals stay ours. Go talks to the model through one small interface, so changing model versions is a config change plus an eval run.

---

## 15. Build order (one build, in this order)

0. **Project foundation:** monorepo, Docker Compose, Taskfile, seed data, migrations, CI skeleton, environments, secrets (section 24.7).
0.5. **Walking skeleton:** one thin path through every layer before deepening any of them: type an idea in the browser → Go → Claude (one tool) → engine (one simple subscription formula) → a single chart updates on the canvas, streamed, saved, with RLS and CI green. Proves the pieces connect; every later step thickens a part that already works end to end.
1. **Data foundation:** Python ingest + clean for all sources, with data quality checks; R priors and survival curves; methodology report.
2. **Go engine:** composable revenue/cost blocks, time block (hours and effective hourly pay), cash flow, presets for every business type, feature (change) mode, currencies, goal-seek ("what would have to be true"), stress tests, Bayesian updating from real results (including weighted evidence from interviews and polls), sensitivity analysis, hand-checked tests.
3. **Models:** baselines → fine-tuned Idea Encoder → success models → SBA model → ONNX + quantization → evals.
4. **Search:** LanceDB with past launches, pgvector with knowledge chunks.
5. **ML service:** FastAPI + ONNX Runtime.
6. **Agent:** Go loop with Claude, tools, context pack, guardrails, number and citation checks.
7. **Evals:** chat eval set, simulated user, graders, CI.
8. **Frontend:** landing page with chat box; the split-screen workspace (canvas + chat, linked references, live updates); other app pages; form-mode fallback.
9. **Platform:** Supabase auth (guest → sign-in with account linking), roles and super-admin with two-factor, storage, observability, the control tower, cost caps, audit log.
10. **Research, exports and the loop:** competitor research, learning resources and funding finder; pre-mortem; idea finder; experiment board with kill criteria and decision journal; customer interview scripts and logging; feedback link with poll; website tracker and evidence updates; data flywheel opt-in; learn-as-you-go explanations; solution document generator (section library, Markdown → PDF / Word / text); landing page and starter app templates; GitHub and GitLab export with preview, files, issues; ZIP download.
11. **Launch:** deploy, link from the portfolio. After that: iterate (that's "V2").

---

## 16. What this is now, who else does it, and how to make it stronger

### 16.1 What the product is
It started as a forecasting calculator. It's now an **AI analyst that takes any idea from "what if" to "here's the proof"**:
1. **Understand:** chat about any idea (a new business anywhere, or a feature inside an existing company).
2. **Model:** build a financial model from building blocks and simulate thousands of outcomes, including cash.
3. **Reality-check:** compare the plan with what actually happened to similar businesses, using real public data and our own trained models.
4. **Research:** find real competitors, prices, rules and learning resources, with links.
5. **Hand off:** a solution document, a website to test demand, and a to-do list of experiments in GitHub or GitLab.

**One-line pitch (draft):** "Describe any idea. Get an honest plan, a reality check from real data, and a kit to test it this week."

**Category:** somewhere between an AI business plan tool, an idea validator and a launch kit. That gap is the point.

### 16.2 Competitors, by piece

| What we do | Who else does it | How we differ |
|---|---|---|
| AI business plan | Upmetrics, LivePlan, Bizplanr, IdeaBuddy | They produce documents with single-number projections; ours are simulated ranges, checked against real outcomes, with sources |
| Idea validation score | IdeaProof, ValidatorAI-type tools | They give an AI opinion or score; we give numbers you can trace and a test to run |
| Monte Carlo projections | Revenue Map, MonteSheet | Aimed at investors and finance pros, paid; ours is free, conversational, for beginners |
| Competitor research | ChatGPT / Claude deep research, Upmetrics | We tie competitor prices directly into the model and the reality check |
| Website to test the idea | Lovable, Bolt, Durable, Carrd | They build sites; ours is built around the one assumption the plan depends on |
| Feature business cases | Spreadsheets, product analytics tools | Same engine, with and without the feature |

**The honest biggest competitor: plain ChatGPT or Claude.** Free, already open in people's browsers, and good enough for many. We beat it only where it's weak: consistent numbers, real outcome data, sourced facts, saved work, and the hand-off.

**Is anyone doing all of it?** Not that our research found (2026-12-08). Plan generators don't build websites; site builders don't model finances; Monte Carlo tools don't chat. But a combination of features isn't a moat on its own; anyone can copy a feature list. Section 16.3 is about what's hard to copy.

### 16.3 Enhancements that make it hard to copy

**1. Close the loop: from simulated to real (the biggest one).**
Today the app ends with "go test this." Instead, the test comes back in:
- The exported website includes a small, privacy-friendly tracker (with the user's consent) that reports visitors, button clicks and sign-ups to their idea in our app.
- Users can also log results by hand in the chat: "12 bookings this week."
- The engine **updates the assumptions with real evidence** (Bayesian updating: the range narrows toward what actually happened) and reruns.
- The results page shows the shift: "Your conversion assumption was 2–8%. Your page converted 3.1% on 640 visitors. New range: 2.6–3.7%. Break-even odds went from 41% to 63%."

Plan → test → evidence → better plan. No competitor found does this, and it turns the app from a one-time report into something people come back to.

**2. "What would have to be true" mode.**
Run the engine backwards. The user sets a goal ("€3,000 a month by month 6" or "pay back the feature within a year") and the engine solves for what it takes: "You'd need 14 bookings a week at €150, or 10 at €210. Similar businesses average 9." Cheap to build (the engine already exists) and very clarifying for beginners.

**3. Stress tests.**
One-click shocks: ad costs double, supplier raises prices 20%, a slow season, a recession-level drop in demand, a key competitor cuts prices. Shows how fragile the plan is. Reuses the engine.

**4. Experiment board.**
"What to test first" becomes a live board: each test has a goal, a deadline, a status and a result. Synced with the GitHub/GitLab issues. Results feed enhancement 1.

**5. Data flywheel (the long-term moat).**
With explicit opt-in, anonymized real results from users' tests (conversion rates, prices, early sales by industry and country) feed back into the priors and the training data. Every test run improves the defaults for the next user. Public datasets are available to anyone; **real early-stage results from thousands of small tests are not**. Needs careful privacy design: opt-in only, aggregated, minimum group sizes before anything is used.

**6. Funding and support finder.**
Grants, small-business loans, accelerators and free programs relevant to the idea and country, found through search of official sources with links. Strong value for first-time founders; same anti-hallucination rules as competitors.

### 16.4 More enhancements (product, not plumbing)
Chosen because each one strengthens the core loop (plan → reality → test → evidence) rather than adding a separate feature.

**7. Your time is a cost.** Side hustlers' scarcest resource is hours, not money. The engine adds a **time block**: hours per week the business needs (making, selling, shipping, admin) vs. hours the user has (from the founder profile). Results show **effective hourly pay**: "After costs, this pays you about $11 an hour for 14 hours a week." If the plan needs more hours than the user has, it says so, and the goal solver can answer "what would it take to make this worth $25 an hour?"

**8. Pre-mortem.** One button: "Imagine it's a year from now and this failed. Why?" Claude lists the most likely reasons, but each one is grounded: tied to a specific assumption, its sensitivity ranking, and what happened to similar businesses, with a test that would catch it early. Turns vague worry into a checklist. Also available in feature mode ("why the feature didn't pay off").

**9. Kill criteria, set in advance.** Before a test starts, the user sets what result would mean stop, change, or go ("If fewer than 2% of 500 visitors pre-order, I change the price or stop"). When results arrive, the app compares them with the user's own rule, not with how they feel after investing time. Every decision is recorded in a **decision journal** on the idea, so the history of why it changed is clear.

**10. Customer conversations as evidence.** Many tests are conversations, not websites. The app generates an interview script for the idea (questions about past behavior and real spending, not "would you buy this?", which people answer too kindly), and a simple form to log each conversation. Structured answers ("paid for something similar: yes/no", "what they paid") become evidence that updates the assumptions, like website results do.

**11. Find ideas from your situation.** A second way in: instead of bringing an idea, the user describes their situation ("$2,000, 10 hours a week, good at video editing, in Lagos"). The AI suggests several ideas that fit; each gets a quick simulation and a reality check, shown side by side, and any one can be opened as a full idea.

**12. Feedback link with a quick poll.** Share a read-only version of the idea with friends, a mentor or potential customers. They can comment on assumptions and answer a short poll ("Would you pay $25 for this? How often?"). Responses are labeled as weak evidence (friends are kind) and can update the assumptions with lower weight than real sales.

**13. Learn-as-you-go mode.** Every term (churn, margin, break-even, runway) has a plain-English hover explanation with a tiny example from the user's own numbers ("Your margin: of each $25 case, you keep $9"). A "new to this" setting makes the AI explain more; an "expert" setting makes it terser and shows more numbers.

**What not to add:** features that pull away from the core (social feeds, generic business-plan templates, an AI logo maker, a CRM). Each would be a worse version of an existing product and dilute what makes this one different.

**All of 1–13 are in the first build.** Placement of 7–13: the time block and pre-mortem with the engine and agent; kill criteria, decision journal, interview logging and the feedback poll with the experiment board; idea finder with the interview; learn-as-you-go with the frontend.

Placement of 1–6: 2 and 3 in the engine step; 1 and 4 with exports; 5's opt-in and storage designed from day one (it improves the data once there are users); 6 alongside competitor research.

---

## 17. The workspace: canvas on the left, chat on the right

### 17.1 Layout
```
┌──────────────────────────────────────────────┬──────────────────────────┐
│ CANVAS (≈60%)                                 │ CHAT (≈40%)              │
│ [Overview] [Model] [Reality] [Tests]  ⟳ Run   │                          │
│                                               │ AI: Who are you mainly   │
│ ┌ Idea card ──────────────────────────────┐   │ serving: car owners or   │
│ │ Mobile detailing · Local service 0.93   │   │ businesses?              │
│ │ Atlanta · USD · Start: Mar 2027         │   │                          │
│ └─────────────────────────────────────────┘   │ You: Regular people,     │
│ ┌ Profit by month (fan chart) ────────────┐   │ weekends at first.       │
│ │   ░░▒▒▓▓██ 10th–90th percentile         │   │                          │
│ │   shaded band = typical for industry    │   │ AI: Here's who you're up │
│ └─────────────────────────────────────────┘   │ against… your cash dips  │
│ ┌ Cash runway ┐ ┌ Break-even odds ┐           │ lowest in [Cash · May    │
│ │  ↘ May 2027 │ │      41%        │           │ 2027] ← hover highlights │
│ └─────────────┘ └─────────────────┘           │                          │
│ ┌ What matters most (tornado) ─────────────┐  │ ┌──────────────────────┐ │
│ │ Bookings/week ███████████                │  │ │ Ask or describe…  ⏎ │ │
│ │ Price         ██████                     │  │ └──────────────────────┘ │
│ └──────────────────────────────────────────┘  │                          │
└──────────────────────────────────────────────┴──────────────────────────┘
```
- Resizable divider; the chat can collapse to focus on the canvas, or expand for long conversations.
- Canvas tabs: **Overview** (headline charts), **Model** (the building-block diagram and assumptions), **Reality** (similar businesses, competitors, survival, success odds), **Tests** (experiment board and real evidence).
- Desktop-first. On a narrow browser window, the two halves stack with a toggle.

### 17.2 The canvas builds itself as the conversation goes
The canvas starts nearly empty and fills in as the AI learns about the idea. Each stage appears when its data exists, so the user watches their idea take shape.

| Stage | Triggered when | Canvas shows |
|---|---|---|
| 0. Empty | New session | A faded example of what's coming, and "Your model will appear here" |
| 1. Understanding | First message | Idea card: what, who, where, business type with confidence, currency, start date |
| 2. Model | Interview fills in drivers | **Block diagram** (revenue and cost blocks as connected nodes, each with its range; defaults tagged with source) |
| 3. First results | Enough assumptions to run | Fan charts by month (revenue, profit), cash runway, break-even odds, key number tiles |
| 4. Reality | Retrieval and competitor scan done | Industry "typical range" bands overlaid on charts; similar businesses; success odds; survival curve; competitor price band on the price slider |
| 5. What matters | After first results | Tornado chart (which assumption swings profit most); "test this first" list |
| 6. Tools | Any time after results | Goal solver, stress test switches, scenario comparison |
| 7. Evidence | After tests start | Experiment board; before/after ranges as real results arrive |

### 17.3 Chat and canvas are linked, both ways
**The AI can point at the canvas.**
- Every chart element has an address: panel + series + point. For example `cash:2027-05`, `profit:p10:2027-Q3`, `block:bookings_per_week`.
- Claude references them in its replies. They show up as chips like **[Cash · May 2027]**. Hovering a chip highlights that exact point on the canvas; clicking scrolls to it.
- Go checks every address exists, the same way it checks source IDs. The AI can't point at something that isn't there.

**The user can point at the chat from the canvas.**
- Clicking any point, block or bar offers "Ask about this," which drops a chip into the chat box: "Why does [Cash · May 2027] dip?"

**Both edit the same model.**
- There's one **canvas state** per idea version (a JSON document stored by Go): the idea card, blocks, assumptions, latest results, flags.
- When the chat changes something (Claude sets an assumption), Go updates the state and the canvas animates the change.
- When the user drags a slider, Go reruns the engine (no AI call, free, instant) and adds a short note to the conversation context ("User changed price to $150; break-even odds 41% → 52%"), so Claude's next reply knows. Claude doesn't comment on every slider move; it mentions big shifts only.

**Time is real calendar time.** The user sets a start date, and every chart uses real dates with a week / month / quarter toggle, so a reference like "week 2 of January 2029" points at a real spot on the timeline.

### 17.4 How the parts of the system show up on the canvas
R and PyTorch don't run while the user chats. Their work was done earlier; what the user sees are its results. Every panel has a small **"where this comes from" badge**.

| Canvas element | Produced by | Badge |
|---|---|---|
| Fan charts, cash runway, break-even odds, tornado chart, goal solver, stress tests, scenario comparison | Go simulation engine (live) | "Simulated from your assumptions, 10,000 runs" |
| Shaded "typical range" bands, default values, survival curve, "how we got this" pop-ups | R (offline priors and survival analysis) | "From public data: [sources]" |
| Business-type chip, similar businesses, success odds | Our models (PyTorch-trained, ONNX-served, live) | "Model trained on N real launches; accuracy X" |
| Competitors, prices, rules, videos, funding | Claude's web search + official APIs (live) | "From public websites, checked [date]" |
| Real results and updated ranges | The user's tests (website tracker, manual entries) | "Your real data: N visitors" |
| Everything written in the chat | Claude | Numbers and points linked to the canvas |

### 17.5 How the live updates travel
- One live connection per open tab (server-sent events) from Go to the browser, shared by every idea in that tab and synced across devices (section 20.5), carrying typed events:
  - `text.delta`: chat text as it's written.
  - `canvas.patch`: a change to the canvas state (new block, new results, new competitor list).
  - `highlight`: point at a canvas address.
  - `tool.status`: what's happening ("Searching competitors in Atlanta…", "Running 10,000 simulations…").
  - `turn.done`.
- Slider changes go through a separate fast endpoint (`POST /ideas/:id/run`) that returns a canvas patch.
- Full breakdown of REST vs. streaming vs. WebSockets: section 10.1.
- Charts: Recharts (time series, fan charts, tornado). Block diagram: React Flow (draggable nodes and connections).

---

## 18. User workflows

Each workflow: what starts it, the steps (what the user does, what the system does, what the canvas shows), and how it ends.

### 18.1 First visit → first result ("try now")
1. Lands on the home page; sees the pitch and the chat box.
2. Types an idea and hits enter. A guest account is created silently.
3. The workspace opens: chat on the right with the first reply already streaming; canvas on the left shows stage 1 (idea card).
4. The interview (18.2) begins.
**Ends:** the first results appear on the canvas, usually within 3–5 replies. Goal: first result in under 3 minutes.

### 18.2 The interview
1. Claude asks 2–3 questions at a time, in order of importance (the sensitivity of the business type decides what matters most).
2. Each answer updates the idea card and the block diagram live.
3. When what/who/where are known: the competitor scan runs (`tool.status` shows it) and the Reality tab fills in.
4. Claude asks about price, anchored by competitor prices.
5. Anything the user doesn't know: Claude offers a sourced default ("Most new detailers book 6–12 cars a week [P31]. Use that for now?").
6. Skeptic step: flagged outliers get friendly pushback.
**Ends:** enough assumptions to run; the first simulation runs automatically (stage 3).

### 18.3 Reading the results
1. Canvas shows the Overview: profit range, cash runway, break-even odds, tornado chart.
2. Claude writes a short summary with chips pointing at the key spots: the cash low point, the break-even month, the biggest assumption.
3. The Reality tab compares the plan with similar businesses and flags the gap.
**Ends:** the user knows the likely range, the risk, and what matters most.

### 18.4 Exploring and adjusting
- **Sliders:** drag any assumption; canvas reruns instantly; no AI cost.
- **Ask about anything:** click a chart point → "Ask about this."
- **Goal solver:** "I want $3,000 a month by month 6." The engine solves; the canvas shows the required numbers next to what's typical.
- **Stress tests:** flip "ad costs double" or "slow season"; charts show the hit.
- **Scenarios:** save the current state as a named version ("Premium pricing"), compare two side by side.
**Ends:** the user settles on a version they believe in.

### 18.5 Saving (guest → account)
1. Triggered by: clicking Save, Export, starting a second idea, or hitting the guest message limit.
2. Sign-in sheet: GitHub, Google, email (phone when switched on).
3. The guest account links to the new identity; everything is kept.
**Ends:** the idea appears in My Ideas.

### 18.6 Exporting
1. **Document:** "Generate solution document" → outline preview → generated → view, then download as Markdown, PDF, Word or text.
2. **Website and repo:** "Create repo" → choose GitHub, GitLab or ZIP → connect account if needed → preview files → confirm → repo created with website, document, assumptions file and issues.
3. Option to switch on the **website tracker** (closing the loop) during export, with a plain explanation of what it collects.
**Ends:** the user has a document and a live-ready test website.

### 18.7 Testing and tracking (closing the loop)
1. The Tests tab shows the experiment board: each test with a goal, deadline and status, synced with repo issues.
2. Real results arrive: automatically from the website tracker, or typed into the chat ("12 bookings this week").
3. The engine updates the assumptions with the evidence and reruns. The canvas shows before/after: the range narrowing, odds moving.
4. Claude explains what changed and what to test next.
5. Optional email nudges (opt-in): "Your test ends Friday" or "Your page had 200 visitors; here's what it means."
**Ends:** decisions based on real evidence: go, change the plan, or stop.

### 18.8 Coming back
1. My Ideas: each idea with its headline numbers, last update and test status.
2. Open one → the workspace restores exactly (canvas state + chat).
3. Compare two ideas side by side.
**Ends:** the user picks up where they left off.

### 18.9 Feature mode (inside a company)
Same workspace, different stages: baseline → feature → with/without comparison → payback → competitors with the feature → experiment plan. Exports a feature business case instead of a business plan.

### 18.10 Funding and support
Available once results exist: "Find funding" → grants, loans, accelerators and free programs for the idea and country, with links and eligibility notes, added to the Reality tab and the document.

### 18.11 Settings and data
Connected accounts (GitHub, GitLab), data sharing opt-in (the flywheel), export all my data, delete everything, language, currency.

### 18.12 When things go wrong
| Situation | What the user sees |
|---|---|
| No local data for their country or industry | Plain note on the affected panels, wider ranges, "rougher estimate" badge |
| The AI is down or the daily budget is spent | Form mode: the same canvas, with a questionnaire instead of chat |
| Guest limit reached | Sign-in prompt; nothing lost |
| Harmful or illegal idea | Polite decline; nothing saved |
| An export fails | Clear error, nothing half-created, retry button |
| A check fails (number or citation) | The AI's sentence is regenerated or replaced with the plain numbers |

---

## 19. How the platform gets smarter over time

**Principle:** the base model (Claude) doesn't learn from our users. *Our* parts do: the priors, our own models, the interview strategy, the retrieval ranking and the eval set. Every improvement is versioned, passes a quality gate, and can be rolled back. Diagram: section 22.6.

### 19.1 What the platform learns from

| Signal | Where it comes from | Consent |
|---|---|---|
| Real test results (conversion, bookings, sales, prices) | Website tracker, manual entries (closing the loop) | Opt-in to sharing; always used for the user's own idea |
| Corrections | User changes the business type, industry, or an AI-suggested default | Product data, anonymized |
| Feedback | Thumbs up/down, regenerate, "this is wrong" | Product data |
| Engagement | Which similar businesses, sources, videos and competitors users open | Product data, aggregated |
| Usage analytics | Where people click, which canvas panels and tools get used, where they drop off (PostHog: events and heatmaps; session replay off, or masked) | Analytics consent where the law requires it (EU); aggregated |
| Research cache | Competitor prices and offerings found by web search, by industry and location | Public information |
| Forecast outcomes | Ideas whose real results arrive months later | Opt-in |

Raw chat text is never used for training without explicit opt-in.

### 19.2 What gets better, and how

**1. Priors get local and current (Bayesian updating).**
- Today's defaults come from public data. As opted-in results arrive, the priors for each industry × country are updated: the public data is the starting belief, real results move it.
- Hierarchical: a "mobile detailing, Atlanta" range borrows strength from "local services, US" until it has enough of its own data.
- **Minimum group size** (for example 20 independent results) before any group's data is used, so no single business is identifiable.
- Result: defaults go from "US small retailers, 2018" to "people like you, this year, near you."

**2. The platform learns how wrong it is (calibration).**
- Every forecast states a range. When real results arrive, we check: did reality land inside the range?
- If our "80% range" only contains reality 60% of the time, the engine widens ranges for that kind of business. If it contains reality 95% of the time, ranges were too cautious.
- Published on the methodology page: "Our ranges contained the real result X% of the time." That's the honest kind of wisdom: knowing your own error.

**3. Our models retrain on new labels.**
- User corrections to business type and industry are high-value training examples (the model got them wrong).
- Real outcomes from tracked tests become new labeled examples for the success model, in the exact domain we care about (small, early tests), which public datasets don't cover.
- Retrained quarterly; each new version must beat the current one on the evals before it replaces it.

**4. The interview gets sharper.**
- Across sessions, the engine records which assumptions ended up mattering most (from sensitivity analysis) for each business type and country.
- The interview asks those first. Questions that rarely change the result get dropped or defaulted.
- Result: fewer questions, faster to a useful answer.

**5. Retrieval gets more relevant.**
- Which similar businesses and sources users open, and which they ignore, tunes the reranking of search results.
- The research cache grows into a regional database of competitor prices (each entry with a date, re-checked when stale), which feeds back into the priors (price bands by industry and city).

**6. The eval set grows from mistakes.**
- Every thumbs-down, failed check and correction is reviewed; good examples join the eval set.
- So every past mistake becomes a permanent test that future prompts and models must pass.

**7. The product itself improves from usage.**
- Click and usage analytics show which panels, tools and exports people actually use, where they get stuck, and where they leave.
- Used for product decisions (what to simplify, what to move up, what to cut), not to train models.
- Funnels tracked: first message → first result → saved → exported → first real result.

**8. Prompts improve under test.**
- Prompt and tool-description changes are tried against the eval set, then on a small share of live traffic (A/B), compared on completion rate, feedback and cost.

### 19.3 Schedule and safety
- **Nightly:** aggregate signals, update the research cache, calibration stats.
- **Monthly:** priors update (R), reviewed before release.
- **Quarterly:** model retraining (Python), fine-tuning, quantization, evals.
- **Every change:** versioned (priors, models, prompts), quality gate (evals and model metrics must not drop), easy rollback.
- **Drift alarms:** if the mix of ideas or the model's confidence shifts sharply, flag for review.
- **Guarding against bad data:** outlier filters, one result per idea per period, ignore data from suspicious accounts, a human review before priors changes ship.

---

## 20. Multiple ideas, shared context, and titles

### 20.1 Should chats know about each other?
**Recommendation: ideas are separate, the person is shared.**
- **Each idea is its own workspace:** its own chat, canvas, assumptions and versions. Assumptions never leak between ideas. A phone-case business and a detailing business must not share a churn rate by accident.
- **A founder profile is shared across ideas:** location, currency, language, budget available, hours per week, skills and experience, risk comfort. Learned from conversations (with a confirmation: "Should I remember you have about $3,000 to start?") and fully visible and editable in settings. So the user isn't asked the same personal questions in every new idea.
- **Cross-idea context only when the user asks:**
  - Mention another idea: "Use the supplier info from @Phone cases."
  - Compare: "Which of my ideas is the safest?" pulls headline numbers from each.
  - Search: "What did I say about permits in my other idea?" (search over the user's own ideas, by embedding).
- **Why:** silent mixing makes numbers untrustworthy and feels creepy; a shared profile removes repetition; explicit references give the power without the surprise. Diagram: section 22.9.

**Structure:**
- A user has **folders** (optional) containing **ideas**.
- An idea has a **conversation tree**: a main branch plus any number of branches.
- Each branch has its own **canvas state** history (assumptions, results), so branches are true alternatives.
- Documents, exports and experiments belong to the idea and record which branch they came from.

### 20.3 Branching conversations
**What it is:** from any message, the user can branch: "What if I sold at weekend markets instead of online?" A new branch starts from that point, sharing everything before it, and goes its own way. The original stays untouched.

**How it works:**
- **Messages form a tree.** Each message points to its parent. A branch is a name plus a pointer to its latest message. Branching costs nothing: no copying, just a new pointer.
- **Canvas state per branch:** the new branch starts with a copy of the canvas state at the branch point, then changes independently.
- **Ways to branch:** hover a message → "Branch from here"; edit an earlier message (creates a branch instead of overwriting, like Claude and ChatGPT); or ask the AI ("try this with premium pricing as a branch").
- **Auto-named** branches ("Weekend markets"), renameable.
- **Comparing branches:** open two side by side (split view), or a comparison table: key numbers, assumptions that differ, odds.
- **Bringing things back:** "Use this assumption in main" copies a specific assumption (or a whole block) from one branch to another, shown as a clear change. Branches don't silently merge.
- **Promote:** make any branch the main one.
- **Token savings:** branches share their history up to the branch point, so the shared part of the prompt stays cached and costs less.
- Diagram: section 22.15.

### 20.4 The sidebar: a file explorer, not a flat list
Instead of a flat list of chats, the left sidebar is a file tree, like VS Code's explorer.

```
EXPLORER                         ⌕  +
▾ 📁 Food ideas
  ▾ 💡 Taco truck in Austin
      ⎇ main
      ⎇ weekend-only
      ⎇ catering-first
      📄 Solution document
      🧪 Experiments (2 running)
  ▸ 💡 Home bakery
▾ 📁 Online
  ▾ 💡 Phone cases on TikTok
      ⎇ main
      ⎇ premium-pricing
      ▸ ⎇ local-markets
          ⎇ local-markets / summer-only
      📦 Repo: github.com/…
▸ 📁 Work: banking app features
  💡 Unsorted idea
```
(Icons here are placeholders; the real UI uses a consistent icon set.)

**How it behaves:**
- **Folders** for organizing ideas; drag and drop ideas between folders; nested folders.
- **Each idea expands** to its branches (nested where a branch was made from another branch), its documents, experiments and exports.
- **Clicking opens a tab.** The workspace has editor-style **tabs** across the top: several ideas or branches open at once; switch with a click or keyboard. Tabs can be pinned; a single click opens a preview tab that's replaced by the next click (as in VS Code), a double click keeps it.
- **Split view:** drag a tab to the side to see two branches or two ideas side by side.
- **Right-click menu:** rename, branch, duplicate, move, compare with…, export, delete (to trash).
- **Quick open (Ctrl/Cmd + P):** type to jump to any idea, branch or document.
- **Search everything (Ctrl/Cmd + Shift + F):** search across all of a user's ideas, messages and documents.
- **Status dots:** a branch with a running test, unread results, or a job in progress shows a small indicator.
- **Trash:** deleted items go to a trash folder for 30 days.
- The sidebar collapses to icons for more room, and the layout (open tabs, splits, expanded folders) is remembered per user.

**Tab and window behavior with the canvas:** each tab is a full workspace (canvas + chat) for one branch. Changes in one tab never affect another branch.

**Two tabs on the same branch** (or two devices): each canvas state has a version number; a change based on an outdated version is refused and the tab refreshes with a short note ("Updated in another tab"). No silent overwrites.

### 20.5 Live sync across devices
Open the same idea on a laptop and a phone browser: everything happening on one appears on the other instantly, including a reply while it's still being written.

**What syncs live:**
- New messages from either device, and the AI's reply as it streams (word by word on both screens).
- Voice: the transcript of what's said on the phone appears on the laptop as it's spoken.
- Canvas changes (slider moves, new results, new blocks).
- The sidebar: new ideas, branches, renames, auto-titles, folders, trash.
- Job progress and finished documents, exports, test results, notifications.

**How it works:**
1. **One live connection per open tab** to Go (`GET /api/v1/events`, server-sent events), subscribed to the signed-in user's events. This replaces the per-turn stream from section 17.5: chat deltas, canvas patches and everything else arrive on this one stream, tagged with the idea and branch they belong to.
2. **Every change becomes an event** in a per-user, numbered **event log** (Postgres table, kept 7 days). Each event has an increasing sequence number.
3. **Fan-out between servers:** when more than one Go instance runs, an instance that creates an event announces it with Postgres `LISTEN/NOTIFY`; every instance with a connection for that user forwards it. Still no Redis.
4. **Streaming replies are mirrored:** the instance talking to Claude publishes the reply's text deltas (batched every ~50 ms) as events, so a second device sees the same typewriter effect.
5. **Catch-up:** a device that was asleep or offline reconnects with the last sequence number it saw and receives everything after it. If it's been away longer than the log keeps, it reloads the current state.
6. **RLS applies:** a device only ever receives the signed-in user's events.

**Conflicts:**
- Only one reply generates per branch at a time. Sending a message from the phone while the laptop's reply is still coming shows "A reply is in progress"; the message queues and sends when it finishes (or the user can stop the current reply).
- Canvas edits use the version numbers above: the later, outdated edit is refused and that device refreshes.
- Sidebar actions (move, rename, delete) apply in the order the server receives them; every device ends up the same.

**Presence (small touch):** "Also open on your phone" indicator in the workspace header. Diagram: section 22.17.

### 20.2 Auto-generated titles
- After the first message, a fast cheap model call (Claude Haiku 5.5) writes a 3–6 word title in the user's language: "Mobile detailing in Atlanta."
- Retitled once more when the idea becomes clear (after the business type is confirmed), unless the user has renamed it.
- Users can rename any time. Titles show in My Ideas and the browser tab.

---

## 21. Voice, themes and design

### 21.1 What voice includes
- **Voice mode:** a full spoken conversation. An animated orb at the bottom of the workspace shows the state: listening, thinking, speaking. The canvas keeps updating while you talk, so voice and visuals work together ("Look at the cash chart on the left: it dips in May").
- **Dictation:** a mic button in the chat box turns speech into text you can edit before sending.
- **Read aloud:** a speaker button on any AI message.
- **Multiple voices:** a curated set of natural voices across languages, chosen in settings or at the start of voice mode. Voice cloning off.

### 21.2 How it works: voice is a layer on the same agent
Voice doesn't get its own separate AI. It's an input and output layer around the same Go agent loop, so the same tools, checks, canvas updates and saved history apply. Diagram: section 22.7.

1. **Browser** records the microphone and streams audio to Go over a WebSocket. Voice activity detection notices when the user stops talking.
2. **Speech-to-text:** Go streams the audio to **ElevenLabs speech-to-text (Scribe)**, gets partial and final transcripts. Partial text shows live in the chat.
3. **Agent turn:** the final transcript goes through the normal agent loop, with a **voice style** added to the context: short spoken sentences, no tables, point at the canvas instead of reading numbers out, one question at a time.
4. **Canvas** updates as usual.
5. **Text-to-speech:** Go sends the reply to **ElevenLabs streaming text-to-speech** sentence by sentence as Claude writes it, so speech starts before the full reply is done. Audio streams back to the browser.
6. **Interrupting:** if the user starts talking while the AI speaks, playback stops immediately, the rest of the reply is cancelled, and the new speech is processed.

**Latency target:** first spoken words within about 1.5–2 seconds of the user finishing.

**Saving voice conversations:** saved exactly like text chats. Each spoken turn is stored as its transcript, marked with a mic icon, in the same conversation. **Audio isn't stored** by default (privacy, storage cost). Users can switch between voice and typing mid-conversation; it's one history.

**Cost and limits:** ElevenLabs charges by usage (characters spoken, minutes transcribed), so voice is for signed-in users, with a daily voice-minutes cap. When the cap is hit, voice mode turns off politely and text keeps working.

**Guardrails:** the AI voice never claims to be human; the same number and citation checks run on spoken replies before they're spoken.

**The orb:** a simple circle driven by the real audio level (Web Audio API), with distinct states for listening, thinking and speaking. Respects "reduce motion" settings.

### 21.3 Themes and modes
- **Light, dark, and follow the system.**
- **High-contrast** theme for accessibility.
- **Chart colors** chosen to work in both light and dark and for color-blind users.
- **Density:** comfortable or compact (more numbers on screen).
- **Reduce motion:** honors the operating system setting; turns off animations.

### 21.4 Fits any screen
The workspace adapts from a small laptop to an ultrawide monitor, and stays usable in a phone browser.
- **Layout with CSS Grid and resizable panels** (`react-resizable-panels`): the canvas/chat split is a draggable divider, remembered per user.
- **Container queries:** each canvas panel adapts to *its own* width, not the window's. A chart in a narrow column switches to a compact version; in a wide one it shows more detail and labels.
- **Fluid sizing:** type and spacing scale smoothly with `clamp()` instead of jumping at fixed breakpoints.
- **Layouts by available width:**

| Width | Layout |
|---|---|
| Ultrawide (≥ 1920 px) | Canvas shows two columns of panels side by side; chat on the right |
| Desktop / laptop (1024–1920 px) | Canvas left, chat right, one or two panel columns depending on space |
| Tablet / narrow window (640–1024 px) | Canvas and chat as two tabs, with the chat as a slide-over drawer |
| Phone browser (< 640 px) | Stacked: chat first, canvas panels as cards below; voice orb fixed at the bottom |

- **Charts resize to their container** and redraw cleanly; long labels truncate with a hover tooltip.
- **Tested** at fixed widths in the browser (Playwright screenshots at each size) on every change to the workspace.

### 21.5 Thinking indicator and loading states
**Thinking indicator** (like Claude's): while the AI works on a reply, the chat shows a small animated mark, the word "Thinking," and a running timer ("Thinking · 4s").
- When tools run, the label changes to what's actually happening: "Searching competitors…", "Running 10,000 simulations…", "Checking numbers…" (from the `tool.status` events).
- **Optional "show reasoning":** Claude can return a readable summary of its reasoning. A collapsed "How I got here" line under each reply expands to show it. Off by default to keep the chat clean.
- Respects "reduce motion": the animation becomes a static icon.

**Skeleton loaders, used where they help:**
- When a panel's data is on the way and its shape is known (a chart, a table of competitors), show a skeleton of that exact shape, so nothing jumps when the data arrives.
- Subtle pulse, not a shimmer sweep; never on things that load instantly; replaced by the honest status text if loading takes more than a second or two.
- Panels update in place (the chart animates from old numbers to new) rather than flashing back to a skeleton on every rerun.

### 21.6 How replies appear: the typewriter effect
Replies appear word by word as they're generated, like ChatGPT and Claude, never as a whole paragraph dropped in at once.

**The pipeline:**
1. Claude streams its reply in small pieces (tokens) as it writes.
2. Go forwards each piece immediately as a `text.delta` event, after swapping value references for real numbers (section 7.6) and checking chip addresses.
3. The browser buffers incoming text and **reveals it at a steady pace** (a few characters per animation frame), so the motion is smooth even when the network delivers text in bursts. If the buffer grows large (a fast reply), the reveal speeds up to keep pace instead of lagging behind.
4. **Markdown renders as it streams:** bold, lists and links form as the text arrives; a half-finished table or list waits until its row or line is complete, so nothing flickers or jumps.
5. **Chips** ([Cash · May 2027]) and source tags pop in as soon as their reference is complete.

**Details that make it feel right:**
- A blinking cursor at the end of the text while writing; it disappears when the reply finishes.
- The thinking indicator (21.5) shows before the first words, then hands over to the text.
- **Stop button** while generating: stops the reply mid-sentence (and stops billing for the rest).
- **Auto-scroll** follows the new text, but pauses if the user scrolls up to read; a "Jump to latest" button appears.
- The same reveal happens on every synced device (section 20.5).
- **Reduce motion:** text appears in sentence-sized chunks instead of character by character.
- In voice mode, the text streams on screen while the audio plays, roughly in step.

### 21.7 Design rules: no generic "AI" look
**Avoid:**
- Purple-to-blue gradients, glowing blobs, sparkle icons on everything.
- Shimmer skeletons on every load.
- "Magic" language ("Unleash the power of AI").
- Decorative charts that don't mean anything.

**Instead:**
- **The data is the hero.** Clean typography, a restrained color palette, generous whitespace; charts are the visual centerpiece.
- **Honest progress:** show what's actually happening ("Searching competitors in Atlanta…", "Running 10,000 simulations…") instead of a generic shimmer.
- **Plain, direct copy.**
- **Every animation means something:** a chart animates because its numbers changed; the orb moves because someone is speaking.
- **Design references to study:** serious data tools and financial products (Linear, Stripe's dashboard, the Financial Times' charts) rather than AI chatbot landing pages.

---

## 22. Visual workflows

Diagrams in Mermaid. They render in GitHub, in VS Code with a Mermaid extension, and in `docs/diagrams.html` (open it in a browser).

### 22.1 System architecture
See section 3.

### 22.2 User journey: first visit to real evidence
```mermaid
flowchart TD
  A["Lands on home page"] --> B["Types idea in the hero chat box"]
  B --> C["Guest account created silently"]
  C --> D["Workspace opens: canvas left, chat right"]
  D --> E["Interview: 2-3 questions at a time"]
  E --> F{"Knows what, who, where?"}
  F -- No --> E
  F -- Yes --> G["Competitor scan and reality data"]
  G --> H["Price and remaining assumptions"]
  H --> I["First simulation runs"]
  I --> J["Read results: ranges, cash, odds, what matters"]
  J --> K["Explore: sliders, goal solver, stress tests, versions"]
  K --> L{"Save or export?"}
  L -- Not yet --> K
  L -- Yes --> M["Sign in: GitHub, Google, email"]
  M --> N["Export: document, website, repo, issues"]
  N --> O["Run tests: website tracker and manual results"]
  O --> P["Evidence updates the assumptions"]
  P --> J
```

### 22.3 One chat turn, behind the scenes
```mermaid
sequenceDiagram
  participant U as User browser
  participant G as Go API
  participant M as ML service
  participant V as pgvector
  participant C as Claude
  participant E as Engine
  U->>G: Message, stream opens
  G->>G: Input guardrails
  G->>M: Classify and embed
  M-->>G: Type, industry, embedding
  par Retrieval
    G->>M: Similar launches from LanceDB
  and
    G->>V: Knowledge chunks
  and
    G->>G: Priors lookup
  end
  G->>C: System prompt, tools, context pack, recent turns
  C-->>G: Text and tool calls
  G->>E: run_simulation
  E-->>G: Results
  G-->>U: canvas.patch, new charts
  G->>C: Tool results
  C-->>G: Reply with source IDs and canvas references
  G->>G: Number, citation and address checks
  G-->>U: text.delta, then turn.done
  G->>G: Log tokens, cost, checks
```

### 22.4 How the canvas fills in
```mermaid
stateDiagram-v2
  [*] --> Empty
  Empty --> Understanding: first message
  Understanding --> Model: drivers known
  Model --> FirstResults: enough to run
  FirstResults --> Reality: retrieval and competitors done
  Reality --> WhatMatters: sensitivity computed
  WhatMatters --> Tools: user explores
  Tools --> Evidence: tests started
  Evidence --> FirstResults: new evidence reruns the model
```

### 22.5 Closing the loop: real results update the plan
```mermaid
flowchart LR
  A["Website tracker: visitors, clicks, sign-ups"] --> C["Go: validate and store evidence"]
  B["Typed in chat: 12 bookings this week"] --> C
  C --> D["Bayesian update: prior range plus evidence gives a narrower range"]
  D --> E["Engine reruns 10,000 paths"]
  E --> F["Canvas: before and after ranges, odds change"]
  F --> G["Claude explains and suggests the next test"]
  D --> H["Opt-in: anonymized result joins the shared pool"]
```

### 22.6 How the platform gets smarter
```mermaid
flowchart LR
  subgraph Signals
    A1["Real test results, opt-in"]
    A2["User corrections to type or industry"]
    A3["Thumbs up or down, edited defaults"]
    A4["Competitor and price research cache"]
    A5["Which sources and launches users open"]
  end
  subgraph Pipeline["Nightly, monthly, quarterly"]
    P1["Anonymize and aggregate, minimum group size"]
    P2["Bayesian update of priors by industry and country"]
    P3["Calibration: did reality land inside our ranges?"]
    P4["Retrain Idea Encoder and success models"]
    P5["Grow the eval set from failures"]
  end
  A1 --> P1 --> P2
  A1 --> P3
  A2 --> P4
  A3 --> P5
  A4 --> P2
  A5 --> P4
  P2 --> Q["Quality gate: evals and metrics must not drop"]
  P3 --> Q
  P4 --> Q
  P5 --> Q
  Q --> R["New versioned priors, models, prompts"]
  R --> S["Better defaults, ranges, matches, answers"]
  S --> A1
```

### 22.7 Voice mode
```mermaid
sequenceDiagram
  participant U as User
  participant B as Browser and orb
  participant G as Go API
  participant S as ElevenLabs speech-to-text
  participant C as Claude
  participant T as ElevenLabs text-to-speech
  U->>B: Speaks
  B->>G: Audio stream over WebSocket
  G->>S: Audio
  S-->>G: Partial and final transcript
  G-->>B: Transcript shown in chat
  G->>C: Normal agent turn with voice style
  C-->>G: Reply text and tool calls
  G-->>B: canvas.patch
  G->>T: Reply, sentence by sentence
  T-->>G: Audio chunks
  G-->>B: Audio plays, orb animates
  U->>B: Interrupts
  B->>G: Stop playback, cancel rest of reply
```

### 22.8 Guest to account
```mermaid
stateDiagram-v2
  [*] --> Visitor
  Visitor --> Guest: types first idea
  Guest --> Guest: chats within allowance
  Guest --> SignedIn: save, export, second idea, or limit reached
  Guest --> Removed: no sign-in for 7 days
  SignedIn --> SignedIn: links more sign-in methods
  SignedIn --> Removed: deletes account
  Removed --> [*]
```

### 22.9 Context across a user's ideas
```mermaid
flowchart TD
  P["Founder profile: location, currency, language, budget, hours, skills. Visible and editable"]
  I1["Idea A: own chat, canvas, assumptions"]
  I2["Idea B: own chat, canvas, assumptions"]
  I3["Idea C: own chat, canvas, assumptions"]
  P --> I1
  P --> I2
  P --> I3
  I1 -. "only when the user asks: mention, compare, search" .-> I2
```

### 22.10 Export to a repo
```mermaid
flowchart TD
  A["Click Create repo"] --> B{"Destination"}
  B -- "GitHub or GitLab" --> C{"Repo permission granted?"}
  C -- No --> D["Ask for repo permission, with explanation"]
  D --> C
  C -- Yes --> E["Pick template by business type"]
  B -- ZIP --> E
  E --> F["Claude fills in text only"]
  F --> G["Go validates files against the template"]
  G --> H["Preview: name, private by default, file list"]
  H --> I{"User confirms?"}
  I -- No --> J["Nothing created"]
  I -- Yes --> K["New repo, one commit, issues created"]
  K --> L["Optional: switch on the website tracker"]
```

### 22.11 How the parts talk
```mermaid
flowchart LR
  B["Browser: Next.js"]
  G["Go API"]
  M["ML service"]
  X["Claude, ElevenLabs, GitHub, GitLab, YouTube"]
  W["Exported websites"]
  B -- "REST: ideas, sliders, exports, settings" --> G
  G -- "SSE: chat text, canvas patches, status" --> B
  B <-->|"WebSocket: voice audio and transcripts"| G
  W -- "REST beacon: visits, clicks, sign-ups" --> G
  G -- "REST, internal only" --> M
  G -- "Official APIs and SDKs" --> X
```

### 22.12 Opening the control tower
```mermaid
flowchart TD
  A["Signs in: GitHub, Google or email"] --> B{"Role in app_metadata"}
  B -- user --> C["Normal workspace; /admin returns not found"]
  B -- admin --> D{"Two-factor code verified?"}
  D -- No --> E["Ask for authenticator code"]
  E --> D
  D -- Yes --> F["Control tower opens"]
  F --> G{"Dangerous action? rollback, kill switch, delete"}
  G -- Yes --> H["Ask for code again"]
  H --> I["Action runs and is written to the audit log"]
  G -- No --> I
  A --> J["New device or location: email alert to owner"]
```

### 22.13 Background jobs
```mermaid
sequenceDiagram
  participant U as User browser
  participant G as Go API
  participant Q as River queue in Postgres
  participant W as Go worker
  participant X as External services
  U->>G: Generate document or create repo
  G->>Q: Insert job
  G-->>U: Job started, progress stream opens
  W->>Q: Pick up job
  W->>X: Claude, Pandoc worker, GitHub or GitLab
  X-->>W: Results
  W-->>U: Progress updates via SSE
  alt Success
    W->>Q: Mark done, save output
    W-->>U: Done, link to result
  else Failure
    W->>Q: Retry with backoff
    Q-->>W: Gives up after max attempts
    W-->>U: Clear error, nothing half-created
  end
```

### 22.14 From code change to production
```mermaid
flowchart LR
  A["Push branch"] --> S["Security: secrets, CodeQL, gosec, dependencies, containers, RLS lint"]
  S --> B["Lint and unit tests"]
  B --> C["Engine property and golden tests"]
  C --> D["Build all services"]
  D --> E["Integration tests with Docker Compose"]
  E --> F["AI eval subset"]
  F --> G["End-to-end tests against the full stack"]
  G --> H{"Merge?"}
  H -- No --> A
  H -- Yes --> I["Database migrations"]
  I --> J["Staging deploy and smoke tests"]
  J --> K["Production deploy (manual approval)"]
  K --> L["Watch control tower: errors, latency, spend"]
```

### 22.15 Branching a conversation
```mermaid
gitGraph
  commit id: "Phone cases on TikTok"
  commit id: "Who buys? Teens, online"
  commit id: "Competitors found"
  branch premium-pricing
  commit id: "What if 40 dollars?"
  commit id: "Fewer sales, more margin"
  checkout main
  commit id: "Price set at 25"
  branch local-markets
  commit id: "Sell at weekend markets"
  branch summer-only
  commit id: "Summer markets only"
  checkout main
  commit id: "First results"
  merge premium-pricing id: "Use 40 dollar price in main"
```

### 22.16 Data model (main tables)
```mermaid
erDiagram
  USERS ||--|| FOUNDER_PROFILES : has
  USERS ||--o{ FOLDERS : owns
  FOLDERS ||--o{ IDEAS : contains
  USERS ||--o{ IDEAS : owns
  IDEAS ||--o{ BRANCHES : has
  BRANCHES ||--o{ MESSAGES : "points to latest"
  MESSAGES ||--o{ MESSAGES : "parent of"
  BRANCHES ||--o{ CANVAS_STATES : "versions"
  CANVAS_STATES ||--o{ SIMULATION_RUNS : produces
  IDEAS ||--o{ DOCUMENTS : generates
  IDEAS ||--o{ EXPORTS : creates
  IDEAS ||--o{ EXPERIMENTS : tracks
  EXPERIMENTS ||--o{ EVIDENCE_EVENTS : receives
  MESSAGES ||--o{ AI_TURNS : "logged as"
  USERS ||--o{ FEEDBACK : gives
```

### 22.17 Live sync across devices
```mermaid
sequenceDiagram
  participant P as Phone browser
  participant G1 as Go instance A
  participant DB as Postgres event log
  participant G2 as Go instance B
  participant L as Laptop browser
  P->>G1: Sends message
  G1->>DB: Save message, append event 41
  DB-->>G2: NOTIFY new event for this user
  G2-->>L: Event 41: message appears
  G1->>G1: Claude reply streams
  loop Every 50 ms
    G1-->>P: Text delta
    G1->>DB: Append delta event
    DB-->>G2: NOTIFY
    G2-->>L: Same text delta, typewriter on laptop too
  end
  G1->>DB: Reply saved, event 57
  Note over L,G2: Laptop sleeps, wakes later
  L->>G2: Reconnect: last seen event 57
  G2->>DB: Events after 57
  DB-->>G2: Missed events
  G2-->>L: Catch up
```

---

## 23. The control tower (super-admin)

Users see their own ideas and nothing else. Usage analytics, costs, model controls and everything else about the platform live in one private dashboard that only the developer's account can open.

### 23.1 How the super-admin account works
- **Same sign-in as everyone** (GitHub, Google or email), so it works from any laptop. What's different is the **role** attached to the account.
- **The role lives server-side** (in Supabase's `app_metadata`, which users can't edit). It can only be set directly in the database or with a command-line script, never through the app's UI. There's no "make me admin" button anywhere to attack.
- **Enforced by Go, not just hidden in the UI.** Every `/api/v1/admin/*` endpoint checks the role on every request. A normal user who guesses the URL gets "not found," as if the page doesn't exist.
- **Roles are a list, not a flag** (`user`, `admin`; room for `support` or `viewer` later), so adding a collaborator someday is a database change, not a rewrite.

### 23.2 Extra protection, because this account can do everything
- **Two-factor required** for the admin role: an authenticator app code (Supabase supports TOTP), with passkeys as a later option. Without the second factor, the account behaves like a normal user's.
- **Short admin sessions:** the control tower asks for the code again after a few hours, and again before dangerous actions (rollbacks, kill switches, deleting data).
- **New-device alert:** an email whenever the admin account signs in from a new device or location.
- **Audit log:** every admin action is recorded (who, what, when, from where) and can't be edited from the app.
- **Recovery plan:** backup codes stored offline, so losing a phone doesn't lock the owner out.

### 23.3 What's in the control tower
| Area | What it shows or does |
|---|---|
| **Overview** | Users today / this week, ideas created, first results, exports, real results coming in, spend vs. cap |
| **Usage analytics** | Funnels (first message → first result → saved → exported → real results), where people click, panels and tools used, drop-off points, countries, languages, business types (from PostHog and our own tables) |
| **AI and costs** | Spend by day and by feature (chat, voice, web search, titles), cost per session, tokens, cache hit rate, model used per role |
| **Quality** | Eval scores per release, number-check and citation-check failures, thumbs-down rate, guardrail trips |
| **Models and data** | Current versions of priors, Idea Encoder, success models, prompts; one-click rollback; calibration stats; drift alarms; data pipeline status (last refresh per source) |
| **Data pool** | Opted-in results per industry × country, which groups have passed the minimum size, review queue before priors updates ship |
| **Controls** | Kill switches (AI chat, voice, web search, exports, sign-ups), switch models, set spend caps and guest limits, feature flags |
| **Users** | Searchable list and user detail pages, with actions (section 23.4) |
| **Abuse and security** | Ban lists (accounts, IPs, email domains), suspicious activity (many guest accounts from one IP, unusual spend, rapid sign-ups), rate-limit hits, failed admin sign-in attempts |
| **Review queue** | Flagged ideas, reported content, failed exports, thumbs-down conversations (anonymized by default), appeals from banned users |
| **Communication** | Site-wide announcement banner, maintenance mode, email to users who opted in to updates |
| **Requests** | Data export and deletion requests from users (privacy law), with status and deadlines |
| **Access** | Sign-up mode: open, invite-only, or waitlist; invite codes; per-user limit overrides (extra AI or voice allowance) |
| **System health** | Errors (Sentry), latency, uptime, background jobs |
| **Audit log** | Every admin action |

### 23.4 User management
**User list:** searchable and sortable: email or display name, sign-in methods, guest or signed-in, joined, last active, country, ideas, exports, AI spend, voice minutes, status (active, suspended, banned), flags.

**User detail page:** account info, usage and spend over time, ideas list (titles and headline numbers only; content needs a reason, 23.5), sign-in history (dates, devices, approximate location), ban and action history.

**Actions** (each asks for a reason, confirms, and goes to the audit log):

| Action | What it does | How |
|---|---|---|
| Suspend | Temporary block (hours to weeks), with a message to the user | Supabase Auth's user ban with a duration; Go rejects their requests |
| Ban | Permanent block of the account | Same, with no end date; sign-in shows a short notice and how to appeal |
| Ban IP / IP range | Blocks all requests from an address | Go middleware checks a blocklist table; serious cases pushed to Cloudflare firewall rules at the edge |
| Block email domain | Stops sign-ups from throwaway email services | Checked at sign-up |
| Sign out everywhere | Ends all of the user's sessions | Supabase Auth |
| Reset or adjust limits | Give extra AI or voice allowance, or tighten it | Per-user override |
| Delete account | Removes the account and all their data | Soft delete for 30 days (recoverable), then permanent; exports already in their own GitHub/GitLab stay theirs |
| Export their data | Builds the user's data download (for privacy requests) | Same as the user's own "export my data" |

**Notes on IP bans:**
- They're a blunt tool. Many people share one IP (schools, offices, phone networks), and VPNs get around them easily. So IP bans expire by default (for example after 30 days), and abuse is mainly handled with rate limits, CAPTCHA on sign-up, and account bans.
- IP addresses count as personal data under GDPR, so they're kept only as long as needed for security (for example 90 days in logs), and the privacy policy says so.

**Automatic protection** (so the admin isn't the only defense): alerts when one IP creates many guest accounts, when a user's spend spikes, or when someone repeatedly tries prompt-injection; optional auto-suspend that the admin reviews.

### 23.5 Privacy, even for the admin
- Analytics are **aggregated by default**. The control tower shows patterns, not people.
- Opening a specific user's idea or chat requires typing a reason (for example "investigating a reported bug"); the access is logged.
- The privacy policy says plainly what the operator can see and when.

---

## 24. Engineering foundations and gaps found in review

A review of the whole plan for things a real team would need that weren't written down yet. Ordered by how badly they'd hurt if missed.

### 24.1 The engine's math (the most important gap)
The engine is the heart of the product, and these details decide whether its numbers make sense.

**Correlated assumptions.** If the engine draws price and conversion independently, it will happily simulate "high price *and* high conversion," which is unrealistic and makes results too optimistic.
- Price affects demand through an explicit **price elasticity** block: raise the price, conversion falls by a typical amount for the industry (from priors).
- Other natural pairs are linked too (ad spend ↔ visitors, capacity ↔ staff, season ↔ demand).
- Remaining dependencies use a **correlation matrix** applied when drawing samples (Gaussian copula), with sensible defaults per business type.

**Distributions for user ranges.** A user's "low / most likely / high" becomes a **PERT distribution** (the standard for expert estimates: smooth, weighted toward the most likely value). Percentages that must stay between 0 and 1 use Beta distributions; counts use Poisson or negative binomial.

**Time step.** The engine runs **weekly** (so "week 2 of January" is a real point) and rolls up to months and quarters for charts. Calendar-aware: real dates, month lengths, holidays and seasonality by country.

**Money handling.** Amounts stored as integers in the smallest unit (cents) with an explicit currency, never as floating-point dollars. Avoids rounding drift in sums over thousands of runs.

**Reproducible runs.** Every simulation stores its random seed plus the versions of the engine, priors and models it used. Same inputs + same versions = the exact same result, every time. This is what lets the platform answer "why did my numbers change?"

**Goal solver details.** "What would have to be true" uses root-finding (bisection) over the engine, with the same random draws reused across attempts (common random numbers) so the answer is stable rather than noisy.

**Real-results updates (closing the loop).** Uses conjugate Bayesian updates, which are instant and exact:
- Conversion and other rates: Beta prior + observed successes and trials → Beta posterior.
- Counts per week (bookings, orders): Gamma prior + observed counts → Gamma posterior (Gamma-Poisson).
- Amounts (order value, price paid): Normal prior updated with observed mean and spread.

#### Where the formulas come from
Math is math, but each formula should come from an established, cited source, not be invented. Every formula the engine uses gets an entry on the public methodology page: the formula, what it means in plain English, its source, and the test that checks it.

| Area | Formulas | Standard sources |
|---|---|---|
| Unit economics | Contribution margin, break-even units = fixed costs ÷ (price − variable cost per unit), customer acquisition cost, payback period, lifetime value | Corporate finance and managerial accounting textbooks (e.g. Brealey, Myers & Allen, *Principles of Corporate Finance*); Damodaran's valuation material |
| Cash flow | Cash at end = cash at start + money in − money out; working capital (paying for inventory before it sells); runway | Accounting identities (any financial accounting textbook) |
| Subscriptions | Customers next month = customers × (1 − churn) + new customers; revenue per period | Cohort and retention models used across SaaS analytics |
| Price and demand | Constant-elasticity demand: quantity ∝ price^elasticity | Microeconomics (e.g. Varian, *Intermediate Microeconomics*); elasticity values from published empirical studies and our priors |
| New product and feature adoption | **Bass diffusion model**: adoption over time driven by innovators and imitators | Bass (1969), "A New Product Growth Model for Consumer Durables"; widely used in marketing science |
| Uncertainty and simulation | Monte Carlo simulation, PERT distributions, correlated sampling (Gaussian copula), common random numbers | Glasserman, *Monte Carlo Methods in Financial Engineering*; project management (PERT) literature |
| Learning from real results | Conjugate Bayesian updates (Beta-Binomial, Gamma-Poisson, Normal) and hierarchical models | Gelman et al., *Bayesian Data Analysis* |
| Survival | Kaplan–Meier survival curves, hazard rates by industry | Survival analysis texts; BLS methodology |
| Forecast evaluation | Interval coverage, calibration, proper scoring rules | Hyndman & Athanasopoulos, *Forecasting: Principles and Practice* (free online) |
| Feature mode | Incremental (with vs. without) cash flows, payback, net present value | Capital budgeting chapters of corporate finance textbooks |

These live in code as small, separately tested functions (`api/internal/sim/formulas/`), one per formula, each with a citation comment and tests against worked examples from the source.

#### Is this prediction modeling?
Partly, and it's worth being precise, because it's a mix of three kinds of modeling:

1. **The simulation engine is a structural (driver-based) model.** It doesn't predict on its own. It says "*if* these assumptions hold, here's the range of outcomes." That's scenario analysis and probabilistic forecasting *conditional on assumptions*. Finance teams, project managers and engineers use exactly this.
2. **Our trained models are predictive models** in the machine-learning sense: they learn from hundreds of thousands of real outcomes to predict how ideas like yours tend to go (supervised learning).
3. **The Bayesian updates turn it into real forecasting over time.** Once real results arrive, assumptions stop being guesses and become estimates learned from evidence. And calibration tracking (section 19.2) measures how often the forecasts turned out right.

So it's not "one step down" from prediction modeling. It's a **decision-support system** combining structural modeling (why the numbers are what they are), predictive modeling (what usually happens), and Bayesian learning (what's happening for you). Pure prediction models are often black boxes; the structural part is what lets the app say *which assumption* to test first.

**Engine tests beyond hand-calculated examples:**
- **Property tests:** rules that must always hold, checked on thousands of random inputs. Examples: more customers never lowers revenue; higher costs never raise profit; zero sales means zero revenue; cash at month end = cash at start + money in − money out.
- **Golden tests:** fixed scenarios whose full output is saved; any change to the output fails the test until reviewed.
- **Statistical tests:** sampling from a known distribution reproduces its mean and spread within tolerance.

#### As built (step 2, 2026-12-17)
Code: `api/internal/sim` (engine), `api/internal/priors` (benchmarks and starting models), `api/internal/fx` (exchange rates), `api/internal/agent/tools.go` (Claude's tools).

- **Blocks.** A model is a list of up to 24 blocks, each one of 22 kinds: revenue (sales, subscription, service, marketplace, audience, contracts), costs (fixed, marketing, staff, sales share, start-up), money (savings, loan, owner pay, tax), time, and feature mode (baseline, feature, and four effects). One table (`kinds.go`) defines every field's limits, units and help text. The validator, Claude's tool description and the web app's labels (`GET /api/v1/engine`) all read it, so they can't disagree.
- **Calendar.** Real dates. Runs are cut at every week and month boundary, so monthly totals are exact and weekly cash is real (the skeleton was monthly only).
- **Distributions.** Ranges people give are PERT. Benchmarks are different: their low and high are the 10th and 90th percentiles of real businesses, so they're drawn as a split normal through those three points (on the log-odds scale for shares). Fitting PERT to them failed: its bounded tails can't reach wide benchmarks.
- **Correlation.** One-factor Gaussian copula: demand numbers move together (ρ 0.5), spending numbers too (ρ 0.3). Price elasticity defaults to −1.76 (range −2.62 to −0.5), from Tellis (1988) and Bijmolt et al. (2005).
- **Luck.** Monthly sales get Poisson noise on top of the drawn rates, so a small business has realistic month-to-month swings.
- **Common random numbers.** Every number draws from its own stream, seeded by its address. Changing one block doesn't reshuffle the others, and stress tests, goal-seek and the tornado chart replay the same draws.
- **Widening.** Industry averages are narrower than single businesses. Measured on gross margin across the nine types (IRS industry figures against SEC company spread), single businesses spread a median **1.6×** as far on the log-odds scale. Ranges that describe industries are widened by that, and by a further **1.25×** outside the US (a judgement call, revisit with non-US data). Stock and receivables shares from large public companies aren't widened.
- **Evidence weights** (power prior): sales 1, website 0.5, interviews 0.25, poll 0.1. One piece of evidence counts as at most 100 observations.
- **Currencies.** European Central Bank daily reference rates, fetched by the server, cached six hours, falling back to the last good rates. Rates are frozen into each idea's model, so numbers don't drift day to day.
- **Claude's tools.** `look_up_benchmarks`, `run_simulation` (the whole model every time), `add_evidence`, `solve_for_goal`, `stress_test` and `check_similar_businesses` (the SBA model, US only; saved with the idea and never part of the simulation). A cited benchmark ID always gets the server's numbers, never Claude's. Claude only sees results in whole currency units.
- **Limits.** At most two simulations run at once (192 MB container). 10,000 runs take about 0.2 s, a feature model about 0.55 s, a full stress test about 0.9 s.
- **Old runs.** Runs saved by the skeleton engine (`skeleton-1`) are skipped when an idea loads; nothing was deployed with them.

### 24.2 Background jobs
Several tasks take too long for a normal request: generating a solution document, creating a repo, competitor research, embedding, PDF/Word conversion, nightly aggregation, sending emails.
- **Job queue in Postgres** using **River** (a Go job queue built on the same `pgx` driver). No extra infrastructure: jobs live in the database we already have.
- The request starts a job and returns at once; progress streams to the browser (SSE) or shows in the UI ("Your document is being written… 3 of 9 sections").
- Retries with backoff, timeouts, a dead-letter list visible in the control tower.
- **Scheduled jobs** (nightly aggregates, cache refresh, deleting expired guest accounts) run through River's scheduler. The offline data and training pipelines run as GitHub Actions on a schedule.
- Diagram: section 22.13.

**Why not BullMQ or Redis?**
- **BullMQ is a Node.js library.** Our backend is Go, so it doesn't fit.
- **Redis-based Go queues exist** (Asynq), but Redis is one more service to host, pay for, secure, back up and monitor.
- **A Postgres queue can be transactional:** "save the idea" and "queue the document job" happen in one database transaction, so a job can never exist without its data, or the data without its job. With a separate Redis, a crash between the two leaves them out of sync.
- **Our volume is low** (a few jobs per user action, not thousands per second). Postgres handles that easily.
- **When to switch:** if jobs ever reach thousands per second, or if Redis is added anyway for caching, revisit with Asynq. The job code is behind a small interface, so the switch is contained.

**Rate limiting without Redis:** at first, one API instance keeps limits in memory. When running more than one instance, limits move to Postgres (or a free managed Redis such as Upstash, used only for counters).

### 24.3 Storage size and the free tier (a real constraint)
- 600,000+ past launches × 384-number embeddings ≈ 0.9 GB of vectors before indexes. **Supabase's free tier database is 500 MB.** It won't fit.
- **Options:**
  1. **Supabase Pro** (paid monthly plan, larger database). Simplest: one database for everything.
  2. **Half-precision vectors** (pgvector's `halfvec`) halve the size; combined with indexing only launches that have useful descriptions, it may fit a smaller paid tier.
  3. **Separate vector store** for past launches (for example LanceDB as files inside the ML service, or a managed vector database's free tier), keeping Postgres for app data.
- **Recommendation:** start with option 3 (LanceDB inside the ML service: free, fast, no extra service), keep user data and knowledge chunks in Supabase. Revisit if it gets awkward.
- Raw datasets stay out of the database entirely (Parquet files in S3).

### 24.4 Running cost (since this is self-funded)
Rough monthly picture at small scale; check current prices before committing.

| Item | Likely cost |
|---|---|
| AWS: one EC2 t4g.small (web, Go API, ML service, worker in Docker), public IP, disk, Route 53, S3, SES, CloudWatch | About $20 a month; new-account credits ($100–200) cover the first months (section 24.14) |
| Supabase | Free to start; Pro plan if storage or backups require it |
| Claude API | Usage-based; capped by the global spend cap |
| Web search | Usage-based, per search; capped per idea |
| ElevenLabs | Plan-based; capped by voice minutes |
| SMS (phone sign-in) | $0 while switched off |
| Email (Amazon SES) | Pennies at this volume |
| Sentry, PostHog | Free tiers |
| Domain | About $10–15 a year |

- **One monthly budget number** set in the control tower (for example $50). The spend caps for AI, search and voice are derived from it, and the control tower shows a forecast for the month.
- **What's left for AI:** about $20 of the $50 goes to hosting, leaving about $30 for Claude, web search and voice. The spend caps are derived from that remainder.

### 24.5 Email
- Supabase's built-in email sender is heavily rate-limited and meant for testing. Production needs a real email provider (**Amazon SES**, connected to Supabase as its SMTP server) for sign-in emails. SES starts in a sandbox; request production access before launch.
- Same provider for: test reminders and result nudges (opt-in), admin alerts (new-device sign-in, spend spikes, failed jobs), data-export-ready emails, ban and suspension notices.
- Templates in the user's language; every non-essential email has an unsubscribe link.

### 24.6 Security, beyond the admin account
- **Rendering AI output safely:** Claude's replies are Markdown. They're rendered with a sanitizer (no raw HTML, safe links only), so a crafted reply can't inject scripts (XSS).
- **Prompt injection from the web:** competitor pages and search results can contain hidden instructions. Retrieved content is wrapped as clearly marked data in the context, the prompt says it's never instructions, and since tools are limited and validated, the worst case is a bad sentence that the checks catch.
- **The website tracker can be faked.** Anyone could send fake "visits" to inflate someone's evidence. So: each exported site gets a signed key; events are rate-limited per site and per IP; bot traffic is filtered; implausible jumps (10,000 visits in a minute) are quarantined; the evidence panel shows data quality. Evidence only enters the shared data pool after these checks.
- **Row-level security (RLS) from the first migration:**
  - Every table is created with RLS enabled and explicit policies (for example: a user can read and change only rows where `owner_id` is their ID; branches and messages inherit through their idea).
  - **Go queries as the user.** For user requests, Go sets the signed-in user's identity on the database connection for that transaction, so RLS actually applies to everything Go does on their behalf. A bug in Go's own checks still can't leak another user's data.
  - **The all-powerful service key is used only for jobs and admin actions**, in a separate code path, and admin use is audited.
  - **Enforced in CI:** a check fails the build if any table lacks RLS or policies (Supabase's database linter), and policy tests (pgTAP) prove that user A can't read user B's ideas, branches, messages, documents or evidence.
  - Guest accounts are real (anonymous) users, so RLS covers them too.
- **Standard web hardening:** Content Security Policy, secure cookies, CORS limited to our domains, HTTPS everywhere, security headers.
- **Secrets:** in each host's secret manager; separate keys per environment; a written rotation checklist for when a key leaks.
- **Dependencies:** Dependabot and `govulncheck` / `pip-audit` / `npm audit` in CI.

### 24.7 Dev environment, testing and delivery
**Local setup in one command:** Docker Compose runs Postgres (with pgvector), the ML service and the document worker; Go and Next.js run natively with hot reload. A `Taskfile` (or Makefile) wraps the common commands: `task dev`, `task test`, `task eval`, `task seed`.

**Seed data:** a small fake dataset (a few hundred launches, sample priors, demo users, a sample idea at every canvas stage) so the app runs fully offline in development without the real datasets.

**Database migrations** as versioned SQL files (Supabase migrations), applied automatically in CI and on deploy. Never hand-edit production.

**Environments:** local → CI (every pull request runs the full stack in Docker Compose and the end-to-end tests against it) → staging → production. Staging and production are two Compose stacks on the same EC2 instance (`staging.` subdomain, separate Supabase project and keys, small caps).

**Testing layers:**

| Layer | What | Tool |
|---|---|---|
| Unit | Functions in each language | Go `testing`, pytest, testthat (R), Vitest |
| Engine | Property, golden and statistical tests (24.1) | Go + `rapid` (property testing) |
| Contract | REST API matches the OpenAPI spec | Generated client + schema tests |
| Integration | Go + real Postgres + ML service together | Docker Compose in CI |
| End to end | User workflows (section 18) in a real browser, at several screen widths | Playwright |
| AI evals | Chat behavior (7.14) | Our eval runner |
| Model evals | Our models (7.13) | Python |
| Load | Simulation and chat endpoints under load | k6 |
| Data quality | Pipeline outputs have the expected shape and sane values | pandera (Python), `validate` (R) |

**CI/CD** (GitHub Actions): lint → unit and engine tests → build → integration tests → AI eval subset → preview deploy → (on merge) migrations → staging → production. Diagram: section 22.14.

**Security checks on every push and pull request:**

| Check | What it catches | Tool |
|---|---|---|
| Secret scanning | API keys, passwords or tokens committed by accident | gitleaks (also as a local pre-commit hook), plus GitHub secret scanning and push protection |
| Code scanning | Injection, unsafe code patterns, weak crypto | GitHub CodeQL (Go, TypeScript, Python), gosec (Go), Semgrep rules |
| Dependency vulnerabilities | Known-vulnerable libraries | govulncheck, pip-audit, npm audit, Dependabot alerts and update PRs |
| Container scanning | Vulnerable packages in Docker images | Trivy |
| Database security | Tables without RLS, risky functions, exposed views | Supabase database linter + pgTAP policy tests |
| License check | Dependencies with incompatible licenses | License scanner in CI |
| Dynamic scan (weekly) | Missing headers, common web vulnerabilities on the running preview site | OWASP ZAP baseline scan |

**Repo rules:** `main` is protected; changes go through pull requests; all checks must pass before merging; no force pushes; secrets only in GitHub's encrypted secrets, per environment. Deploys to production need the checks green and run from `main` only.

**Feature flags** (in the database, controlled from the control tower) so unfinished features can ship turned off, and new ones can be turned on for the admin first.

### 24.8 Reproducibility and change history for users
- Saved results never change silently. When priors or models update, saved ideas show "Defaults were updated in [month]. Rerun to see the new numbers?" with a before/after comparison.
- Every idea has a history: each version records its assumptions, seed and the versions of everything used.
- **Undo / redo** on the canvas (it's just stepping through canvas-state history).

### 24.9 Workflow gaps
- **Bring your own numbers:** people with an existing side hustle or a company feature already have data. Upload a CSV or Excel file (sales history, website stats, current metrics) → the app maps the columns, shows what it found, and uses it as the baseline or as evidence. Direct connections (Shopify, Stripe, Etsy, Google Analytics) are a post-launch addition.
- **First-time guidance:** a short, skippable tour of the workspace the first time, and good empty states ("Your model will appear here as we talk").
- **Keyboard shortcuts:** new idea, focus chat, run, undo/redo, toggle voice, switch canvas tabs.
- **Notification center:** in-app list of finished jobs, test milestones and updates.
- **Printing:** the results page and document have print-friendly styles.

### 24.10 Data pipeline quality
- Schema and value checks after every download and cleaning step (a column changes name upstream, a file comes back empty, a rate jumps from 3% to 300%): the pipeline stops and alerts instead of publishing bad priors.
- Each priors file records which raw files it came from (the manifest), so any number can be traced back to its source file.

### 24.11 Legal and terms
- Terms of service and privacy policy pages, written for this product (a template plus edits; not legal advice).
- **Disclaimer** everywhere results appear: estimates, not financial, legal or tax advice.
- **Third-party terms to follow:**
  - YouTube API: show YouTube branding on videos, refresh or delete stored API data within the period their terms set.
  - Product Hunt: non-commercial use.
  - ICPSR and Kaggle dataset licenses: attribution on the methodology page.
  - ElevenLabs: voices used within their terms; no cloning.
  - Anthropic usage policies.
- **Attribution page:** every dataset and API credited.

### 24.12 Your own tools (since this is your app)
- **Lab mode** (admin only): see the raw canvas state, seeds, model and prompt versions behind any result; rerun any of your own sessions with a different prompt or model to compare.
- **Engine CLI:** run the engine from the terminal with a JSON file of assumptions, for quick experiments and debugging without the UI.
- **Runbooks:** short written steps for the bad days: spend spike, Claude outage, leaked key, bad priors release, database restore.
- **Architecture decision records:** the decisions log (section 2) plus one short file per big decision in `docs/decisions/`, so future you remembers why.

### 24.13 Last gaps
- **Resumable streams:** if the connection drops or the page refreshes mid-reply, the browser reconnects and resumes from the last event it received (SSE's `Last-Event-ID`); the reply keeps generating on the server meanwhile, so nothing is lost or paid for twice.
- **Time zones:** everything stored in UTC; shown in the user's time zone; the engine's calendar uses the business's location (a Paris business has Paris holidays even if the user is in New York).
- **Number and date formats** follow the user's locale (1,000.50 vs 1.000,50; dates day-first or month-first), using the browser's built-in `Intl` formatting.
- **Offline and slow connections:** clear "reconnecting" state; actions taken while offline are refused with a message, never silently lost.
- **Accessibility of charts:** every chart has a text summary and a data table view for screen readers.

### 24.14 Hosting on AWS (decided 2026-12-08)
**Why AWS:** one provider for compute, storage, email, DNS, secrets and logs instead of Vercel + Fly.io + R2 + Resend, and it's the cloud most employers use. Supabase stays (Postgres, Auth, RLS, pgvector): rebuilding guest accounts, identity linking, OAuth and two-factor on Cognito would be weeks of work for nothing the user sees, and RDS would cost $15+ a month after credits.

**What runs where:**

| Piece | AWS service | Notes |
|---|---|---|
| Next.js, Go API, ML service, document worker | **EC2** (one Graviton `t4g.small`, 2 GB, arm64) running **Docker Compose** | Caddy in front for HTTPS (automatic certificates) and routing: `/api/*` → Go, everything else → Next.js. SSE and WebSockets pass straight through |
| Container images | **ECR** | Built for arm64 in GitHub Actions; old images expire by lifecycle rule |
| Exports, raw data, model files, backups | **S3** | Private buckets; downloads through short-lived signed URLs |
| Email | **SES** | Supabase sign-in emails over SMTP, plus app emails |
| Secrets | **SSM Parameter Store** (SecureString) | Free tier; the instance reads them at start-up through its IAM role. No keys on disk in the repo |
| Logs, metrics, alarms | **CloudWatch** | Docker log driver ships container logs; alarms for CPU, memory, disk, 5xx rate; Sentry and PostHog stay for app errors and product analytics |
| DNS | **Route 53** | Domain, `staging.` subdomain, SES verification records |
| Cost guard | **AWS Budgets** | Alerts at 50%, 80% and 100% of the monthly hosting share |
| Deploys | **GitHub Actions → OIDC role → SSM Run Command** | No long-lived AWS keys in GitHub, no SSH port open; the instance pulls the new images and restarts the stack |
| Infrastructure | **Terraform** (`infra/`) | VPC, security group, instance, roles, buckets, ECR, DNS, budgets: all in code, reviewed in pull requests |

**Why not the other AWS options:**
- **App Runner:** closed to new customers since April 30, 2026, and it doesn't support WebSockets (voice needs them).
- **Amplify Hosting:** its server-side rendering support officially covers Next.js 12–15; we'd be pinned to an older Next.js, and it's one more product to learn for one piece.
- **ECS Fargate + load balancer:** the right shape at scale, but the load balancer alone is about $16+ a month before any containers run. The same images move to ECS without code changes when traffic justifies it.
- **Lambda:** long-lived SSE streams, WebSockets and the in-memory ONNX models fit a server better than functions.

**What you'll learn by doing it:** IAM (roles, least privilege, OIDC), VPC and security groups, EC2, ECR, S3, SES, Route 53, Parameter Store, CloudWatch, Budgets, and Terraform.

**Account setup (owner):** create the AWS account, turn on MFA for the root user and then stop using it, create an admin user in IAM Identity Center, set a billing alert, pick one region (default `us-east-1`). New accounts get $100–200 in credits; the Free plan ends after six months or when credits run out, so upgrade to the Paid plan before then to keep the account and any remaining credits.

---

## 25. Open questions

### 25.1 Decided by the owner (2026-12-08)
1. **Name:** Hendrix (working name; check trademark and domain before buying).
2. **Monthly budget:** $50/month. All spend caps derive from it.
3. **Guest allowance:** 1 idea, 10 messages (enough for first results and one competitor scan). Sign in to save, export, use voice or continue.
4. **Interface languages:** English only at launch, with all interface text in translation files from day one. The AI chat replies in any language regardless.
5. **Starting model:** Claude Opus 5.5 for the main chat; Claude Haiku 5.5 for auto-titles. Evals decide later whether a cheaper model holds up for any role.

### 25.2 Recommended defaults (change any of them)
| Question | Default |
|---|---|
| Vector storage | LanceDB inside the ML service |
| ML service hosting | Same EC2 instance as everything else; move to its own instance or ECS only if memory runs out |
| Raw data home | Local disk now, S3 once the pipeline is scheduled |
| Daily chat limit per user | 50 messages; voice 15 minutes |
| Web search budget | 5 searches per idea per day; results cached 7 days |
| YouTube quota | Cache by topic, shared across users |
| Data pool minimum group size | 20 independent results, plus manual review before release |
| ElevenLabs | Cheapest paid plan; 4 voices at launch (2 English, plus 1 each for the next two languages) |
| GitHub repo permission | GitHub App with per-repo access; GitLab via OAuth with the narrowest scope that can create projects |
| Landing page templates first | Product pre-order and local-service booking (cover most ideas), then the rest |
| SMS provider (when switched on) | Twilio via Supabase |

### 25.3 Decided later, by data
- Claude model per role (Opus 5.5 vs. Haiku 5.5): decided by the evals.
- Which national statistics sources to add: decided by where users come from.
- Whether quantization stays at 8-bit: decided by the model evals.

### 25.4 To confirm before launch
- Terms: ICPSR Kickstarter data, Product Hunt API, Anthropic terms for training the classifier on generated examples, YouTube API data retention.
