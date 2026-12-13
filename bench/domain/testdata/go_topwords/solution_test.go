package solution

import (
	"reflect"
	"testing"
)

func TestTopWords(t *testing.T) {
	text := "The cat and the hat. THE CAT sat; a cat! Hat-trick? don't"
	got := TopWords(text, 4)
	want := []WordCount{{"cat", 3}, {"the", 3}, {"hat", 2}, {"a", 1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestDigitsAndUnicode(t *testing.T) {
	got := TopWords("ESP32 esp32 rp2040 Café café cafe", 10)
	want := []WordCount{{"café", 2}, {"esp32", 2}, {"cafe", 1}, {"rp2040", 1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestKLargerThanVocab(t *testing.T) {
	got := TopWords("b a b", 99)
	want := []WordCount{{"b", 2}, {"a", 1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestEdge(t *testing.T) {
	if got := TopWords("anything here", 0); len(got) != 0 {
		t.Fatalf("k=0 got %v", got)
	}
	if got := TopWords("  ... !!! ", 3); len(got) != 0 {
		t.Fatalf("no words got %v", got)
	}
	if got := TopWords("x", -1); len(got) != 0 {
		t.Fatalf("k<0 got %v", got)
	}
}

func TestApostropheSplits(t *testing.T) {
	got := TopWords("don't won't", 10)
	want := []WordCount{{"t", 2}, {"don", 1}, {"won", 1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
