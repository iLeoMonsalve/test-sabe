package client

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type PokeAPIResponse struct {
	Name  string `json:"name"`
	ID    int    `json:"id"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
	Sprites struct {
		Other struct {
			Official struct {
				FrontDefault string `json:"front_default"`
			} `json:"official-artwork"`
		} `json:"other"`
	} `json:"sprites"`
}

func GetPokemonFromAPI(index int) (*PokeAPIResponse, error) {
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%d", index)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data PokeAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	return &data, nil
}
