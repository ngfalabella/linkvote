package store

import (
	"sync"

	"github.com/ngfalabella/linkvote/domain"
)

type PollStore struct {
	mu     sync.Mutex
	polls  []domain.Poll
	nextID int
}

func NewPollStore() *PollStore {
	return &PollStore{
		polls:  make([]domain.Poll, 0),
		nextID: 1,
	}
}

func (store *PollStore) CreatePoll(encuesta domain.Poll) (domain.Poll, error) {
	store.mu.Lock()
	defer store.mu.Unlock()

	encuesta.ID = store.nextID
	store.polls = append(store.polls, encuesta)
	store.nextID++

	return encuesta, nil
}

func (store *PollStore) ListPolls() []domain.Poll {
	store.mu.Lock()
	defer store.mu.Unlock()

	copia := make([]domain.Poll, len(store.polls))
	copy(copia, store.polls)
	return copia
}
