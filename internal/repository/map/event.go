package _map

import (
	"calendar/internal/models"
	"sync"
	"time"
)

type EventRepoInterface interface {
	CreateEvent(event *models.Event) error
	UpdateEvent(userID, eventID uint64, date, text string) error
	DeleteEvent(userID, eventID uint64) error
	GetEvent(userID, eventID uint64) (*models.Event, error)
	GetEventsForDay(userID uint64, date string) ([]*models.Event, error)
	GetEventsForWeek(userID uint64, date string) ([]*models.Event, error)
	GetEventsForMonth(userID uint64, date string) ([]*models.Event, error)
}

type EventRepo struct {
	mu     sync.RWMutex
	data   map[uint64]map[uint64]*models.Event
	nextID uint64
}

func NewEventRepo() *EventRepo {
	return &EventRepo{
		data:   make(map[uint64]map[uint64]*models.Event),
		nextID: 1,
	}
}

func (r *EventRepo) CreateEvent(event *models.Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	event.ID = r.nextID
	r.nextID++
	event.Created = time.Now()
	event.Updated = event.Created

	if _, ok := r.data[event.UserID]; !ok {
		r.data[event.UserID] = make(map[uint64]*models.Event)
	}
	r.data[event.UserID][event.ID] = event

	return nil
}

func (r *EventRepo) UpdateEvent(userID, eventID uint64, date, text string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	userEvents, ok := r.data[userID]
	if !ok {
		return models.ErrEventNotFound
	}

	old, ok := userEvents[eventID]
	if !ok {
		return models.ErrEventNotFound
	}

	if date != "" {
		old.Date = date
	}
	if text != "" {
		old.Text = text
	}
	old.Updated = time.Now()

	return nil
}

func (r *EventRepo) DeleteEvent(userID uint64, eventID uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	userEvents, ok := r.data[userID]
	if !ok {
		return models.ErrEventNotFound
	}

	if _, ok := userEvents[eventID]; !ok {
		return models.ErrEventNotFound
	}

	delete(userEvents, eventID)
	return nil
}

func (r *EventRepo) GetEvent(userID, eventID uint64) (*models.Event, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	userEvents, ok := r.data[userID]
	if !ok {
		return nil, models.ErrEventNotFound
	}

	e, ok := userEvents[eventID]
	if !ok {
		return nil, models.ErrEventNotFound
	}

	return &models.Event{
		ID:      e.ID,
		UserID:  e.UserID,
		Date:    e.Date,
		Text:    e.Text,
		Created: e.Created,
		Updated: e.Updated,
	}, nil
}

func (r *EventRepo) allUserEvents(userID uint64) []*models.Event {
	r.mu.RLock()
	defer r.mu.RUnlock()

	userEventsMap, ok := r.data[userID]
	if !ok {
		return []*models.Event{}
	}
	res := make([]*models.Event, 0, len(userEventsMap))
	for _, e := range userEventsMap {
		res = append(res, &models.Event{
			ID:      e.ID,
			UserID:  e.UserID,
			Date:    e.Date,
			Text:    e.Text,
			Created: e.Created,
			Updated: e.Updated,
		})
	}
	return res
}

func parseDateYMD(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}

func dateInRange(d, start, end time.Time) bool {
	d = time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, d.Location())
	start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, start.Location())
	end = time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, end.Location())

	if d.Before(start) {
		return false
	}
	if d.After(end) {
		return false
	}
	return true
}

func (r *EventRepo) GetEventsForDay(userID uint64, date string) ([]*models.Event, error) {
	day, err := parseDateYMD(date)
	if err != nil {
		return nil, err
	}
	return r.GetEventsForRange(userID, day, day)
}

func (r *EventRepo) GetEventsForWeek(userID uint64, date string) ([]*models.Event, error) {
	d, err := parseDateYMD(date)
	if err != nil {
		return nil, err
	}
	weekday := int(d.Weekday())
	offset := (weekday + 6) % 7
	start := d.AddDate(0, 0, -offset)
	end := start.AddDate(0, 0, 6)
	return r.GetEventsForRange(userID, start, end)
}

func (r *EventRepo) GetEventsForMonth(userID uint64, date string) ([]*models.Event, error) {
	d, err := parseDateYMD(date)
	if err != nil {
		return nil, err
	}
	start := time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, d.Location())
	firstNextMonth := start.AddDate(0, 1, 0)
	end := firstNextMonth.AddDate(0, 0, -1)
	return r.GetEventsForRange(userID, start, end)
}

func (r *EventRepo) GetEventsForRange(userID uint64, start, end time.Time) ([]*models.Event, error) {
	all := r.allUserEvents(userID)
	res := make([]*models.Event, 0)
	for _, ev := range all {
		evtDate, err := parseDateYMD(ev.Date)
		if err != nil {
			continue
		}
		if dateInRange(evtDate, start, end) {
			res = append(res, ev)
		}
	}
	return res, nil
}
