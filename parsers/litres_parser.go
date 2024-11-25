package parsers

import (
	"context"
	"log"
	"mymodule/db"
	"mymodule/models"
	"time"

	"github.com/chromedp/chromedp"
	"go.mongodb.org/mongo-driver/mongo"
)

func ParseBooksCatalog(ctx context.Context, catalogURL string, collection *mongo.Collection) error {
	err := chromedp.Run(ctx, chromedp.Navigate(catalogURL))
	if err != nil {
		log.Printf("Ошибка навигации на каталог: %v", err)
		return err
	}
	var bookLinks []string
	err = chromedp.Run(ctx, chromedp.Evaluate(`
        Array.from(document.querySelectorAll('a[data-testid="art__cover"], a[data-testid="art__title"]'))
            .map(el => el.href)
    `, &bookLinks))

	for index1, URL1 := range bookLinks {
		for index2, URL2 := range bookLinks {
			if URL1 == URL2 && index1 != index2 {
				bookLinks = append(bookLinks[:index2], bookLinks[index2+1:]...)
			}
		}
	}

	if err != nil {
		log.Printf("Ошибка получения ссылок на книги: %v", err)
		return err
	}

	log.Printf("Найдено %d книг на странице.", len(bookLinks))
	if len(bookLinks) == 0 {
		log.Println("На странице не найдено книг. Завершение парсинга.")
		return nil
	}
	for _, link := range bookLinks {
		var book models.Book
		book.URL = link
		bookCtx, bookCancel := context.WithTimeout(ctx, 30*time.Second)
		err := chromedp.Run(bookCtx, chromedp.Tasks{
			chromedp.Navigate(link),
			chromedp.Text(`h1[itemprop="name"]`, &book.Title, chromedp.NodeVisible, chromedp.ByQuery),
			chromedp.Text(`a[href^="/author/"] span[itemprop="name"]`, &book.Author, chromedp.NodeVisible, chromedp.ByQuery),
			chromedp.AttributeValue(`meta[itemprop="ratingValue"]`, "content", &book.Rating, nil, chromedp.ByQuery),
			chromedp.AttributeValue(`meta[itemprop="ratingCount"]`, "content", &book.RatingCount, nil, chromedp.ByQuery),
			chromedp.Evaluate(`
                Array.from(document.querySelectorAll('div[data-testid="book-genres-and-tags__wrapper"] a[href^="/tags/"]'))
                    .map(el => el.innerText.trim())
            `, &book.Genres),
			chromedp.Evaluate(`
                Array.from(document.querySelectorAll('div[data-testid="book__infoAboutBook--wrapper"] p'))
                    .map(el => el.innerText.trim())
                    .join(' ')
            `, &book.Description),
		})
		if err != nil {
			log.Printf("Ошибка парсинга книги %s: %v", link, err)
			bookCancel()
			continue
		}
		added, err := db.SaveBook(collection, &book)
		if err != nil {
			log.Printf("Ошибка сохранения книги %s: %v", book.Title, err)
		} else {
			if added {
				log.Printf("Книга \"%s\" успешно добавлена в базу данных.", book.Title)
			} else {
				log.Printf("Книга \"%s\" уже существует в MongoDB.", book.Title)
			}
		}
		err = chromedp.Run(bookCtx, chromedp.Tasks{
			chromedp.Navigate(catalogURL),
			chromedp.WaitVisible(`a[data-testid="art__cover"], a[data-testid="art__title"]`, chromedp.ByQuery),
		})
		if err != nil {
			log.Printf("Ошибка навигации обратно к каталогу: %v", err)
			bookCancel()
			break
		}
		bookCancel()
		time.Sleep(500 * time.Millisecond)
	}
	log.Println("Парсинг страницы завершён.")
	return nil
}
