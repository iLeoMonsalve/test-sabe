package application

import (
	"errors"
	"pokemon-test/internal/domain/model"
	"testing"

	"github.com/stretchr/testify/assert"
)

type mockRepo struct {
	pokemons []model.Pokemon
	err      error
}

func (m *mockRepo) Save(p model.Pokemon) error {
	if m.err != nil {
		return m.err
	}
	m.pokemons = append(m.pokemons, p)
	return nil
}
func (m *mockRepo) FindByIndex(index int) (*model.Pokemon, error) {
	for _, p := range m.pokemons {
		if p.PokedexIndex == index {
			return &p, nil
		}
	}
	return nil, errors.New("not found")
}
func (m *mockRepo) FindAll() ([]model.Pokemon, error) {
	return m.pokemons, nil
}

func TestGetAndSavePokemon(t *testing.T) {
	mock := &mockRepo{}
	service := NewPokemonService(mock)

	pokemon, err := service.GetAndSavePokemon(1)
	assert.Nil(t, err)
	assert.NotNil(t, pokemon)
	assert.Equal(t, 1, pokemon.PokedexIndex)
	assert.NotEmpty(t, pokemon.Name)
	assert.NotEmpty(t, pokemon.Types)
}

func TestGetAllPokemons(t *testing.T) {
	mock := &mockRepo{
		pokemons: []model.Pokemon{{Name: "bulbasaur", PokedexIndex: 1}},
	}
	service := NewPokemonService(mock)

	all, err := service.GetAllPokemons()
	assert.Nil(t, err)
	assert.Equal(t, 1, len(all))
	assert.Equal(t, "bulbasaur", all[0].Name)
}
