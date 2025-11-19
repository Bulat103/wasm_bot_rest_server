package domain

import "time"

// Item represents a simple domain entity to demonstrate CRUD.
type Item struct {
    ID          int64     `json:"id"`
    Title       string    `json:"title"`
    Description string    `json:"description"`
    CreatedAt   time.Time `json:"created_at"`
}
