package repository

import "pokemon-test/internal/domain/model"

type PokemonRepository interface {
	Save(pokemon model.Pokemon) error
	FindByIndex(index int) (*model.Pokemon, error)
	FindAll() ([]model.Pokemon, error)
}
