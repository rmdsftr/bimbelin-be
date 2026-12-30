package identity

import "github.com/google/uuid"

type Actor struct {
	UserID  uuid.UUID
	IsOwner bool
}

func (a Actor) BolehAkses(pemilikID uuid.UUID) bool {
	return a.IsOwner || a.UserID == pemilikID
}
