package v2

import (
	"context"
	pb "github.com/va6996/travelingman/pb/v2"
)

type TravelAgent interface {
	PlanNewTrip(ctx context.Context, query string) (*pb.ExecutionContext, *pb.Blueprint, error)
	ResumeTrip(ctx context.Context, bp *pb.Blueprint, prevCtx *pb.ExecutionContext, inputs map[string]*pb.VariableValue) (*pb.ExecutionContext, error)
}
