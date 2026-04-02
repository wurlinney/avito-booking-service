package domain

import "errors"

var (
	ErrNotFound          = errors.New("not found")
	ErrAlreadyExists     = errors.New("already exists")
	ErrSlotAlreadyBooked = errors.New("slot is already booked")
	ErrScheduleExists    = errors.New("schedule for this room already exists and cannot be changed")
	ErrForbidden         = errors.New("forbidden")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrInvalidRequest    = errors.New("invalid request")
	ErrSlotInPast        = errors.New("cannot book a slot in the past")
	ErrEmailTaken        = errors.New("email already taken")
)
