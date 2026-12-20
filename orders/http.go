package orders

import (
	"context"
	"encoding/json"
	"github.com/go-kit/kit/endpoint"
	httpkit "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"net/http"
	"strings"
)

type request struct {
	ID    string
	Order Order
}

func endpoints(s Service) map[string]endpoint.Endpoint {
	return map[string]endpoint.Endpoint{
		"POST /orders": func(ctx context.Context, v any) (any, error) {
			id, err := s.Create(ctx, v.(request).Order)
			return map[string]string{"id": id}, err
		},
		"GET /orders/{id}": func(ctx context.Context, v any) (any, error) { return s.GetByID(ctx, v.(request).ID) },
		"PATCH /orders/{id}/status": func(ctx context.Context, v any) (any, error) {
			r := v.(request)
			err := s.ChangeStatus(ctx, r.ID, r.Order.Status)
			return map[string]string{"status": r.Order.Status}, err
		},
	}
}
func decode(ctx context.Context, r *http.Request) (any, error) {
	req := request{ID: mux.Vars(r)["id"]}
	if r.Method != "GET" {
		if err := json.NewDecoder(r.Body).Decode(&req.Order); err != nil {
			return nil, err
		}
	}
	return req, nil
}
func Register(router *mux.Router, s Service) {
	for route, ep := range endpoints(s) {
		method, _, _ := strings.Cut(route, " ")
		router.Handle(route[len(method)+1:], httpkit.NewServer(ep, decode, httpkit.EncodeJSONResponse, httpkit.ServerErrorEncoder(func(ctx context.Context, err error, w http.ResponseWriter) {
			code := 400
			if err.Error() == "заказ не найден" {
				code = 404
			}
			http.Error(w, err.Error(), code)
		}))).Methods(method)
	}
}
