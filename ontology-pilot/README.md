# Ontology Pilot

Ask a database questions in plain English, with an AI that first learns what the data means and a person who approves what it learned.

The pilot connects [Temporal](https://temporal.io) and [NVIDIA Auto Ontology](https://github.com/NVIDIA/auto-ontology) with a small amount of Go. The AI models run locally in Docker, so no API key is needed.

> This is a demonstration with made-up data, not a production system. See [the limits](docs/lessons-learned.md#limits-of-this-pilot).

![The question page showing the number of customers per country](docs/images/question-page.png)

## What it does

An **ontology** is a list of business terms, what they mean, and which tables hold their data. The pilot builds one in five steps:

1. **Read** the tables and columns of a sample shop database.
2. **Draft** the business terms with AI.
3. **Test** the draft with three questions whose answers we already know.
4. **Review**: the workflow waits until a person approves or rejects.
5. **Certify** the approved terms.

```mermaid
flowchart LR
    You --> Temporal --> Worker --> AO[Auto Ontology]
    You --> Page[Question page] --> AO
    AO --> Gateway --> Models[Local AI models]
    AO --> DB[(Postgres)]
```

The worker, the gateway and the question page are the Go programs in this repository.

## Quick start

You need Docker Desktop with **Docker Model Runner** turned on, the Temporal CLI (`brew install temporal`), and about 20 GB of free disk space. The pilot has only been tested on a Mac (Apple M4 Pro, 24 GB of memory).

**1. Get the code.** Put both projects in the same folder:

```bash
git clone https://github.com/NVIDIA/auto-ontology.git
git -C auto-ontology checkout 3f9537a0533c1606c262c24936dcc3a88fe1479c
git clone <address of this repository> ontology-pilot
```

The second command selects the Auto Ontology version that the pilot was tested with.

**2. Start Temporal** and leave it running:

```bash
temporal server start-dev
```

**3. Start the pilot** in a second terminal. The first start downloads about 5 GB of models and can take a while:

```bash
cd ontology-pilot
./start.sh
```

**4. Run the workflow:**

```bash
temporal workflow start --type OntologyPilot --task-queue ontology-pilot --workflow-id shop-pilot
```

**5. Watch it** at <http://localhost:8233>. When the three questions are finished, approve the result:

```bash
temporal workflow signal --workflow-id shop-pilot --name review --input true
```

**6. Ask your own questions** at <http://localhost:8090>.

## Documentation

| Page | Read it to |
| --- | --- |
| [User guide](docs/user-guide.md) | Run the pilot, review a draft, ask questions, stop or reset |
| [How it works](docs/how-it-works.md) | Understand each part, the two AI models and what happens to a question |
| [Developer guide](docs/developer-guide.md) | Find your way in the code, change it and test it |
| [Troubleshooting](docs/troubleshooting.md) | Fix common problems |
| [Lessons learned](docs/lessons-learned.md) | See our results, what went wrong, the limits and open questions |
| [Contributing](CONTRIBUTING.md) | Share a change or an experience |
