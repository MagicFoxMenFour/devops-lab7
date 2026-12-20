package main

import (
	"github.com/gorilla/mux"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"lab6/orders"
	"lab6/pb"
	"lab6/subscriptions"
	"log"
	"net"
	"net/http"
)

func main() {
	mux := mux.NewRouter()
	orders.Register(mux, orders.New())
	e := subscriptions.MakeEndpoints(subscriptions.New())
	subscriptions.Register(mux, e)
	listener, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatal(err)
	}
	server := grpc.NewServer()
	pb.RegisterSubscriptionsServer(server, subscriptions.GRPC(e))
	reflection.Register(server)
	go func() { log.Fatal(server.Serve(listener)) }()
	log.Println("HTTP localhost:8080, gRPC localhost:9090")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
