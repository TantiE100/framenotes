package domain

type EventName string

const (
	EventSnapshot     EventName = "snapshot"
	EventText         EventName = "text"
	EventStep         EventName = "step"
	EventOutline      EventName = "outline"
	EventSlide        EventName = "slide"
	EventPresentation EventName = "presentation"
	EventOffer        EventName = "offer"
	EventConfirmation EventName = "confirmation"
	EventSuggestions  EventName = "suggestions"
	EventDone         EventName = "done"
	EventError        EventName = "error"
)

type SlideChangeKind string

const (
	SlideCreated SlideChangeKind = "created"
	SlideUpdated SlideChangeKind = "updated"
	SlideMoved   SlideChangeKind = "moved"
	SlideDeleted SlideChangeKind = "deleted"
)

type SlidePosition struct {
	SlideID  int64
	Position int
}

type SlideEvent struct {
	Change    SlideChangeKind
	SlideID   int64
	Slide     *Slide
	Positions []SlidePosition
	Revision  int64
}

type PresentationEvent struct {
	Title        string
	TemplateID   *int64
	TemplateName *string
	Theme        Theme
	Revision     int64
}

type TextEvent struct {
	Text string
}

type SuggestionsEvent struct {
	Items []string
}

type DoneEvent struct {
	Status   RunStatus
	Revision int64
	CanUndo  bool
}

type RunEvent struct {
	Name EventName
	Data any
}
