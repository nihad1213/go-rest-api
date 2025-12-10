package main

import (
	"go-rest-api-in-gin/internal/database"

	"github.com/gin-gonic/gin"
)

func (app *application) createEvent(c *gin.Context) {
	var event database.Event

	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(400, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	// INSERT into DB using your EventModel
	id, err := app.models.Events.Insert(event)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to create event"})
		return
	}

	event.Id = id

	c.JSON(201, gin.H{
		"message": "Event created successfully",
		"event":   event,
	})
}

func (app *application) getAllEvents(c *gin.Context) {
	events, err := app.models.Events.GetAll()
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch events"})
		return
	}

	c.JSON(200, events)
}

func (app *application) getEvent(c *gin.Context) {
	id := c.Param("id")

	event, err := app.models.Events.Get(id)
	if err != nil {
		c.JSON(404, gin.H{"error": "Event not found"})
		return
	}

	c.JSON(200, event)
}

func (app *application) updateEvent(c *gin.Context) {
	id := c.Param("id")

	var event database.Event
	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(400, gin.H{
			"error":   "Invalid request",
			"details": err.Error(),
		})
		return
	}

	err := app.models.Events.Update(id, event)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to update event"})
		return
	}

	c.JSON(200, gin.H{
		"message": "Event updated successfully",
	})
}

func (app *application) deleteEvent(c *gin.Context) {
	id := c.Param("id")

	err := app.models.Events.Delete(id)
	if err != nil {
		c.JSON(404, gin.H{"error": "Event not found"})
		return
	}

	c.JSON(200, gin.H{
		"message": "Event deleted successfully",
	})
}
