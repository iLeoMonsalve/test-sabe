package model

type Game struct {
	ID     int    `bson:"id"`
	NameEs string `bson:"name_es"`
	NameEn string `bson:"name_en"`
}
