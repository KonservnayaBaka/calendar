package eventHandler

import (
	"calendar/internal/models"
	"calendar/internal/service"
	"errors"
	"github.com/gin-gonic/gin"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

type EventHandler struct {
	svc service.EventService
	log *slog.Logger
}

func NewEventHandler(svc service.EventService, log *slog.Logger) *EventHandler {
	return &EventHandler{svc: svc, log: log}
}

func (h *EventHandler) CreateEvent(c *gin.Context) {
	var req struct {
		UserID uint64 `form:"user_id" json:"user_id" binding:"required"`
		Date   string `form:"date" json:"date" binding:"required"`
		Text   string `form:"event" json:"event" binding:"required"`
	}

	if err := c.ShouldBind(&req); err != nil {
		h.log.Error("create: bind error", slog.String("err", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if _, err := time.Parse("2006-01-02", req.Date); err != nil {
		h.log.Error("create: invalid date format", slog.String("date", req.Date), slog.String("err", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format, expected YYYY-MM-DD"})
		return
	}

	event, err := h.svc.CreateEvent(req.UserID, req.Date, req.Text)
	if err != nil {
		h.log.Error("create: internal error", slog.String("err", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"result": event})
}

func (h *EventHandler) UpdateEvent(c *gin.Context) {
	var req struct {
		UserID uint64 `form:"user_id" json:"user_id" binding:"required"`
		ID     uint64 `form:"id" json:"id" binding:"required"`
		Date   string `form:"date" json:"date"`
		Text   string `form:"event" json:"event"`
	}

	if err := c.ShouldBind(&req); err != nil {
		h.log.Error("update: bind error", slog.String("err", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Date != "" {
		if _, err := time.Parse("2006-01-02", req.Date); err != nil {
			h.log.Error("update: invalid date format", slog.String("date", req.Date))
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format, expected YYYY-MM-DD"})
			return
		}
	}

	updated, err := h.svc.UpdateEvent(req.UserID, req.ID, req.Date, req.Text)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrEventNotFound):
			h.log.Error("update: business error", slog.String("err", err.Error()))
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		default:
			h.log.Error("update: internal error", slog.String("err", err.Error()))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"result": updated})
}

func (h *EventHandler) DeleteEvent(c *gin.Context) {
	var req struct {
		ID     uint64 `form:"id" json:"id" binding:"required"`
		UserID uint64 `form:"user_id" json:"user_id" binding:"required"`
	}

	if err := c.ShouldBind(&req); err != nil {
		h.log.Error("delete: bind error", slog.String("err", err.Error()))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.svc.DeleteEvent(req.UserID, req.ID)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrEventNotFound):
			h.log.Error("delete: business error", slog.String("err", err.Error()))
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": err.Error()})
			return
		default:
			h.log.Error("delete: internal error", slog.String("err", err.Error()))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"result": "event deleted"})
}

func (h *EventHandler) EventsForDay(c *gin.Context) {
	userIDStr := c.Query("user_id")
	date := c.Query("date")

	userID, err := strconv.ParseUint(userIDStr, 10, 64)
	if err != nil {
		h.log.Error("events_for_day: invalid user_id", slog.String("user_id", userIDStr))
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
		return
	}

	if _, err := time.Parse("2006-01-02", date); err != nil {
		h.log.Error("events_for_day: invalid date format", slog.String("date", date))
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format, expected YYYY-MM-DD"})
		return
	}

	events, err := h.svc.GetEventsForDay(userID, date)
	if err != nil {
		h.log.Error("events_for_day: internal error", slog.String("err", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"result": events})
}

func (h *EventHandler) EventsForWeek(c *gin.Context) {
	userIDStr := c.Query("user_id")
	date := c.Query("date")

	userID, err := strconv.ParseUint(userIDStr, 10, 64)
	if err != nil {
		h.log.Error("events_for_week: invalid user_id", slog.String("user_id", userIDStr))
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
		return
	}

	if _, err := time.Parse("2006-01-02", date); err != nil {
		h.log.Error("events_for_week: invalid date format", slog.String("date", date))
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format, expected YYYY-MM-DD"})
		return
	}

	events, err := h.svc.GetEventsForWeek(userID, date)
	if err != nil {
		h.log.Error("events_for_week: internal error", slog.String("err", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"result": events})
}

func (h *EventHandler) EventsForMonth(c *gin.Context) {
	userIDStr := c.Query("user_id")
	date := c.Query("date")

	userID, err := strconv.ParseUint(userIDStr, 10, 64)
	if err != nil {
		h.log.Error("events_for_month: invalid user_id", slog.String("user_id", userIDStr))
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user_id"})
		return
	}

	if _, err := time.Parse("2006-01-02", date); err != nil {
		h.log.Error("events_for_month: invalid date format", slog.String("date", date))
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format, expected YYYY-MM-DD"})
		return
	}

	events, err := h.svc.GetEventsForMonth(userID, date)
	if err != nil {
		h.log.Error("events_for_month: internal error", slog.String("err", err.Error()))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"result": events})
}
