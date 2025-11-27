package core

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"sort"
)

type Service struct {
	log     *slog.Logger
	storage Storage
	norm    Normalizer
}

func NewService(log *slog.Logger, storage Storage, norm Normalizer) (*Service, error) {
	return &Service{
		log:     log,
		storage: storage,
		norm:    norm,
	}, nil
}

func (s *Service) Search(ctx context.Context, phrase string, limit int) ([]Comic, error) {
	if limit < 1 {
		limit = 10
	}
	if phrase == "" {
		return nil, fmt.Errorf("phrase cannot be empty: %w", ErrBadArguments)
	}

	normalized, err := s.norm.Norm(ctx, phrase)
	if err != nil {
		return nil, fmt.Errorf("normalize search phrase '%s': %w", phrase, err)
	}

	comics, err := s.storage.GetAll(ctx)

	if err != nil {
		return nil, fmt.Errorf("get all comics: %w", err)
	}

	documents := make([][]string, len(comics))
	for i, c := range comics {
		documents[i] = c.Words
	}

	scores := make([]float64, len(comics))
	for i, doc := range documents {
		for _, kw := range normalized {
			scores[i] += float64(countOccurrences(kw, doc))
		}
		scores[i] /= math.Log(float64(len(doc) + 1))
	}

	Rank(comics, scores)

	if limit > len(comics) {
		limit = len(comics)
	}
	return comics[:limit], nil
}

func countOccurrences(keyword string, document []string) int {
	count := 0
	for _, w := range document {
		if keyword == w {
			count++
		}
	}
	return count
}

// Sort slice target by scores (Desc)
func Rank[T any](target []T, scores []float64) {
	indices := make([]int, len(scores))
	for i := range indices {
		indices[i] = i
	}

	sort.Slice(indices, func(i, j int) bool {
		return scores[indices[i]] > scores[indices[j]] // Desc
	})

	temp := make([]T, len(target))
	copy(temp, target)

	for i, idx := range indices {
		target[i] = temp[idx]
	}
}
