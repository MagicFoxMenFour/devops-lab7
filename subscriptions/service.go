package subscriptions

import (
	"context"
	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"math"
	"strings"
	"sync"
	"time"
)

type Subscription struct {
	ID        string  `json:"id"`
	UserID    string  `json:"user_id"`
	Plan      string  `json:"plan"`
	Price     float64 `json:"price"`
	StartDate int64   `json:"start_date"`
	Active    bool    `json:"active"`
}
type Service interface {
	Create(context.Context, Subscription) (string, error)
	GetByID(context.Context, string) (Subscription, error)
	Cancel(context.Context, string) error
}
type repository struct {
	mu    sync.RWMutex
	items map[string]Subscription
}
type service struct{ db *repository }

func New() Service { return &service{&repository{items: make(map[string]Subscription)}} }
func (s *service) Create(ctx context.Context, sub Subscription) (string, error) {
	if strings.TrimSpace(sub.UserID) == "" || strings.TrimSpace(sub.Plan) == "" || sub.Price < 0 || math.IsNaN(sub.Price) || math.IsInf(sub.Price, 0) || sub.StartDate < 0 {
		return "", status.Error(codes.InvalidArgument, "Проверьте пользователя, тариф, цену и дату")
	}
	if sub.StartDate == 0 {
		sub.StartDate = time.Now().Unix()
	}
	sub.ID = uuid.NewString()
	sub.Active = true
	s.db.mu.Lock()
	defer s.db.mu.Unlock()
	s.db.items[sub.ID] = sub
	return sub.ID, nil
}
func (s *service) GetByID(ctx context.Context, id string) (Subscription, error) {
	s.db.mu.RLock()
	defer s.db.mu.RUnlock()
	sub, ok := s.db.items[id]
	if !ok {
		return Subscription{}, status.Error(codes.NotFound, "Подписка не найдена")
	}
	return sub, nil
}
func (s *service) Cancel(ctx context.Context, id string) error {
	s.db.mu.Lock()
	defer s.db.mu.Unlock()
	sub, ok := s.db.items[id]
	if !ok {
		return status.Error(codes.NotFound, "Подписка не найдена")
	}
	sub.Active = false
	s.db.items[id] = sub
	return nil
}
