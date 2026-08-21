package routine

import "time"

type Routine struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Repeat    string    `json:"repeat"`
	CreatedAt time.Time `json:"created_at"`
}
