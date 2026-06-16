package converter

import "testing"

func TestUTF16OffsetToByteIndexASCII(t *testing.T) {
	text := "hello"
	idx, err := UTF16OffsetToByteIndex(text, 4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if idx != 4 {
		t.Fatalf("expected byte index 4, got %d", idx)
	}
}

func TestUTF16OffsetToByteIndexCyrillic(t *testing.T) {
	text := "привет"
	idx, err := UTF16OffsetToByteIndex(text, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if idx != len("при") {
		t.Fatalf("expected byte index %d, got %d", len("при"), idx)
	}
}

func TestUTF16OffsetToByteIndexEmoji(t *testing.T) {
	text := "A😀B"
	idx, err := UTF16OffsetToByteIndex(text, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if idx != len("A😀") {
		t.Fatalf("expected byte index %d, got %d", len("A😀"), idx)
	}
}

func TestUTF16OffsetToByteIndexInsideSurrogatePair(t *testing.T) {
	text := "A😀B"
	_, err := UTF16OffsetToByteIndex(text, 2)
	if err == nil {
		t.Fatal("expected error for offset inside surrogate pair")
	}
}

func TestConvertMixedTextWithEmojiAndCyrillic(t *testing.T) {
	text := "Привет 😀 мир"
	result := Convert(text, []Entity{
		{Type: "bold", Offset: 0, Length: 6},
		{Type: "italic", Offset: 10, Length: 3},
	})

	if result.HTML != "<b>Привет</b> 😀 <i>мир</i>" {
		t.Fatalf("unexpected HTML: %q", result.HTML)
	}
	if result.MarkdownV2 != "*Привет* 😀 _мир_" {
		t.Fatalf("unexpected MarkdownV2: %q", result.MarkdownV2)
	}
	if result.PlainText != text {
		t.Fatalf("unexpected plain text: %q", result.PlainText)
	}
}

func TestConvertEscapesHTMLAndMarkdown(t *testing.T) {
	text := `5 < 7 & link [x](y)!`
	result := Convert(text, nil)

	if result.HTML != "5 &lt; 7 &amp; link [x](y)!" {
		t.Fatalf("unexpected HTML: %q", result.HTML)
	}
	if result.MarkdownV2 != `5 < 7 & link \[x\]\(y\)\!` {
		t.Fatalf("unexpected MarkdownV2: %q", result.MarkdownV2)
	}
}

func TestConvertLink(t *testing.T) {
	text := "Open site"
	result := Convert(text, []Entity{
		{Type: "text_link", Offset: 5, Length: 4, URL: "https://example.com/?a=1&b=(x)"},
	})

	if result.HTML != `Open <a href="https://example.com/?a=1&amp;b=(x)">site</a>` {
		t.Fatalf("unexpected HTML: %q", result.HTML)
	}
	if result.MarkdownV2 != `Open [site](https://example.com/?a=1&b=(x\))` {
		t.Fatalf("unexpected MarkdownV2: %q", result.MarkdownV2)
	}
}

func TestConvertCodeEscaping(t *testing.T) {
	text := "Use `x\\y`"
	result := Convert(text, []Entity{
		{Type: "code", Offset: 4, Length: 5},
	})

	if result.MarkdownV2 != "Use `\\`x\\\\y\\``" {
		t.Fatalf("unexpected MarkdownV2: %q", result.MarkdownV2)
	}
}
