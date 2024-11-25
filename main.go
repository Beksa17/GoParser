package main

import (
	"context"
	"log"
	"mymodule/db"
	"mymodule/parsers"
	"strconv"
	"time"

	"github.com/chromedp/chromedp"
)

func main() {
	catalogURL := "https://www.litres.ru/popular/?page="

	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()
	ctx, cancel = context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	mongoURI := "mongodb://localhost:27017"
	client, mongoCtx, mongoCancel, err := db.ConnectMongoDB(mongoURI)
	if err != nil {
		log.Printf("Ошибка подключения к MongoDB: %v", err)
	}
	defer mongoCancel()
	defer client.Disconnect(mongoCtx)

	collection := client.Database("litres").Collection("books")
	for i := 4; i < 1000; i++ {
		log.Printf("Переход на страницу №%v", i)
		err = parsers.ParseBooksCatalog(ctx, catalogURL+strconv.Itoa(i), collection)
		if err != nil {
			log.Printf("Ошибка парсинга каталога: %v", err)
		}
		log.Printf("Страница № %v отпаршена", i)
	}

}
