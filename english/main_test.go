package english

import (
	"testing"
)

var tokenizer, _ = NewSentenceTokenizer(nil)

func TestEnglishSmartQuotes(t *testing.T) {
	t.Log("Tokenizer should break sentences that end in smart quotes ...")

	actualText := "Here is a quote, ”a smart one.” Will this break properly?"
	actual := tokenizer.Tokenize(actualText)

	expected := []string{
		"Here is a quote, ”a smart one.”",
		" Will this break properly?",
	}

	if len(actual) != len(expected) {
		t.Fatalf("Actual: %d, Expected: %d", len(actual), len(expected))
	}

	for index, sent := range actual {
		if sent.Text != expected[index] {
			t.Fatalf("Actual: %s\nExpected: %s", sent.Text, expected[index])
		}
	}
}

func TestEnglishCustomAbbrev(t *testing.T) {
	t.Log("Tokenizer should detect custom abbreviations and not always sentence break on them.")

	actualText := "One custom abbreviation is F.B.I.  The abbreviation, F.B.I. should properly break."
	actual := tokenizer.Tokenize(actualText)

	expected := []string{
		"One custom abbreviation is F.B.I.",
		"  The abbreviation, F.B.I. should properly break.",
	}

	if len(actual) != len(expected) {
		t.Fatalf("Actual: %d, Expected: %d", len(actual), len(expected))
	}

	for index, sent := range actual {
		if sent.Text != expected[index] {
			t.Fatalf("Actual: %s\nExpected: %s", sent.Text, expected[index])
		}
	}

	actualText = "An abbreviation near the end of a G.D. sentence.  J.G. Wentworth was cool."
	actual = tokenizer.Tokenize(actualText)

	expected = []string{
		"An abbreviation near the end of a G.D. sentence.",
		"  J.G. Wentworth was cool.",
	}

	if len(actual) != len(expected) {
		t.Fatalf("Actual: %d, Expected: %d", len(actual), len(expected))
	}

	for index, sent := range actual {
		if sent.Text != expected[index] {
			t.Fatalf("Actual: %s\nExpected: %s", sent.Text, expected[index])
		}
	}
}

func TestEnglishSupervisedAbbrev(t *testing.T) {
	t.Log("Tokenizer should detect list of supervised abbreviations.")

	actualText := "I am a Sgt. in the army.  I am a No. 1 student.  The Gov. of Michigan is a dick."
	actual := tokenizer.Tokenize(actualText)

	expected := []string{
		"I am a Sgt. in the army.",
		"  I am a No. 1 student.",
		"  The Gov. of Michigan is a dick.",
	}

	if len(actual) != len(expected) {
		t.Fatalf("Actual: %d, Expected: %d", len(actual), len(expected))
	}

	for index, sent := range actual {
		if sent.Text != expected[index] {
			t.Fatalf("Actual: %s\nExpected: %s", sent.Text, expected[index])
		}
	}
}

func TestEnglishPossessiveAbbrev(t *testing.T) {
	for _, text := range []string{
		"THAT IS JFK JR.'S BOOK.",
		"The U.S.'s Inspection team arrived.",
		"The F.B.I.’s Inspection Division investigated.",
		"The F.B.I.ʼs Inspection Division investigated.",
		"'Is that the F.B.I.'s?', she asked.",
		"The U.S.(U.K.'s ally) agreed.",
		"'That is JFK Jr.'s.' he muttered.",
		"I read the F.B.I.’s—i.e. the bureau’s—report.",
	} {
		compareSentences(t, text, []string{text}, text)
	}

	text := "That policy is the U.S.’s. Bob agreed."
	compareSentences(t, text, []string{"That policy is the U.S.’s.", " Bob agreed."}, text)
}

func TestEnglishAbbrevAndQuotes(t *testing.T) {
	for _, text := range []string{
		"The U.S.[1] economy grew.",
		"The Ph.D.(Harvard) student graduated.",
		`He said, "I visited the F.B.I."[1] and left.`,
	} {
		compareSentences(t, text, []string{text}, text)
	}

	text := `(He said, "Hello.") 2020 was different.`
	compareSentences(t, text, []string{`(He said, "Hello.")`, " 2020 was different."}, text)
}

func TestEnglishSemicolon(t *testing.T) {
	t.Log("Tokenizer should parse sentences with semicolons")

	actualText := "I am here; you are over there.  Will the tokenizer output two complete sentences?"
	actual := tokenizer.Tokenize(actualText)

	expected := []string{
		"I am here; you are over there.",
		"  Will the tokenizer output two complete sentences?",
	}

	if len(actual) != len(expected) {
		t.Fatalf("Actual: %d, Expected: %d", len(actual), len(expected))
	}

	for index, sent := range actual {
		if sent.Text != expected[index] {
			t.Fatalf("Actual: %s\nExpected: %s", sent.Text, expected[index])
		}
	}
}
