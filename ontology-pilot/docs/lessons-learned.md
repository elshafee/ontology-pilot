# Lessons learned

What we saw while building the pilot. Please add [your own experience](#team-experiences).

## Results

Measured on 15 December 2026 on an Apple M4 Pro with 24 GB of memory, starting from an empty database:

| Check | Result |
| --- | --- |
| Draft | 5 terms: Category, Customer, Order Item, Orders, Product |
| Test questions | 3 of 3 correct |
| Time until the review | About 80 seconds, after the models were downloaded |
| Approve | All 5 terms were marked as certified |
| Reject | The workflow ended as "rejected" |
| Worker stopped during a question | Temporal noticed after about a minute, repeated the step and finished correctly |

These are the results **after** we fixed the problems below. In the first run, 0 of 3 questions were marked correct.

## What went wrong, and what we learned

**A wrong test result can come from the test.**
Our check read Auto Ontology's reply in the wrong format, so it marked correct answers as wrong. We fixed it and added an automatic test. *Look at the raw answer before blaming the AI.*

**A small model struggles with optional settings.**
Qwen3 wrote correct SQL but also set search filters that it did not need, and Auto Ontology then refused the SQL. Hiding the filters solved it. *Give a small model fewer choices.*

**Models are not simply interchangeable.**
Auto Ontology expects vectors of 2048 numbers, and our model gives 768. A small adapter was enough, and we did not have to change Auto Ontology. *Put differences between models in one place.*

**Memory is the limit on a laptop.**
We halved the model's context size from 32,768 to 16,384 to reduce memory use. Building Auto Ontology's own web page ran out of memory, so we left it out and wrote a small page instead.

**"Finished" must be checked.**
Auto Ontology reads a database in the background and reports errors only in its log. The worker therefore checks that every table and column has really been read before it continues.

**A vague question gets a confident answer.**
We asked for "expensive" products, and the AI decided that this means "above the average price". *Show the SQL, so people can see how the question was understood.*

## Limits of this pilot

- **Three questions are only a quick check.** They do not show how accurate the system is on real data.
- **The sample data is small and clean.** Real databases have unclear names, missing links and many more tables.
- **The local model is small.** It can write weak descriptions or wrong answers.
- **Approval is all or nothing**, and the pilot does not record who approved.
- **The question page has no login.** Do not open it to a network as it is.
- **Temporal runs in development mode** and loses its history when it stops.

## Open questions for the team

- How accurate is it on a copy of one real database, with 20 to 30 questions from people who know the business?
- Does a larger model give clearly better terms and SQL?
- Who should approve terms, and should they be able to correct a single term?
- What should happen to the terms when the database changes?

## Team experiences

Add a row for each thing you tried, including when it did not work.

| Date | Who | What you tried | Computer and models | Correct answers | What you learned |
| --- | --- | --- | --- | --- | --- |
| 2026-12-15 | Pilot | Sample shop | M4 Pro, 24 GB; Qwen3 8B, EmbeddingGemma | 3 of 3 | See above |
