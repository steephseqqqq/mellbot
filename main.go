package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"
	"github.com/mymmrac/telego"
)

var (
	globalBot *telego.Bot
	globalDB  *sqlx.DB
)

func main() {
	if err := godotenv.Load(); err != nil {
		fmt.Println("failed to load .env")
		os.Exit(1)
	}

	botToken := os.Getenv("BOT_TOKEN")

	var err error
	globalBot, err = telego.NewBot(botToken, telego.WithDefaultLogger(false, true))

	if err != nil {
		fmt.Println("failed to create bot:", err)
		os.Exit(1)
	}

	globalDB, err = InitDB()
	if err != nil {
		fmt.Println("failed to init db:", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	updates, err := globalBot.UpdatesViaLongPolling(ctx, nil)
	if err != nil {
		fmt.Println("failed to start updates:", err)
		os.Exit(1)
	}

	fmt.Println("success start")
	for update := range updates {
		if update.InlineQuery != nil {
			go func(iq *telego.InlineQuery) {
				searchQuery := strings.TrimSpace(strings.ToLower(iq.Query))

				fileIDs, err := GetStickers(ctx, searchQuery)
				if err != nil {
					fmt.Println("failed to get stickers:", err)
					return
				}

				var results []telego.InlineQueryResult
				for i, fileID := range fileIDs {
					id := strconv.Itoa(i + 1)
					sticker := &telego.InlineQueryResultCachedSticker{
						Type:          "sticker",
						ID:            id,
						StickerFileID: fileID,
					}
					results = append(results, sticker)
				}

				params := &telego.AnswerInlineQueryParams{
					InlineQueryID: iq.ID,
					Results:       results,
					CacheTime:     300,
				}

				err = globalBot.AnswerInlineQuery(ctx, params)
				if err != nil {
					fmt.Println("failed to send inline query: ", err)
				}
			}(update.InlineQuery)
		}
	}
}

func InitDB() (*sqlx.DB, error) {
	dsn := os.Getenv("DB_URL")

	db, err := sqlx.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("Failed to open db: %w", err)
	}

	db.SetMaxIdleConns(25)
	db.SetMaxOpenConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping db: %w", err)
	}

	return db, nil
}

func GetStickers(ctx context.Context, searchPattern string) ([]string, error) {
	query := `
		SELECT
		file_id
		FROM stickers
		WHERE LOWER(keywords) LIKE $1
		`

	searchString := "%" + searchPattern + "%"
	fileIDs := []string{}

	if err := globalDB.SelectContext(ctx, &fileIDs, query, searchString); err != nil {
		return nil, err
	}

	return fileIDs, nil
}
