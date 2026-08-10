package store

import (
	"github.com/ngfalabella/linkvote/domain"
)

type PollStore struct {
	polls []domain.Poll
}
