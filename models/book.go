package models

type Book struct {
	Title       string   `bson:"title"`
	Author      string   `bson:"author"`
	Rating      string   `bson:"rating"`
	RatingCount string   `bson:"rating_count"`
	Genres      []string `bson:"genres"`
	Description string   `bson:"description"`
	URL         string   `bson:"url"`
}
