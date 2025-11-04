package api

import (
	"strconv"

	"pokemon-test/internal/application"

	"github.com/gofiber/fiber/v2"
)

type PokemonHandler struct {
	service application.PokemonServicePort
}

func NewPokemonHandler(service application.PokemonServicePort) *PokemonHandler {
	return &PokemonHandler{service}
}

func (h *PokemonHandler) GetPokemon(c *fiber.Ctx) error {
	indexStr := c.Params("index")
	index, err := strconv.Atoi(indexStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Invalid index")
	}

	pokemon, err := h.service.GetAndSavePokemon(index)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(pokemon)
}

func (h *PokemonHandler) ListPokemons(c *fiber.Ctx) error {
	pokemons, err := h.service.GetAllPokemons()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(pokemons)
}
