package converter

import (
	"fmt"
	"html"
	"sort"
	"strings"
)

type User struct {
	ID        int64
	Username  string
	FirstName string
	LastName  string
}

type Entity struct {
	Type     string
	Offset   int
	Length   int
	URL      string
	User     *User
	Language string
}

type Result struct {
	HTML       string
	MarkdownV2 string
	PlainText  string
}

type span struct {
	entity    Entity
	startByte int
	endByte   int
	order     int
}

type event struct {
	byteIndex int
	opens     []span
	closes    []span
}

func Convert(text string, entities []Entity) Result {
	return Result{
		HTML:       render(text, entities, htmlRenderer{}),
		MarkdownV2: render(text, entities, markdownRenderer{}),
		PlainText:  text,
	}
}

func UTF16OffsetToByteIndex(s string, offset int) (int, error) {
	if offset < 0 {
		return 0, fmt.Errorf("offset must be non-negative")
	}
	if offset == 0 {
		return 0, nil
	}

	current := 0
	for i, r := range s {
		if current == offset {
			return i, nil
		}
		current += utf16Len(r)
		if current > offset {
			return 0, fmt.Errorf("offset %d points inside UTF-16 surrogate pair", offset)
		}
	}
	if current == offset {
		return len(s), nil
	}
	return 0, fmt.Errorf("offset %d is out of range, string has %d UTF-16 code units", offset, current)
}

func render(text string, entities []Entity, r renderer) string {
	spans := normalizeEntities(text, entities)
	if len(spans) == 0 {
		return r.escapeText(text, nil)
	}

	events := make(map[int]*event, len(spans)*2)
	for _, sp := range spans {
		if events[sp.startByte] == nil {
			events[sp.startByte] = &event{byteIndex: sp.startByte}
		}
		if events[sp.endByte] == nil {
			events[sp.endByte] = &event{byteIndex: sp.endByte}
		}
		events[sp.startByte].opens = append(events[sp.startByte].opens, sp)
		events[sp.endByte].closes = append(events[sp.endByte].closes, sp)
	}

	points := make([]int, 0, len(events))
	for point := range events {
		points = append(points, point)
	}
	sort.Ints(points)

	var b strings.Builder
	pos := 0
	active := make([]span, 0)
	for _, point := range points {
		if point > pos {
			b.WriteString(r.escapeText(text[pos:point], active))
		}

		ev := events[point]
		sort.SliceStable(ev.closes, func(i, j int) bool {
			a, z := ev.closes[i], ev.closes[j]
			if a.startByte != z.startByte {
				return a.startByte > z.startByte
			}
			if a.endByte != z.endByte {
				return a.endByte < z.endByte
			}
			return a.order > z.order
		})
		for _, sp := range ev.closes {
			b.WriteString(r.close(sp.entity))
			active = removeActive(active, sp)
		}

		sort.SliceStable(ev.opens, func(i, j int) bool {
			a, z := ev.opens[i], ev.opens[j]
			if a.endByte != z.endByte {
				return a.endByte > z.endByte
			}
			if a.startByte != z.startByte {
				return a.startByte < z.startByte
			}
			return a.order < z.order
		})
		for _, sp := range ev.opens {
			b.WriteString(r.open(sp.entity))
			active = append(active, sp)
		}

		pos = point
	}
	if pos < len(text) {
		b.WriteString(r.escapeText(text[pos:], active))
	}

	return b.String()
}

func removeActive(active []span, target span) []span {
	for i := len(active) - 1; i >= 0; i-- {
		if active[i].order == target.order {
			return append(active[:i], active[i+1:]...)
		}
	}
	return active
}

func normalizeEntities(text string, entities []Entity) []span {
	spans := make([]span, 0, len(entities))
	for i, ent := range entities {
		if ent.Length <= 0 || !isSupportedEntity(ent.Type) {
			continue
		}
		start, err := UTF16OffsetToByteIndex(text, ent.Offset)
		if err != nil {
			continue
		}
		end, err := UTF16OffsetToByteIndex(text, ent.Offset+ent.Length)
		if err != nil || end < start {
			continue
		}
		spans = append(spans, span{
			entity:    ent,
			startByte: start,
			endByte:   end,
			order:     i,
		})
	}

	sort.SliceStable(spans, func(i, j int) bool {
		if spans[i].startByte != spans[j].startByte {
			return spans[i].startByte < spans[j].startByte
		}
		if spans[i].endByte != spans[j].endByte {
			return spans[i].endByte > spans[j].endByte
		}
		return spans[i].order < spans[j].order
	})

	return dropCrossingSpans(spans)
}

func dropCrossingSpans(spans []span) []span {
	kept := make([]span, 0, len(spans))
	for _, candidate := range spans {
		crosses := false
		for _, existing := range kept {
			leftCross := existing.startByte < candidate.startByte && candidate.startByte < existing.endByte && existing.endByte < candidate.endByte
			rightCross := candidate.startByte < existing.startByte && existing.startByte < candidate.endByte && candidate.endByte < existing.endByte
			if leftCross || rightCross {
				crosses = true
				break
			}
		}
		if !crosses {
			kept = append(kept, candidate)
		}
	}
	return kept
}

func isSupportedEntity(t string) bool {
	switch t {
	case "bold", "italic", "underline", "strikethrough", "spoiler", "code", "pre", "text_link", "text_mention", "blockquote", "expandable_blockquote":
		return true
	default:
		return false
	}
}

func utf16Len(r rune) int {
	if r > 0xFFFF {
		return 2
	}
	return 1
}

type renderer interface {
	escapeText(string, []span) string
	open(Entity) string
	close(Entity) string
}

type htmlRenderer struct{}

func (htmlRenderer) escapeText(s string, _ []span) string {
	return html.EscapeString(s)
}

func (htmlRenderer) open(e Entity) string {
	switch e.Type {
	case "bold":
		return "<b>"
	case "italic":
		return "<i>"
	case "underline":
		return "<u>"
	case "strikethrough":
		return "<s>"
	case "spoiler":
		return "<tg-spoiler>"
	case "code":
		return "<code>"
	case "pre":
		if e.Language != "" {
			return `<pre><code class="language-` + html.EscapeString(e.Language) + `">`
		}
		return "<pre>"
	case "text_link":
		return `<a href="` + html.EscapeString(e.URL) + `">`
	case "text_mention":
		if e.User != nil && e.User.ID != 0 {
			return fmt.Sprintf(`<a href="tg://user?id=%d">`, e.User.ID)
		}
	case "blockquote", "expandable_blockquote":
		return "<blockquote>"
	}
	return ""
}

func (htmlRenderer) close(e Entity) string {
	switch e.Type {
	case "bold":
		return "</b>"
	case "italic":
		return "</i>"
	case "underline":
		return "</u>"
	case "strikethrough":
		return "</s>"
	case "spoiler":
		return "</tg-spoiler>"
	case "code":
		return "</code>"
	case "pre":
		if e.Language != "" {
			return "</code></pre>"
		}
		return "</pre>"
	case "text_link":
		return "</a>"
	case "text_mention":
		if e.User != nil && e.User.ID != 0 {
			return "</a>"
		}
	case "blockquote", "expandable_blockquote":
		return "</blockquote>"
	}
	return ""
}

type markdownRenderer struct{}

func (markdownRenderer) escapeText(s string, active []span) string {
	for _, sp := range active {
		if sp.entity.Type == "code" || sp.entity.Type == "pre" {
			return EscapeMarkdownV2Code(s)
		}
	}
	return EscapeMarkdownV2Text(s)
}

func (markdownRenderer) open(e Entity) string {
	switch e.Type {
	case "bold":
		return "*"
	case "italic":
		return "_"
	case "underline":
		return "__"
	case "strikethrough":
		return "~"
	case "spoiler":
		return "||"
	case "code":
		return "`"
	case "pre":
		lang := EscapeMarkdownV2Code(e.Language)
		if lang != "" {
			return "```" + lang + "\n"
		}
		return "```\n"
	case "text_link":
		return "["
	case "text_mention":
		if e.User != nil && e.User.ID != 0 {
			return "["
		}
	case "blockquote", "expandable_blockquote":
		return ">"
	}
	return ""
}

func (markdownRenderer) close(e Entity) string {
	switch e.Type {
	case "bold":
		return "*"
	case "italic":
		return "_"
	case "underline":
		return "__"
	case "strikethrough":
		return "~"
	case "spoiler":
		return "||"
	case "code":
		return "`"
	case "pre":
		return "\n```"
	case "text_link":
		return "](" + EscapeMarkdownV2URL(e.URL) + ")"
	case "text_mention":
		if e.User != nil && e.User.ID != 0 {
			return fmt.Sprintf("](tg://user?id=%d)", e.User.ID)
		}
	case "blockquote", "expandable_blockquote":
		return ""
	}
	return ""
}

func EscapeMarkdownV2Text(s string) string {
	var b strings.Builder
	for _, r := range s {
		if strings.ContainsRune(`_*[]()~`+"`"+`>#+-=|{}.!`, r) {
			b.WriteRune('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func EscapeMarkdownV2Code(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == '`' || r == '\\' {
			b.WriteRune('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func EscapeMarkdownV2URL(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == ')' || r == '\\' {
			b.WriteRune('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}
