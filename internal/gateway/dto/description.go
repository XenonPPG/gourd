package dto

type Description struct {
	Content any    `json:"content,omitempty"`
	Key     string `json:"key,omitempty"`
}

type TextDescription struct {
	Text string `json:"text,omitempty"`
}

type ReplacerDescription struct {
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
}
