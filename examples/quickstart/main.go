// Command quickstart is a runnable tour of the Qeet AI Go SDK: it registers an
// agent, gives it a memory (an entity + a fact), reads the fact back, and lists
// the module inventory.
//
// Run it against a local Qeet AI dev server:
//
//	QEETAI_API_KEY=sk_dev_... go run ./examples/quickstart
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	qeetai "github.com/qeetgroup/qeet-ai-go"
)

func main() {
	client := qeetai.New(os.Getenv("QEETAI_BASE_URL"), os.Getenv("QEETAI_API_KEY"))
	ctx := context.Background()

	agent, err := client.Identity.CreateAgent(ctx, qeetai.CreateAgentInput{
		Name:     "billing-copilot",
		Metadata: qeetai.Map{"team": "finance"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("agent:", agent.ID, agent.Status)

	entity, err := client.Memory.CreateEntity(ctx, qeetai.CreateEntityInput{
		Type: "customer",
		Name: "Acme Corp",
	})
	if err != nil {
		log.Fatal(err)
	}

	if _, err := client.Memory.WriteFact(ctx, qeetai.WriteFactInput{
		EntityID:  entity.ID,
		Predicate: "plan",
		Value:     "enterprise",
		Source:    "crm-sync",
	}); err != nil {
		log.Fatal(err)
	}

	facts, err := client.Memory.ListFacts(ctx, entity.ID, nil)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s has %d fact(s)\n", entity.Name, len(facts.Facts))

	mods, err := client.Modules(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("modules available:", len(mods.Modules))
}
