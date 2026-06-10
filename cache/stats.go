package cache

type Stats struct {
	Hits      uint64
	Misses    uint64
	Puts      uint64
	Evictions uint64
	Deletes   uint64
	Size      int
	Capacity  int
}

func (s Stats) Requests() uint64 {
	return s.Hits + s.Misses
}

func (s Stats) HitRate() float64 {
	requests := s.Requests()
	if requests == 0 {
		return 0
	}

	return float64(s.Hits) / float64(requests)
}
