package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/molder/borealis/internal/dto"
)

type ghCalendarResponse struct {
	Total         int                       `json:"total"`
	Contributions [][]ghCalendarDay         `json:"contributions"`
}

type ghCalendarDay struct {
	Date      string `json:"date"`
	Count     int    `json:"count"`
	Intensity string `json:"intensity"`
}

type ContributionService struct {
	mu       sync.RWMutex
	username string
	cached   *dto.ContributionCalendar
	expires  time.Time
	ttl      time.Duration
}

func NewContributionService(username string) *ContributionService {
	return &ContributionService{
		username: username,
		ttl:      6 * time.Hour,
	}
}

func (s *ContributionService) SetUsername(username string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if username != s.username {
		s.username = username
		s.cached = nil
	}
}

func (s *ContributionService) Get() (*dto.ContributionCalendar, error) {
	s.mu.RLock()
	if s.cached != nil && time.Now().Before(s.expires) {
		cal := s.cached
		s.mu.RUnlock()
		return cal, nil
	}
	s.mu.RUnlock()

	return s.Refresh()
}

func (s *ContributionService) Refresh() (*dto.ContributionCalendar, error) {
	cal, err := s.fetch()
	if err != nil {
		s.mu.RLock()
		stale := s.cached
		s.mu.RUnlock()
		if stale != nil {
			return stale, nil
		}
		return &dto.ContributionCalendar{
			Total:         0,
			Contributions: [][]dto.ContributionDay{},
			UpdatedAt:     time.Now().UTC().Format("2006-01-02T15:04:05Z"),
		}, nil
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.cached = cal
	s.expires = time.Now().Add(s.ttl)
	return cal, nil
}

func (s *ContributionService) Status() *dto.AdminContributionStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	status := &dto.AdminContributionStatus{
		Username:    s.username,
		AutoRefresh: true,
	}
	if s.cached != nil {
		status.Total = s.cached.Total
		status.CachedAt = s.cached.UpdatedAt
		status.NextRefresh = s.expires.Format("2006-01-02 15:04:05")
	}
	return status
}

func (s *ContributionService) fetch() (*dto.ContributionCalendar, error) {
	url := fmt.Sprintf("https://gh-calendar.rschristian.dev/user/%s", s.username)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("User-Agent", "borealis/1.0")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch calendar: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("gh-calendar API: HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var raw ghCalendarResponse
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	days := make([][]dto.ContributionDay, len(raw.Contributions))
	for i, week := range raw.Contributions {
		wdays := make([]dto.ContributionDay, len(week))
		for j, d := range week {
			wdays[j] = dto.ContributionDay{
				Date:      d.Date,
				Count:     d.Count,
				Intensity: d.Intensity,
			}
		}
		days[i] = wdays
	}

	return &dto.ContributionCalendar{
		Total:         raw.Total,
		Contributions: days,
		UpdatedAt:     time.Now().UTC().Format("2006-01-02T15:04:05Z"),
	}, nil
}
