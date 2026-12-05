package models

import "time"

// Class represents a school class and section.
type Class struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Section   string    `json:"section"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ClassRequest represents create/update input for a class.
type ClassRequest struct {
	Name    string `json:"name" binding:"required,min=1,max=100"`
	Section string `json:"section" binding:"required,min=1,max=10"`
}
