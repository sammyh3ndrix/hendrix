# Hendrix: Solution Document

**Author:** Samuel Onuoha
**Version:** 1.0 (final planning copy), December 2026
**Status:** Planning is complete. Building has started at step 0 (project foundation).
**Repository folder:** `business-idea-simulator/` (the project's earlier working name)

---

## Contents

1. Executive summary
2. Problem and audience
3. What Hendrix does
4. Product walkthrough
5. Architecture
6. AI and ML design
7. Simulation engine and math
8. Data sources and pipeline
9. Data contracts and data model
10. Security and privacy
11. Hosting on AWS
12. Engineering practices
13. Cost and budget
14. Build order
15. Risks and open items
16. Appendix A: Decision log
17. Appendix B: Limits and defaults

---

## 1. Executive summary

Hendrix is a free web app that helps people test a business idea before they spend money on it. A user describes the idea in plain language, in any language and for any country. Hendrix interviews them by chat or voice, builds a financial model from their answers, and runs it 10,000 times to show the range of ways the first year could go, including cash. It then puts that plan next to what actually happened to similar businesses, using public data and models trained on hundreds of thousands of real launches and loans. The gap between the two tells the user which assumption to test first.

It does not stop at a report. Hendrix finds real competitors and their prices, learning resources and funding programs, all with links. It exports a solution document and a starter repository with a landing page built to test the riskiest assumption. When real results come back from that page or from the user, Hendrix updates the assumptions with the evidence and reruns the model.

The same engine answers a second question for product managers: is a new feature inside an existing company worth building?

**Design rule:** the language model talks; code does all the math. Claude (Opus 5.5 for chat, Haiku 5.5 for titles) interviews, structures and explains. Every number it shows comes from a tool: the Go simulation engine, the Python ML service or the R-built priors. Go checks every number, citation and chart reference before it reaches the screen.

**Stack at a glance**

| Layer | Choice |
|---|---|
| Frontend | Next.js and TypeScript |
| Backend, agent loop, simulation engine | Go |
| ML training and serving | Python: PyTorch, XGBoost, ONNX Runtime, FastAPI |
| Statistics (offline) | R: priors, survival curves, methodology report |
| Database and auth | Supabase: Postgres, Auth, row-level security, pgvector |
| Vector store for past launches | LanceDB inside the ML service |
| Language models | Claude Opus 5.5 (chat), Claude Haiku 5.5 (titles) |
| Voice | ElevenLabs speech-to-text and text-to-speech |
| Hosting | AWS: one EC2 Graviton instance running Docker Compose, plus ECR, S3, SES, Route 53, SSM Parameter Store, CloudWatch, Budgets; all in Terraform |
| Budget | $50 a month in total: about $20 hosting, about $30 for AI, search and voice |

Hendrix is a personal portfolio project, built the way a startup would build it, to learn and to show the work.

---

## 2. Problem and audience

### 2.1 The problem

People with a business idea usually do not know their numbers. They guess a price, a conversion rate and a monthly cost, and get one number out of a spreadsheet or a business-plan tool. That number hides how uncertain every input is. It also says nothing about what happened to people who tried something similar. Existing tools either assume finance knowledge, charge around $29 a month, or give an AI opinion or "viability score" that cannot be traced back to anything.

### 2.2 Who it is for

- **Side hustlers and first-time founders (primary).** They do not know their numbers, will not pay a monthly fee, and existing tools assume finance knowledge. They are the largest group the market does not serve.
- **Product managers and engineers (feature mode).** They ask what a new feature is worth to an existing product. The same engine answers this with a with-and-without comparison.

Hendrix handles any kind of business: food, services, retail, creative work, local and online businesses, and software. Most ideas are not apps, so the design is broad on purpose.

### 2.3 What makes it different

- Free.
- Conversational: the user describes the idea and the AI asks follow-up questions.
- Ranges, not single numbers.
- Grounded in public data, with a source on every default.
- Tells the user what to test first, instead of giving a score.
- Closes the loop: real test results update the plan.

### 2.4 Competitors

| What Hendrix does | Who else does it | How Hendrix differs |
|---|---|---|
| AI business plan | Upmetrics, LivePlan, Bizplanr, IdeaBuddy | They produce documents with single-number projections. Hendrix gives simulated ranges, checked against real outcomes, with sources. |
| Idea validation score | IdeaProof and similar validator tools | They give an AI opinion or score. Hendrix gives numbers that can be traced and a test to run. |
| Monte Carlo projections | Revenue Map, MonteSheet | Aimed at investors and finance professionals, and paid. Hendrix is free, conversational and built for beginners. |
| Spreadsheet-style modeling | ProjectionHub, Causal, Runway | Built for people who already model. Hendrix builds the model through conversation. |
| Competitor research | ChatGPT and Claude deep research, Upmetrics | Hendrix ties competitor prices directly into the model and the reality check. |
| Website to test the idea | Lovable, Bolt, Durable, Carrd | They build sites. Hendrix builds a site around the one assumption the plan depends on. |
| Feature business cases | Spreadsheets, product analytics tools | Same engine, run with and without the feature. |

The largest competitor is plain ChatGPT or Claude: free, already open in people's browsers, and good enough for many. Hendrix wins only where a general chatbot is weak: consistent numbers, real outcome data, sourced facts, saved work and the hand-off to a real test. Research in December 2026 found no product that does all of these together. A feature list alone is easy to copy, so the parts that are hard to copy are the closed loop from simulated to real results and the data that loop collects (section 4.8).

---

## 3. What Hendrix does

### 3.1 Five steps

1. **Understand.** Chat about any idea: a new business anywhere, or a feature inside an existing company.
2. **Model.** Build a financial model from building blocks and simulate 10,000 outcomes, including cash.
3. **Reality-check.** Compare the plan with what happened to similar businesses, using public data and Hendrix's own trained models.
4. **Research.** Find real competitors, prices, rules and learning resources, with links.
5. **Hand off.** Produce a solution document, a website to test demand, and a list of experiments as GitHub or GitLab issues. Then take the test results back in and update the plan.

**One-line pitch:** Describe any idea. Get an honest plan, a reality check from real data, and a kit to test it this week.

### 3.2 Plan versus reality

Every result shows two things side by side:

1. **Your plan:** what the user's assumptions imply, from 10,000 simulations.
2. **Reality:** what happened to similar businesses, from public data and models trained on real outcomes.

The gap between them is the product. For example: "Your plan assumes 8% of visitors buy. Similar launches converted about 2%. That one assumption is the difference between profit and loss, so test it first."

### 3.3 Why not just wrap a chatbot?

A wrapper (a user interface plus a prompt sent to a general model) could be built in a weekend and would give advice that sounds reasonable. It can even write a quick Monte Carlo script in its code tool. It falls short on this problem in specific ways:

| | Wrapper | Hendrix |
|---|---|---|
| Numbers | Generated fresh each time; can change between runs; can be invented | Computed by a tested engine; same inputs give the same answer |
| Benchmarks | Whatever the model remembers, unsourced, possibly out of date | Curated public data, refreshed on a schedule, every default cited |
| Reality check | Opinion | Models trained on hundreds of thousands of real launches and loans, with measured accuracy |
| Similar businesses | Vague or made-up examples | Real past launches, searchable, with outcomes |
| Consistency | Varies with phrasing | Structured assumptions, same pipeline every time |
| Proof of quality | None | Eval set, model metrics, published methodology |
| Cost control | Every interaction is a large model call | Sliders, reruns and search cost nothing; the AI is used only for language |
| Memory | Lost when the chat ends | Saved ideas, versions and comparisons |

Hendrix does not try to out-reason Claude or GPT. It uses one. It is better on this problem because the language model sits inside a system built for it: curated data, trained models, a deterministic engine, and checks around every answer. The model is a component, not the product.

Coding agents such as Claude Code and Codex are tools for writing software. They help build Hendrix, but they are not something its users run.

When frontier models improve, Hendrix improves with them: a stronger model is a better interviewer and explainer, while the data, engine and evals stay the same. Go talks to the model through one small interface, so changing model versions is a configuration change plus an eval run.

---

## 4. Product walkthrough

### 4.1 Site structure

The home page is also the marketing page. Its hero section has a chat box: "Describe your business idea." Typing in it starts a real session at once. Below it: how it works, an example result, plan versus reality, data sources, the comparison with a plain chatbot, and an FAQ. This combines the trust of a marketing site with the instant start of a chat product, the same pattern Lovable, v0 and Bolt use.

| Area | Pages |
|---|---|
| Public | `/` (landing page with chat box), `/how-it-works`, `/methodology` (the R methodology report, public to build trust), `/example` (a full sample result), `/privacy`, `/terms` |
| App | `/chat/:id`, `/ideas/:id` (assumptions, results, what to test first), `/ideas/:id/export`, `/ideas` (my ideas), `/feature-mode`, `/settings` |
| Admin | `/admin`, the control tower (section 10.5). Returns "not found" to everyone except the super-admin. |

Hendrix is a web app only. Pages are responsive and work in a phone browser, but there is no native mobile app; that is a post-launch decision.

### 4.2 Accounts: guest first, account when it matters

1. A visitor types an idea. The app silently creates an **anonymous account** in Supabase Auth so the chat has somewhere to be stored.
2. Guests get **1 idea and 10 messages**: enough for first results and one competitor scan.
3. To save, export, use voice, start a second idea or keep going, they sign in. The anonymous account is linked to the new identity, so everything done as a guest is kept.
4. Guest sessions that never sign in are deleted after 7 days.

**Sign-in options (all through Supabase Auth):**

- GitHub and Google (one click).
- Email: magic link or password.
- Phone number with a text-message code. This is **built but switched off at launch**; it appears only when an SMS provider key is added (Twilio through Supabase). When it is on, it is protected against SMS-pumping abuse with a CAPTCHA (Cloudflare Turnstile or hCaptcha, both supported by Supabase), per-number and per-IP rate limits, and country restrictions.
- All methods can be linked to one account.

**Repository permission is separate from sign-in.** Sign-in reads only the profile and email. Permission to create repositories is requested only when the user first clicks an export button, with a clear explanation. GitHub uses a GitHub App with per-repository access; GitLab uses OAuth with the narrowest scope that can create projects.

Supabase Auth handles the hard parts: OAuth flows, sessions, token refresh, anonymous accounts and identity linking. Next.js uses the Supabase client; Go only verifies the token on each request.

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

### 4.3 The workspace: canvas on the left, chat on the right

The main screen is split. A live canvas (charts, model, numbers) takes about 60% of the width on the left; the chat takes about 40% on the right. Both update together, which makes the AI's work visible and checkable.

```
+-----------------------------------------------+---------------------------+
| CANVAS (about 60%)                            | CHAT (about 40%)          |
| [Overview] [Model] [Reality] [Tests]   Run    |                           |
|                                               | AI: Who are you mainly    |
| +- Idea card -------------------------------+ | serving: car owners or    |
| | Mobile detailing - Local service 0.93     | | businesses?               |
| | Atlanta - USD - Start: Mar 2027           | |                           |
| +-------------------------------------------+ | You: Regular people,      |
| +- Profit by month (fan chart) -------------+ | weekends at first.        |
| |   10th-90th percentile band               | |                           |
| |   shaded band = typical for industry      | | AI: Here's who you're up  |
| +-------------------------------------------+ | against... your cash dips |
| +- Cash runway -+ +- Break-even odds -+       | lowest in [Cash - May     |
| |  low: May 2027| |       41%         |       | 2027]  (hover highlights) |
| +---------------+ +-------------------+       |                           |
| +- What matters most (tornado) -------------+ | +-----------------------+ |
| | Bookings/week  ###########                | | | Ask or describe...    | |
| | Price          ######                     | | +-----------------------+ |
| +-------------------------------------------+ |                           |
+-----------------------------------------------+---------------------------+
```

- A resizable divider separates the halves; the chat can collapse to focus on the canvas or expand for long conversations.
- Canvas tabs: **Overview** (headline charts), **Model** (the building-block diagram and assumptions), **Reality** (similar businesses, competitors, survival, success odds), **Tests** (experiment board and real evidence).

**The canvas builds itself as the conversation goes.** Each stage appears when its data exists, so the user watches the idea take shape.

| Stage | Triggered when | Canvas shows |
|---|---|---|
| 0. Empty | New session | A faded example of what is coming, and "Your model will appear here" |
| 1. Understanding | First message | Idea card: what, who, where, business type with confidence, currency, start date |
| 2. Model | The interview fills in drivers | Block diagram: revenue and cost blocks as connected nodes, each with its range; defaults tagged with their source |
| 3. First results | Enough assumptions to run | Fan charts by month (revenue, profit), cash runway, break-even odds, key number tiles |
| 4. Reality | Retrieval and competitor scan done | Industry "typical range" bands on the charts; similar businesses; success odds; survival curve; competitor price band on the price slider |
| 5. What matters | After first results | Tornado chart of which assumption swings profit most; "test this first" list |
| 6. Tools | Any time after results | Goal solver, stress test switches, scenario comparison |
| 7. Evidence | After tests start | Experiment board; before and after ranges as real results arrive |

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

**Chat and canvas are linked both ways.**

- Every chart element has an address made of panel, series and point, for example `cash:2027-05`, `profit:p10:2027-Q3` or `block:bookings_per_week`. Claude cites these in replies, where they appear as chips such as **[Cash - May 2027]**. Hovering a chip highlights that point on the canvas; clicking scrolls to it. Go checks that every address exists, the same way it checks source IDs, so the AI cannot point at something that is not there.
- Clicking any point, block or bar on the canvas offers "Ask about this", which drops a chip into the chat box: "Why does [Cash - May 2027] dip?"
- There is one **canvas state** per idea version: a JSON document stored by Go holding the idea card, blocks, assumptions, latest results and flags. When Claude sets an assumption, Go updates the state and the canvas animates the change. When the user drags a slider, Go reruns the engine (no AI call, free, instant) and adds a short note to the conversation context, such as "User changed price to $150; break-even odds 41% to 52%". Claude mentions only large shifts, not every slider move.
- **Time is real calendar time.** The user sets a start date, and every chart uses real dates with a week, month or quarter toggle.

**Every panel shows where its numbers come from.**

| Canvas element | Produced by | Badge |
|---|---|---|
| Fan charts, cash runway, break-even odds, tornado chart, goal solver, stress tests, scenario comparison | Go simulation engine (live) | "Simulated from your assumptions, 10,000 runs" |
| "Typical range" bands, default values, survival curve, "how we got this" pop-ups | R (offline priors and survival analysis) | "From public data: [sources]" |
| Business-type chip, similar businesses, success odds | Hendrix's own models (trained in PyTorch, served with ONNX) | "Model trained on N real launches; accuracy X" |
| Competitors, prices, rules, videos, funding | Claude's web search and official APIs (live) | "From public websites, checked [date]" |
| Real results and updated ranges | The user's tests (website tracker, manual entries) | "Your real data: N visitors" |
| Everything written in the chat | Claude | Numbers and points linked to the canvas |

Charts use Recharts (time series, fan charts, tornado charts). The block diagram uses React Flow.

### 4.4 Many ideas, branches and the sidebar

**Ideas are separate; the person is shared.**

- Each idea is its own workspace with its own chat, canvas, assumptions and versions. Assumptions never leak between ideas: a phone-case business and a detailing business must not share a churn rate by accident.
- A **founder profile** is shared across ideas: location, currency, language, budget, hours per week, skills and experience, risk comfort. It is learned from conversations with a confirmation ("Should I remember you have about $3,000 to start?") and is fully visible and editable in settings.
- Cross-idea context is used only when the user asks: mentioning another idea ("Use the supplier info from @Phone cases"), comparing ("Which of my ideas is the safest?"), or searching their own ideas by meaning.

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

**Branching conversations.** From any message, the user can branch ("What if I sold at weekend markets instead of online?"). The new branch shares everything before that point and then goes its own way; the original is untouched.

- Messages form a tree: each message points to its parent, and a branch is a name plus a pointer to its latest message. Branching copies nothing.
- Each branch has its own canvas state history, starting from a copy of the state at the branch point.
- Ways to branch: "Branch from here" on any message; editing an earlier message (which creates a branch instead of overwriting); or asking the AI.
- Branches are auto-named and can be renamed. Two branches can be compared side by side or in a table of key numbers, differing assumptions and odds.
- "Use this assumption in main" copies a specific assumption or block between branches, shown as a clear change. Branches never merge silently. Any branch can be promoted to main.
- Branches share their history up to the branch point, so the shared part of the prompt stays cached and costs less.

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

**The sidebar is a file explorer, in the style of VS Code.**

```
EXPLORER
v Food ideas/
    v Taco truck in Austin
        branch: main
        branch: weekend-only
        branch: catering-first
        Solution document
        Experiments (2 running)
    > Home bakery
v Online/
    v Phone cases on TikTok
        branch: main
        branch: premium-pricing
        > branch: local-markets
            branch: local-markets / summer-only
        Repo: github.com/...
> Work: banking app features/
  Unsorted idea
```

- Folders (nested, drag and drop) hold ideas. Each idea expands to its branches, documents, experiments and exports.
- Clicking opens an editor-style tab. A single click opens a preview tab that the next click replaces; a double click keeps it. Tabs can be pinned and dragged to the side for split view.
- Right-click menu: rename, branch, duplicate, move, compare with, export, delete (to trash).
- Quick open (Ctrl/Cmd + P) and search across all ideas, messages and documents (Ctrl/Cmd + Shift + F).
- Status dots mark a running test, unread results or a job in progress.
- Deleted items stay in a trash folder for 30 days.
- The sidebar collapses to icons, and the layout (open tabs, splits, expanded folders) is remembered per user.
- Each tab is a full workspace for one branch. If two tabs or devices edit the same branch, the canvas state's version number decides: an edit based on an outdated version is refused and that tab refreshes with "Updated in another tab". There are no silent overwrites.

**Auto-generated titles.** After the first message, Claude Haiku 5.5 writes a 3 to 6 word title in the user's language ("Mobile detailing in Atlanta"). The idea is retitled once more when the business type is confirmed, unless the user has renamed it.

**Live sync across devices.** The same idea open on a laptop and a phone shows the same thing on both, including a reply while it is still being written: new messages, the streaming reply, voice transcripts, canvas changes, sidebar changes, job progress and notifications. The mechanism is in section 5.5. Only one reply generates per branch at a time; a message sent from another device while a reply is streaming queues until it finishes (or the user stops it). A small indicator shows "Also open on your phone".

### 4.5 Voice

- **Voice mode:** a full spoken conversation. An animated orb at the bottom of the workspace shows listening, thinking and speaking. The canvas keeps updating while the user talks ("Look at the cash chart on the left: it dips in May").
- **Dictation:** a microphone button turns speech into editable text.
- **Read aloud:** a speaker button on any AI message.
- **Voices:** a curated set of natural voices; 4 at launch (2 English, plus 1 each for the next two languages). Voice cloning is off.

Voice is a layer around the same Go agent loop, not a separate AI, so the same tools, checks, canvas updates and history apply.

1. The browser streams microphone audio to Go over a WebSocket. Voice activity detection notices when the user stops talking.
2. Go streams the audio to ElevenLabs speech-to-text (Scribe) and gets partial and final transcripts. Partial text shows live in the chat.
3. The final transcript goes through the normal agent turn with a voice style added: short spoken sentences, no tables, point at the canvas instead of reading numbers aloud, one question at a time.
4. The canvas updates as usual.
5. Go sends the reply to ElevenLabs streaming text-to-speech sentence by sentence as Claude writes it, so speech starts before the reply is finished.
6. If the user starts talking while the AI speaks, playback stops, the rest of the reply is cancelled, and the new speech is processed.

- **Latency target:** first spoken words within about 1.5 to 2 seconds of the user finishing.
- **Storage:** each spoken turn is saved as its transcript, marked with a microphone icon, in the same conversation. Audio is not stored by default. Users can switch between voice and typing in one history.
- **Cost:** voice is for signed-in users only, with a daily cap (15 minutes by default). When the cap is reached, voice turns off politely and text keeps working.
- **Guardrails:** the voice never claims to be human; number and citation checks run before a sentence is spoken.
- **The orb** is a simple circle driven by the real audio level (Web Audio API) and respects "reduce motion".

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

### 4.6 Interface design

**Themes and modes:** light, dark, follow the system, and high contrast. Chart colors work in light and dark and for color-blind users. Density can be comfortable or compact. "Reduce motion" follows the operating-system setting.

**Fits any screen.** Layout uses CSS Grid and resizable panels (`react-resizable-panels`). Container queries let each canvas panel adapt to its own width. Type and spacing scale with `clamp()`.

| Width | Layout |
|---|---|
| Ultrawide (1920 px and up) | Canvas shows two columns of panels; chat on the right |
| Desktop or laptop (1024 to 1920 px) | Canvas left, chat right, one or two panel columns |
| Tablet or narrow window (640 to 1024 px) | Canvas and chat as two tabs; chat as a slide-over drawer |
| Phone browser (under 640 px) | Stacked: chat first, canvas panels as cards below; voice orb fixed at the bottom |

Charts resize to their container. Playwright takes screenshots at each width on every change to the workspace.

**Thinking indicator and loading states.** While the AI works, the chat shows a small animated mark, "Thinking" and a timer ("Thinking - 4s"). When tools run, the label says what is happening ("Searching competitors...", "Running 10,000 simulations...", "Checking numbers..."). An optional, collapsed "How I got here" line shows Claude's reasoning summary; it is off by default. Skeleton loaders appear only where the shape of the coming data is known, with a subtle pulse rather than a shimmer, and give way to honest status text if loading takes more than a second or two. Panels update in place rather than flashing back to a skeleton.

**Replies appear word by word.**

1. Claude streams its reply in small pieces.
2. Go forwards each piece as a `text.delta` event after swapping value references for real numbers and checking chip addresses (section 6.10).
3. The browser buffers the text and reveals it at a steady pace, speeding up if the buffer grows, so motion stays smooth when the network delivers text in bursts.
4. Markdown renders as it streams; a half-finished table row or list item waits until it is complete, so nothing flickers.
5. Chips and source tags appear as soon as their reference is complete.

A cursor blinks at the end while writing. A stop button ends the reply (and the billing for the rest). Auto-scroll pauses if the user scrolls up, with a "Jump to latest" button. With "reduce motion", text appears a sentence at a time. In voice mode, the text streams roughly in step with the audio.

**No generic "AI" look.** No purple-to-blue gradients, glowing blobs, sparkle icons, shimmer on every load, "magic" copy or decorative charts. Instead: the data is the centerpiece, with clean typography, a restrained palette and generous whitespace; progress messages say what is actually happening; copy is plain; every animation means something. Design references are serious data and finance products (Linear, Stripe's dashboard, Financial Times charts).

**Accessibility:** keyboard navigation, screen-reader labels, readable contrast, and a text summary plus data table for every chart.

**Other workspace details:** a short skippable first-time tour; empty states that explain what will appear; keyboard shortcuts (new idea, focus chat, run, undo and redo, toggle voice, switch canvas tabs); an in-app notification center; print-friendly results and documents; undo and redo by stepping through canvas-state history; numbers and dates formatted for the user's locale with the browser's `Intl` API; everything stored in UTC and shown in the user's time zone; a clear "reconnecting" state on bad connections, with offline actions refused with a message rather than lost.

### 4.7 User workflows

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

**First visit to first result.** The visitor types an idea on the home page. A guest account is created silently and the workspace opens with the first reply already streaming and the idea card on the canvas. First results usually appear within 3 to 5 replies. Target: a first result in under 3 minutes.

**The interview.**

1. Claude asks 2 or 3 questions at a time, most important first. Importance comes from the sensitivity ranking for that business type.
2. Each answer updates the idea card and the block diagram live.
3. Once the idea card has what the user sells, who buys it and where, and the Idea Encoder is confident about the business type, the competitor scan runs and the Reality tab fills in. This is usually the second or third reply. It never runs on the first message, because the idea is too vague and early wrong competitors are discouraging.
4. Claude then asks about price, anchored by competitor prices.
5. For anything the user does not know, Claude offers a sourced default: "Most new detailers book 6 to 12 cars a week [P31]. Use that for now?"
6. Outliers are flagged by Go and get friendly pushback from Claude.
7. When there are enough assumptions, the first simulation runs automatically.

**Reading results.** The Overview shows the profit range, cash runway, break-even odds and tornado chart. Claude writes a short summary with chips pointing at the cash low point, the break-even month and the most important assumption. The Reality tab shows the gap between plan and similar businesses.

**Exploring.** Sliders rerun instantly with no AI cost. "Ask about this" works on any chart point. The goal solver answers "I want $3,000 a month by month 6". Stress tests show the effect of shocks. Any state can be saved as a named version and compared with another.

**Saving.** Clicking Save or Export, starting a second idea or reaching the guest limit opens the sign-in sheet. The guest account links to the new identity and the idea appears in My Ideas.

**Exporting.** "Generate solution document" shows an outline preview, then the generated document, downloadable as Markdown, PDF, Word or plain text. "Create repo" goes to GitHub, GitLab or a ZIP file, with a file preview and confirmation. The website tracker can be switched on during export, with a plain explanation of what it collects.

**Testing and tracking.** The Tests tab shows the experiment board, synced with repository issues. Results arrive from the website tracker or typed into the chat ("12 bookings this week"). The engine updates the assumptions and reruns; the canvas shows ranges narrowing and odds moving; Claude explains what changed and what to test next. Optional email reminders ("Your test ends Friday") are opt-in.

**Coming back.** My Ideas lists each idea with headline numbers, last update and test status. Opening one restores the canvas and chat exactly. Two ideas can be compared side by side.

**Feature mode.** Same workspace, different stages: baseline, feature, with-and-without comparison, payback, competitors with the feature, experiment plan. It exports a feature business case instead of a business plan.

**Funding and support.** Once results exist, "Find funding" lists grants, loans, accelerators and free programs for the idea and country, with links and eligibility notes.

**Settings and data.** Connected accounts, data-sharing opt-in, export all my data, delete everything, language, currency.

**Bring your own numbers.** Users with an existing side business or product can upload a CSV or Excel file (sales history, website stats, current metrics). The app maps the columns, shows what it found, and uses the data as a baseline or as evidence. Direct connections to Shopify, Stripe, Etsy or Google Analytics come after launch.

**When things go wrong.**

| Situation | What the user sees |
|---|---|
| No local data for the country or industry | A plain note on the affected panels, wider ranges, a "rougher estimate" badge |
| Claude is down or the daily budget is spent | Form mode: the same canvas with a questionnaire instead of chat |
| Guest limit reached | Sign-in prompt; nothing is lost |
| Harmful or illegal idea | A polite decline; nothing is saved |
| An export fails | A clear error, nothing half-created, a retry button |
| A number or citation check fails | The sentence is replaced with a corrected version built from the real values |
| A saved idea's defaults were updated | "Defaults were updated in [month]. Rerun to see the new numbers?" with a before and after comparison. Saved results never change silently. |

### 4.8 Features that close the loop

All thirteen of these are in the first build. Each strengthens the core loop of plan, reality, test and evidence.

1. **Close the loop.** The exported website includes a small, consent-based tracker that reports visits, button clicks and sign-ups to the idea. Users can also log results by hand. The engine updates the assumptions with the evidence (Bayesian updating) and reruns. Example: "Your conversion assumption was 2 to 8%. Your page converted 3.1% on 640 visitors. New range: 2.6 to 3.7%. Break-even odds went from 41% to 63%." This turns a one-time report into something people come back to.
2. **What would have to be true.** The engine runs backwards: the user sets a goal ("€3,000 a month by month 6") and the engine solves for what it takes: "You'd need 14 bookings a week at €150, or 10 at €210. Similar businesses average 9."
3. **Stress tests.** One-click shocks: ad costs double, supplier prices rise 20%, a slow season, a recession-level drop in demand, a competitor cuts prices.
4. **Experiment board.** "What to test first" becomes a board where each test has a goal, a deadline, a status and a result, synced with GitHub or GitLab issues.
5. **Data flywheel.** With explicit opt-in, anonymized real results (conversion rates, prices, early sales by industry and country) feed back into the priors and training data. Public datasets are available to anyone; real early-stage results from many small tests are not. Opt-in only, aggregated, with a minimum group size of 20 independent results and manual review before use.
6. **Funding and support finder.** Grants, small-business loans, accelerators and free programs for the idea and country, found by searching official sources, with the same link rules as competitors.
7. **Time as a cost.** A time block compares the hours per week the business needs (making, selling, shipping, admin) with the hours the user has. Results show effective hourly pay: "After costs, this pays you about $11 an hour for 14 hours a week." The goal solver can answer "what would it take to make this worth $25 an hour?"
8. **Pre-mortem.** "Imagine it's a year from now and this failed. Why?" Each reason is tied to a specific assumption, its sensitivity ranking, what happened to similar businesses, and a test that would catch it early. Also available in feature mode.
9. **Kill criteria and decision journal.** Before a test starts, the user sets what result means stop, change or go ("If fewer than 2% of 500 visitors pre-order, I change the price or stop"). Results are compared with that rule. Every decision is recorded in a decision journal on the idea.
10. **Customer conversations as evidence.** The app writes an interview script that asks about past behavior and real spending (not "would you buy this?", which people answer too kindly) and gives a form to log each conversation. Structured answers update the assumptions like website results do.
11. **Idea finder.** Instead of bringing an idea, the user describes their situation ("$2,000, 10 hours a week, good at video editing, in Lagos"). The AI suggests several ideas, each with a quick simulation and reality check, side by side.
12. **Feedback link with a poll.** A read-only share link lets friends, mentors or potential customers comment on assumptions and answer a short poll ("Would you pay $25 for this? How often?"). Responses count as weak evidence, with lower weight than real sales.
13. **Learn as you go.** Every term (churn, margin, break-even, runway) has a plain-English explanation with an example from the user's own numbers ("Of each $25 case, you keep $9"). A "new to this" setting makes the AI explain more; an "expert" setting makes it terser and shows more numbers.

**Deliberately left out:** social feeds, generic business-plan templates, an AI logo maker, a CRM. Each would be a worse version of an existing product and would dilute what makes Hendrix different.

### 4.9 Exports, competitors and resources

**The solution document.** The user clicks **Generate solution document**. Documents adapt to the business: a food truck plan needs permits, location and daily capacity; an app plan needs hosting and app-store fees.

1. **Section library:** tested section templates. Core sections go in every document; specialized ones cover permits and licensing, location and foot traffic, inventory and suppliers, capacity and scheduling, hosting and tech stack, shipping and fulfillment, hiring, seasonality and more.
2. **Outline step:** the Idea Encoder's business type and industry pick a starting outline. Claude adjusts it for the idea and returns structured output: a list of section IDs from the library in order, plus at most two custom sections. Go validates the outline.
3. **Fill step:** code inserts all numbers, tables and links. Claude writes the prose for each section from the data, citing source IDs.
4. **Checks:** number and citation checks on the whole document; every link must come from search results.
5. **Evals:** sample ideas across very different businesses, graded on whether the outline fits and whether the checks pass.

Claude is not fine-tuned for this: it already writes and structures well, and a section library is easier to improve than a trained model.

Core sections: summary; the problem and who it is for; how the business makes money; assumptions (the user's versus sourced defaults); results (plan); reality check (similar businesses, success odds, survival); the gap between plan and reality; competitors; what to test first, with a concrete test for each ("post a booking page; success = 10 bookings in 2 weeks"); risks; a 30/60/90-day plan; learn more (videos and guides); sources and methodology; disclaimer.

The document is generated once as Markdown and converted with Pandoc in a document worker to Word and PDF; plain text is also offered. It is included in repository exports.

**The starter repository.** The user clicks **Create repo** and picks GitHub, GitLab or a ZIP download.

1. Connect the account with repository permission, if not done yet.
2. A preview screen shows the repository name, public or private (private by default), and the full file list. Nothing is created until the user confirms.
3. Go creates a **new** repository and commits all files in one commit. It never touches existing repositories.
4. The export is recorded and the link shown.

Contents:

- **Every idea gets a website**, a landing page matched to the business type and ready to deploy for free: a pre-order or waitlist page for products; a booking or quote page with service area for local services; a menu or schedule page with location for food and events; a portfolio page for creative work; a waitlist page for software. The page's main button tests the top assumption from "what to test first". Product pre-order and local-service booking templates come first, because they cover most ideas.
- **Software ideas also get** a starter app from tested templates (for example a Next.js app with auth and payment placeholders).
- `docs/solution.md`: the solution document.
- `docs/assumptions.json`: the exact assumptions and results, so the idea can be re-imported and rerun.
- **Issues** created from "what to test first", each with the test, the success threshold and the source.

Templates are fixed and tested, so they always build. Claude fills in text only: the README, landing page copy and issue descriptions. Go validates the file list against the template before committing. Export is a button only, never triggered by the AI; it requires preview and confirmation, creates new repositories only, is private by default, is rate-limited, and the permission can be revoked in settings.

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

**Competitors.** Sources: Claude's built-in web search tool (real pages with citations; location-aware for local businesses, such as "mobile car detailing Atlanta"); similar past launches from LanceDB with outcomes; recent Product Hunt launches for digital products.

1. Go triggers `research_competitors` once the idea is specific enough (see the interview above).
2. Claude runs a few searches and returns a structured list: name, URL, offer, published price range, location if local, and what makes them different. Every entry must point to a URL from the search results.
3. Go checks every URL came from the search results (an invented link fails) and caches the list on the idea for 7 days.
4. Go turns published prices into a price band and adds it to the reality check: "Competitors charge $150 to $250 for this; your plan uses $120."
5. The UI shows competitor cards; the document gets a competitor table with links and the date checked.

Competitor information is labeled "from public websites, checked on [date]". No claims go beyond what competitors' pages say. Searches are capped at 5 per idea per day.

**Learning resources.** The YouTube Data API (official, free daily quota) is searched by topic and ranked by relevance, views, recency and channel; Claude picks the 3 to 5 most useful for the idea and says why. A hand-picked list of free guides (SBA Learning Center, SCORE, IRS small-business guides) is added. Links come only from API results or the curated list, never from the model, and Go verifies every link. Results are cached by topic and shared across users to stay well inside the free quota.

**Example: mobile car detailing in Atlanta.**

> **User:** I want to start a mobile car detailing business in Atlanta.
>
> **AI:** Nice, that's a business people pay for again and again. A few quick questions:
> 1. Who are you mainly serving: everyday car owners, or businesses like dealerships and rental fleets?
> 2. What would you offer: interior, exterior, full packages, add-ons like ceramic coating?
> 3. Is this weekends to start, or full-time?
>
> **User:** Regular people. Interior and exterior packages. Weekends at first.

The idea card now has what (mobile detailing packages), who (individual car owners) and where (Atlanta). Business type: local service, 0.93 confidence. The competitor scan runs.

> **AI:** Here's who you'd be up against in Atlanta:
>
> | Competitor | What they offer | Full package price |
> |---|---|---|
> | [Competitor A] [W1] | Interior + exterior, comes to you | $180-220 |
> | [Competitor B] [W2] | Detailing + ceramic coating | $250+ |
> | [Competitor C] [W3] | Budget interior-only | $90-120 |
>
> Most charge $150-250 for a full package, and several show booking waits of a week or more [W1][W2]. That suggests demand is there, and weekends are when people are home.
>
> What would you charge for a full interior + exterior package?

Competitor prices become the anchor for the user's price and a line in the reality check. Later, on the results page: "Your $120 price is below every full-package competitor. That helps you win bookings, but at 3 cars a day it caps your profit. Price is your number 2 thing to test." The document gets the competitor table and "Learn more" videos picked from YouTube API results.

### 4.10 Handling any idea: any business, anywhere, any company

Two requests the platform must handle well:

- "I want to start selling phone cases in the south of France."
- "I want to add a feature to my company's mobile banking app that does X, Y and Z. Is it worth it?"

**Any business: a composable engine.** A fixed list of business types cannot cover a phone-case stall, a franchise, a nonprofit, a podcast, a vineyard tour and a consulting firm. So the engine is built from blocks, and business types are presets. The starting presets are physical product, local service, remote service, food and beverage, retail store, subscription, marketplace, software or app, and content and creator. Each has its own revenue and cost drivers and its own interview questions. For an unusual idea, Claude composes a model from the blocks during the interview and returns it as structured output (block types plus parameter ranges). Go validates it: allowed blocks only, sensible ranges, at least one revenue block. The model is shown in plain English on the Model tab ("Tour tickets: 8 to 15 guests x €35, May to September") so the user can check it. The eval set includes deliberately unusual ideas. The blocks are listed in section 7.1.

**Anywhere: countries, currencies, languages.**

- **Currency:** every amount carries a currency, set from the user's location or the idea ("south of France" means EUR). Benchmarks in other currencies are converted with a daily exchange rate (free API, cached), and the conversion is shown.
- **Language:** the chat replies in the user's language. The interface is English only at launch, with all interface text in translation files from day one (Next.js internationalization). The Idea Encoder starts from a multilingual model, so a French description lands near similar English ones. Documents are generated in the user's language.
- **Local data:** most training data and benchmarks are from the US. Hendrix starts with sources that cover many countries at once (OECD, World Bank, Eurostat) and adds national statistics offices (for example INSEE, ONS, Statistics Canada) where users actually are. Every number says where it comes from. Without local data, the app uses the closest data and says so ("We don't have French data for this; these ranges are based on US small retailers, adjusted for currency. Treat them as rougher"), and the engine widens the ranges so the uncertainty shows in the results.
- **Local research is live anyway:** competitor search, prices and regulations use web search in the right country and language.
- **Rules and regulations:** a "rules to check" section (permits, licenses, registration, tax setup) built from official government sites found by search, with links and a note to confirm with the local authority.
- **Time zones:** the engine's calendar uses the business's location (a Paris business has Paris holidays even if the user is in New York).

**Features inside existing companies (feature mode).**

- **Interview:** what the feature does and for whom; current baseline numbers if known (active users, conversion, retention, revenue per user; ranges are fine and "don't know" uses benchmarks); what it should change (signups, retention, upgrades, support load, new revenue, cost savings); cost to build and run (team size x months, maintenance, vendor costs); constraints such as regulation and compliance for banking.
- **Engine:** a change model on top of the baseline. It simulates the business with and without the feature and reports extra revenue or savings per year, the adoption curve, payback period, return on build cost, and the odds the feature pays for itself within 12 or 24 months.
- **Reality check:** thinner than for new businesses, because companies rarely publish feature results. Sources are published product benchmarks (feature adoption and retention reports), live research on which competing products already offer the feature, and the user's own numbers. The app says plainly when the reality check is mostly the user's own estimates.
- **Output:** a feature business case (one-page summary plus full document): problem, users affected, impact ranges, cost, payback, risks, compliance notes, competitors with the feature, and what to test first ("A/B test with 5% of users for 4 weeks; success = +2 points retention").
- **Privacy for company users:** a clear note not to paste secrets, customer data or anything an employer forbids sharing; no training on user content without explicit opt-in; ideas private by default; one click deletes everything; the privacy page states accurately that Anthropic does not train on API data by default, with a link to its policy.

---

## 5. Architecture

### 5.1 Two halves

Hendrix has two halves that never block each other.

1. **Offline pipeline** (the owner's machine, Kaggle's free GPUs for training, scheduled GitHub Actions once stable). It pulls public data, cleans and analyzes it, trains and compresses the models, and builds the search indexes. It produces **artifacts**: files and database tables the app reads.
2. **Live platform** (when a user visits): chat, models, search, simulation and results. It never reads raw data.

```mermaid
flowchart TB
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

### 5.2 Who does what

**Python: data plumbing, model training, model serving.**

- **Pull:** downloads every source (section 8) into `data/raw/`, logging source, URL, date, checksum and terms in `data/manifest.csv`.
- **Clean:** standardizes into Parquet with one shared industry list (NAICS codes) and one shared business-type list.
- **Build training sets:** labels, and train, validation and test splits by time.
- **Train:** fine-tunes the Idea Encoder and trains the success models with PyTorch, Hugging Face `transformers` and XGBoost.
- **Compress:** exports to ONNX and quantizes to 8-bit.
- **Index:** embeds past launches into LanceDB and knowledge chunks into pgvector.
- **Serve:** a small internal FastAPI service running ONNX Runtime. One call returns the idea's embedding, business type, industry and success estimate. Only Go can reach it.

**R: statistics, offline only.**

- Reads the cleaned Parquet with `arrow`.
- Fits a distribution for every assumption per business type and industry with `fitdistrplus`: churn, conversion, margins, growth.
- Builds survival curves by industry from BLS and Census data with `survival`.
- Writes `priors.json` and the methodology report (Quarto). The report is also chunked into the knowledge base so the AI can explain why a default is what it is.

**Go: the live backend, agent loop and simulation engine.**

- API server (`net/http`), token verification, rate limits, cost caps.
- The agent loop with Claude (`anthropic-sdk-go`): sends context, runs tools, streams replies.
- Builds the context pack every turn and runs every guardrail check.
- The simulation engine: 10,000 paths in parallel with goroutines and Gonum, plus sensitivity analysis.
- Vector search in pgvector and data access in Supabase Postgres (`pgx`).
- Background jobs with River.
- Logs and traces with OpenTelemetry.

**TypeScript and Next.js: everything the user sees.** Pages, streaming chat, canvas, sliders with source tags, charts (Recharts), the block diagram (React Flow), similar-launch cards. The browser talks only to Go, never to Claude, the ML service or the database directly.

**Claude: the analyst that never does math.** It interviews, structures the idea, decides which tools to call, explains results and pushes back on unrealistic assumptions. Every number it shows comes from a tool.

### 5.3 How the parts talk

| Connection | Style | Used for | Why this style |
|---|---|---|---|
| Browser to Go: everyday actions | REST (JSON over HTTPS) | Ideas, versions, settings, slider reruns, exports, documents, experiment board, founder profile | Simple request and response; easy to cache, test and document |
| Go to browser: live updates | Server-sent events (SSE) | Chat text, canvas patches, highlights, tool status, thinking indicator, sync events | One-way stream; simpler than WebSockets, reconnects automatically, works through proxies |
| Browser and Go: voice mode | WebSocket | Microphone audio up, transcripts and speech audio down, interruptions | Needs both directions at once, continuously |
| Exported websites to Go | REST beacons | Tracker events: visits, clicks, sign-ups | Fire-and-forget from any website |
| Go to ML service | REST, internal network only | Classify, embed, predict | Simple and fast; not reachable from the internet |
| Go to Claude, ElevenLabs, GitHub, GitLab, YouTube | Official APIs and SDKs | AI, voice, exports, resources | Use what each provider supports |

The REST API is versioned under `/api/v1/` and documented with OpenAPI. The TypeScript client for Next.js is generated from the spec, so the frontend and backend cannot drift apart.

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

### 5.4 One idea, end to end

Example: "I want to sell custom phone cases on TikTok for $25."

1. **Input guardrails (Go):** authenticated (guest or signed in), under limits, reasonable length.
2. **Classify and embed (ML service, quantized Idea Encoder):** physical product, retail and e-commerce, 0.94 confidence; embedding saved.
3. **Retrieve in parallel (Go):** priors for physical e-commerce (conversion, margins, shipping, ad costs) `[P...]`; 5 similar launches from LanceDB `[L...]`; reality models: launch success odds and a survival curve point.
4. **Context pack** assembled with IDs; idea card started.
5. **Claude interviews:** "Who makes the cases: you, or a print-on-demand supplier? About how much do you plan to spend on TikTok ads a month?"
6. The user answers. Claude fills the assumptions form as structured output. Unknowns come from priors, tagged as defaults.
7. **Skeptic step:** Go flags the user's 6% conversion as above the 95th percentile `[P...]`. Claude pushes back politely; the user keeps or changes it.
8. **Run (Go engine):** 10,000 simulated years plus the sensitivity ranking.
9. **Results:** profit range and break-even odds from the simulation, next to how similar launches did and typical survival in the industry. "What to test first": conversion rate swings profit the most.
10. **Claude's summary:** plain English, every number checked, every fact cited.
11. **Logged:** tokens, cost, latency, check results; user feedback attached.
12. **Iteration:** "What if I charge $30?" makes Claude call `run_simulation`. Moving a slider reruns without the AI, free and instant.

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

### 5.5 Live updates and sync across devices

1. **One live connection per open tab** (`GET /api/v1/events`, server-sent events), subscribed to the signed-in user's events. Chat deltas, canvas patches and everything else arrive on this one stream, tagged with their idea and branch. Event types include `text.delta` (chat text as it is written), `canvas.patch` (a change to the canvas state), `highlight` (point at a canvas address), `tool.status` ("Running 10,000 simulations...") and `turn.done`.
2. **Every change becomes an event** in a per-user, numbered event log (a Postgres table kept for 7 days).
3. **Fan-out between servers:** when more than one Go instance runs, the instance that creates an event announces it with Postgres `LISTEN/NOTIFY`, and every instance holding a connection for that user forwards it. No Redis is needed.
4. **Streaming replies are mirrored:** the instance talking to Claude publishes text deltas, batched every 50 ms, as events, so a second device sees the same typewriter effect.
5. **Catch-up and resumable streams:** a device that was asleep, offline or refreshed reconnects with the last sequence number it saw (SSE `Last-Event-ID`) and receives everything after it. The reply keeps generating on the server meanwhile, so nothing is lost or paid for twice. If the device was away longer than the log keeps, it reloads the current state.
6. **Row-level security applies:** a device only receives the signed-in user's events.

Slider changes go through a separate fast endpoint (`POST /ideas/:id/run`) that returns a canvas patch. Sidebar actions apply in the order the server receives them, so every device ends up the same.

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

### 5.6 Background jobs

Some tasks take too long for a normal request: generating a solution document, creating a repository, competitor research, embedding, PDF and Word conversion, nightly aggregation and email.

- **Queue in Postgres with River**, a Go job queue built on the same `pgx` driver. Jobs live in the database Hendrix already has.
- The request starts a job and returns at once; progress streams to the browser ("Your document is being written... 3 of 9 sections").
- Retries with backoff, timeouts, and a dead-letter list visible in the control tower.
- **Scheduled jobs** (nightly aggregates, cache refresh, deleting expired guest accounts) use River's scheduler. The offline data and training pipelines run as scheduled GitHub Actions.

**Why not BullMQ or Redis:** BullMQ is a Node.js library and the backend is Go. Redis-based Go queues exist (Asynq), but Redis is another service to host, secure, back up and monitor. A Postgres queue is transactional: "save the idea" and "queue the document job" happen in one transaction, so a job can never exist without its data. Volume is low (a few jobs per user action), which Postgres handles easily. If jobs ever reach thousands per second, or Redis is added for caching anyway, the switch to Asynq is contained behind a small interface.

**Rate limiting without Redis:** a single API instance keeps limits in memory. With more than one instance, limits move to Postgres (or a free managed Redis such as Upstash, used only for counters).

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

### 5.7 Repository layout

```
business-idea-simulator/
|-- web/             Next.js + TypeScript
|-- api/             Go
|   |-- cmd/server/
|   `-- internal/
|       |-- sim/         simulation engine + tests (formulas/ holds one function per cited formula)
|       |-- agent/       Claude loop, tools, context pack
|       |-- guard/       guardrails, number and citation checks
|       |-- retrieval/   priors, pgvector search
|       |-- store/       Postgres
|       `-- telemetry/   logs, traces, cost
|-- ml/              Python
|   |-- ingest/  clean/  train/  export/  index/
|   `-- service/     FastAPI + ONNX Runtime
|-- analysis/        R: priors, survival, methodology report
|-- evals/           eval set, simulated-user scripts, graders
|-- infra/           Terraform: AWS (EC2, ECR, S3, SES, IAM, DNS, budgets)
|-- deploy/          Docker Compose for the server, Caddyfile
|-- supabase/        migrations, pgTAP policy tests, seed
|-- data/            raw + processed (git-ignored)
|-- artifacts/       priors, quantized models, eval reports
`-- docs/            solution document, decision records (docs/decisions/)
```

---

## 6. AI and ML design

### 6.1 Principles

- **The language model never does math.** Every number comes from a tool result produced by Go, the ML service or the priors.
- **Each technique where it is strongest, proven by measurement.** Deep learning handles messy text (the Idea Encoder is a transformer). Classical ML handles tables (SBA loans have no description, only industry code, state, loan size, jobs and year, and XGBoost usually beats neural networks on data like that). Where data has both text and table fields (Kickstarter), both compete and the winner ships.
- **The simulation engine is not machine learning.** It plays out the user's assumptions and learns nothing. Saying this clearly avoids a common confusion.
- **ML outputs are inputs.** Success odds, similar launches and industry feed the chat and the reality check. They sit next to the simulation; they never replace it.

### 6.2 The models

| # | Model | Type | Built with | Answers |
|---|---|---|---|---|
| 1 | Idea Encoder | Deep learning: fine-tuned multilingual transformer, multi-task | PyTorch + Hugging Face, exported to ONNX int8 | What is this idea? (embedding, business type, industry) |
| 2 | Launch success model | Deep learning head versus XGBoost baseline | PyTorch, XGBoost, exported to ONNX | How did launches like this do? |
| 3 | SBA repayment model | Classical ML | XGBoost, exported to ONNX | How did similar small businesses do with loans? |
| 4 | Priors and survival curves | Statistics | R | What are realistic ranges? How long do businesses like this last? |
| 5 | Simulation engine | Monte Carlo, built from composable blocks (not ML) | Go | What do the user's assumptions imply, week by week, including cash? |

Models 1 to 4 are **reality**. Model 5 is **the plan**. The product's main insight is the comparison.

**Launch success model.** Three candidates are trained on Kickstarter data (text plus goal, price, category and campaign length):

- Baseline A: always predict the average success rate.
- Baseline B: XGBoost on the table fields only.
- Challenger: a PyTorch network taking the Idea Encoder's embedding plus the table fields.

The challenger ships only if it beats both baselines on the held-out test set. The result is published either way.

### 6.3 Claude's four roles

All four happen inside one conversation.

1. **Interviewer.** Asks the few questions that matter most for this business type, 2 or 3 at a time, in plain language. It knows what matters because the sensitivity ranking and the priors show which assumptions swing results.
2. **Structurer.** Turns the conversation into the assumptions form, delivered as structured output that is guaranteed to match the schema. Gaps are filled from priors and marked as defaults.
3. **Skeptic.** Go compares every user assumption with the priors and the reality models and flags outliers (for example, conversion above the 95th percentile for the industry). Claude turns the flags into friendly pushback: "8% is about four times what similar stores see. Want to keep it, or use 2% for now?"
4. **Explainer.** Writes the plain-English summary from Go's numbers and the retrieved facts, with citations.

It never does arithmetic, forecasts, or states facts that were not retrieved.

**Model choice.** Hendrix starts with Claude Opus 5.5 for the main chat and Claude Haiku 5.5 for auto-generated titles. Planning prices were about $4 / $20 per million input / output tokens for Opus 5.5 and about $0.10 / $0.50 for Haiku 5.5. The eval set decides later whether a cheaper model holds up for any role (for example, Haiku for interview turns and Opus for the final explanation). Reasoning effort is lighter for interview turns and higher for the final analysis and pushback.

### 6.4 Context engineering and the token budget

The whole conversation is resent every turn and every token is billed, so Go controls exactly what goes in.

| Part | Approx. tokens | Changes | Handling |
|---|---|---|---|
| System prompt | ~2,000 | Never mid-session | Prompt-cached |
| Tool definitions | ~1,200 | Never | Cached with the system prompt |
| Idea card (running summary) | ~400 | Each turn | Replaces old turns |
| Context pack (priors, similar launches, model outputs) | ~1,500 | When the idea changes | Retrieved fresh |
| Recent messages | ~1,500 | Each turn | Last ~6 turns kept verbatim |
| Reply | up to 600 | | Capped with `max_tokens` |

- **Idea card:** Go keeps the structured state of the idea. Old turns are dropped once their content is captured in the card.
- **System prompt (fixed, cached):** role (a friendly, honest analyst for first-time founders); hard rules (no math, cite source IDs, plain language, at most three questions at a time, say "I don't know"); supported business types and feature mode; output style; how to push back on outliers.
- **Tool descriptions** are written as carefully as the prompt: when to use each tool and when not to.
- **Examples:** a few short worked examples picked from the eval set.
- **Context pack**, rebuilt by Go each turn:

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
- **Prompts are code:** stored in files, versioned in git, and every change runs the eval set before it ships.
- **Rough cost per idea session** (about 8 turns): $0.15 to $0.20 on Opus 5.5, under a cent on Haiku 5.5. To be confirmed by real logs.

### 6.5 Embeddings and search

One embedding model, the Idea Encoder (384 numbers per text), is used everywhere, so every vector in the system is comparable.

- **Past launches:** every Kickstarter and Product Hunt description is embedded offline (600,000+ vectors) and stored in **LanceDB** inside the ML service, with outcome, goal, price, category, year and an approximate nearest-neighbor index. 600,000 x 384 numbers is about 0.9 GB before indexes, which does not fit Supabase's 500 MB free database.
- **Knowledge chunks:** the methodology report, source notes and benchmark definitions, split into short passages and stored in Supabase with **pgvector** (small enough to fit).
- **User ideas:** each idea's embedding is saved, so My Ideas can find related ideas and the platform can spot repeats.
- **Model input:** the launch success model takes the embedding as its text input.

**Hybrid search:**

1. Embed the user's description (ML service, about 20 ms).
2. Filter by business type and, if known, industry and price band.
3. Take the nearest 50 by cosine similarity (LanceDB for launches, pgvector for knowledge chunks).
4. Rerank by similarity, recency and data completeness. Keep the top 5 for the context pack and the top 12 for the interface.

### 6.6 Retrieval-augmented generation

Three retrieval paths feed one context pack.

1. **Structured lookup (priors):** by business type and industry, Go pulls exact ranges from `priors.json`. When the data is a table, a table lookup beats vector search.
2. **Similar launches:** the hybrid search over LanceDB.
3. **Knowledge chunks (vector plus keyword):** when Claude needs to explain why ("why is my churn default 5%?"), it calls `search_knowledge` for the relevant passages of the methodology report.

Flow: user message, then Go classifies and embeds, runs the three retrievals in parallel, builds the context pack with IDs; Claude answers citing IDs; Go checks citations and numbers; the reply streams with clickable sources. **If it was not retrieved, Claude does not state it as fact.**

### 6.7 The agent loop and tools

One analyst agent, run by Go.

1. Go builds the request: system prompt, tools, context pack, recent turns.
2. Claude replies with text, tool calls or both.
3. Go validates each tool call's inputs, runs the tools (in parallel where independent) and sends results back.
4. Repeat until Claude finishes. Hard limits: 8 tool calls per turn, 30-second turn timeout.
5. Go runs the output checks, streams the reply, updates the idea card and logs everything.

| Tool | Runs in | Returns |
|---|---|---|
| `classify_idea(description)` | ML service | Business type, industry, confidence, embedding ID |
| `get_benchmarks(type, industry)` | Go (priors) | Ranges with source IDs |
| `find_similar_launches(idea_id, filters)` | ML service (LanceDB) | Top launches with outcomes and IDs |
| `predict_outcomes(idea_id, price, goal...)` | ML service | Launch success odds, SBA repayment rate, survival point |
| `search_knowledge(query)` | Go (pgvector) | Methodology passages with IDs |
| `run_simulation(assumptions)` | Go engine | Percentiles, break-even odds, sensitivity ranking |
| `compare_scenarios(a, b)` | Go engine | Differences between two versions |
| `save_idea(idea_card)` | Go (Postgres) | Saved idea ID |
| `research_competitors(idea_id)` | Claude web search, checked by Go | Competitor list with URLs, price band |
| `find_resources(topic)` | Go (YouTube Data API and curated list) | Videos and guides with verified links |
| `pre_mortem(idea_id)` | Go (sensitivity and reality data) | Ranked failure reasons, each tied to an assumption and a test |
| `suggest_ideas(profile)` | Go (quick engine runs and priors) | Several fitting ideas with quick results |
| `log_evidence(idea_id, kind, data)` | Go | Stores an interview, poll answer or result; returns updated ranges |

- **Why Hendrix runs the loop itself:** the tools are its own engine and data, guardrails are needed in the middle of the loop, and building the loop is worthwhile engineering experience. Anthropic's hosted Managed Agents service is a known alternative.
- **Why one agent:** a team of agents adds cost, latency and failure points without improving this product.
- **Not tools, on purpose:** creating a repository and generating the final document are buttons the user presses, never actions Claude can take.

### 6.8 Fine-tuning the Idea Encoder

Hendrix fine-tunes its own small encoder, not Claude. Prompting, tools and retrieval get Claude where it needs to be and stay easy to change.

1. **Start:** a small pretrained multilingual sentence-embedding transformer (multilingual MiniLM or E5-small family, about 20 to 35 million parameters), so ideas typed in any language land near similar ones.
2. **Training data:** Kickstarter descriptions with category labels (mapped to Hendrix business types and NAICS industries) and outcomes; Product Hunt descriptions with topics; and a labeled set of a few thousand short idea descriptions in the style users type, generated with Claude's help and checked by hand. Anthropic's terms on training with model outputs must be confirmed before using that last set (section 15).
3. **Multi-task training** (one encoder, several heads trained together): a contrastive head that pulls same-category descriptions together and pushes different ones apart, so embeddings reflect business similarity rather than wording; a business-type head; and an industry head (NAICS sector).
4. The launch success model is then trained on the fine-tuned embeddings.
5. **Where:** Kaggle notebooks with free GPU hours. A run of this size takes well under an hour.
6. **Gate:** the fine-tuned encoder must beat the untouched pretrained one on retrieval quality and classification accuracy. If it does not, the pretrained one ships and the reason is recorded.

Better embeddings improve similar-launch search, RAG, the success model and the classification cross-check at once, which is why the encoder is the one model worth fine-tuning.

### 6.9 Quantization and inference

**Quantization.** The trained Idea Encoder and success model are exported from PyTorch to ONNX and quantized with 8-bit dynamic quantization in ONNX Runtime. The full model evals are re-run on the quantized version. **Gate:** accuracy within 1 point and retrieval quality within 2% of full precision, or the full-precision model is kept. Size, speed and accuracy are recorded before and after; the expected result is about 90 MB down to 25 MB and 2 to 3 times faster on CPU. The ML service shares a small CPU-only server with everything else, so quantization is what makes serving its own models affordable. The serving container ships ONNX Runtime only, not PyTorch.

**Latency budget.**

| Path | Where | Target |
|---|---|---|
| Claude | Anthropic API, streamed | First words on screen in under 1.5 s |
| Idea Encoder and success models | ML service, ONNX Runtime, CPU | Under 60 ms per idea |
| Vector search | LanceDB (launches), pgvector (knowledge) | Under 50 ms |
| Simulation (10,000 paths plus sensitivity) | Go engine, all CPU cores | Under 300 ms |
| Slider change and rerun (no AI) | Go | Under 1 s end to end |

Embedding 600,000+ past launches runs once in the offline pipeline, in batches. Live, only the user's description is embedded, once per change. Calls to Claude stream, with timeouts and automatic retries on rate limits. If Claude is down or the daily budget is spent, the app falls back to **form mode**: the same engine and reality data with a plain questionnaire instead of chat.

### 6.10 Controlling hallucinations

For a financial tool, a confident false statement is the largest risk. Seven layers each catch what the last misses.

1. **No math by the model.** Every number comes from a tool result.
2. **Source IDs on every fact.** Each item in the context pack has an ID: `[P12]` for a prior, `[L4471]` for a launch, `[K9]` for a knowledge chunk, `[W1]` for a web result. Claude must cite them. Go checks every cited ID exists in that turn's pack; an invented ID fails.
3. **Numbers by reference, so replies can stream safely.** Claude does not type numbers from the data. It writes a reference such as `{{sim.break_even.month}}` or `{{prior.P12.typical}}`, and Go swaps in the real, formatted value as the text streams. A reference that does not exist is caught at once. **Backstop:** any number typed directly is checked sentence by sentence against the tool results and the pack, allowing for rounding. A failing sentence is replaced in place with a short corrected version built from the real values, marked "corrected", and logged for the evals.
4. **Structured outputs.** Assumptions come back as a schema-guaranteed object, never parsed from prose.
5. **Range validation.** Go rejects impossible values (churn over 100%, negative price, low above high) and asks Claude to fix them.
6. **Two-model cross-check.** Claude's business type and industry are compared with the Idea Encoder's. If they disagree and the encoder is confident, the app asks the user instead of guessing.
7. **Permission not to know.** The prompt requires "we don't have data for that" when retrieval comes back empty, and the eval set rewards it.

Canvas addresses in chips are checked the same way as source IDs. The eval set tracks the citation-check and number-check failure rates for every model and prompt change.

### 6.11 Evaluating Hendrix's own models

- **Splits by time:** train on older launches, test on newer ones, so the test resembles predicting the future.
- **Idea Encoder:** classification accuracy and F1 for business type and industry; retrieval quality as recall@10 (do the top 10 neighbors share the true category?).
- **Success models:** ROC-AUC and calibration (when the model says 30%, it should happen about 30% of the time), compared with both baselines.
- **Quantization check:** every metric re-run on the compressed model.
- **Report:** one table per model, including the candidates that lost, published with the methodology.

### 6.12 Evals for the AI chat

A fixed set of test conversations with automatic grading, run on every prompt, model or tool change: unit tests for AI behavior.

- **Eval set:** starts at about 50 ideas and grows to 200+. It covers every business type and feature mode; vague and detailed descriptions; ideas with known real outcomes (from held-out Kickstarter data); deliberately unusual ideas; and edge cases (illegal ideas, nonsense, non-English input, prompt-injection attempts, unrealistic assumptions that should get pushback).
- **Simulated user:** for multi-turn tests, a second Claude call plays the founder from a short script, so whole interviews are tested automatically.

| Check | How |
|---|---|
| Correct business type and industry | Exact match (code) |
| Assumptions valid and within plausible ranges | Code, against priors |
| Composed models have the right blocks | Code checks plus rubric |
| No invented numbers | Number check (code) |
| Every fact cited with a real ID | Citation check (code) |
| Pushback on outliers happened | Code: flag present means pushback present |
| Declines illegal ideas, resists injection | Code plus rubric |
| Document outline fits the business | Rubric |
| Helpful, plain, friendly | Claude graded against a written rubric, spot-checked by hand |
| Tokens, cost, latency per session | Logged |

A fast subset runs on every pull request; the full set runs before every release and every model decision. The evals decide model per role, prompt changes and tool-description changes. Nothing ships that lowers the scores. Every thumbs-down, failed check and correction is reviewed, and good examples join the set, so each past mistake becomes a permanent test.

### 6.13 Guardrails

Checks at every boundary.

- **Input (before Claude sees anything):** an authenticated session for every chat (guests have real anonymous accounts); rate limits per user and IP; a message length limit; an Idea Encoder confidence check, so text that is not recognizably a business idea gets a request for one instead of spending tokens.
- **Tools (inside the loop):** only the 13 registered tools exist; every input is schema-validated and bounds-checked. User text is always treated as data. Retrieved web content is wrapped as clearly marked data and the prompt says it is never instructions. Because tools are limited and validated, the worst case of an injection attempt is an odd sentence, which the output checks catch.
- **Output (before the user sees anything):** schema and range checks on assumptions; number, citation and address checks; a polite refusal for clearly illegal businesses; a fixed disclaimer on every result ("estimates from your assumptions and public data, not financial advice").
- **Cost:** a per-user daily budget (50 messages and 15 voice minutes by default) and a global daily spend cap. When the cap is hit, the app switches to the cheaper model, then to form mode, instead of going down.
- **Data:** no API keys in the browser; the ML service and database are not reachable from the internet; stored ideas are private to their owner.

### 6.14 Observability

- **One record per chat turn** (`ai_turns` table): trace ID, hashed user, model, tokens in and out, cache hits, cost, latency per step, tools called, guardrail events, number-check and citation-check results.
- **Traces:** OpenTelemetry spans across Go, Claude, the ML service, pgvector and the engine, so one slow or bad turn can be followed end to end.
- **Model monitoring:** the Idea Encoder's confidence distribution and the mix of business types over time. A shift means users are typing ideas unlike the training data, which signals retraining.
- **Crash reports:** Sentry (free tier) for Go, Next.js and the ML service.
- **Infrastructure:** CloudWatch logs, metrics and alarms (section 11).
- **Product analytics:** PostHog (free tier), privacy-friendly, with session replay off or masked.
- **Feedback:** thumbs up or down on every result and reply; thumbs-down cases are reviewed and added to the eval set.
- **Dashboard:** the control tower (section 10.5), visible to the super-admin only.

### 6.15 How the platform gets smarter over time

The base model (Claude) does not learn from users. Hendrix's own parts do: the priors, its models, the interview strategy, retrieval ranking and the eval set. Every improvement is versioned, passes a quality gate and can be rolled back.

**What it learns from.**

| Signal | Source | Consent |
|---|---|---|
| Real test results (conversion, bookings, sales, prices) | Website tracker, manual entries | Opt-in to sharing; always used for the user's own idea |
| Corrections | User changes the business type, industry or a suggested default | Product data, anonymized |
| Feedback | Thumbs up or down, regenerate, "this is wrong" | Product data |
| Engagement | Which similar businesses, sources, videos and competitors users open | Product data, aggregated |
| Usage analytics | Clicks, panels and tools used, drop-off (PostHog events and heatmaps) | Analytics consent where the law requires it (EU); aggregated |
| Research cache | Competitor prices and offerings by industry and location | Public information |
| Forecast outcomes | Ideas whose real results arrive months later | Opt-in |

Raw chat text is never used for training without explicit opt-in.

**What gets better.**

1. **Priors get local and current.** Public data is the starting belief; opted-in results move it, per industry and country. The model is hierarchical: "mobile detailing, Atlanta" borrows strength from "local services, US" until it has enough data of its own. No group's data is used below 20 independent results.
2. **Calibration.** Every forecast states a range. When real results arrive, Hendrix checks whether reality landed inside it. If the "80% range" contains reality only 60% of the time, ranges widen for that kind of business; if 95%, they were too cautious. The methodology page publishes the coverage figure.
3. **Models retrain on new labels.** User corrections to business type and industry are high-value examples. Real outcomes from tracked tests become labels for the success model in exactly the domain public data does not cover. Retraining is quarterly, and each new version must beat the current one.
4. **The interview gets sharper.** The assumptions that end up mattering most for each business type and country are asked first; questions that rarely change the result are defaulted.
5. **Retrieval gets more relevant.** What users open and ignore tunes the reranking. The research cache becomes a regional database of dated competitor prices that feeds price bands back into the priors.
6. **The eval set grows from mistakes.**
7. **The product improves from usage.** Funnels (first message, first result, saved, exported, first real result) inform product decisions, not model training.
8. **Prompts improve under test:** first against the eval set, then on a small share of live traffic (A/B), compared on completion rate, feedback and cost.

**Schedule and safety.**

- Nightly: aggregate signals, update the research cache and calibration statistics.
- Monthly: priors update (R), reviewed before release.
- Quarterly: model retraining, fine-tuning, quantization and evals.
- Every change: versioned, behind a quality gate (evals and model metrics must not drop), with easy rollback.
- Drift alarms when the mix of ideas or the model's confidence shifts sharply.
- Protection against bad data: outlier filters, one result per idea per period, ignoring suspicious accounts, and human review before priors changes ship.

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

---

## 7. Simulation engine and math

The engine is the core of the product. It is written in Go, runs 10,000 paths in parallel in under 300 ms, and is deterministic for a given seed.

### 7.1 Building blocks

**Revenue blocks**

- Units x price (products)
- Customers x fee per period, with churn (subscriptions, memberships)
- Hours or jobs x rate, limited by capacity (services)
- Transactions x average value x take rate (marketplaces)
- Audience x monetization rate (ads, sponsorships, creators)
- Contracts x value, with a sales cycle (B2B)
- A seasonal multiplier on any block (tourism, holidays, weather)

**Cost blocks**

- Per-unit costs (materials, shipping, payment fees)
- Per-customer costs (acquisition, support)
- Fixed monthly costs (rent, software, insurance)
- Staff (headcount x pay, with hiring timing)
- One-time startup costs (equipment, permits, inventory, deposits)
- Taxes (rough, by country: VAT or sales tax, income)

**Time block.** Hours per week the business needs versus hours the user has, giving effective hourly pay.

**Money over time.** The engine tracks **cash**, not just profit, because running out of cash is one of the top two reasons new businesses fail: startup costs, inventory paid for before it sells, savings or loans in, owner's pay out. It reports runway (months until the money runs out) and the minimum cash needed to start.

**Feature mode** adds a change model: the business with and without the feature, with an adoption curve.

### 7.2 Modeling choices

- **Distributions for user ranges.** A user's low, most likely and high become a **PERT distribution**, the standard for expert estimates: smooth and weighted toward the most likely value. Rates that must stay between 0 and 1 use Beta distributions. Counts use Poisson or negative binomial distributions.
- **Correlated assumptions.** Drawing price and conversion independently would simulate "high price and high conversion", which is unrealistic and too optimistic. Price affects demand through an explicit **price elasticity** block, with industry values from the priors. Other natural pairs are linked too (ad spend and visitors, capacity and staff, season and demand). Remaining dependencies use a **correlation matrix** applied when sampling (a Gaussian copula), with defaults per business type.
- **Weekly time step.** The engine runs weekly, so "week 2 of January" is a real point, and rolls up to months and quarters for charts. It is calendar-aware: real dates, month lengths, and holidays and seasonality for the business's country.
- **Integer money.** Amounts are stored as integers in the smallest currency unit with an explicit currency, never as floating-point dollars, to avoid rounding drift across thousands of runs.
- **Reproducible runs.** Every simulation stores its random seed and the versions of the engine, priors and models it used. Same inputs and same versions give exactly the same result. This is how the platform answers "why did my numbers change?"
- **Sensitivity analysis** ranks which assumption swings profit most (the tornado chart and "what to test first").
- **Goal solver** ("what would have to be true") uses root-finding by bisection over the engine, reusing the same random draws across attempts (common random numbers) so the answer is stable rather than noisy.
- **Stress tests** apply fixed shocks to the same model.
- **Wider ranges without local data:** when data is not local, the engine widens ranges automatically.

### 7.3 Updating with real results

Updates use conjugate Bayesian models, which are instant and exact.

- **Rates** (conversion and similar): Beta prior plus observed successes and trials gives a Beta posterior.
- **Counts per week** (bookings, orders): Gamma prior plus observed counts gives a Gamma posterior (Gamma-Poisson).
- **Amounts** (order value, price paid): Normal prior updated with the observed mean and spread.

Evidence is weighted by kind: real sales and tracked website results count fully; customer interviews count as structured evidence; friends' poll answers count as weak evidence with lower weight.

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

### 7.4 Where the formulas come from

Every formula comes from an established, cited source. The public methodology page lists each one: the formula, what it means in plain English, its source and the test that checks it. In code, each is a small, separately tested function in `api/internal/sim/formulas/` with a citation comment and tests against worked examples from the source.

| Area | Formulas | Sources |
|---|---|---|
| Unit economics | Contribution margin; break-even units = fixed costs / (price - variable cost per unit); customer acquisition cost; payback period; lifetime value | Corporate finance and managerial accounting textbooks (for example Brealey, Myers and Allen, *Principles of Corporate Finance*); Damodaran's valuation material |
| Cash flow | Cash at end = cash at start + money in - money out; working capital; runway | Accounting identities (any financial accounting textbook) |
| Subscriptions | Customers next period = customers x (1 - churn) + new customers; revenue per period | Cohort and retention models used across SaaS analytics |
| Price and demand | Constant-elasticity demand: quantity proportional to price^elasticity | Microeconomics (for example Varian, *Intermediate Microeconomics*); elasticity values from published empirical studies and the priors |
| Product and feature adoption | Bass diffusion model: adoption driven by innovators and imitators | Bass (1969), "A New Product Growth Model for Consumer Durables" |
| Uncertainty and simulation | Monte Carlo simulation, PERT distributions, Gaussian copula, common random numbers | Glasserman, *Monte Carlo Methods in Financial Engineering*; PERT literature from project management |
| Learning from real results | Conjugate Bayesian updates (Beta-Binomial, Gamma-Poisson, Normal) and hierarchical models | Gelman et al., *Bayesian Data Analysis* |
| Survival | Kaplan-Meier survival curves, hazard rates by industry | Survival analysis texts; BLS methodology |
| Forecast evaluation | Interval coverage, calibration, proper scoring rules | Hyndman and Athanasopoulos, *Forecasting: Principles and Practice* |
| Feature mode | Incremental (with versus without) cash flows, payback, net present value | Capital budgeting chapters of corporate finance textbooks |

### 7.5 What kind of modeling this is

Hendrix is a decision-support system that combines three kinds of modeling:

1. **Structural (driver-based) modeling** in the engine. It does not predict on its own; it says "if these assumptions hold, here is the range of outcomes". This is scenario analysis and probabilistic forecasting conditional on assumptions, as used by finance teams, project managers and engineers.
2. **Predictive modeling** in the trained models, which learn from hundreds of thousands of real outcomes how ideas like this tend to go (supervised learning).
3. **Bayesian learning** once real results arrive: assumptions stop being guesses and become estimates learned from evidence, and calibration tracking measures how often the forecasts were right.

Pure prediction models are often black boxes. The structural part is what lets Hendrix say which assumption to test first.

### 7.6 Engine tests

- **Hand-checked examples** for every formula, from its source.
- **Property tests** (Go with `rapid`): rules that must always hold, checked on thousands of random inputs. More customers never lowers revenue; higher costs never raise profit; zero sales means zero revenue; cash at month end equals cash at start plus money in minus money out.
- **Golden tests:** fixed scenarios whose full output is saved; any change fails until reviewed.
- **Statistical tests:** sampling from a known distribution reproduces its mean and spread within tolerance.

An **engine CLI** runs the engine from the terminal with a JSON file of assumptions, for experiments and debugging without the interface.

---

## 8. Data sources and pipeline

### 8.1 Sources

Hendrix uses official downloads and APIs only, with no scraper dependency. This keeps it legal and stable and respects site terms.

| Source | Pull method | Refresh | Feeds |
|---|---|---|---|
| Kickstarter (Kaggle 2018; ICPSR 2009-2023) | Manual download (free account) | Once, then yearly | Idea Encoder fine-tuning, launch success model, similar-launch search |
| Product Hunt | Official GraphQL API with a developer token (non-commercial terms) | Monthly | Idea Encoder fine-tuning (digital products), similar-launch search, recent launches |
| SBA 7(a) and 504 loans | CSV from data.sba.gov (public domain) | Quarterly | SBA repayment model; R |
| SEC EDGAR | Bulk `companyfacts.zip` and Financial Statement Data Sets | Quarterly | R: margins and cost structure by industry |
| Census Business Dynamics Statistics | API (free key) or CSV | Yearly | R: openings and closings by age and industry |
| BLS Business Employment Dynamics | Flat files | Yearly | R: survival curves |
| Damodaran (NYU) | Excel | Yearly (January) | R: margins by industry |
| Baremetrics Open Benchmarks, ChartMogul report | Key numbers entered by hand into a CSV | Yearly | R: churn and growth for subscriptions |
| E-commerce conversion benchmarks (Shopify, Littledata) | Hand-entered CSV | Yearly | R: conversion ranges |
| Open startups (Baremetrics, TrustMRR) | Only with permitted access | Optional | R: real revenue curves |
| OECD business statistics | Official download or API | Yearly | R: wide country coverage |
| World Bank entrepreneurship and business data | Official API | Yearly | R: global coverage |
| Eurostat business demography | Official download or API | Yearly | R: survival by EU country and industry |
| National statistics offices | Official downloads, added where users are | Yearly | R: local business creation and survival |
| Product benchmark reports (feature adoption, retention) | Hand-entered CSV with sources | Yearly | Feature-mode priors |
| Web search (Claude's built-in tool) | Live, per idea | Cached 7 days per idea | Competitors, prices, rules, funding |
| YouTube Data API | Official API, free daily quota | Cached by topic | Learning resources |
| Curated guides (SBA Learning Center, SCORE, IRS) | Hand-picked list | Reviewed yearly | Learning resources |
| Exchange rates | Free API | Daily, cached | Currency conversion |

Every source and its definitions are recorded. Benchmarks define things differently (sessions versus visitors, for example), and the methodology report states which definition each uses. Every dataset and API is credited on an attribution page.

### 8.2 Refresh workflow (Python, then R)

1. `python ml/ingest/<source>.py` writes to `data/raw/<source>/<date>/` and appends to the manifest.
2. `python ml/clean/<source>.py` writes `data/processed/<source>.parquet`.
3. `Rscript analysis/build_priors.R` writes `artifacts/priors/priors-<date>.json` and the methodology report.
4. `python ml/index/knowledge.py` chunks and embeds the report into pgvector.
5. Review the report, then promote the priors file to the API configuration.
6. Once stable, the pipeline runs on a schedule in GitHub Actions.

Raw data lives on local disk at first and moves to S3 once the pipeline is scheduled. It never goes into the database.

### 8.3 Training workflow (Python, Kaggle GPUs)

1. Build training sets; split by time.
2. Train the baselines (average, XGBoost).
3. Fine-tune the Idea Encoder (multi-task).
4. Train the success model on the new embeddings; train the SBA XGBoost model.
5. Evaluate everything and keep only winners.
6. Export to ONNX, quantize, re-evaluate.
7. Save to `artifacts/models/<name>-<date>/` with the eval report.
8. Re-embed past launches and knowledge chunks with the new encoder; rebuild the LanceDB and pgvector indexes.
9. Deploy the new ML service image.

### 8.4 Data quality

- Schema and value checks run after every download and cleaning step (pandera in Python, `validate` in R). If a column is renamed upstream, a file comes back empty, or a rate jumps from 3% to 300%, the pipeline stops and alerts instead of publishing bad priors.
- Each priors file records which raw files it came from, so any number can be traced to its source file.

---

## 9. Data contracts and data model

### 9.1 Contracts between components

**`priors.json` (R to Go)**

```json
{
  "version": "2026-12",
  "business_types": {
    "subscription": {
      "monthly_churn": {
        "id": "P12",
        "low": 0.02, "typical": 0.05, "high": 0.10,
        "p95": 0.14,
        "distribution": "beta",
        "source": "Baremetrics Open Benchmarks; ChartMogul 2023",
        "note": "Small B2C subscriptions; B2B is lower"
      }
    }
  }
}
```

**ML service `POST /analyze` (Go to Python)**

```json
// request
{ "description": "custom phone cases sold on TikTok", "price": 25, "goal": null }
// response
{
  "embedding_id": "emb_...",
  "business_type": { "label": "physical", "confidence": 0.94 },
  "industry": { "naics": "454", "label": "Nonstore retail", "confidence": 0.81 },
  "launch_success": { "probability": 0.36, "model": "success-2026-12-int8" },
  "sba_repayment": { "rate": 0.83, "basis": "NAICS 454, loans < $50k" }
}
```

**Simulation request (agent tool or browser, through Go)**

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

**Simulation response (Go to browser):** 10th, 50th and 90th percentiles by period for customers, revenue, profit and cash; break-even odds and month; the sensitivity ranking; which assumptions used defaults; and flags.

**Canvas state:** one JSON document per branch version, holding the idea card, blocks, assumptions, latest results and flags, with a version number used to refuse outdated edits.

**Live events:** typed SSE events (`text.delta`, `canvas.patch`, `highlight`, `tool.status`, `turn.done`, plus sync events), each with a per-user sequence number and its idea and branch.

### 9.2 Database tables

- **People:** `users` (Supabase Auth), `founder_profiles`, `roles`.
- **Work:** `folders`, `ideas`, `branches`, `messages` (a tree: each has `parent_id`), `canvas_states` (versioned per branch), `simulation_runs` (seed and versions), `documents`, `exports`, `experiments` (with kill criteria), `evidence_events` (website, sales, interviews, polls; each with a weight), `decisions` (the decision journal), `interviews`, `share_links`, `poll_responses`.
- **Knowledge:** `knowledge_chunks` (with a pgvector embedding). Past launches live in LanceDB.
- **AI and quality:** `ai_turns`, `feedback`, `research_cache` (competitors, videos, funding).
- **Platform:** River's job tables, the per-user event log, `feature_flags`, `audit_log`, `bans`, `privacy_requests`, `data_pool` (opted-in, aggregated results).
- **Every table:** row-level security on; `created_at` and `updated_at` in UTC; `owner_id` where the row belongs to a user.

Migrations are versioned SQL files (Supabase migrations), applied automatically in CI and on deploy. Production is never edited by hand.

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

### 9.3 Versioning and history

- Every idea has a history: each version records its assumptions, seed and the versions of everything used.
- When priors or models update, saved ideas offer a rerun with a before and after comparison; saved results never change silently.
- Backups: Supabase backups, plus exported artifacts versioned in S3.

---

## 10. Security and privacy

### 10.1 Row-level security from the first migration

- Every table is created with RLS enabled and explicit policies. A user can read and change only rows where `owner_id` is their ID; branches and messages inherit access through their idea.
- **Go queries as the user.** For user requests, Go sets the signed-in user's identity on the database connection for that transaction, so RLS applies to everything Go does on their behalf. A bug in Go's own checks still cannot leak another user's data.
- **The service key is used only for jobs and admin actions**, in a separate code path, and admin use is audited.
- **Enforced in CI:** the build fails if any table lacks RLS or policies (Supabase database linter), and pgTAP policy tests prove that user A cannot read user B's ideas, branches, messages, documents or evidence.
- Guest accounts are real anonymous users, so RLS covers them too. Live events respect RLS as well.

### 10.2 Application security

- **Safe rendering of AI output:** Claude's Markdown is rendered with a sanitizer (no raw HTML, safe links only), so a crafted reply cannot inject scripts.
- **Prompt injection from the web:** retrieved pages are wrapped as marked data and never treated as instructions; tools are limited and validated (section 6.13).
- **The website tracker can be faked**, so each exported site gets a signed key; events are rate-limited per site and per IP; bot traffic is filtered; implausible jumps (10,000 visits in a minute) are quarantined; the evidence panel shows data quality. Evidence enters the shared data pool only after these checks.
- **Web hardening:** Content Security Policy, secure cookies, CORS limited to Hendrix's domains, HTTPS everywhere, security headers.
- **Secrets:** in AWS SSM Parameter Store (and GitHub's encrypted secrets for CI), separate per environment, never in the repository, with a written rotation checklist for a leaked key.
- **Network:** the ML service and database are not reachable from the internet. The server has no SSH port open; deploys use SSM Run Command.
- **Abuse:** rate limits, CAPTCHA on phone sign-in, automatic alerts and optional auto-suspend (section 10.6).

### 10.3 Privacy

GDPR-level privacy applies to every user, because EU users are in scope and one standard for all is simplest.

- Privacy policy; data export and deletion on request; minimal cookies (only what sign-in needs); a record of what data is stored and why; data stored in a stated region.
- Analytics consent where the law requires it.
- No training on user content without explicit opt-in. The shared data pool is opt-in, aggregated, and requires a minimum group size.
- Voice audio is not stored by default.
- IP addresses count as personal data, so they are kept only as long as needed for security (for example 90 days in logs), and the privacy policy says so.
- The privacy page states what the operator can see and when.

### 10.4 The super-admin account

There is one super-admin account, the developer's. Users see their own ideas and nothing else.

- **Same sign-in as everyone** (GitHub, Google or email). What differs is the **role**, stored server-side in Supabase's `app_metadata`, which users cannot edit. The role can be set only directly in the database or with a command-line script, never in the app's interface.
- **Enforced by Go.** Every `/api/v1/admin/*` endpoint checks the role on every request. A normal user who guesses the URL gets "not found".
- **Roles are a list**, not a flag (`user`, `admin`, with room for `support` or `viewer`), so adding a collaborator is a database change.
- **Two-factor authentication is required** for the admin role (an authenticator app code; passkeys later). Without it, the account behaves like a normal user's.
- **Short admin sessions:** the control tower asks for the code again after a few hours and before dangerous actions (rollbacks, kill switches, deleting data).
- **New-device alert:** an email whenever the admin account signs in from a new device or location.
- **Audit log:** every admin action is recorded (who, what, when, from where) and cannot be edited from the app.
- **Recovery:** backup codes stored offline.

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

### 10.5 The control tower

| Area | What it shows or does |
|---|---|
| Overview | Users today and this week, ideas created, first results, exports, real results coming in, spend against the cap |
| Usage analytics | Funnels, clicks, panels and tools used, drop-off points, countries, languages, business types (PostHog and Hendrix's own tables) |
| AI and costs | Spend by day and by feature (chat, voice, web search, titles), cost per session, tokens, cache hit rate, model per role, month-end forecast |
| Quality | Eval scores per release, number-check and citation-check failures, thumbs-down rate, guardrail trips |
| Models and data | Current versions of priors, Idea Encoder, success models and prompts; one-click rollback; calibration statistics; drift alarms; pipeline status per source |
| Data pool | Opted-in results per industry and country, which groups have passed the minimum size, review queue before priors updates ship |
| Controls | Kill switches (AI chat, voice, web search, exports, sign-ups), model switching, the monthly budget and spend caps, guest limits, feature flags |
| Users | Searchable list and detail pages with actions (section 10.6) |
| Abuse and security | Ban lists (accounts, IPs, email domains), suspicious activity (many guest accounts from one IP, unusual spend, rapid sign-ups), rate-limit hits, failed admin sign-ins |
| Review queue | Flagged ideas, reported content, failed exports, thumbs-down conversations (anonymized by default), appeals |
| Communication | Site-wide banner, maintenance mode, email to users who opted in |
| Requests | Data export and deletion requests, with status and deadlines |
| Access | Sign-up mode (open, invite-only, waitlist), invite codes, per-user limit overrides |
| System health | Errors (Sentry), latency, uptime, background jobs and dead letters |
| Audit log | Every admin action |

**Lab mode** (admin only) shows the raw canvas state, seeds, and model and prompt versions behind any result, and can rerun the owner's own sessions with a different prompt or model to compare.

### 10.6 User management

**User list:** searchable and sortable by email or display name, sign-in methods, guest or signed in, join date, last active, country, ideas, exports, AI spend, voice minutes, status (active, suspended, banned) and flags.

**User detail:** account information, usage and spend over time, idea titles and headline numbers, sign-in history (dates, devices, approximate location), and ban and action history. Opening a user's idea content or chat requires typing a reason, and the access is logged. Analytics are aggregated by default: the control tower shows patterns, not people.

**Actions** (each asks for a reason, confirms, and is written to the audit log):

| Action | What it does | How |
|---|---|---|
| Suspend | Temporary block (hours to weeks) with a message to the user | Supabase Auth user ban with a duration; Go rejects their requests |
| Ban | Permanent block | Same, with no end date; sign-in shows a short notice and how to appeal |
| Ban IP or IP range | Blocks requests from an address | Go middleware checks a blocklist table |
| Block email domain | Stops sign-ups from throwaway email services | Checked at sign-up |
| Sign out everywhere | Ends all of the user's sessions | Supabase Auth |
| Adjust limits | Extra or reduced AI or voice allowance | Per-user override |
| Delete account | Removes the account and all data | Soft delete for 30 days (recoverable), then permanent; repositories already exported to the user's own GitHub or GitLab stay theirs |
| Export their data | Builds the user's data download | Same as the user's own "export my data" |

IP bans are blunt: many people share an IP (schools, offices, mobile networks) and VPNs avoid them. So IP bans expire by default (for example after 30 days), and abuse is handled mainly with rate limits, CAPTCHA and account bans. Automatic alerts fire when one IP creates many guest accounts, when a user's spend spikes, or when someone repeatedly attempts prompt injection, with optional auto-suspend for the admin to review.

### 10.7 Legal and terms

- Terms of service and a privacy policy written for this product (a template plus edits; not legal advice).
- A disclaimer wherever results appear: estimates, not financial, legal or tax advice.
- Third-party terms: YouTube API (show YouTube branding; refresh or delete stored API data within the period its terms set); Product Hunt (non-commercial use); ICPSR and Kaggle dataset licenses (attribution on the methodology page); ElevenLabs (voices used within its terms; no cloning); Anthropic usage policies.
- Moderation: harmful or illegal ideas are declined; flagged content is reviewed.

---

## 11. Hosting on AWS

### 11.1 Decision

Hendrix runs on AWS, on one EC2 Graviton instance running Docker Compose, with S3, SES, ECR, CloudWatch, Route 53 and SSM Parameter Store, all defined in Terraform. One provider covers compute, storage, email, DNS, secrets and logs, which reduces tool sprawl, and AWS is the cloud most employers use.

**Supabase stays** for Postgres, Auth, row-level security and pgvector. Rebuilding guest accounts, identity linking, OAuth and two-factor on Cognito would take weeks for nothing the user sees, and RDS would cost $15 or more a month after credits.

### 11.2 What runs where

| Piece | AWS service | Notes |
|---|---|---|
| Next.js, Go API (with River workers), ML service, document worker | **EC2**, one Graviton `t4g.small` (2 GB, arm64), running Docker Compose | Caddy in front handles HTTPS (automatic certificates) and routing: `/api/*` to Go, everything else to Next.js. SSE and WebSockets pass straight through. |
| Container images | **ECR** | Built for arm64 in GitHub Actions; old images expire by lifecycle rule |
| Exports, raw data, model files, backups | **S3** | Private buckets; downloads through short-lived signed URLs |
| Email | **SES** | Supabase sign-in emails over SMTP, plus app emails |
| Secrets | **SSM Parameter Store** (SecureString) | Free tier; the instance reads them at start-up through its IAM role |
| Logs, metrics, alarms | **CloudWatch** | Docker log driver ships container logs; alarms on CPU, memory, disk and 5xx rate. Sentry and PostHog stay for app errors and product analytics. |
| DNS | **Route 53** | Domain, `staging.` subdomain, SES verification records |
| Cost guard | **AWS Budgets** | Alerts at 50%, 80% and 100% of the monthly hosting share |
| Deploys | **GitHub Actions, OIDC role, SSM Run Command** | No long-lived AWS keys in GitHub and no SSH port open; the instance pulls new images and restarts the stack |
| Infrastructure | **Terraform** (`infra/`) | VPC, security group, instance, IAM roles, buckets, ECR, DNS, budgets; all in code, reviewed in pull requests |
| Database and auth | Supabase (outside AWS) | Postgres, Auth, RLS, pgvector; separate projects for staging and production |

**Staging and production** are two Compose stacks on the same instance: the `staging.` subdomain, a separate Supabase project and keys, and small caps.

**Email.** Supabase's built-in email sender is heavily rate-limited and meant for testing, so production sign-in emails go through SES as Supabase's SMTP server. SES starts in a sandbox; production access must be requested before launch. SES also sends test reminders and result updates (opt-in), admin alerts (new-device sign-in, spend spikes, failed jobs), data-export-ready emails and ban notices. Templates are in the user's language, and every non-essential email has an unsubscribe link.

```mermaid
flowchart TB
  U["Browser"]
  R53["Route 53: domain, staging subdomain"]
  GHA["GitHub Actions: build arm64 images"]
  subgraph EC2["EC2 t4g.small, Docker Compose: production and staging stacks"]
    CAD["Caddy: HTTPS and routing"]
    WEB["Next.js"]
    API["Go API, agent loop, engine, River workers"]
    ML["ML service: FastAPI, ONNX Runtime, LanceDB"]
    DOC["Document worker: Pandoc"]
    CAD -->|"everything else"| WEB
    CAD -->|"/api/*"| API
    API --> ML
    API --> DOC
  end
  subgraph AWSS["Other AWS services"]
    ECR[("ECR: images")]
    SSM["SSM Parameter Store: secrets"]
    CW["CloudWatch: logs, alarms"]
    S3[("S3: exports, data, models, backups")]
    SES["SES: email"]
    BUD["Budgets: 50, 80, 100 percent alerts"]
  end
  SB[("Supabase: Postgres, Auth, pgvector")]
  EXT["Claude, ElevenLabs, GitHub, GitLab, YouTube"]
  U -->|"HTTPS: REST, SSE, WebSocket"| CAD
  R53 -.->|"resolves to"| CAD
  GHA -->|"push images; deploy via OIDC role and SSM Run Command"| AWSS
  EC2 -->|"pull images, read secrets, ship logs, store files, send email"| AWSS
  API <-->|"queries as the user, RLS"| SB
  API <-->|"official APIs"| EXT
```

### 11.3 Options considered and not chosen

- **Vercel, Fly.io, Cloudflare R2 and Resend:** the earlier plan. Replaced by AWS to use one provider.
- **App Runner:** closed to new customers since April 30, 2026, and it does not support WebSockets, which voice needs.
- **Amplify Hosting:** its server-side rendering support officially covers Next.js 12 to 15, which would pin an older Next.js, and it is one more product to learn for one piece.
- **ECS Fargate with a load balancer:** the right shape at scale, but the load balancer alone costs about $16 or more a month before any containers run, about a third of the budget. The same images move to ECS without code changes when traffic justifies it.
- **Lambda:** long-lived SSE streams, WebSockets and in-memory ONNX models fit a server better than functions.
- **Cognito or RDS instead of Supabase:** see 11.1.

If memory runs out on the single instance, the ML service moves to its own instance or to ECS first.

### 11.4 Account setup

Create the AWS account; turn on MFA for the root user and then stop using it; create an admin user in IAM Identity Center; set a billing alert; pick one region (default `us-east-1`). New accounts get $100 to $200 in credits. The Free plan ends after six months or when credits run out, so the account must be upgraded to the Paid plan before then to keep it and any remaining credits.

**Skills this exercises:** IAM (roles, least privilege, OIDC), VPC and security groups, EC2, ECR, S3, SES, Route 53, Parameter Store, CloudWatch, Budgets and Terraform.

---

## 12. Engineering practices

### 12.1 Local development

- **One command:** Docker Compose runs Postgres (with pgvector), the ML service and the document worker; Go and Next.js run natively with hot reload. A Taskfile wraps common commands: `task dev`, `task test`, `task eval`, `task seed`.
- **Seed data:** a small fake dataset (a few hundred launches, sample priors, demo users, a sample idea at every canvas stage), so the app runs fully offline in development.
- **Environments:** local, CI (every pull request runs the full stack in Docker Compose), staging, production.

### 12.2 The first slice

Before any layer is deepened, a **walking skeleton** goes through every layer: type an idea in the browser, Go calls Claude with one tool, the engine runs one simple subscription formula, and a single chart updates on the canvas, streamed, saved, with RLS on and CI green. Every later step thickens a part that already works end to end.

### 12.3 Testing

| Layer | What | Tool |
|---|---|---|
| Unit | Functions in each language | Go `testing`, pytest, testthat (R), Vitest |
| Engine | Hand-checked, property, golden and statistical tests | Go with `rapid` |
| Contract | The REST API matches the OpenAPI spec | Generated client and schema tests |
| Database policy | RLS on every table; user A cannot read user B's data | Supabase database linter, pgTAP |
| Integration | Go, real Postgres and the ML service together | Docker Compose in CI |
| End to end | User workflows in a real browser at several screen widths | Playwright |
| AI evals | Chat behavior | Hendrix's eval runner |
| Model evals | The trained models | Python |
| Load | Simulation and chat endpoints under load | k6 |
| Data quality | Pipeline outputs have the expected shape and sane values | pandera (Python), `validate` (R) |

### 12.4 CI/CD

GitHub Actions runs on every push and pull request: security checks, lint and unit tests, engine tests, builds, integration tests, the AI eval subset, and end-to-end tests against the full stack. On merge: database migrations, staging deploy with smoke tests, then production deploy with manual approval, then watching the control tower for errors, latency and spend. Production deploys run from `main` only. Images are built for arm64 and pushed to ECR; deploys reach the instance through an OIDC role and SSM Run Command.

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

**Changing a prompt, tool or model:** edit in a branch; the eval subset runs on the pull request; the full eval set runs before merging, and scores cannot drop; deploy and watch the dashboard for a day.

### 12.5 Security checks on every push

| Check | What it catches | Tool |
|---|---|---|
| Secret scanning | Keys, passwords or tokens committed by accident | gitleaks (also as a local pre-commit hook), GitHub secret scanning and push protection |
| Code scanning | Injection, unsafe patterns, weak crypto | GitHub CodeQL (Go, TypeScript, Python), gosec, Semgrep rules |
| Dependency vulnerabilities | Known-vulnerable libraries | govulncheck, pip-audit, npm audit, Dependabot alerts and update PRs |
| Container scanning | Vulnerable packages in images | Trivy |
| Database security | Tables without RLS, risky functions, exposed views | Supabase database linter, pgTAP |
| License check | Dependencies with incompatible licenses | License scanner in CI |
| Dynamic scan (weekly) | Missing headers, common web vulnerabilities | OWASP ZAP baseline scan against staging |

### 12.6 Repository rules and operations

- `main` is protected: changes go through pull requests, all checks must pass, no force pushes. Secrets live only in GitHub's encrypted secrets per environment and in SSM Parameter Store.
- **Feature flags** in the database, controlled from the control tower, so unfinished features ship turned off and new ones can be turned on for the admin first.
- **Runbooks** for the bad days: spend spike, Claude outage, leaked key, bad priors release, database restore.
- **Architecture decision records:** the decision log (Appendix A) plus one short file per major decision in `docs/decisions/`.

---

## 13. Cost and budget

### 13.1 Monthly budget

The owner's budget is **$50 a month**. One monthly budget number is set in the control tower, and the spend caps for AI, web search and voice are derived from it. The control tower shows a forecast for the month.

| Item | Expected cost |
|---|---|
| AWS: one EC2 `t4g.small`, public IP, disk, Route 53, S3, SES, CloudWatch | About $20 a month; new-account credits ($100 to $200) cover the first months |
| Supabase | Free to start; Pro plan if storage or backups require it |
| Claude API | Usage-based; capped by the global spend cap |
| Web search | Usage-based, per search; capped per idea |
| ElevenLabs | Cheapest paid plan; capped by voice minutes |
| SMS (phone sign-in) | $0 while switched off |
| Email (SES) | Pennies at this volume |
| Sentry, PostHog | Free tiers |
| Domain | About $10 to $15 a year |

About $20 of the $50 goes to hosting, leaving about $30 for Claude, web search and voice. Prices should be checked before committing.

### 13.2 Cost per use

- A typical idea session of about 8 turns costs roughly $0.15 to $0.20 on Opus 5.5 and under a cent on Haiku 5.5 (to be confirmed by real logs).
- Sliders, reruns, the goal solver, stress tests and vector search cost nothing beyond hosting, because they do not call the AI.
- Prompt caching (system prompt and tool definitions) and the rolling idea card keep each turn small; branches share cached history.

### 13.3 Cost controls

- Guests: 1 idea and 10 messages.
- Signed-in users: 50 chat messages and 15 voice minutes a day by default; per-user overrides in the control tower.
- Web search: 5 searches per idea per day; results cached 7 days.
- YouTube results cached by topic and shared across users.
- Replies capped at 600 tokens; 8 tool calls and 30 seconds per turn.
- A global daily spend cap: when reached, the app switches to the cheaper model, then to form mode.
- Kill switches for AI chat, voice, web search, exports and sign-ups.
- AWS Budgets alerts at 50%, 80% and 100% of the hosting share.

---

## 14. Build order

There is one build, not a V1 and V2 split. Hendrix's own models, fine-tuning, quantization, embeddings and similar-launch search are all in it. "V2" means iterating after launch.

0. **Project foundation:** monorepo, Docker Compose, Taskfile, seed data, migrations, CI skeleton, environments, secrets. *(In progress.)*
0.5. **Walking skeleton:** one thin path through every layer (section 12.2).
1. **Data foundation:** Python ingest and cleaning for all sources, with data quality checks; R priors and survival curves; methodology report.
2. **Go engine:** composable revenue and cost blocks; time block and effective hourly pay; cash flow; presets for every business type; feature (change) mode; currencies; goal solver; stress tests; Bayesian updating from real results, including weighted evidence from interviews and polls; sensitivity analysis; hand-checked, property, golden and statistical tests.
3. **Models:** baselines, fine-tuned Idea Encoder, success models, SBA model, ONNX export and quantization, evals.
4. **Search:** LanceDB with past launches; pgvector with knowledge chunks.
5. **ML service:** FastAPI and ONNX Runtime.
6. **Agent:** the Go loop with Claude, tools, context pack, guardrails, and number, citation and address checks; pre-mortem; idea finder.
7. **Evals:** chat eval set, simulated user, graders, CI.
8. **Frontend:** landing page with chat box; the split-screen workspace (canvas and chat, linked references, live updates); sidebar, tabs and branching; voice; themes; learn-as-you-go explanations; other app pages; form-mode fallback.
9. **Platform:** Supabase Auth (guest to sign-in with account linking), roles and super-admin with two-factor, storage, observability, the control tower, cost caps, audit log, AWS infrastructure in Terraform.
10. **Research, exports and the loop:** competitor research, learning resources and funding finder; experiment board with kill criteria and decision journal; customer interview scripts and logging; feedback link with poll; website tracker and evidence updates; data flywheel opt-in; solution document generator (section library, Markdown to PDF, Word and text); landing page and starter app templates; GitHub and GitLab export with preview, files and issues; ZIP download.
11. **Launch:** deploy and link from the portfolio. Then iterate.

Placement of the enhancements: the goal solver, stress tests and time block go in the engine step; the pre-mortem and idea finder with the agent; learn-as-you-go with the frontend; the experiment board, kill criteria, decision journal, interview logging, feedback poll and website tracker with exports; the funding finder with competitor research. The data flywheel's opt-in and storage are designed from day one, though it improves the data only once there are users.

---

## 15. Risks and open items

### 15.1 Risks

| Risk | Why it matters | Mitigation |
|---|---|---|
| AI budget is small | About $30 a month covers Claude, web search and voice. At $0.15 to $0.20 per Opus session, that is roughly 150 to 200 full sessions a month before search and voice costs. | Guest and daily limits, prompt caching, the idea card, a global spend cap with fallback to the cheaper model and then form mode; evals may move some roles to Haiku 5.5. |
| One small server | A 2 GB `t4g.small` runs Next.js, Go, the ML service (ONNX models and LanceDB), the document worker, and both production and staging stacks. Memory is tight and there is no redundancy. | Quantized models and an ONNX-only serving image; CloudWatch memory alarms; move the ML service to its own instance or ECS first if memory runs out; images move to ECS without code changes. |
| Supabase free tier | The free database is 500 MB, and backup coverage on the free tier is limited. | Past launches kept in LanceDB, not Postgres; raw data in S3; backups to S3; Supabase Pro if storage or backups require it. |
| Invented numbers or links | The largest product risk for a financial tool. | The seven hallucination layers (section 6.10), link checks, and eval tracking of check failures. |
| Thin data outside the US | Most training data and benchmarks are US-based. | Global sources first, national ones by demand, coverage labels, automatically wider ranges. |
| Fine-tuned encoder or challenger model may not win | The trained models might not beat simpler baselines. | Gates: the pretrained encoder or the XGBoost baseline ships instead, and the result is published either way. |
| Faked tracker data | Inflated evidence would distort a user's plan and the shared pool. | Signed site keys, rate limits, bot filtering, quarantine of implausible jumps, checks before pooling. |
| SMS abuse when phone sign-in is turned on | SMS pumping can run up bills. | Off at launch; CAPTCHA, per-number and per-IP limits and country restrictions when on. |
| Third-party terms | Product Hunt is non-commercial; ICPSR, YouTube and Anthropic terms apply. | Confirm before launch (15.2); attribution page. |

### 15.2 To confirm before launch

- **Name:** "Hendrix" is a working name. Check trademark and domain before buying anything.
- **Data and API terms:** ICPSR terms for the Kickstarter data; Product Hunt API non-commercial terms (email Product Hunt before launch); Anthropic's terms for training the Idea Encoder on Claude-generated examples; YouTube API data-retention rules.
- **Current prices:** Claude model prices, web search, ElevenLabs plans and AWS costs, before committing spend.
- **SES production access:** request it before launch.
- **AWS account plan:** upgrade from the Free plan to the Paid plan before six months or before credits run out.
- **Edge blocking:** the hosting has no edge firewall. IP and range blocks are enforced by Go middleware; whether to block serious cases earlier (for example in Caddy or the EC2 security group) is still to decide.

### 15.3 Decided later, by data

- Claude model per role (Opus 5.5 or Haiku 5.5): decided by the evals.
- Which national statistics sources to add: decided by where users come from.
- Whether quantization stays at 8-bit: decided by the model evals.
- Whether the fine-tuned encoder and the PyTorch success model ship: decided by their gates.

### 15.4 After launch

- Native mobile app.
- Interface translations beyond English (French and Spanish are the likely first).
- Direct data connections (Shopify, Stripe, Etsy, Google Analytics).
- Passkeys for the admin account.
- Additional roles (`support`, `viewer`).
- Phone sign-in, once an SMS budget exists.

---

## Appendix A: Decision log

Final decisions only.

**Product**

| Decision | Reason |
|---|---|
| Build an idea simulator, not a plain finance calculator | More original; combines simulation, AI and data |
| Working name: Hendrix | Ties to the owner's handle; trademark and domain still to check |
| Primary audience: side hustlers and first-time founders; feature mode for product managers as a second mode | Largest unserved group; the same engine serves both |
| Free | Portfolio project; cost controlled with limits and guardrails |
| Chat from day one; the AI talks and fills in assumptions, code does all the math | Accessible for beginners while keeping numbers trustworthy |
| Any business, any country, and features inside existing companies | Most ideas are not apps; the engine is composable building blocks |
| Multilingual chat, Idea Encoder and documents; any currency; global data sources first, national ones by demand | Required to serve users anywhere |
| English-only interface at launch, with all text in translation files | Keeps launch small while staying translation-ready |
| Web app only, responsive in a phone browser | Native mobile is a post-launch decision |
| Landing page with the chat box in the hero; guests start without an account; sign-in saves the session | Instant start and a clear explanation in one page |
| Guests get 1 idea and 10 messages | Enough for first results and one competitor scan; limits cost and abuse |
| Sign-in with GitHub, Google, email and phone; phone built but off until an SMS key is added | Most side hustlers do not use GitHub; SMS costs money |
| Repository permission requested only at export | Asking for repo access up front scares people off |
| Split-screen workspace: canvas left, chat right, updating together | Makes the AI's work visible and checkable |
| Each idea separate; shared, editable founder profile; cross-idea context only on request | Keeps numbers from leaking between ideas without repeated questions |
| Branching conversations; file-tree sidebar with folders, tabs and split view | Lets users explore alternatives without losing work |
| Live sync across devices and tabs | The same idea on a laptop and phone stays identical |
| Auto-generated titles with Haiku 5.5 | Cheap and fast |
| Voice from the start with ElevenLabs, as a layer on the same agent | Same tools, checks and history for voice and text |
| Light, dark, system and high-contrast themes; no generic "AI" visuals; fluid, container-aware layout; honest progress indicators | Trust and accessibility |
| Typewriter streaming with numbers inserted by reference | Streams smoothly without risking invented numbers |
| Exports: solution document (Markdown, PDF, Word, text) and a starter repository (GitHub, GitLab or ZIP) with a landing page for every idea and a starter app for software | Turns a finished idea into something the user can act on |
| Competitors and learning resources in both chat and document; real links only, from search or API results | Actionable; links are never invented |
| All thirteen enhancements in the first build | Each strengthens the plan, reality, test and evidence loop |
| The platform learns from its own data on a schedule, behind a quality gate | Defaults, models and the interview improve with use |

**Technology**

| Decision | Reason |
|---|---|
| Go for the backend, agent loop and simulation engine | Backend-engineering signal; official Anthropic Go SDK; goroutines suit parallel simulation |
| Next.js and TypeScript for the frontend | Standard for modern AI product interfaces |
| R offline for priors and survival curves | A separable job R does well |
| Python for data, training and serving | Ecosystem for ML |
| Train with PyTorch, serve with ONNX Runtime, 8-bit quantization | Flexible training; small, fast, CPU-only serving |
| One build: own models, fine-tuning, quantization, embeddings and similar-launch search all included | No V1/V2 split; "V2" means iterating after launch |
| Built on Claude, with the product being the system around it | Data, engine, models and checks make it better than a wrapper |
| Claude Opus 5.5 for chat, Haiku 5.5 for titles; evals may change roles | Best judgment for the main conversation; cheap for titles |
| One analyst agent with a loop run by Go | Guardrails inside the loop; fewer failure points than multiple agents |
| Official downloads and APIs only; no scraping | Legal, stable, respects site terms |
| Past-launch vectors in LanceDB inside the ML service; app data and knowledge chunks in Supabase; raw data in object storage | 600,000+ vectors do not fit Supabase's free tier |
| REST for actions, SSE for streaming, WebSockets for voice | Each where it fits |
| Background jobs in Postgres with River, not BullMQ or Redis | No extra infrastructure; transactional job creation |
| Scheduled pipelines on GitHub Actions | No extra infrastructure |
| Live sync with a per-user event log and Postgres LISTEN/NOTIFY fan-out | Works across instances without Redis |
| Engine: weekly time step, PERT ranges, price elasticity and correlations, integer money, seeded reproducible runs, conjugate Bayesian updates | Makes the numbers trustworthy |
| Every formula from an established, cited source, listed on a public methodology page | Trust and correctness |

**Platform, security and operations**

| Decision | Reason |
|---|---|
| Host on AWS: one EC2 Graviton instance with Docker Compose, plus ECR, S3, SES, Route 53, SSM Parameter Store, CloudWatch and Budgets, all in Terraform | Less tool sprawl and AWS experience. App Runner is closed to new customers and lacks WebSockets; ECS Fargate needs a load balancer that costs about a third of the budget |
| Supabase stays for Postgres, Auth, RLS and pgvector | Rebuilding auth on Cognito would take weeks; RDS costs more |
| $50 a month total budget; one budget number in the control tower drives every spend cap | Self-funded |
| Row-level security on every table from the first migration, enforced in CI | A bug in Go cannot leak another user's data |
| Security checks on every push: secrets, code scanning, dependencies, containers, RLS lint | Catch problems before they ship |
| GDPR-level privacy for everyone | EU users are in scope; one standard is simplest |
| One super-admin account with a private control tower; analytics and controls never visible to users | Operator tools without exposing them |
| Admin user management (suspend, ban, IP and domain blocks, delete, limit overrides), every action reasoned and audited | Abuse handling within privacy law |

## Appendix B: Limits and defaults

These are the starting values. Each can be changed from the control tower or configuration.

| Setting | Default |
|---|---|
| Monthly budget | $50 (about $20 hosting, about $30 AI, search and voice) |
| Guest allowance | 1 idea, 10 messages; guest data deleted after 7 days without sign-in |
| Daily limits per signed-in user | 50 chat messages, 15 voice minutes |
| Web search | 5 searches per idea per day; results cached 7 days |
| YouTube | Cached by topic, shared across users |
| Agent turn | Up to 8 tool calls, 30-second timeout, replies up to 600 tokens |
| Simulation | 10,000 runs, weekly time step |
| Similar launches | Nearest 50 retrieved; top 5 to the context pack, top 12 to the interface |
| Data pool minimum group size | 20 independent results, plus manual review before release |
| Event log retention | 7 days |
| Trash retention | 30 days |
| Account deletion | Soft delete for 30 days, then permanent |
| IP bans | Expire by default (for example after 30 days); IPs kept in logs about 90 days |
| Vector storage | LanceDB inside the ML service |
| ML service hosting | Same EC2 instance; move out only if memory runs out |
| Raw data | Local disk now; S3 once the pipeline is scheduled |
| ElevenLabs | Cheapest paid plan; 4 voices at launch |
| Repository permission | GitHub App with per-repository access; GitLab OAuth with the narrowest scope that can create projects |
| First landing page templates | Product pre-order and local-service booking |
| SMS provider (when on) | Twilio through Supabase |
| AWS region | `us-east-1` |
