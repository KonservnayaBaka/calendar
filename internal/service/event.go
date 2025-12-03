package service

import (
	"calendar/internal/models"
	_map "calendar/internal/repository/map"
	"github.com/pkg/errors"
	"log/slog"
	"time"
)

type EventServiceInterface interface {
	CreateEvent(userID uint64, date, text string) (*models.Event, error)
	UpdateEvent(userID, id uint64, date, text string) (*models.Event, error)
	DeleteEvent(userID, eventID uint64) error
	GetEventsForDay(userID uint64, date string) ([]*models.Event, error)
	GetEventsForWeek(userID uint64, date string) ([]*models.Event, error)
	GetEventsForMonth(userID uint64, date string) ([]*models.Event, error)
}

type EventService struct {
	repo _map.EventRepoInterface
	log  *slog.Logger
}

func NewEventService(repo _map.EventRepoInterface, log *slog.Logger) *EventService {
	return &EventService{repo: repo, log: log}
}

func (s *EventService) CreateEvent(userID uint64, date, text string) (*models.Event, error) {
	e := &models.Event{
		UserID: userID,
		Date:   date,
		Text:   text,
	}

	err := s.repo.CreateEvent(e)
	return e, err
}

func (s *EventService) UpdateEvent(userID, id uint64, date, text string) (*models.Event, error) {
	if date != "" {
		if _, err := time.Parse("2006-01-02", date); err != nil {
			return nil, errors.New("invalid date")
		}
	}

	err := s.repo.UpdateEvent(userID, id, date, text)
	if err != nil {
		return nil, err
	}

	return s.repo.GetEvent(userID, id)
}

func (s *EventService) DeleteEvent(userID, eventID uint64) error {
	return s.repo.DeleteEvent(userID, eventID)
}

func (s *EventService) GetEventsForDay(userID uint64, date string) ([]*models.Event, error) {
	return s.repo.GetEventsForDay(userID, date)
}

func (s *EventService) GetEventsForWeek(userID uint64, date string) ([]*models.Event, error) {
	return s.repo.GetEventsForWeek(userID, date)
}

func (s *EventService) GetEventsForMonth(userID uint64, date string) ([]*models.Event, error) {
	return s.repo.GetEventsForMonth(userID, date)
}
