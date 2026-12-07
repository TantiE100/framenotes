package search

import (
	"context"
	"encoding/base64"
	"fmt"
	"strconv"

	"framenotes/api/internal/application/resolve"
	"framenotes/api/internal/domain"
	"framenotes/api/internal/domain/ports"
)

type Service struct {
	search   ports.SearchRepository
	resolver resolve.Resolver
}

func NewService(search ports.SearchRepository, meetings ports.MeetingRepository, speakers ports.SpeakerRepository) *Service {
	return &Service{search: search, resolver: resolve.Resolver{Meetings: meetings, Speakers: speakers}}
}

type Hit struct {
	Hit     domain.SearchHit
	Meeting domain.MeetingRef
	Speaker *domain.Speaker
}

type Page struct {
	Items []Hit
	Next  string
}

func decodeCursor(cursor string) (int, error) {
	if cursor == "" {
		return 0, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return 0, domain.ErrCursorInvalid
	}
	offset, err := strconv.Atoi(string(raw))
	if err != nil || offset < 0 {
		return 0, domain.ErrCursorInvalid
	}
	return offset, nil
}

func encodeCursor(offset int) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.Itoa(offset)))
}

func (s *Service) Search(ctx context.Context, accountID int64, query, cursor string) (Page, error) {
	normalized, err := domain.NormalizeQuery(query)
	if err != nil {
		return Page{}, err
	}
	offset, err := decodeCursor(cursor)
	if err != nil {
		return Page{}, err
	}
	rows, err := s.search.Search(ctx, accountID, normalized, offset, domain.SearchPageSize+1)
	if err != nil {
		return Page{}, fmt.Errorf("search: %w", err)
	}
	page := Page{Items: []Hit{}}
	if len(rows) > domain.SearchPageSize {
		rows = rows[:domain.SearchPageSize]
		page.Next = encodeCursor(offset + domain.SearchPageSize)
	}
	meetingIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		meetingIDs = append(meetingIDs, row.Meeting.ID)
	}
	_, speakers, err := s.resolver.SpeakerLabels(ctx, meetingIDs)
	if err != nil {
		return Page{}, err
	}
	for _, row := range rows {
		hit := Hit{Hit: domain.BuildHit(row, normalized), Meeting: row.Meeting}
		if speaker, found := speakers[row.SpeakerID]; found && row.SpeakerID != 0 {
			hit.Speaker = &speaker
		}
		page.Items = append(page.Items, hit)
	}
	return page, nil
}
