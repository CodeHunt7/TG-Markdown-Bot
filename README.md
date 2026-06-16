# Telegram formatting converter bot

Небольшой Telegram-бот на Go, который принимает сообщение с форматированием и возвращает три версии для копирования в Salebot:

1. HTML
2. MarkdownV2
3. plain text

HTML считается основным вариантом: его проще проверять глазами, он стабильнее переносит вложенное форматирование и обычно удобнее для вставки в Salebot. MarkdownV2 оставлен как дополнительный формат, потому что у него больше правил экранирования и выше шанс ошибиться при ручной правке.

## Возможности

- обычный текст, пересланные сообщения и сообщения с caption;
- `message.Text`, `message.Caption`, `message.Entities`, `message.CaptionEntities`;
- Telegram offsets в UTF-16 code units;
- HTML и MarkdownV2 с экранированием;
- форматирование: bold, italic, underline, strikethrough, spoiler, code, pre, text_link, text_mention, blockquote и expandable_blockquote при наличии в Telegram API;
- без базы данных, Docker и webhook;
- long polling.

## Создание бота

1. Откройте Telegram и найдите `@BotFather`.
2. Выполните команду `/newbot`.
3. Задайте имя и username бота.
4. Скопируйте token, который выдаст BotFather.

## Настройка

Скопируйте пример окружения:

```bash
cp .env.example .env
```

Заполните `.env`:

```dotenv
TELEGRAM_BOT_TOKEN=123456:your-token
ALLOWED_USER_IDS=123456789,987654321
DEFAULT_OUTPUT_MODE=both
```

`ALLOWED_USER_IDS` можно оставить пустым, тогда бот будет отвечать всем. Для личного production-использования лучше указать свой Telegram user ID.

## Запуск

```bash
make run
```

Тесты:

```bash
make test
```

Сборка:

```bash
make build
```

## Использование

1. Откройте своего бота в Telegram.
2. Нажмите Start или отправьте `/start`.
3. Перешлите боту formatted-сообщение или отправьте сообщение с форматированием.
4. Скопируйте HTML-блок и вставьте его в Salebot.

Если форматирования в исходном сообщении нет, бот всё равно вернет HTML, MarkdownV2 и plain text.

## Если Telegram API недоступен из терминала

Проверьте доступность API:

```bash
curl "https://api.telegram.org/bot<YOUR_TOKEN>/getMe"
```

Если запрос не проходит, проверьте сеть, DNS и доступность Telegram API из вашей страны или хостинга. Часто помогает включить TUN-режим в VPN или настроить proxy на уровне системы/терминала.
