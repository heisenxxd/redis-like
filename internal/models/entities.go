package models

type Item struct {
	Value     string
	ExpiresAt *int64
}

func (i *Item) IsExpired(time int64) bool {
	if i.ExpiresAt == nil {
		return false
	}

	return time >= *i.ExpiresAt
}
