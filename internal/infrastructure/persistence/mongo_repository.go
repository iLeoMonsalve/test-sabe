package persistence

import (
	"context"
	"pokemon-test/internal/domain/model"
	"pokemon-test/internal/domain/repository"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type MongoPokemonRepository struct {
	Collection *mongo.Collection
}

func NewMongoPokemonRepository(db *mongo.Database) repository.PokemonRepository {
	return &MongoPokemonRepository{
		Collection: db.Collection("pokemons"),
	}
}

func (r *MongoPokemonRepository) Save(p model.Pokemon) error {
	_, err := r.Collection.InsertOne(context.Background(), p)
	return err
}

func (r *MongoPokemonRepository) FindByIndex(index int) (*model.Pokemon, error) {
	var pokemon model.Pokemon
	err := r.Collection.FindOne(context.Background(), bson.M{"pokedex_index": index}).Decode(&pokemon)
	if err != nil {
		return nil, err
	}
	return &pokemon, nil
}

func (r *MongoPokemonRepository) FindAll() ([]model.Pokemon, error) {
	cursor, err := r.Collection.Find(context.Background(), bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(context.Background())

	var pokemons []model.Pokemon
	if err := cursor.All(context.Background(), &pokemons); err != nil {
		return nil, err
	}
	return pokemons, nil
}
