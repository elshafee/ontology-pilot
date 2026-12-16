# Developer guide

## Files

Start with [`worker/workflow.go`](../worker/workflow.go). It is short and shows the whole process.

| File | Contents |
| --- | --- |
| `worker/workflow.go` | The five steps in order, and the test questions |
| `worker/steps.go` | The work inside each step |
| `worker/steps_test.go` | Tests for the code that checks an answer |
| `worker/main.go` | Connects the worker to Temporal |
| `gateway/main.go` | The adapter for the local models |
| `web/main.go` | Serves the question page and passes questions to Auto Ontology |
| `web/index.html` | The question page |
| `db/shop.sql` | The sample shop |
| `db/01-create-databases.sh` | Creates the shop database and its read-only user |
| `docker-compose.yml` | The containers and their settings |
| `Dockerfile` | Builds the three Go programs into one image |
| `start.sh` | Creates passwords, downloads the models and starts the containers |

Nothing inside Auto Ontology was changed. The pilot only uses its API, plus one read-only check in its database to see whether all tables have been read.

## Change and test

You need Go 1.27 to run the checks on your computer:

```bash
go vet ./...
go test ./...
```

Then run `./start.sh` to rebuild and restart the containers, and run the workflow once. The automatic tests cover only the answer check, so a full run is the real test.

## Common changes

### Other test questions

Edit the `questions` list in `worker/workflow.go`. Work out the correct answers with plain SQL, not with the AI.

A question counts as correct when one value in the **first row** of the result equals the expected text exactly. Choose questions with one clear answer.

Finish or terminate running workflows first. Temporal expects the steps of a running workflow to stay the same.

### Your own database

1. Create a database user that can only read.
2. In `worker/steps.go`, change the connection details in `ReadDatabase`, and the name `shop` there and in `AskQuestion`.
3. In `web/index.html`, change the name `shop` and the example questions.
4. Change the test questions.
5. Run `docker compose down -v`, then `./start.sh`.

Use a copy of the database, and ask the owner of the data first. The worker container must be able to reach it, and so must Auto Ontology's containers.

### Another local model

Change `LOCAL_CHAT_MODEL` or `LOCAL_EMBED_MODEL` in `docker-compose.yml`, and the model names in `start.sh`.

For another embedding model, also check the `prompts` function in `gateway/main.go`, because its hints are specific to EmbeddingGemma. Run `docker compose down -v` first: vectors from different models cannot be mixed.

### NVIDIA's hosted models

Set the `DEFAULT_MODELS_*` values in `docker-compose.yml`, plus Auto Ontology's `EMBED_*` values. Run `docker compose down -v` first. We have not tested this. Table descriptions and sample values are then sent to NVIDIA, so check that this is allowed for your data.

## Settings

| Setting | Meaning |
| --- | --- |
| `AUTO_ONTOLOGY_DIR` | Location of Auto Ontology, if it is not next to this project |
| `POSTGRES_PASSWORD`, `SHOP_PASSWORD` | Created by `start.sh` in `.env` |

Postgres uses the passwords only when its data is first created. If you delete `.env`, also run `docker compose down -v`, or the new passwords will not match. Do this before deleting `.env`, because `docker compose` needs the file.
