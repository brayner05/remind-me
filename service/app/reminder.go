package app

type Reminder struct {
	Content      string `json:"content"`
	DelaySeconds uint64 `json:"delaySeconds"`
}
