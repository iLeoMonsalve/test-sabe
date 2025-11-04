package api

import (
	"encoding/json"
	"net/http/httptest"
	"pokemon-test/internal/domain/model"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

type mockPokemonService struct {
	pokemons []model.Pokemon
	err      error
}

func (m *mockPokemonService) GetAndSavePokemon(index int) (*model.Pokemon, error) {
	p := model.Pokemon{Name: "bulbasaur", PokedexIndex: 1, Types: []string{"grass"}}
	return &p, nil
}

func (m *mockPokemonService) GetAllPokemons() ([]model.Pokemon, error) {
	return m.pokemons, m.err
}

func TestListPokemons(t *testing.T) {
	app := fiber.New()
	mockService := &mockPokemonService{
		pokemons: []model.Pokemon{{Name: "pikachu", PokedexIndex: 25}},
	}
	handler := NewPokemonHandler(mockService)

	app.Get("/api/v1/pokemons", handler.ListPokemons)

	req := httptest.NewRequest("GET", "/api/v1/pokemons", nil)
	resp, _ := app.Test(req)

	assert.Equal(t, 200, resp.StatusCode)

	var data []model.Pokemon
	json.NewDecoder(resp.Body).Decode(&data)
	assert.Equal(t, "pikachu", data[0].Name)
}
func TestGetPokemon(t *testing.T) {
	app := fiber.New()
	mockService := &mockPokemonService{}
	handler := NewPokemonHandler(mockService)

	app.Get("/api/v1/pokemons/:index", handler.GetPokemon)

	req := httptest.NewRequest("GET", "/api/v1/pokemons/1", nil)
	resp, _ := app.Test(req)

	assert.Equal(t, 200, resp.StatusCode)

	var p model.Pokemon
	json.NewDecoder(resp.Body).Decode(&p)
	assert.Equal(t, "bulbasaur", p.Name)
	assert.Equal(t, 1, p.PokedexIndex)
}
