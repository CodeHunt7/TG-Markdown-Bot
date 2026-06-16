package main

import (
	"context"
	"errors"
	"fmt"
	"html"
	"log"
	"os"
	"os/signal"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"tg-markdown-bot/internal/config"
	"tg-markdown-bot/internal/converter"
)

const telegramMessageLimit = 4096

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	app := &application{cfg: cfg}

	b, err := bot.New(cfg.TelegramBotToken, bot.WithDefaultHandler(app.handleMessage))
	if err != nil {
		log.Fatalf("create bot: %v", err)
	}

	b.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypeExact, app.handleStart)

	log.Println("bot started with long polling")
	b.Start(ctx)
	log.Println("bot stopped")
}

type application struct {
	cfg config.Config
}

func (a *application) handleStart(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}
	if !a.isAllowed(update.Message) {
		a.sendText(ctx, b, update.Message.Chat.ID, "Access denied.")
		return
	}

	text := strings.TrimSpace(`Привет! Перешли мне сообщение с форматированием или отправь текст/caption.

Я верну три версии для Salebot:

1. HTML - основной рекомендуемый вариант
2. MarkdownV2 - дополнительный вариант
3. Plain text - чистый текст`)

	a.sendText(ctx, b, update.Message.Chat.ID, text)
}

func (a *application) handleMessage(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil {
		return
	}
	msg := update.Message

	if !a.isAllowed(msg) {
		log.Printf("denied user_id=%d chat_id=%d", senderID(msg), msg.Chat.ID)
		a.sendText(ctx, b, msg.Chat.ID, "Access denied.")
		return
	}

	text, entities := messageTextAndEntities(msg)
	if text == "" {
		a.sendText(ctx, b, msg.Chat.ID, "Отправь или перешли текстовое сообщение, можно с форматированием или caption.")
		return
	}

	result := converter.Convert(text, entities)
	log.Printf("converted chat_id=%d user_id=%d chars=%d entities=%d", msg.Chat.ID, senderID(msg), len([]rune(text)), len(entities))

	responses := buildResponseMessages(result)
	for _, response := range responses {
		if err := a.sendHTML(ctx, b, msg.Chat.ID, response); err != nil {
			log.Printf("send html response failed: %v", err)
			a.sendText(ctx, b, msg.Chat.ID, response)
		}
	}
}

func (a *application) isAllowed(msg *models.Message) bool {
	return a.cfg.IsUserAllowed(senderID(msg))
}

func senderID(msg *models.Message) int64 {
	if msg == nil || msg.From == nil {
		return 0
	}
	return msg.From.ID
}

func messageTextAndEntities(msg *models.Message) (string, []converter.Entity) {
	if msg.Text != "" {
		return msg.Text, convertEntities(msg.Entities)
	}
	if msg.Caption != "" {
		return msg.Caption, convertEntities(msg.CaptionEntities)
	}
	return "", nil
}

func convertEntities(items []models.MessageEntity) []converter.Entity {
	entities := make([]converter.Entity, 0, len(items))
	for _, item := range items {
		entities = append(entities, converter.Entity{
			Type:     string(item.Type),
			Offset:   item.Offset,
			Length:   item.Length,
			URL:      item.URL,
			User:     convertUser(item.User),
			Language: item.Language,
		})
	}
	return entities
}

func convertUser(user *models.User) *converter.User {
	if user == nil {
		return nil
	}
	return &converter.User{
		ID:        user.ID,
		Username:  user.Username,
		FirstName: user.FirstName,
		LastName:  user.LastName,
	}
}

func buildResponseMessages(result converter.Result) []string {
	parts := []string{"<b>Готово. Для Salebot обычно лучше копировать HTML.</b>"}
	parts = append(parts, formatSection("HTML", result.HTML)...)
	parts = append(parts, formatSection("MarkdownV2", result.MarkdownV2)...)
	parts = append(parts, formatSection("Plain text", result.PlainText)...)
	return parts
}

func formatSection(title, value string) []string {
	const codeOverhead = len("<pre><code></code></pre>") + 64
	chunks := splitLongMessage(value, telegramMessageLimit-codeOverhead)
	out := make([]string, 0, len(chunks))
	for i, chunk := range chunks {
		label := title
		if len(chunks) > 1 {
			label = fmt.Sprintf("%s, part %d/%d", title, i+1, len(chunks))
		}
		out = append(out, "<b>"+html.EscapeString(label)+"</b>\n<pre><code>"+html.EscapeString(chunk)+"</code></pre>")
	}
	return out
}

func splitLongMessage(text string, limit int) []string {
	if limit <= 0 {
		return []string{text}
	}
	if len([]rune(text)) <= limit {
		return []string{text}
	}

	var chunks []string
	var current strings.Builder
	currentLen := 0

	flush := func() {
		if currentLen == 0 {
			return
		}
		chunks = append(chunks, current.String())
		current.Reset()
		currentLen = 0
	}

	for _, line := range strings.SplitAfter(text, "\n") {
		lineLen := len([]rune(line))
		if lineLen > limit {
			flush()
			for _, chunk := range splitRunes(line, limit) {
				chunks = append(chunks, chunk)
			}
			continue
		}
		if currentLen+lineLen > limit {
			flush()
		}
		current.WriteString(line)
		currentLen += lineLen
	}
	flush()

	return chunks
}

func splitRunes(text string, limit int) []string {
	runes := []rune(text)
	chunks := make([]string, 0, len(runes)/limit+1)
	for start := 0; start < len(runes); start += limit {
		end := start + limit
		if end > len(runes) {
			end = len(runes)
		}
		chunks = append(chunks, string(runes[start:end]))
	}
	return chunks
}

func (a *application) sendHTML(ctx context.Context, b *bot.Bot, chatID int64, text string) error {
	_, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID:    chatID,
		Text:      text,
		ParseMode: models.ParseModeHTML,
	})
	return err
}

func (a *application) sendText(ctx context.Context, b *bot.Bot, chatID int64, text string) {
	for _, chunk := range splitLongMessage(text, telegramMessageLimit) {
		_, err := b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: chatID,
			Text:   chunk,
		})
		if err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("send text failed: %v", err)
		}
	}
}
