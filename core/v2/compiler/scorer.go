package compiler

import (
	pb "github.com/va6996/travelingman/pb"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
)

type Scorer struct {
	priceWeight    float64
	durationWeight float64
	comfortWeight  float64
}

func NewScorer() *Scorer {
	return &Scorer{
		priceWeight:    0.5,
		durationWeight: 0.3,
		comfortWeight:  0.2,
	}
}

func NewScorerWithWeights(price, duration, comfort float64) *Scorer {
	return &Scorer{
		priceWeight:    price,
		durationWeight: duration,
		comfortWeight:  comfort,
	}
}

type ScoredOption struct {
	Option        interface{}
	Score         float64
	Index         int
	IsRecommended bool
}

func (s *Scorer) ScoreTransportOptions(options []*pb.Transport, preferences *pb_v2.Preferences) []*ScoredOption {
	if len(options) == 0 {
		return nil
	}

	scored := make([]*ScoredOption, len(options))
	maxPrice := s.getMaxPrice(options)
	maxDuration := s.getMaxDuration(options)

	for i, opt := range options {
		score := s.scoreTransport(opt, preferences, maxPrice, maxDuration)
		scored[i] = &ScoredOption{
			Option: opt,
			Score:  score,
			Index:  i,
		}
	}

	bestIdx := 0
	bestScore := 0.0
	for i, opt := range scored {
		if opt.Score > bestScore {
			bestScore = opt.Score
			bestIdx = i
		}
	}
	scored[bestIdx].IsRecommended = true

	return scored
}

func (s *Scorer) scoreTransport(transport *pb.Transport, preferences *pb_v2.Preferences, maxPrice, maxDuration float64) float64 {
	if transport == nil {
		return 0
	}

	score := 0.0

	if preferences != nil {
		budget := float64(preferences.Budget)
		if budget > 0 && transport.Cost != nil {
			cost := transport.Cost.Value
			if cost <= budget {
				priceScore := 1.0 - (cost / budget)
				score += s.priceWeight * priceScore
			} else {
				score += s.priceWeight * (1.0 - (cost-budget)/budget) * 0.5
			}
		}

		if preferences.Filters != nil && preferences.Filters.Flight != nil {
			flightPrefs := preferences.Filters.Flight
			if flightPrefs.DirectOnly && len(transport.GetFlight().GetSegments()) > 1 {
				score *= 0.5
			}
			if flightPrefs.MaxLayovers > 0 {
				layovers := len(transport.GetFlight().GetSegments()) - 1
				if layovers > int(flightPrefs.MaxLayovers) {
					score *= 0.7
				}
			}
		}
	}

	durationScore := 0.0
	if flight := transport.GetFlight(); flight != nil && maxDuration > 0 {
		segments := len(flight.Segments)
		if segments > 0 {
			durationScore = 1.0 - (float64(segments) / maxDuration)
		}
	}
	score += s.durationWeight * durationScore

	return score
}

func (s *Scorer) getMaxPrice(options []*pb.Transport) float64 {
	max := 0.0
	for _, opt := range options {
		if opt.Cost != nil && opt.Cost.Value > max {
			max = opt.Cost.Value
		}
	}
	return max
}

func (s *Scorer) getMaxDuration(options []*pb.Transport) float64 {
	max := 0.0
	for _, opt := range options {
		if flight := opt.GetFlight(); flight != nil {
			segments := float64(len(flight.Segments))
			if segments > max {
				max = segments
			}
		}
	}
	return max
}

func (s *Scorer) ScoreAccommodationOptions(options []*pb.Accommodation, preferences *pb_v2.Preferences) []*ScoredOption {
	if len(options) == 0 {
		return nil
	}

	scored := make([]*ScoredOption, len(options))
	maxPrice := s.getMaxAccommodationPrice(options)

	for i, opt := range options {
		score := s.scoreAccommodation(opt, preferences, maxPrice)
		scored[i] = &ScoredOption{
			Option: opt,
			Score:  score,
			Index:  i,
		}
	}

	bestIdx := 0
	bestScore := 0.0
	for i, opt := range scored {
		if opt.Score > bestScore {
			bestScore = opt.Score
			bestIdx = i
		}
	}
	scored[bestIdx].IsRecommended = true

	return scored
}

func (s *Scorer) scoreAccommodation(accom *pb.Accommodation, preferences *pb_v2.Preferences, maxPrice float64) float64 {
	if accom == nil {
		return 0
	}

	score := 0.0

	if preferences != nil {
		budget := float64(preferences.Budget)
		if budget > 0 && accom.Cost != nil {
			cost := accom.Cost.Value
			if cost <= budget {
				priceScore := 1.0 - (cost / budget)
				score += s.priceWeight * priceScore
			}
		}

		if preferences.Filters != nil && preferences.Filters.Hotel != nil {
			hotelPrefs := preferences.Filters.Hotel
			if hotelPrefs.MinRating > 0 && accom.Preferences != nil {
				if accom.Preferences.Rating < int32(hotelPrefs.MinRating) {
					score *= 0.5
				}
			}
		}
	}

	return score
}

func (s *Scorer) getMaxAccommodationPrice(options []*pb.Accommodation) float64 {
	max := 0.0
	for _, opt := range options {
		if opt.Cost != nil && opt.Cost.Value > max {
			max = opt.Cost.Value
		}
	}
	return max
}

func (s *Scorer) SelectBest(scored []*ScoredOption) interface{} {
	for _, opt := range scored {
		if opt.IsRecommended {
			return opt.Option
		}
	}
	if len(scored) > 0 {
		return scored[0].Option
	}
	return nil
}

func (s *Scorer) SelectBestIndex(scored []*ScoredOption) int {
	for _, opt := range scored {
		if opt.IsRecommended {
			return opt.Index
		}
	}
	if len(scored) > 0 {
		return scored[0].Index
	}
	return -1
}
