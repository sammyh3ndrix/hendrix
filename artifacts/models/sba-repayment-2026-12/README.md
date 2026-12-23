# SBA repayment model (sba-repayment-2026-12)

*Written by `python -m hendrix_train.sba build`. Don't edit it by hand.*

**Answers:** of businesses like this one that got an SBA 7(a) loan, how many had it written off
within five years? It gives three answers, for a calm year, a typical one and a downturn.

**It isn't for lending decisions.** It's context for someone weighing up their own idea. It must
never be used to approve, refuse or price credit.

## What it uses

Loan amount, industry, state, new or existing business, franchise or not, number of jobs, and
legal form. Nothing about the borrower: names and addresses are deleted in the first cleaning step.

**Left out: the loan's term.** It gives the outcome away. Among 2010 to 2021 loans, 88% of
written-off ones have a term that isn't whole years, against 15% of the rest, so it seems to be
changed after a loan goes bad.

## What it learned from

1,031,088 7(a) loans paid out from 2001 to September 2021
(285,532 to new businesses), from the SBA's public files as of 30 September
2026. 10.0% were written off within five years. Later loans are too young
to know.

## How it was tested

Each year from 2018 to 2021 was predicted from what was known on
1 January of that year: 129,569 loans, 39,234 to new businesses.
Settings were chosen on 2010 to 2012. The
later years also picked between XGBoost and logistic regression, by a rule set beforehand: XGBoost
ships only if it's clearly better.

One change came after the first look at those years. A check on 2007 showed the model overstated
how much risk varies between new businesses. New and existing businesses now get a set of weights
each, chosen on the 2010 to 2012 loans.

New businesses, average of the test years:

| Model | Ranking (AUC, higher is better) | Loss at the right level (lower is better) | Loss (lower is better) |
|:---|---:|---:|---:|
| Same average for everyone | 0.500 | 0.1801 | 0.2204 |
| Industry alone | 0.601 | 0.1768 | 0.2113 |
| XGBoost | 0.681 | 0.1714 | 0.1902 |
| **Logistic regression (ships)** | 0.680 | 0.1713 | 0.1954 |

AUC is how often it puts a loan that failed above one that didn't: 0.5 is a coin toss, 1 is
perfect. This is a modest signal, not a verdict. XGBoost wasn't better: logistic regression's
advantage is -0.00033 to +0.00072 for new businesses (a tie) and +0.00155 to
+0.00219 for all loans (95% ranges).

Of new businesses, the tenth it called safest had their loans written off 0.4% of the time, and the
riskiest tenth 9.6% (the model
said 10.1%, once each year's average was set right).

## Why it gives a range

Risk depends as much on the economy as on the business, and no loan record says what the economy
will do. Loans from 2007 went far worse than any others. So the model gives a calm year (1 in 10
went better), a typical one, and one as bad as 2007.

New businesses in the test years:

| Year | Written off | Calm | Typical | Downturn |
|---:|---:|---:|---:|---:|
| 2018 | 5.2% | 5.0% | 8.5% | 17.0% |
| 2019 | 4.9% | 4.7% | 8.4% | 17.0% |
| 2020 | 3.6% | 4.6% | 8.0% | 16.4% |
| 2021 | 3.9% | 4.5% | 7.6% | 16.0% |

The real rate was inside the range in 2 of 4 years. "Typical" was too
high in all of them: these were calm years, and the government made payments on many loans during
the pandemic.

## Limits

- These businesses got past a bank. Most new businesses never apply, so this isn't the failure rate
  of new businesses.
- US loans only.
- A business can close and still repay its loan, or fail to repay and stay open.
- Amounts aren't adjusted for inflation.
- If someone hasn't said how many jobs, it uses a typical 5. Industry and state fall back to
  average.
- Loans under $5,000 or over $2,750,000 are treated as if
  they were at that edge.
