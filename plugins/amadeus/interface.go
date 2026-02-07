package amadeus

import (
	"context"
	"github.com/va6996/travelingman/pb"
)

// AmadeusClient interface covers methods used by Executors
type AmadeusClient interface {
	SearchFlights(ctx context.Context, transport *pb.Transport) ([]*pb.Transport, error)
	SearchHotelsByCity(ctx context.Context, acc *pb.Accommodation) (*HotelListResponse, error)
	SearchHotelOffers(ctx context.Context, hotelIds []string, acc *pb.Accommodation) ([]*pb.Accommodation, error)
}
