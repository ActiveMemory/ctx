---
#   /    ctx:                         https://ctx.ist
# ,'`./    do you remember?
# `.,'\
#   \    Copyright 2026-present Context contributors.
#                 SPDX-License-Identifier: Apache-2.0

title: "Explain Why, Not How: How Your Minions Consume Comments"
date: 2026-12-08
author: Volkan Özçelik
reviewed_and_finalized: true
topics:
  - code comments
  - context engineering
  - coding agents
  - research
  - field notes
---

# Explain Why, Not How

![ctx](../images/ctx-banner.png)

## How Your Minions Consume Comments

*Volkan Özçelik / December 8, 2026*

What a comment says (*and whether it is still accurate*) matters more to an AI
agent than how many comments there are. That is the **clearest finding** from a
recent set of studies on how language models read commented code.

A comment is worth keeping when it carries something the code can't: **intent,
constraints, guarantees, reasons**.

Comments that restate the implementation cost tokens, go stale, and can even
harm the quality of the generated code.

## tl;dr

Comments should convey **intent, constraints, guarantees, and reasons**.

* **Delete** narration: restated parameters, "what it does" summaries, section
  banners, change history.
* **Move** enforceable facts "*out of comments*" into types, assertions, tests,
  and lint rules, which (*unlike comments*) fail when they drift.
* **Keep** the *why*, the *non-obvious*, and short contract comments at the
  public boundaries.

Good comments help the agents (*and the humans*):
Don't go so far as to delete every comment in your codebase.
As always, you need to balance things, and there are tradeoffs.

!!! info "Treat This as a Starting Point"
    As with any profound suggestion, there's no one-size-fits-all answer.

    Moreover, effects can vary by model, and these suggestions apply more to
    recent frontier models than to older ones. Try the recommendations you see
    here in your own repo and adjust them accordingly.

## Your Agents Read Your Comments Too

Before AI, comments had two typical targets: humans, and documentation tooling.

Now, comments have three readers:

* **humans**,
* **documentation tooling**,
* and recently, **Minions**: The AI agents that read the source directly.

A comment that helps a human can be pure repetition for an agent, and the agent
still pays for it in context size and attention degradation.

The helpful split is *whether the information can be recovered from the code*.

**Recoverable information** is anything the agent can read for itself:

* parameter names and types,
* the return type, "*returns the sum of x and y*",
* usage already shown in tests.

Writing these down again doesn't help the agent.

**Non-recoverable information** is what no amount of reading can reveal:

* why this algorithm or this limit,
* units, invariants across calls,
* ownership and lifetime,
* error semantics outside the signature,
* deliberate deviations,
* business rules that aren't obvious,
* "*changing this breaks X*".

That's where a comment is worth its weight in gold.

If a competent reader can reconstruct the comment from the ~100 lines around it,
**delete the comment** without looking back.

There are some exceptions to this, though:

* **Callees**: An agent editing one file usually sees only the function
  signature that it's working on. A **contract comment** at a boundary saves
  it from opening the body.
* **Untyped languages**: In Python, for example, a `@param` entry is often the
  only place a type appears. There, the entry is the contract and should remain.

## Quality Over Quantity

Whether a comment helps or hurts depends on **what it says**.

Correct, task-relevant comments help and off-topic ones hurt.

Increasing the number of comments without paying attention to quality wastes
tokens at best and confuses the agents at worst.

## What The Research Says

[Pan et al. (2026)](https://arxiv.org/abs/2609.09242) ran 88 models on
LiveCodeBench, first observing how the models comment and then injecting
comments under controlled conditions.

How often a model commented, and with what intent, didn't predict `pass@1`.

* Comments describing a correct solution raised it by `17.2%`.
* Comments from a different problem lowered it by `20.8%`,
* and random text by `17.9%`.

The important findings from the research are as follows:

* **The benefit comes from the information.** Shuffling the comment lines kept
  68% of the lift.
* **Plausible but wrong is worse than noise.** Comments written for a different
  problem hurt more than random text.
* **"Why" over "what" is significant.** "Why" comments correlated with success
  at `ρ = +0.61` and "what" comments at `−0.20`.

**One caveat on the +17.2%** that you should know is that those comments
described a correct solution and were written by stronger models for weaker
ones. That is closer to **leaking the answer** than to ordinary repository
comments.

Two other studies point the same way:

[Macke & Doyle (NAACL Findings 2024)](https://arxiv.org/abs/2404.03114) degraded
the documentation given to LLMs and found that **incorrect documentation greatly
hinders code understanding**, while missing or incomplete documentation has no
significant effect.

[Rahman et al. (2025)](https://arxiv.org/abs/2510.26130) tested class-level code
generation on real-world projects and found that **docstrings did not
significantly improve functional correctness** for most models.

Surprisingly, **form and tone** affect quality too: A
small [Frontiers pilot (2026)](https://www.frontiersin.org/journals/artificial-intelligence/articles/10.3389/frai.2026.1784973/full)
with 2 models and 7 human raters found that **poetic and emotional comments
scored worst**, while philosophical comments lifted Claude's maintainability
score and lowered GPT-5's.

## Wrong Comments Hurt

Or, more precisely, **wrong comments hurt in proportion to how wrong they are**.

A few stale lines do little. A fully wrong set costs accuracy, and outdated
comments do their damage where the code has changed.

Here is some relevant research:

* **A fifth wrong is tolerable; all wrong is not.** In
  a [legacy-code comprehension study](https://arxiv.org/html/2506.11007v1),
  replacing `20%` of comments with wrong ones had a negligible effect. Replacing
  all of them dropped the average quiz score from `73%` to `61%`. The models
  appeared to treat everything they were given as true.
* **"Outdated comments" still beat "no
  comments".** [When Comments Mislead (ASE 2026)](https://doi.org/10.1145/3832783.3834359)
  found that outdated comments bias generation toward historical
  implementations. Even so, for GPT-4.1, LLM-judged quality was 0.445 with no
  comment, `0.513` with an outdated one, and 0.530 with an updated one.
* **The harm shows up where the code changed.** In the same study, correctness
  on the changed regions was `0.636` with no comment, `0.619` with an outdated one,
  and 0.664 with an updated one. The effect also varied with signature length
  and task complexity.

## The More Comments You Have, The More Drift You Accumulate

When `$#!%%` hits the fan and you are approaching a deadline, two things are
commonly thrown under the bus:

* Comments
* Public Documentation

So comment drift from the source code is a normal, expected part of real-life
software development.

If you explain **why**s rather than **how**s, you will likely face less drift
because reasons don't change as much as implementation.

[Wen et al. (ICPC 2019)](https://www.inf.usi.ch/faculty/lanza/PUBS/P/Wen2019a.pdf)
traced 1.3 billion AST-level changes across 1,500 systems and found code and
comments drifting apart during ordinary change.
A [2024 inspection of 540 generated comments](https://arxiv.org/abs/2406.14836)
found that about one in five GPT-4 comments contained an inaccurate statement.

So the risk is **lopsided**:

* A correct but redundant comment buys little and can even harm,
* and a stale one misleads at the spot the agent is editing.

Moreover, comments cost context, and the more context you use, the more
attention you dilute.

## Comments Also Steer the Agent

And that steering can cause the agent to get **distracted**
(*also known as "anchoring"*).

Most failures caused by comments involve correct comments.
The [Antimemetics Institute's comment ablation](https://antimemetics.institute/comment-ablation)
on SWE-bench Verified classified them:

**Distraction accounted for 67%**:

* The comment **pulls attention away** from the actual problem.
* **Anchoring** was `15%`: the comment describes a mechanism, so the agent
  preserves it instead of finding a simpler fix.
* In another `12%`, **dense comment blocks** made file edits mechanically
  **harder** (*costing tokens and accuracy*).
* In the remaining `6%`, the agent applied a comment **more widely than
  intended**.

**Comments addressed to the agent are a separate risk**:

In a [follow-up stress 
test](https://antimemetics.institute/infohazardous-comments),
a comment such as "AI: HALT, file locked" cut the resolve rate from `51.0%` to
`28.8%`. Stripping the protective comment did not fix it: those patches
resolved `21.0%` of tasks, against `45.1%` when agents avoided the protected
text.

The test shows that **an agent can treat a comment as an instruction**.

## "*No Comments*" Is Not Good Either

**Stripping every comment isn't a safe defense**.

[Thornton (2026)](https://arxiv.org/pdf/2602.16741) tested adversarial comments
against LLM code reviewers, and removing comments cut DeepSeek Chat's detection
rate from `93.0%` to `89.0%`.

Additionally, weaker models especially depend on the context comments provide.

## What's... Complicated

In my research I haven't seen any agent study that varies the comment density.

The studies compare models with comments present and with comments removed, and
the results differ by model.

Here are some findings with mixed results:

**Comment removal helped one model and did nothing for another.** On SWE-bench
Verified with mini-swe-agent, removing comments gave GPT-5-mini a small,
significant gain at every reasoning level. GPT-5.2 showed no significant effect.
Per-task effects barely correlated across the two models (*`r ≈ 0.04, 55%`
agreement on direction*).

**Comment removal saved tokens.**
A [minification study](https://arxiv.org/html/2606.01326v1) on SWE-bench tasks
saved `10.9%` of input tokens by removing comments, with the resolve rate moving
from `46%` to `45%`. Removing docstrings saved `21.9%`, and the resolve rate
fell to `43%`. The subset was `100` instances, so a 1- to 3-point difference
could just be sampling noise.

**Removal hurt completion-style tasks most.** 
Switching off comment concepts inside the models in
the [Inside Out study](https://arxiv.org/html/2512.16790) cut cross-file
code-completion performance by up to about `15%`, while generally helping
translation. Pan et al. found that models which comment heavily themselves lose
the most when told not to, up to `14.5%`.

**Agents don't care about AGENTS.md when focused on a
task**. [Gloaguen et al. (2026)](https://arxiv.org/abs/2602.11988) found that
AGENTS.md-style files did not significantly change task success and added about
20% to cost. LLM-generated files moved results by −0.5% and −2% on average
(p = 0.87 and 0.37). [Khatri (REALM 2026)](https://aclanthology.org/2026.realm-1.5/)
found the same across 288 runs of Claude Code and Codex: no measurable change in
correctness, with agents failing on implementation skill more often than on
missing repository knowledge.

**Pretraining** is a separate question. Raising comment density in training data
from 0% to 38.23% lifted Llama 2's HumanEval score from 16.46 to 23.17
([Code Needs Comments, 2024](https://arxiv.org/abs/2402.13013)). However, that
says nothing about comments an agent reads at inference time.

## Things Will Change as Models Evolve

In practice, a comment policy is a default for one model and one harness.

Recheck it when either changes.

!!! info "We Will Try This Approach on `ctx`"
    `ctx` is **extensively** commented. There's maybe almost as much
    comment in the codebase as the actual code.

    We are going to try these suggestions in `ctx`'s codebase too,
    and share our findings.

## How To Put Your Comments on a Diet

Here's what I'd suggest, based on research.

**Sort comments by what they contain**.

Then...

**Delete** restated parameters and returns, "what it does" narration, section
banners, and change history. They carry no information and still cost attention.

**Move** ranges, units, invariants, and ordering rules ("must be called after
X") into a type, assertion, test, or lint rule where that's cheap. A test fails
when the rule is violated; a comment doesn't.

Usage examples belong in doctests or an `examples/` directory that CI runs,
because unexecuted examples rot fastest.

Generate long reference material, such as full argument tables and guides, from
signatures and docstrings so nobody maintains a second copy by hand.

**Keep** the public API contract in one short paragraph: guarantees,
preconditions, side effects, failure modes.

Callers shouldn't need to read the body.

**Keep** business rules, security constraints, and external contracts, which
can't be derived from code.

**Keep** rationale, rejected alternatives, workarounds, and "*do not refactor
this*", or link to an ADR; these give **the most value per line**.

A summary of a complex algorithm can stay if it's short and the logic is dense.

### Use Comments to Prevent Mistakes

This comment is a lossy translation of the code beneath it; it adds literally
nothing:

```ts
/**
 * Calculates the total price.
 *
 * @param price - The price of the item.
 * @param quantity - The quantity of items.
 * @returns The total price.
 */
function calculateTotal(price: number, quantity: number): number {
    return price * quantity;
}
```

This one, on the other hand, **prevents four plausible mistakes**: rejecting
negative quantities, adding discounts, reading the price as dollars, and
converting to floating point.

```ts
/**
 * Prices are in minor currency units.
 *
 * Do not apply discounts here. Discounts are applied after tax
 * to comply with our merchant settlement agreement.
 *
 * Negative quantities are valid for refund transactions.
 */
function calculateTotal(price: number, quantity: number): number {
    return price * quantity;
}
```

### Document Intent Over Behavior

A comment should say why a change could be wrong, since the code already says
how it works.

Instead of this:

```ts
// Low value: restates the constant.
// Wait 30 seconds before retrying.
const RETRY_DELAY_MS = 30_000;
```

Do this:

```ts
// Better: the name carries the constraint,
// the comment carries the source.
// Required by the provider's rate-limit contract.
// See ADR-042.
const PROVIDER_MIN_RETRY_INTERVAL_MS = 30_000;
```

### Encode Before You Describe

Put parameter constraints in types and schemas, and input validation rules in
assertions and validators. Put expected behavior in unit tests, with edge cases
as parameterized tests. Enforce architectural boundaries with dependency rules,
and coding conventions with linters and formatters.

Tests can also go stale, but they sit inside a verification loop. An agent can
run them, see the failure, and correct itself.

## Give Comment Cleanup Its Own Agent

Once you have a comment policy, the obvious move is to write it into
`AGENTS.md` (*or `CLAUDE.md`*) so that every agent follows it while it works.

I'd **strongly** argue **against** that, for three reasons:

### **It asks the agent to work against its grain**: 

Models learned to code from a corpus full of commented code, and commenting is
part of how they work through a problem. 

Pan et al. found that the models that comment heavily lose the most
when told not to: up to `14.5%`. A rule about comment shape pulls the agent
away from those habits, mid-task, while it should be solving the problem.

### **It splits the agent's attention**: 

Every rule in an always-loaded file competes with the task. Shaping comments
becomes a second job running alongside the real one, and the agent spends
part of its budget policing its own prose instead of the problem.

The context-file studies above already found that `AGENTS.md`-style files
added about `20%` to cost **without improving task success**.

### **It takes away the agent's trail**: 

An agent's comments are partly notes to itself: what it changed, and why. 
When a test fails, and it has to retrace its steps, those notes are what it
retraces. Pan et al.'s title puts it well: the model is 
"*talking to itself while coding*". Make it strip or compress those notes as it
goes, and you remove the trail it was planning to follow back.

Instead, **split the jobs**:

* **The implementer**: Solves the problem and comments however it naturally
  does. Its instructions stay about the task.
* **A cleanup agent**: Runs **after** the change is done and the tests pass. It
  gets one job and a dedicated set of instructions: the delete, move, and keep
  rules from the previous section, and nothing else.

A dedicated pass gets things an in-flight rule can't:

* **Focus**: Comment quality is the whole task, so it gets the agent's full
  attention instead of whatever is left over.
* **Distance**: The cleanup agent didn't write the comments, so it reads them
  the way the next agent will: cold, without the context that made them feel
  necessary.
* **A cheap correctness check**: Parse the code before and after with comments
  discarded; the two must match. If they don't, the agent touched behavior,
  and the change is rejected.
* **A natural cadence**: Run it per change, or periodically over the whole
  codebase as an audit.

A starting brief might look like this:

```markdown
Your only job is the comments in the files in this repository.

For each comment:

* Delete it if a competent reader could rebuild it by reading the code.
* If it states a rule the code could enforce (a range, a unit,
  an ordering), replace it with a type, assertion, or test.
* Keep rationale, constraints, business rules, and public
  contracts. **Tighten** them; don't delete them.
* Never have comments addressed to agents.

Report what you deleted, kept, and flagged, with `file:line` references.

## Principles

* Code comments ought to have been written for information the code **cannot** 
  carry: intent, rationale, invariants, external constraints, non-obvious behavior.
  If what comment says can be derived from the code without any surprises,
  delete it.
* Comments must not restate behavior that is apparent from the implementation.
* For comments that describe a deterministic code shape, create names, types, 
  assertions, and tests over descriptive prose.
* For public APIs, document observable contracts: guarantees, preconditions, 
  side effects, failure modes, non-obvious usage requirements.
* Instead of comments that explain how something works, consider executable
  examples. Focus on the "*why*", not "*how*".
* Never invent historical rationale or business requirements.
* When code, tests, and comments disagree, **investigate**; do not assume
  any one of them is correct.

Comments must only clarify what cannot reasonably be inferred, such as:

* business and domain rules
* architectural decisions and trade-offs
* security, performance, and compatibility constraints
* intentional deviations from conventional patterns
* reasons a tempting change would be incorrect

Anything else is dead weight and must be removed.

Comments can become a permission slip to allow hot fixes and suboptimal code
(*because they are documented*). These are code smells. When you spot
one of these, fix the code, remove the smell, and remove the comment.
```

## Test It on Your Own Repository

The published effect changes sign between models, so run the experiment
yourself.

The cheapest way to confirm that the approach works is to do an eval on two
variants:

* the repository as it is,
* and the same repository with comments stripped.

A fuller eval would compare four variants of the same repository:

* **A:** no comments
* **B:** comprehensive Javadoc-style comments
* **C:** intent-focused comments only
* **D:** intent-focused comments plus executable specifications

Run the same agent on identical tasks in fresh sessions, several runs each.

I'd bet on **C** or **D** for the best cost-to-correctness ratio, but no 
published result backs that yet.

A sample of recently completed real tasks makes a good task set.

Then, measure the following:

* task success rate and regression rate
* token consumption and wall-clock time
* unnecessary file modifications
* violations of domain constraints
* comments left stale by the agent's own changes

If you want to go even deeper, five additions can cover the gaps in the
published work:

* **A dose axis**: No comments, docstrings only, inline only, why-only, and full
  coverage, each as a paired comparison on the same tasks. This is the density
  experiment nobody has published.
* **A staleness axis**: For example, `0%`, `20%`, and `100%` wrong comments,
  since harm appears to scale with the wrong fraction.
* **An agent-addressed arm**: Comments written as instructions to the agent, to
  see how your harness reacts.
* **Per-task, per-model analysis**: Task effects barely correlated across models
  in the SWE-bench ablation, so pooled averages hide most of the signal.
* **A role arm**: The same comment rules given to the implementing agent in
  `AGENTS.md`, against the same rules given only to a separate cleanup agent
  after each task. Compare task success, cost, and the comments left behind.

## Limits of the Evidence

The studies in this area are relatively limited, and most evaluated tasks are
relatively simple bug fixes, where comments are most likely to distract.

I haven't seen any similar study for greenfield projects, or for API design from
scratch.

I haven't seen research suggesting an optimal comment density. Maybe there is
none, and it depends, too.

Also, for older and smaller models, there are conflicting results:

* **"How" comments point both ways.**
  [Vitale et al.](https://arxiv.org/abs/2601.23059) found implementation-detail
  comments the most important for fine-tuned bug-fixing models. The Antimemetics
  ablation found that comments describing how code works anchor agents. "Keep
  why, delete how" is a reasonable synthesis, but no study tests it directly.
* **Deleting Javadoc is not settled for completion.** Vitale et al. report
  strong gains from comments at inference time, on tiny fine-tuned models with
  low absolute rates, and the Inside Out results point the same way for
  cross-file completion. The agent results run the other way. The setups differ
  enough that both can be true.

## Where This Connects

This post pulls on several threads from earlier field notes, and it partly
corrects one of them.

* [Code Structure as an Agent Interface][structure-post] is the one it
  corrects. There, our `TestDocComments` audit added 308 doc comments in one
  commit, and we called them "*the content that agents and embeddings
  consume*". The research here says a doc comment that restates its signature
  is noise the agent pays for, and that test is a big part of why `ctx` has
  almost as much comment as code. The rest of that post holds up: turning
  implicit semantics into explicit structure is "*encode before you
  describe*" by another name.
* [Skills That Fight the Platform][platform-post] used "*add docstrings to
  every function*" as its example of an instruction that fights the agent's
  built-in defaults. A comment diet in `AGENTS.md` is the same conflict from
  the other direction. The lesson carries over: teach the agent what it
  doesn't know; don't rewrite how it thinks.
* [The Attention Budget][attention-post] argued for **maximum signal per
  token**, under its own "*Quality over Quantity*" heading. A comment that
  narrates the code is low-signal context the agent rereads every time it
  opens the file.
* [Context as Infrastructure][infra-post] made the case for structured
  decision records, because the *why* is what stops an agent from reversing a
  decision. A why-comment is the in-code version of that record. When the
  rationale outgrows a few lines, the comment should point to the record
  (*"See ADR-042"*) rather than carry it.
* [Defense in Depth][defense-post] treated soft instructions as
  probabilistic, never a security boundary. A "*file locked*" comment is a
  soft instruction living in your source, and the stress test above shows how
  it backfires. If a file must not change, enforce that with permissions or
  code owners, not prose.
* [Not Everything Is a Skill][audit-post] ran documentation drift (*godoc and
  inline comments*) as its own read-only agent, apart from feature work. That
  is the shape of the cleanup agent proposed above.

If you want the *why* to have a home outside the code, `ctx` already ships
one: `ctx decision add` requires `--context`, `--rationale`, and
`--consequence`, so a decision can't be recorded without its reasons. A short
comment that points at that record ages better than a long one that tries to
replace it.

## References

* Macke, Doyle.
  [Testing the Effect of Code Documentation on Large Language Model Code Understanding](https://arxiv.org/abs/2404.03114).
  NAACL Findings 2024.
* Eicher, Irgolič.
  [Comment Removal Improves Agent Performance](https://antimemetics.institute/comment-ablation).
  Antimemetics Institute, February 2026. Conference version:
  [Code Comments as an Alignment Surface](https://neurips.cc/virtual/2026/176319),
  NeurIPS 2026.
* Antimemetics Institute.
  [Infohazardous Comments are Sticky](https://antimemetics.institute/infohazardous-comments).
* Pan, Sun, Zhang, Lo, Du.
  [Talking to Itself While Coding: What Makes Comments Help Code Generation?](https://arxiv.org/abs/2609.09242)
  2026.
* Vitale, Guglielmi, Scalabrino, Oliveto.
  [On the Impact of Code Comments for Automated Bug-Fixing](https://arxiv.org/abs/2601.23059).
  ICPC 2026.
* [When Comments Mislead: An Empirical Study of Outdated Comments in LLM-Based Code Completion](https://doi.org/10.1145/3832783.3834359).
  ASE 2026.
* [Impact of Comments on LLM Comprehension of Legacy Code](https://arxiv.org/html/2506.11007v1).
  2025.
* [Inside Out: Uncovering How Comment Internalization Steers LLMs for Better or Worse](https://arxiv.org/html/2512.16790).
  ICSE 2026.
* [What really happens when a dev vibes with the code?](https://www.frontiersin.org/journals/artificial-intelligence/articles/10.3389/frai.2026.1784973/full)
  Frontiers in Artificial Intelligence, 2026.
* [Reducing Token Usage of State-in-Context Agents using Minification](https://arxiv.org/html/2606.01326v1).
  2026.
* [Code Needs Comments: Enhancing Code LLMs with Comment Augmentation](https://arxiv.org/abs/2402.13013).
  2024.
* Gloaguen, Mündler-Sasahara, Müller, Raychev, Vechev.
  [Evaluating AGENTS.md: Are Repository-Level Context Files Helpful for Coding Agents?](https://arxiv.org/abs/2602.11988)
  2026.
* Khatri.
  [Do Context Files Help Coding Agents? A Two-Agent Ablation Study on Real Repositories](https://aclanthology.org/2026.realm-1.5/).
  REALM 2026.
* Rahman, Khatoonabadi, Shihab.
  [Beyond Synthetic Benchmarks: Evaluating LLM Performance on Real-World Class-Level Code Generation](https://arxiv.org/abs/2510.26130).
  2025.
* Thornton.
  [LLM Code Reviewers Are Harder to Fool Than You Think](https://arxiv.org/pdf/2602.16741).
  2026.
* [Identifying Inaccurate Descriptions in LLM-generated Code Comments via Test Execution](https://arxiv.org/abs/2406.14836).
  2024.
* Wen, Nagy, Bavota, Lanza.
  [A Large-Scale Empirical Study on Code-Comment Inconsistencies](https://www.inf.usi.ch/faculty/lanza/PUBS/P/Wen2019a.pdf).
  ICPC 2019.

---

*This post is part of the [`ctx` field notes][blog] series,
documenting what we learn building persistent context infrastructure
for AI coding sessions.*

[structure-post]: 2026-04-02-code-structure-as-an-agent-interface.md
[platform-post]: 2026-02-04-skills-that-fight-the-platform.md
[attention-post]: 2026-02-03-the-attention-budget.md
[infra-post]: 2026-02-17-context-as-infrastructure.md
[defense-post]: 2026-02-09-defense-in-depth-securing-ai-agents.md
[audit-post]: 2026-02-08-not-everything-is-a-skill.md
[blog]: index.md
