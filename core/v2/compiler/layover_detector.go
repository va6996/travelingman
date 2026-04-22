package compiler

import (
	"fmt"
	"time"

	pb "github.com/va6996/travelingman/pb"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
)

const (
	OvernightLayoverThreshold = 12 * time.Hour
	LongLayoverThreshold      = 12 * time.Hour
)

type LayoverDetector struct{}

func NewLayoverDetector() *LayoverDetector {
	return &LayoverDetector{}
}

type DetectedLayover struct {
	Airport         string
	ArrivalTime     time.Time
	DepartureTime   time.Time
	Duration        time.Duration
	IsOvernight     bool
	SuggestsHotel   bool
	SegmentName     string
	PreviousSegment string
	NextSegment     string
}

func (d *LayoverDetector) DetectLayovers(selection *pb.Transport) []*DetectedLayover {
	if selection == nil || selection.GetFlight() == nil {
		return nil
	}

	flight := selection.GetFlight()
	if len(flight.Segments) < 2 {
		return nil
	}

	var layovers []*DetectedLayover

	for i := 0; i < len(flight.Segments)-1; i++ {
		currentSegment := flight.Segments[i]
		nextSegment := flight.Segments[i+1]

		arrival := currentSegment.ArrivalTime.AsTime()
		departure := nextSegment.DepartureTime.AsTime()

		duration := departure.Sub(arrival)
		isOvernight := arrival.Day() != departure.Day() || arrival.Month() != departure.Month()
		suggestsHotel := isOvernight || duration > OvernightLayoverThreshold

		if suggestsHotel {
			layovers = append(layovers, &DetectedLayover{
				Airport:       currentSegment.ArrivalAirportCode,
				ArrivalTime:   arrival,
				DepartureTime: departure,
				Duration:      duration,
				IsOvernight:   isOvernight,
				SuggestsHotel: true,
			})
		}
	}

	return layovers
}

func (d *LayoverDetector) ShouldPauseForLayover(layovers []*DetectedLayover) bool {
	for _, l := range layovers {
		if l.SuggestsHotel {
			return true
		}
	}
	return false
}

func (d *LayoverDetector) CreateHotelIntentForLayover(layover *DetectedLayover, travelers int32) *pb_v2.Segment {
	checkInDate := layover.ArrivalTime.Format("2006-01-02")

	return &pb_v2.Segment{
		Type: pb_v2.SegmentType_SEGMENT_TYPE_HOTEL,
		Details: &pb_v2.Segment_Hotel{
			Hotel: &pb_v2.HotelSegment{
				Location: layover.Airport,
				CheckInSource: &pb_v2.HotelSegment_CheckInDate{
					CheckInDate: checkInDate,
				},
				Nights:    1,
				Travelers: travelers,
			},
		},
	}
}

func (d *LayoverDetector) FormatLayoverMessage(layover *DetectedLayover) string {
	duration := formatDuration(layover.Duration)

	if layover.IsOvernight {
		return fmt.Sprintf("Your flight has an overnight %s layover in %s. Add hotel?", duration, layover.Airport)
	}

	return fmt.Sprintf("Your flight has a long %s layover in %s. Add hotel?", duration, layover.Airport)
}

func formatDuration(d time.Duration) string {
	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60

	if hours > 0 && minutes > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	} else if hours > 0 {
		return fmt.Sprintf("%dh", hours)
	}
	return fmt.Sprintf("%dm", minutes)
}
