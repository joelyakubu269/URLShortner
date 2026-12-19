package main

import (
	"time"
)

type shortner struct {
	id        int
	url       string
	shortCode string
	createdAt time.Time
	updatedAt time.Time
}
