package main

import (
	"encoding/json"
	"github.com/gorilla/mux"
	"lab6/orders"
	"lab6/subscriptions"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPI(t *testing.T) {
	r := mux.NewRouter()
	subscriptions.Register(r, subscriptions.MakeEndpoints(subscriptions.New()))
	orders.Register(r, orders.New())
	call := func(method, path, data string, want int) map[string]any {
		t.Helper()
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(data)))
		if w.Code != want {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		var result map[string]any
		if want == 200 {
			if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
		}
		return result
	}
	id := call("POST", "/subscriptions", `{"user_id":"u16","plan":"Plus","price":490}`, 200)["id"].(string)
	url := "/subscriptions/" + id
	if call("GET", url, "", 200)["active"] != true {
		t.Fatal("inactive")
	}
	call("PATCH", url+"/cancel", "", 200)
	if call("GET", url, "", 200)["active"] != false {
		t.Fatal("cancel failed")
	}
	call("GET", "/subscriptions/missing", "", 404)
	call("POST", "/subscriptions", `{"user_id":"a","plan":"x","price":-1}`, 400)
	order := call("POST", "/orders", `{"customer_id":"c","restaurant_id":"r","order_items":[{"quantity":1,"unit_price":550}]}`, 200)
	url = "/orders/" + order["id"].(string)
	call("PATCH", url+"/status", `{"status":"Completed"}`, 200)
	if call("GET", url, "", 200)["status"] != "Completed" {
		t.Fatal("status mismatch")
	}
}
func unusedExample() {}
