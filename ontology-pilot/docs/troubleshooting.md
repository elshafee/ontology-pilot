# Troubleshooting

Start with `docker compose ps -a`. Every container should be up, except `migrate`, where "Exited (0)" is normal.

| Problem | What to do |
| --- | --- |
| The workflow starts, but no step runs | The worker is not connected. Check that Temporal is running, then look at `docker compose logs worker`. |
| `DraftOntology` fails | Look at `docker compose logs ingestion-service` |
| A question fails or is very slow | Look at `docker compose logs backend gateway` |
| The question page cannot answer anything | Run the workflow first. It creates the terms. |
| `docker model` is not found | Turn on Docker Model Runner in Docker Desktop's settings |
| A model download fails with "digest mismatch" | Run `./start.sh` again, and only one copy at a time |
| `temporal` commands time out | Add `--address 127.0.0.1:7233` to the command |
| Docker says `run ./start.sh` | The `.env` file is missing. `./start.sh` creates it. |
| Password errors from Postgres | `.env` was replaced but the old data was kept. Run `docker compose down -v`, then `./start.sh`. This deletes the pilot's data. |
| Port 8090 is already in use | Change the first `8090` in the `ports` line of `docker-compose.yml` |
| The computer becomes slow | The models use a lot of memory. Close other large apps, or run `docker compose down`. |
| The log shows `relation "frontend..." does not exist` | Harmless. Those tables belong to Auto Ontology's own web page, which the pilot leaves out. |
| It does not start on Linux or Windows | We have only tested on a Mac. The containers use `host.docker.internal` and `model-runner.docker.internal`, which can need extra setup elsewhere. |
