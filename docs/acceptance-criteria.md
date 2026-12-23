# Hendrix: User Acceptance Criteria

This is the checklist for testing Hendrix by hand before launch. Each row pairs something a person does (the interaction) with what should happen (the expected outcome). Rows are grouped by user journey, in the order someone would meet them.

**Keep it current.** Every change that adds or alters something a person can see or do adds or updates rows here in the same change. Rows are never deleted. A replaced behaviour is struck through and points to the row that replaces it.

**Status:**
- **Built**: in the app now; test it by hand.
- **Auto**: built, and an automated test also checks it (named in the row).
- **Planned**: in the build order but not built yet. The row says what "done" will mean.

**Setup for testing.** Run `task dev` (or `docker compose up --build api` plus `npm --prefix web run dev`), then open http://localhost:3000. Without an Anthropic key the app runs in **demo mode**: the engine, saving and live updates are real, but replies use sample numbers. Rows marked *(Claude)* need a key in `.env`.

Last updated: 2026-12-23 (step 3, the SBA repayment model and its panel).

---

## Journey 1: First visit to first result

| ID | Interaction | Expected outcome | Status |
|---|---|---|---|
| J1.1 | Open the home page. | A single box asks for the idea, with an example placeholder ("I want to sell custom phone cases…"). No sign-in is needed. | Built |
| J1.2 | Leave the box empty. | The submit button stays disabled. | Built |
| J1.3 | Type an idea and press Enter (or the button). | A guest session starts quietly, the idea is saved, and the page moves to the workspace for that idea (`/ideas/<id>`). The message shows in the chat at once. | Auto (`TestMessageStreamsAndSaves`) |
| J1.4 | Wait after sending. | A status line appears in the chat while work happens ("Looking up similar businesses", "Building the model", "Running 10,000 simulations"). It's announced to screen readers. | Built |
| J1.5 | Keep watching. | The canvas fills in: four headline tiles, the running cash chart, "What matters most" and the assumptions table. Then the reply types out at a steady pace. | Auto (`TestMessageStreamsAndSaves`) |
| J1.6 | Turn on "reduce motion" in the OS and send a message. | The reply appears in full at once instead of typing out. | Built |
| J1.7 | Send a message in demo mode. | The header shows "Demo mode: sample numbers", and the reply says plainly that Claude isn't connected and the numbers are a sample. | Built |
| J1.8 | Describe a real idea *(Claude)*. | Claude picks the closest business type, looks up benchmarks, and builds a first model straight away without a questionnaire. The reply is under ~140 words: what the canvas says, the 2–3 numbers that matter most, and one question. | Built |
| J1.9 | Describe something that isn't a business idea *(Claude)*. | A short reply, and the canvas doesn't change. | Built |

## Journey 2: Reading the results (the canvas)

| ID | Interaction | Expected outcome | Status |
|---|---|---|---|
| J2.1 | Look at the first tile. | "Odds of earning the money back", as a percentage, "by" the final month as a date (e.g. "by Jan 2029"). Never shows 0% or 100%: "Under 1%" and "Over 99%" instead. | Built |
| J2.2 | Look at "Typical payback". | The month name and number when half the simulations have earned back everything spent, or "Not reached". | Built |
| J2.3 | Look at "Cash you'd need". | The typical deepest dip in cash, with the bad case (1 in 10) below it. | Auto (`TestCashAddsUp`, `TestResultIsWellFormed`) |
| J2.4 | Look at the fourth tile. | Depends on the model: net present value for a feature; pay per hour if there's a time block; odds savings run out if there's a savings block; otherwise typical cash at the end. | Built |
| J2.5 | Hover over the cash chart. | A readout shows the month number and date, with the good case, typical and bad case amounts. The line is the typical run and the band is where 8 in 10 runs land. The last value is labelled at the right end. | Built |
| J2.6 | Open "Show as a table" under the chart. | Every month with its date and the bad, typical and good case. Works with a keyboard and a screen reader. | Built |
| J2.7 | Look at "What matters most". | Up to six numbers, biggest effect first. Each bar shows cash at the end if that number turns out low or high (1 in 10 each way). A centre line marks the typical result, with "Less cash" and "More cash" labels. Each row shows the low and high values tested, in the right units ($, %, count). | Auto (`TestDrivers`) |
| J2.8 | Open "Show as a table" under "What matters most". | The same numbers as a table: cash at the end if low and if high. | Built |
| J2.9 | Look at the assumptions table. | Grouped by block (e.g. "Members", "Monthly costs", "Start-up costs"), with low, most likely and high for each number. Money shows as currency, shares as percentages. Blocks in another currency or with a season say so. | Built |
| J2.10 | Look at a number taken from a benchmark. | It carries its ID (e.g. "P47"), and the table explains that 8 in 10 real businesses fall between its low and high. | Built |
| J2.11 | If the busiest month needs more hours than the owner has, in 20% of runs or more. | A note above the chart says how often, and how many hours a week the busiest month takes. | Built |
| J2.12 | Switch the OS between light and dark. | Every part of the canvas stays readable, including the chart band, the bars and the centre line. | Built |
| J2.13 | Narrow the window to phone width. | The tiles stack in one column; the assumptions and stress tables scroll sideways instead of squashing. | Built |

## Journey 3: Adjusting the model in conversation

| ID | Interaction | Expected outcome | Status |
|---|---|---|---|
| J3.1 | Say something that changes a number ("I'd charge $25") *(Claude)*. | The model reruns and the canvas updates. Numbers you didn't touch stay as they were. | Built |
| J3.2 | Send the same model twice. | Identical results: each idea keeps its own random seed, so numbers only move when an assumption moves. | Auto (`TestSameSeedSameResult`) |
| J3.3 | Describe a business with several income streams ("market stall plus custom orders") *(Claude)*. | The model has one block per stream (e.g. sales plus service), and each appears in the assumptions. | Auto (`TestResultIsWellFormed`) |
| J3.4 | Mention a busy season ("summer is double") *(Claude)*. | The block gets a season; the assumptions say "seasonal"; the cash chart bends with it. | Auto (`TestSeasonByHand`) |
| J3.5 | Mention how many hours you have ("10 hours a week") *(Claude)*. | A time block is added; the fourth tile shows pay per hour; the overload note shows if it's often too much. | Auto (`TestHoursByHand`) |
| J3.6 | Mention your savings or a loan *(Claude)*. | The savings tile shows the odds of running out; loan repayments come out of cash. | Auto (`TestLoanByHand`, `TestResultIsWellFormed`) |
| J3.7 | Give costs in another currency ("the supplier charges in euros") *(Claude)*. | That block is converted at the ECB rate of the day and marked "in EUR". The rate stays fixed for that idea afterwards, so numbers don't drift daily. | Auto (`TestPrepare`, `TestConvert`, `TestOtherCurrencyByHand`) |
| J3.8 | Name a currency the ECB doesn't publish (e.g. NGN) for one block *(Claude)*. | Claude is told to give those amounts in the model's own currency, and fixes the model without the user seeing an error. | Auto (`TestPrepare`) |
| J3.9 | Claude sends an impossible number (e.g. churn of 5 meaning 5%). | The engine rejects it with every problem listed. Claude fixes and resends in the same turn; the user only sees the result. | Auto (`TestBadInputGoesBackToClaude`) |
| J3.10 | Claude cites a benchmark ID. | The server fills in the benchmark's own numbers, whatever Claude sent. A wrong or mismatched ID is sent back to Claude to fix. | Auto (`TestBenchmarksComeFromTheServer`) |
| J3.11 | Ask about a feature inside an existing product *(Claude)*. | A feature model: baseline, the feature's build cost, and its effects. Tiles say "Odds the feature pays for itself" and show net present value; the cash chart shows what it adds compared with not building it. | Auto (`TestFeatureByHand`, `TestNPVByHand`) |
| J3.12 | Press Stop while a reply is being written. | The reply stops; what was written so far stays. | Built |
| J3.13 | Reload the page during a reply. | The reply stops (one stream per tab comes later). After reload, the saved chat and latest model appear. | Built |

## Journey 4: "What would have to be true" (goal-seek)

| ID | Interaction | Expected outcome | Status |
|---|---|---|---|
| J4.1 | Ask "what would it take to earn it all back in 18 months?" *(Claude)*. | A "What would have to be true" panel shows, for each number Claude picks (up to three), its value now and the value it would need. Everything else stays as planned. | Auto (`TestSolve`, `TestEvidenceStressAndGoals`) |
| J4.2 | Ask for a goal no value can reach. | The row says "no value reaches it" and gives the best odds found and where. | Auto (`TestSolve`) |
| J4.3 | Ask for a goal "to be safe". | Claude asks for higher odds (e.g. 80%), and the panel says "in 80% of simulations". | Built |
| J4.4 | Change the model after a goal was shown. | The goal panel disappears, because it was worked out from the old model. | Built |

## Journey 5: Stress tests

| ID | Interaction | Expected outcome | Status |
|---|---|---|---|
| J5.1 | Ask "what could go wrong?" *(Claude)*. | A "Stress tests" table compares "As planned" with each shock that applies to this business: less demand, a slow season, a price war, opening late, slow payers, dearer supplies, ads or running costs, and for features a slow build, low adoption or a weak effect. Columns: odds of earning it back, cash needed, cash at the end. | Auto (`TestStressTest`) |
| J5.2 | Check the "As planned" row. | It matches the tiles exactly, because every shock replays the same simulations. | Auto (`TestStressTest`) |
| J5.3 | A business without stock or invoices. | Shocks that can't apply (slow payers, dearer supplies) are left out. | Auto (`TestStressTest`) |
| J5.4 | Ask before any model exists. | Claude says there's nothing to test yet instead of making something up. | Auto (`TestEvidenceStressAndGoals`) |

## Journey 6: Updating with real results

| ID | Interaction | Expected outcome | Status |
|---|---|---|---|
| J6.1 | Report real results ("I sold 9 boxes in my first month") *(Claude)*. | The evidence is recorded and the model reruns. A "Changed by real results" panel shows that number's range before and after (where 8 in 10 runs land). | Auto (`TestEvidence`, `TestUpdates`, `TestEvidenceStressAndGoals`) |
| J6.2 | Report interview or poll answers. | They count for less than sales (weights: sales 1, website 0.5, interviews 0.25, poll 0.1), so the range narrows less. | Auto (`TestEvidence`) |
| J6.3 | Change the model after adding evidence. | The evidence stays with the idea and keeps applying to numbers that still exist. Evidence for a removed block is dropped. | Auto (`TestPrepare`) |
| J6.4 | Report a huge sample (e.g. 10,000 visitors). | It can't overwhelm the model: one piece of evidence counts as at most 100 observations. | Built |

## Journey 7: Coming back and keeping ideas

| ID | Interaction | Expected outcome | Status |
|---|---|---|---|
| J7.1 | Go back to the home page. | "Your ideas" lists saved ideas by title; each opens its workspace. | Built |
| J7.2 | Open a saved idea. | The full chat and the latest model appear as they were. | Auto (`TestMessageStreamsAndSaves`) |
| J7.3 | Open an idea saved before the step 2 engine. | The chat loads; the canvas waits for the next reply instead of breaking. | Built |
| J7.4 | As a guest, try to start a second idea. | "Guests can keep one idea. Open it below to carry on." The typed text isn't lost. | Auto (`TestGuestLimits`) |
| J7.5 | As a guest, send more than 10 messages. | "You've used all your messages for now." The unsent text goes back into the box. | Auto (`TestGuestLimits`) |
| J7.6 | Open someone else's idea URL. | Not found: row-level security hides other people's ideas, even from the API. | Auto (`supabase/tests/10_ideas_rls.test.sql`) |
| J7.7 | Open a URL with a malformed idea id. | A clear "not found" message, not a crash. | Built |

## Journey 8: When things go wrong

| ID | Interaction | Expected outcome | Status |
|---|---|---|---|
| J8.1 | Stop the API and send a message. | A plain error in the chat ("Couldn't reach Hendrix…"); the message box still works. | Built |
| J8.2 | Claude's safety system declines a request *(Claude)*. | A polite message that this one can't be answered; nothing is half-saved. | Auto (`TestStopsOnRefusalCutOffAndEndlessTools`) |
| J8.3 | Claude keeps calling tools without finishing. | The turn ends with an error after 8 steps instead of running forever. | Auto (`TestStopsOnRefusalCutOffAndEndlessTools`) |
| J8.4 | The ECB rates can't be fetched. | Yesterday's rates are used if any were fetched; otherwise Claude is told to keep amounts in one currency. | Auto (`TestConvert`) |
| J8.5 | Many people run simulations at once. | At most two run at the same time on the server; the rest wait their turn instead of running the server out of memory. | Built |

## Journey 9: Data behind the numbers (step 1)

| ID | Interaction | Expected outcome | Status |
|---|---|---|---|
| J9.1 | Open `analysis/methodology.md`. | Every range, where it comes from, how it was fitted, and its caveats. | Built |
| J9.2 | Compare a benchmark on the canvas with the methodology report. | Same ID and source. Ranges for single businesses are wider than industry averages (×1.6, measured) and wider again outside the US (×1.25). | Auto (`TestRangesMatchTheBenchmarks`, `TestWidening`) |
| J9.3 | Run `task data:priors VERSION=…`. | Ranges are rebuilt and copied into the API; a test fails if the copy is stale. | Auto (`TestCopyIsCurrent`) |
| J9.4 | Start any of the nine business types. | A starting model with benchmark numbers already filled in runs without errors. | Auto (`TestEveryStarterRuns`) |

## Journey 10: How similar businesses did with loans (step 3)

For US businesses only. The panel is context for the person, never for lending decisions.

| ID | Interaction | Expected outcome | Status |
|---|---|---|---|
| J10.1 | Open the model card, `artifacts/models/sba-repayment-2026-12/README.md`. | It says what the model answers, what it learned from, how it did on years it hadn't seen, what it lost to or beat, and its limits. | Built |
| J10.2 | Ask the API's model about a business. | The same answer the model gave in Python when it was fitted. | Auto (`TestMatchesPython`) |
| J10.3 | Leave out the industry, state or number of jobs. | It uses the average industry or state, or a usual number of jobs. Not saying how many jobs isn't treated as a sign of lower risk. | Auto (`TestGapsAndEdges`) |
| J10.4 | Ask about a loan far bigger or smaller than any it has seen. | It answers for the nearest amount it knows, and says which amount it used. | Auto (`TestGapsAndEdges`) |
| J10.5 | Run `task models:sba VERSION=…`. | The model is tested, refitted and copied into the API; a test fails if the copy is stale. | Auto (`test_the_api_has_the_current_model`) |
| J10.6 | Describe a US idea that needs outside money, or ask how others like it did with loans. | "Checking how similar businesses did" shows while it works. A panel on the canvas gives the share of loans written off in a calm year, a typical one and a downturn, and the average to compare with. It names the industry, state and amount it looked at, and says it isn't the chance of failing or of getting a loan. | Built (panel seen in demo mode; Claude's part tested with scripted replies, `TestSimilarBusinesses`) |
| J10.7 | Ask the same about an idea outside the US, or a product feature. | No panel. Claude is told the records are US only, or only about whole businesses, and carries on without them. | Auto for other countries (`TestSimilarBusinesses`); Built for features |
| J10.8 | Change an assumption after the panel appears. | The panel stays. None of the simulation's numbers change because of it. | Auto (`TestSimilarBusinesses`) |
| J10.9 | Move the idea to another country. | The panel goes away. | Auto (`TestSimilarBusinesses`) |
| J10.10 | Reload a saved idea that has the panel. | The panel is still there with the same numbers. | Built |
| J10.11 | Scroll the canvas to the bottom on a computer. | Only the canvas scrolls. The header and chat stay put. | Built |

## Planned journeys (criteria to fill in as each is built)

| ID | Interaction | Expected outcome | Status |
|---|---|---|---|
| P.1 | Sign in with Google, email or phone after testing as a guest. | The guest's ideas move to the account; nothing is lost. | Planned |
| P.2 | Click a number in the chat. | The matching assumption on the canvas highlights, and the reverse. | Planned |
| P.3 | Edit a range directly on the canvas. | The model reruns and the chat notes the change. | Planned |
| P.4 | Ask about competitors. | A sourced list with links; nothing invented. | Planned |
| P.5 | Export the solution document. | A PDF, Word or Markdown file with every number matching the canvas. | Planned |
| P.6 | Export a starter repo to GitHub or GitLab. | A preview first, then a repo with files and issues. | Planned |
| P.7 | Every number in a reply. | Matches the latest tool result; a mismatch is caught before it's shown. | Planned |
| P.8 | Choose light or dark in settings. | The theme switches without a reload and is remembered. | Planned |
| P.9 | Use voice. | Speech in, spoken replies out. | Planned |
| P.10 | Open the control tower as the owner. | Usage, costs, users and ban tools, behind two-factor sign-in. | Planned |
