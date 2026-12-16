# How it works

## The idea

A database stores data, but not its meaning. An AI that only sees table names can easily give wrong answers. Auto Ontology uses AI to write down the meaning as business terms, and then uses those terms to answer questions.

Creating the terms takes several slow steps, and any of them can fail. Temporal runs the steps in order, tries again when one fails, records the results, and waits for a person's decision.

## The parts

```mermaid
flowchart TB
    You -->|start, approve| Temporal
    You -->|ask| Web[web]
    Temporal <-->|steps and results| Worker[worker]
    subgraph Docker
        Worker --> Backend[backend]
        Worker --> Ingestion[ingestion-service]
        Web --> Backend
        Backend --> Gateway[gateway]
        Ingestion --> Gateway
        Backend --> DB[(postgres)]
        Ingestion --> DB
        Gateway --> Qwen[Qwen3 8B]
        Gateway --> Gemma[EmbeddingGemma]
    end
```

| Part | Made by | Job |
| --- | --- | --- |
| Temporal | Temporal | Decides which step is next and records the results. Runs directly on your computer. |
| `worker` | This project, in Go | Carries out the steps |
| `gateway` | This project, in Go | Adapts Auto Ontology's requests to the local models |
| `web` | This project, in Go | Shows the question page and passes questions on |
| `backend` | Auto Ontology | Stores the terms and answers questions |
| `ingestion-service` | Auto Ontology | Reads the database and drafts the terms |
| `migrate` | Auto Ontology | Creates its tables, then stops. "Exited (0)" is normal. |
| `postgres` | PostgreSQL with pgvector | Holds two separate databases: `shop` and `auto_ontology` |

The containers use a private network. Only the question page can be opened from outside it, and only from your own computer.

## The steps of a run

| Step | Name in Temporal | What it does |
| --- | --- | --- |
| 1 | `ReadDatabase` | Connects the shop database and waits until every table and column has been read |
| 2 | `DraftOntology` | Starts the AI draft and waits for the terms |
| 3 | `AskQuestion` (3 times) | Asks a question and compares the answer with the known correct one |
| 4 | Waits for the `review` signal | Pauses until a person approves or rejects |
| 5 | `CertifyTerms` | If approved, marks every term as certified |

A failed step is tried up to three times. While a step works, it keeps telling Temporal that it is alive. If it goes silent for a minute, Temporal starts it again.

## The two AI models

| Model | Role | What it does |
| --- | --- | --- |
| `ai/qwen3:8B-Q4_K_M` | The writer | Writes the business terms, the SQL and the answer |
| `ai/embeddinggemma` | The searcher | Turns text into a list of numbers (a vector) that represents its meaning |

## What happens to a question

1. The question page sends the question to Auto Ontology.
2. EmbeddingGemma turns the question into a vector.
3. Postgres compares it with the stored vectors to find terms and tables with a similar meaning.
4. Qwen3 uses them to write SQL.
5. Auto Ontology runs the SQL on the shop database, using a login that can only read.
6. Qwen3 writes the answer, and the page shows it with the table and the SQL.

## Why the gateway is needed

Auto Ontology is built for NVIDIA's hosted models. The gateway adapts four things so that small local models work:

| What | Why |
| --- | --- |
| **Vector size** | Auto Ontology stores 2048 numbers per vector, but EmbeddingGemma produces 768. The gateway adds zeros, which does not change how similar two vectors are. |
| **Search hints** | EmbeddingGemma needs to be told whether a text is a question or stored content. |
| **Chat settings** | It turns off Qwen3's long "thinking" output and sets the temperature to 0 for steadier answers. |
| **Search filters** | Qwen3 set two optional filters wrongly, and Auto Ontology then refused its correct SQL. The gateway hides them. |

## The sample data

All of it is made up, and every installation gets the same data.

| Table | Rows | Contents |
| --- | --- | --- |
| `customers` | 120 | Name, country, segment, sign-up date |
| `categories` | 4 | Laptops, Phones, Audio, Accessories |
| `products` | 12 | Price and cost of each product |
| `orders` | 900 | Date and status: completed, cancelled or returned |
| `order_items` | 1,800 | Product, quantity and price |

## Words used here

| Word | Meaning |
| --- | --- |
| Ontology | Business terms, their meaning, and where their data is stored |
| Workflow | The full process that Temporal runs from start to end |
| Activity | One step of a workflow |
| Worker | The program that carries out the steps |
| Signal | A message sent to a running workflow, here the approval |
| Certified | Marked as approved after a person's review |
| Vector, embedding | A list of numbers that represents the meaning of a text |
