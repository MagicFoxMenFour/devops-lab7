package subscriptions

import (
	"context"
	"encoding/json"
	kit "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"net/http"
)

func Register(router *mux.Router, e Endpoints) {
	decode := func(ctx context.Context, r *http.Request) (any, error) {
		if r.Method != "POST" {
			return mux.Vars(r)["id"], nil
		}
		var sub Subscription
		if err := json.NewDecoder(r.Body).Decode(&sub); err != nil {
			return nil, status.Error(codes.InvalidArgument, "Ошибка JSON")
		}
		return sub, nil
	}
	errors := kit.ServerErrorEncoder(func(ctx context.Context, err error, w http.ResponseWriter) {
		code := 400
		if status.Code(err) == codes.NotFound {
			code = 404
		}
		http.Error(w, status.Convert(err).Message(), code)
	})
	router.Handle("/subscriptions", kit.NewServer(e.Create, decode, kit.EncodeJSONResponse, errors)).Methods("POST")
	router.Handle("/subscriptions/{id}", kit.NewServer(e.Get, decode, kit.EncodeJSONResponse, errors)).Methods("GET")
	router.Handle("/subscriptions/{id}/cancel", kit.NewServer(e.Cancel, decode, kit.EncodeJSONResponse, errors)).Methods("PATCH")
}
