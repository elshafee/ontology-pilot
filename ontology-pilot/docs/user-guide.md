# User guide

First follow the [quick start](../README.md#quick-start). This page explains each action in more detail.

## Run the workflow

```bash
temporal workflow start --type OntologyPilot --task-queue ontology-pilot --workflow-id shop-pilot
```

Open <http://localhost:8233/namespaces/default/workflows> and click `shop-pilot`. On our computer, the workflow reached the review after about 80 seconds.

![Temporal timeline with the steps of one run](images/temporal-timeline.png)

## Check the draft

Click a step in Temporal to see its result.

**`DraftOntology`** shows the terms. Check that the names and descriptions make sense to someone who knows the business.

![Draft terms with their descriptions](images/draft-terms.png)

**`AskQuestion`** appears three times. Each one shows the question, the expected answer, the answer received and the SQL used.

![A test question with the expected and received answer](images/test-question.png)

A wrong answer does not stop the workflow. It is recorded, and the person reviewing decides what to do.

## Approve or reject

The workflow shows **Running** while it waits for you. It can wait as long as Temporal keeps running.

![Workflow list: shop-pilot is running and two test runs are completed](images/workflow-list.png)

```bash
# approve: every term is marked as certified
temporal workflow signal --workflow-id shop-pilot --name review --input true

# reject: the workflow ends and nothing is certified
temporal workflow signal --workflow-id shop-pilot --name review --input false
```

Check the draft before you send this. A signal sent too early is kept and used as soon as the workflow reaches the review.

To see the final result:

```bash
temporal workflow result --workflow-id shop-pilot
```

## Ask questions

Open <http://localhost:8090>, type a question and click **Ask**. The page shows the answer, the result table and the SQL. An answer usually takes 5 to 15 seconds.

Some questions to try:

- How many orders were returned?
- Show the number of customers per country
- What are the 3 most expensive products?
- What is our advertising budget? *(The shop has no such data. In our test, the system said that it could not answer.)*

**Always check the SQL for an important answer.** If a question is vague, the AI chooses a meaning. When we asked for "expensive" products, it chose "above the average price". That is reasonable, but it may not be what you meant.

Good to know:

- The workflow must have drafted the terms at least once.
- The page works before approval too. Approval marks the terms as certified, but it does not unlock the page.
- Only your own computer can open the page. It has no login and does not remember earlier questions.

## Stop or reset

```bash
docker compose down       # stop, keep the data
docker compose down -v    # stop and delete the pilot's data
```

Run `./start.sh` to start again. Running the workflow again keeps the existing terms. To draft them from zero, use `docker compose down -v` first.

Temporal runs separately. Stop it with `Ctrl+C` in its terminal. Started as described here, it keeps its history in memory, so stopping it deletes the history of past runs.
