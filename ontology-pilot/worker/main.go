// The worker connects to Temporal and runs the pilot's workflow.
package main

import (
	"context"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

func main() {
	db, err := pgxpool.New(context.Background(), os.Getenv("AUTO_ONTOLOGY_DB"))
	if err != nil {
		log.Fatal("database settings: ", err)
	}
	defer db.Close()

	temporal, err := client.Dial(client.Options{HostPort: os.Getenv("TEMPORAL_ADDRESS")})
	if err != nil {
		log.Fatal("cannot reach Temporal: ", err)
	}
	defer temporal.Close()

	w := worker.New(temporal, "ontology-pilot", worker.Options{})
	w.RegisterWorkflow(OntologyPilot)
	w.RegisterActivity(&Steps{
		Backend:      os.Getenv("BACKEND_URL"),
		Ingestion:    os.Getenv("INGESTION_URL"),
		ShopPassword: os.Getenv("SHOP_PASSWORD"),
		DB:           db,
	})
	if err := w.Run(worker.InterruptCh()); err != nil {
		log.Fatal(err)
	}
}
