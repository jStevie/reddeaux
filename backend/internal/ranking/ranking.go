package ranking

import (
	"math"
	"time"
)

func Hot(score int, createdAt time.Time) float64 {
	sign := 1.0
	if score < 0 {
		sign = -1
	}
	magnitude := math.Log10(math.Max(math.Abs(float64(score)), 1))
	seconds := float64(createdAt.Unix() - 1134028003)
	return sign*magnitude + seconds/45000
}

func Controversial(upvotes, downvotes int) float64 {
	total := float64(upvotes + downvotes)
	if total == 0 {
		return 0
	}
	return float64(upvotes*downvotes) / math.Pow(total, 1.5)
}
