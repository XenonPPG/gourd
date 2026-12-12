package main

import (
	"errors"
	"fmt"
	"gourd/internal/common"
	"gourd/internal/domain/rule"
	"log"
	"os"
	"strings"
)

func makeDescription(desc rule.Description) (string, error) {
	switch desc.Key {
	case rule.TextDesc:
		typed, ok := desc.Content.(rule.TextDescription)
		if !ok {
			return "", errors.New("invalid text description")
		}
		return common.EscapeMarkdownV2(typed.Text), nil
	case rule.ReplacerDesc:
		typed, ok := desc.Content.([]rule.ReplacerDescription)
		if !ok {
			return "", errors.New("invalid replacer description")
		}
		var text strings.Builder
		for _, t := range typed {
			text.WriteString(fmt.Sprintf("`%s` → `%s`<br>", t.From, t.To))
		}
		return text.String(), nil
	default:
		return "", errors.New("invalid rule key")
	}
}

func main() {
	var text strings.Builder
	for _, cat := range rule.Registry() {
		// category name
		text.WriteString(fmt.Sprintf("### %s\n", cat.Name))

		// description
		text.WriteString(fmt.Sprintf("**%s**\n", cat.Description))

		// rules
		text.WriteString("|Правило|Эффект|\n|:-|-|\n")
		for _, r := range cat.Rules {
			desc, err := makeDescription(r.Description)
			if err != nil {
				panic(fmt.Sprintf("failed to make description for %s: %s", r.Name, err.Error()))
			}

			text.WriteString(fmt.Sprintf(
				"|%s|%s|\n",
				r.Name,
				desc,
			))
		}
	}

	input, err := os.ReadFile("./cmd/makereadme/template.md")
	if err != nil {
		log.Fatal("Error reading file:", err)
	}

	output := strings.Replace(string(input), "{{RULES}}", text.String(), 1)

	err = os.WriteFile("./README.md", []byte(output), 0644)
	if err != nil {
		log.Fatal("Error writing file:", err)
	}
}
