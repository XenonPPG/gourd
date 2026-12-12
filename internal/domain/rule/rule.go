package rule

import "gourd/internal/domain/rule/adapter"

type Rule struct {
	ID               string
	Name             string
	Description      Description
	Adapters         adapter.AdaptersMap
	EnabledByDefault bool
}

type DescriptionKey string

const (
	TextDesc     DescriptionKey = "text"
	ReplacerDesc DescriptionKey = "replacer"
)

type Description struct {
	Content any
	Key     DescriptionKey
}

type TextDescription struct {
	Text string
}

func textDescription(text string) Description {
	return Description{
		Content: TextDescription{
			Text: text,
		},
		Key: TextDesc,
	}
}

type ReplacerDescription struct {
	From string
	To   string
}

func replacerDescription(fromStr, toStr string) Description {
	return Description{
		Content: []ReplacerDescription{
			{
				From: fromStr,
				To:   toStr,
			},
		},
		Key: ReplacerDesc,
	}
}

func replacerMultiDescription(fromTo adapter.ReplacerTemplate) Description {
	content := make([]ReplacerDescription, 0, len(fromTo))
	for from, to := range fromTo {
		content = append(content, ReplacerDescription{
			From: from,
			To:   to,
		})
	}

	return Description{
		Content: content,
		Key:     ReplacerDesc,
	}
}
