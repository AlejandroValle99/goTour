package types

import (
	"github.com/google/uuid"
)

type User struct {
	Age int
	Name string
	Email string
	UserId *uuid.UUID
}