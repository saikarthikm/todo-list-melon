package models

type Item struct {
	ID       int    `json:"id"`
	Content  string `json:"content"`
	Position int    `json:"position"`
}