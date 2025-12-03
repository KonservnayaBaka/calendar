package routes

import (
	"calendar/internal/http/handler/eventHandler"
	"github.com/gin-gonic/gin"
)

func InitRoutes(r *gin.Engine, eventHandler eventHandler.EventHandler) {
	r.POST("/events", eventHandler.CreateEvent)
	r.POST("/update_event", eventHandler.UpdateEvent)
	r.POST("/delete_event", eventHandler.DeleteEvent)
	r.GET("/events_for_day", eventHandler.EventsForDay)
	r.GET("/events_for_week", eventHandler.EventsForWeek)
	r.GET("/events_for_month", eventHandler.EventsForMonth)
}
