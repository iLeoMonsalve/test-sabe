package model

type Pokemon struct {
	Name         string   `bson:"name"`
	Games        []Game   `bson:"games"`
	Types        []string `bson:"types"`
	PokedexIndex int      `bson:"pokedex_index"`
	ArtworkURL   string   `bson:"artwork_url"`
}
