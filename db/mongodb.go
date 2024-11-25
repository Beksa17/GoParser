package db

import (
	"context"
	"log"
	"mymodule/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func ConnectMongoDB(uri string) (*mongo.Client, context.Context, context.CancelFunc, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	clientOptions := options.Client().ApplyURI(uri)

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		cancel()
		return nil, nil, nil, err
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		cancel()
		return nil, nil, nil, err
	}

	return client, ctx, cancel, nil
}

func SaveBook(collection *mongo.Collection, book *models.Book) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"title": book.Title, "author": book.Author}
	var existingBook models.Book
	err := collection.FindOne(ctx, filter).Decode(&existingBook)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			_, err := collection.InsertOne(ctx, book)
			if err != nil {
				return false, err
			}
			log.Println("Данные о книге успешно сохранены в MongoDB.")
			return true, nil
		}
		return false, err
	}
	return false, nil
}
