package domain

import "time"

type ProfilePicture struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	StorageKey string    `json:"storage_key"` // e.g. "42/profile_pictures/uuid.jpg"
	URL        string    `json:"url"`
	IsCurrent  bool      `json:"is_current"`
	CreatedAt  time.Time `json:"created_at"`
}
