package core_http_types

import (
	"encoding/json"

	"github.com/GinciuuKitakaze/golang-todoapp/internal/core/domain"
)

type Nullable[T any] struct {
	domain.Nyllable[T]
}

func (n *Nullable[T]) UnmarshalJSON(b []byte) error {
	n.Set = true

	if string(b) == "null" {
		n.Value = nil

		return nil
	}

	var value T
	if err := json.Unmarshal(b, &value); err != nil {
		return err
	}

	n.Value = &value

	return nil
}

func (n *Nullable[T]) ToDomain() domain.Nyllable[T] {
	return domain.Nyllable[T]{
		Value: n.Value,
		Set:   n.Set,
	}
}
