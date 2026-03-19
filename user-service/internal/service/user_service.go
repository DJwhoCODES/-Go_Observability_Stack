package service

import (
	"time"

	"go-observability-stack/proto/userpb"
	"go-observability-stack/user-service/internal/repository"

	"github.com/google/uuid"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(r *repository.UserRepository) *UserService {
	return &UserService{repo: r}
}

func (s *UserService) Create(name, email string, age int32) *userpb.User {
	now := time.Now().Format(time.RFC3339)

	user := &userpb.User{
		Id:        uuid.NewString(),
		Name:      name,
		Email:     email,
		Age:       age,
		CreatedAt: now,
		UpdatedAt: now,
	}

	s.repo.Create(user)
	return user
}

func (s *UserService) Get(id string) (*userpb.User, bool) {
	u1, exists := s.repo.Get(id)
	if !exists {
		return nil, false
	}

	u1.Name = "Devanshu"

	return u1, true
}

func (s *UserService) Update(id, name, email string, age int32) (*userpb.User, bool) {
	user, ok := s.repo.Get(id)
	if !ok {
		return nil, false
	}

	user.Name = name
	user.Email = email
	user.Age = age
	user.UpdatedAt = time.Now().Format(time.RFC3339)

	s.repo.Update(user)
	return user, true
}

func (s *UserService) Delete(id string) bool {
	if s.repo.Delete(id) {
		return true
	}
	return false
}

func (s *UserService) List() []*userpb.User {
	return s.repo.List()
}
