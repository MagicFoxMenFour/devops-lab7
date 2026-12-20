package subscriptions

import (
	"context"
	"github.com/go-kit/kit/endpoint"
)

type Endpoints struct{ Create, Get, Cancel endpoint.Endpoint }

func MakeEndpoints(s Service) Endpoints {
	return Endpoints{
		Create: func(ctx context.Context, v any) (any, error) {
			id, err := s.Create(ctx, v.(Subscription))
			return map[string]string{"id": id}, err
		},
		Get:    func(ctx context.Context, v any) (any, error) { return s.GetByID(ctx, v.(string)) },
		Cancel: func(ctx context.Context, v any) (any, error) { return struct{}{}, s.Cancel(ctx, v.(string)) },
	}
}
