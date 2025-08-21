package routes

import (
	"Rest_API/models"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func deleteEvent(context *gin.Context) {
	eventId, err := getParam(context, "id")
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not read event id!"})
		return
	}

	originalEvent, err := models.GetEventById(eventId)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not find event!"})
		return
	}
	userId := context.GetInt64("userId")
	if originalEvent.UserId != userId {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "You are not allowed to delete this event!"})
		return
	}

	err = originalEvent.Delete()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not delete event!"})
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": "Event deleted successfully!"})
}

func updateEvent(context *gin.Context) {
	eventId, err := getParam(context, "id")
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not read event id!"})
		return
	}

	originalEvent, err := models.GetEventById(eventId)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not find event to update!"})
		return
	}

	userId := context.GetInt64("userId")
	if originalEvent.UserId != userId {
		context.JSON(http.StatusUnauthorized, gin.H{"message": "You are not allowed to update this event!"})
		return
	}

	var updatedEvent models.Event
	err = context.ShouldBind(&updatedEvent)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not bind all event details!"})
		return
	}
	updatedEvent.ID = eventId
	updatedEvent.UserId = originalEvent.UserId

	err = updatedEvent.Update()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not update event!", "error": err.Error()})
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": "Event updated successfully!"})
}

func getEvent(context *gin.Context) {
	eventId, err := getParam(context, "id")
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not read event id!"})
		return
	}
	event, err := models.GetEventById(eventId)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not get event!"})
		return
	}
	context.JSON(http.StatusOK, event)
}

func createEvent(context *gin.Context) {
	var event models.Event
	// Gin automatically binds data from the request ody to the event model
	err := context.ShouldBindJSON(&event)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "Could not parse body!"})
		return
	}

	userId := context.GetInt64("userId")
	event.UserId = userId
	err = event.Save()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not save event"})
		return
	}

	context.JSON(http.StatusCreated, gin.H{"message": "Event created!", "event": event})
}

func getEvents(context *gin.Context) {
	events, err := models.GetAllEvents()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Could not get all events"})
		return
	}
	context.JSON(http.StatusOK, events)
}

func pong(context *gin.Context) {
	context.JSON(http.StatusOK, gin.H{
		"message": "pong",
	})
	// context.HTML(http.StatusOK, "index.html", nil)
}

func getParam(context *gin.Context, paramName string) (int64, error) {
	strId, _ := context.Params.Get(paramName)
	eventId, err := strconv.ParseInt(strId, 10, 64)
	return eventId, err
}
