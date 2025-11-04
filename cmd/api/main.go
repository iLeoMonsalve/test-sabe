package main

import (
	"context"
	"log"
	"pokemon-test/internal/application"
	"pokemon-test/internal/infrastructure/api"
	"pokemon-test/internal/infrastructure/config"
	"pokemon-test/internal/infrastructure/persistence"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	cfg := config.Load()

	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI(cfg.MongoURI))
	if err != nil {
		log.Fatal(err)
	}

	db := client.Database(cfg.DatabaseName)
	repo := persistence.NewMongoPokemonRepository(db)
	service := application.NewPokemonService(repo)
	handler := api.NewPokemonHandler(service)

	app := fiber.New()
	app.Get("/api/v1/pokemons", handler.ListPokemons)
	app.Get("/api/v1/pokemons/:index", handler.GetPokemon)

	log.Println("Server running on port 8080 🚀")
	app.Listen(":8080")
}
