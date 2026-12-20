package subscriptions

import (
	"context"
	kit "github.com/go-kit/kit/transport/grpc"
	"lab6/pb"
)

type server struct {
	pb.UnimplementedSubscriptionsServer
	create, get, cancel kit.Handler
}

func GRPC(e Endpoints) pb.SubscriptionsServer {
	id := func(ctx context.Context, v any) (any, error) { return v.(*pb.ID).Id, nil }
	return &server{
		create: kit.NewServer(e.Create, func(ctx context.Context, v any) (any, error) {
			a := v.(*pb.Subscription)
			return Subscription{UserID: a.UserId, Plan: a.Plan, Price: a.Price, StartDate: a.StartDate}, nil
		}, func(ctx context.Context, v any) (any, error) { return &pb.ID{Id: v.(map[string]string)["id"]}, nil }),
		get: kit.NewServer(e.Get, id, func(ctx context.Context, v any) (any, error) {
			a := v.(Subscription)
			return &pb.Subscription{Id: a.ID, UserId: a.UserID, Plan: a.Plan, Price: a.Price, StartDate: a.StartDate, Active: a.Active}, nil
		}),
		cancel: kit.NewServer(e.Cancel, id, func(context.Context, any) (any, error) { return &pb.Empty{}, nil }),
	}
}
func (s *server) Create(ctx context.Context, in *pb.Subscription) (*pb.ID, error) {
	_, out, err := s.create.ServeGRPC(ctx, in)
	if err != nil {
		return nil, err
	}
	return out.(*pb.ID), nil
}
func (s *server) GetByID(ctx context.Context, in *pb.ID) (*pb.Subscription, error) {
	_, out, err := s.get.ServeGRPC(ctx, in)
	if err != nil {
		return nil, err
	}
	return out.(*pb.Subscription), nil
}
func (s *server) Cancel(ctx context.Context, in *pb.ID) (*pb.Empty, error) {
	_, out, err := s.cancel.ServeGRPC(ctx, in)
	if err != nil {
		return nil, err
	}
	return out.(*pb.Empty), nil
}
