package api

import "github.com/google/uuid"

var Users application

type id uuid.UUID

type user struct {
	Firstname string
	Lastname  string
	biography string
}

type application struct {
	data map[id]user
}
