// Package repository contains infrastructure interfaces and implementations.
package repository

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"my-go-project/internal/domain"
)

// TextArtRepository is an in-process infrastructure implementation.
type TextArtRepository struct{}

// NewTextArtRepository creates a repository implementation.
func NewTextArtRepository() *TextArtRepository { return &TextArtRepository{} }

func (r *TextArtRepository) Decode(input string) (string, error) {
	var b strings.Builder
	for i := 0; i < len(input); {
		if input[i] != '[' {
			b.WriteByte(input[i])
			i++
			continue
		}

		end := strings.IndexByte(input[i:], ']')
		if end == -1 {
			return "", domain.NewValidationError("unbalanced brackets")
		}
		end += i
		content := input[i+1 : end]
		sep := strings.IndexByte(content, ' ')
		if sep == -1 {
			return "", domain.NewValidationError("missing separator")
		}
		countStr := content[:sep]
		repeatStr := content[sep+1:]
		if repeatStr == "" {
			return "", domain.NewValidationError("empty repeat")
		}
		count, err := strconv.Atoi(countStr)
		if err != nil || count < 0 {
			return "", domain.NewValidationError("count not a number")
		}
		for j := 0; j < count; j++ {
			b.WriteString(repeatStr)
		}
		i = end + 1
	}
	return b.String(), nil
}

func (r *TextArtRepository) Encode(input string) (string, error) {
	if input == "" {
		return "", nil
	}

	var b strings.Builder
	runes := []rune(input)
	for i := 0; i < len(runes); {
		j := i + 1
		for j < len(runes) && runes[j] == runes[i] {
			j++
		}
		runLen := j - i
		seg := string(runes[i])

		if runLen > 1 || seg == "[" || seg == "]" {
			b.WriteString("[")
			b.WriteString(strconv.Itoa(runLen))
			b.WriteString(" ")
			b.WriteString(seg)
			b.WriteString("]")
		} else {
			if utf8.RuneCountInString(seg) == 1 {
				b.WriteString(seg)
			}
		}
		i = j
	}

	return b.String(), nil
}
