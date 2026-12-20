package orders

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"sync"
	"time"
)

type OrderItem struct {
	ProductCode string  `json:"product_code"`
	Name        string  `json:"name"`
	UnitPrice   float32 `json:"unit_price"`
	Quantity    int32   `json:"quantity"`
}
type Order struct {
	ID           string      `json:"id"`
	CustomerID   string      `json:"customer_id"`
	RestaurantID string      `json:"restaurant_id"`
	Status       string      `json:"status"`
	CreatedOn    int64       `json:"created_on"`
	OrderItems   []OrderItem `json:"order_items"`
}
type Service interface {
	Create(context.Context, Order) (string, error)
	GetByID(context.Context, string) (Order, error)
	ChangeStatus(context.Context, string, string) error
}
type memory struct {
	mu   sync.RWMutex
	data map[string]Order
}
type service struct{ repo *memory }

func New() Service { return &service{&memory{data: make(map[string]Order)}} }
func (s *service) Create(ctx context.Context, o Order) (string, error) {
	if o.CustomerID == "" || o.RestaurantID == "" || len(o.OrderItems) == 0 {
		return "", errors.New("неполный заказ")
	}
	for _, item := range o.OrderItems {
		if item.Quantity <= 0 || item.UnitPrice < 0 {
			return "", errors.New("ошибка в позиции заказа")
		}
	}
	o.ID = uuid.NewString()
	o.CreatedOn = time.Now().Unix()
	o.Status = "Pending"
	s.repo.mu.Lock()
	defer s.repo.mu.Unlock()
	s.repo.data[o.ID] = o
	return o.ID, nil
}
func (s *service) GetByID(ctx context.Context, id string) (Order, error) {
	s.repo.mu.RLock()
	defer s.repo.mu.RUnlock()
	o, ok := s.repo.data[id]
	if !ok {
		return Order{}, errors.New("заказ не найден")
	}
	return o, nil
}
func (s *service) ChangeStatus(ctx context.Context, id, status string) error {
	if status == "" {
		return errors.New("статус не задан")
	}
	s.repo.mu.Lock()
	defer s.repo.mu.Unlock()
	o, ok := s.repo.data[id]
	if !ok {
		return errors.New("заказ не найден")
	}
	o.Status = status
	s.repo.data[id] = o
	return nil
}
