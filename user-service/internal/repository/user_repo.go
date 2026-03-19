package repository

import (
	"sync"

	"go-observability-stack/proto/userpb"
)

type UserRepository struct {
	mu    sync.RWMutex
	users map[string]*userpb.User
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		users: make(map[string]*userpb.User),
	}
}

func (r *UserRepository) Create(user *userpb.User) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.users[user.Id] = user
}

func (r *UserRepository) Get(id string) (*userpb.User, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	user, ok := r.users[id]
	return user, ok
}

func (r *UserRepository) Update(user *userpb.User) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.users[user.Id] = user
}

func (r *UserRepository) Delete(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.users[id]; !exists {
		return false
	}

	delete(r.users, id)
	return true
}

func (r *UserRepository) List() []*userpb.User {
	r.mu.RLock()
	defer r.mu.RUnlock()

	users := make([]*userpb.User, 0, len(r.users))
	for _, u := range r.users {
		users = append(users, u)
	}
	return users
}
