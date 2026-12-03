package internal

import "testing"

func TestBaseConverter(t *testing.T) {
	got := BaseConverter("42 (hex) and 10 (bin)")
	want := "66 and 2"
	if got != want {
		t.Fatalf("BaseConverter() = %q, want %q", got, want)
	}
}

func TestCaseModifier(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{name: "single word", text: "one two (up)", want: "one TWO"},
		{name: "count with split modifier", text: "one two (cap, 2)", want: "One Two"},
		{name: "modifier at end", text: "one two (up, 2)", want: "ONE TWO"},
		{name: "modifier without preceding words", text: "(up, 2)", want: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := CaseModifier(test.text); got != test.want {
				t.Fatalf("CaseModifier(%q) = %q, want %q", test.text, got, test.want)
			}
		})
	}
}

func TestFixArticles(t *testing.T) {
	tests := []struct {
		text string
		want string
	}{
		{text: "a apple", want: "an apple"},
		{text: "an story", want: "a story"},
		{text: "A", want: "A"},
		{text: "an", want: "an"},
	}
	for _, test := range tests {
		if got := FixArticles(test.text); got != test.want {
			t.Errorf("FixArticles(%q) = %q, want %q", test.text, got, test.want)
		}
	}
}

func TestFixQuote(t *testing.T) {
	got := FixQuote(`say ' hello ' and " world "`)
	want := `say 'hello' and "world"`
	if got != want {
		t.Fatalf("FixQuote() = %q, want %q", got, want)
	}
}

func TestFixPunctuation(t *testing.T) {
	got := FixPunctuation("Punctuation tests are ... kinda boring ,what do you think ?")
	want := "Punctuation tests are... kinda boring, what do you think?"
	if got != want {
		t.Fatalf("FixPunctuation() = %q, want %q", got, want)
	}
}

func TestProcessor(t *testing.T) {
	got := Processor("42 (hex) and 10 (bin)\na apple")
	want := "66 and 2\nan apple"
	if got != want {
		t.Fatalf("Processor() = %q, want %q", got, want)
	}
}
