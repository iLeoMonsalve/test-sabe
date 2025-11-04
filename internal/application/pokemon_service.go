package application

import (
	"pokemon-test/internal/domain/model"
	"pokemon-test/internal/domain/repository"
	"pokemon-test/internal/infrastructure/client"
)

type PokemonServicePort interface {
	GetAndSavePokemon(index int) (*model.Pokemon, error)
	GetAllPokemons() ([]model.Pokemon, error)
}

type PokemonService struct {
	repo repository.PokemonRepository
}

func NewPokemonService(repo repository.PokemonRepository) *PokemonService {
	return &PokemonService{repo}
}

func (s *PokemonService) GetAndSavePokemon(index int) (*model.Pokemon, error) {
	apiData, err := client.GetPokemonFromAPI(index)
	if err != nil {
		return nil, err
	}

	pokemon := model.Pokemon{
		Name:         apiData.Name,
		PokedexIndex: apiData.ID,
		Types:        extractTypes(apiData),
		ArtworkURL:   apiData.Sprites.Other.Official.FrontDefault,
		Games:        []model.Game{},
	}

	if err := s.repo.Save(pokemon); err != nil {
		return nil, err
	}

	return &pokemon, nil
}

func extractTypes(apiData *client.PokeAPIResponse) []string {
	types := []string{}
	for _, t := range apiData.Types {
		types = append(types, t.Type.Name)
	}
	return types
}

func (s *PokemonService) GetAllPokemons() ([]model.Pokemon, error) {
	return s.repo.FindAll()
}
