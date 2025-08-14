package models

import "time"

// Organisation represents a tenant/organisation.
type Organisation struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string    `gorm:"size:255;not null;uniqueIndex" json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Users []User `gorm:"constraint:OnDelete:CASCADE;" json:"users,omitempty"`
	Tasks []Task `gorm:"constraint:OnDelete:CASCADE;" json:"tasks,omitempty"`
}

// User represents a person inside an organisation.
type User struct {
	ID             uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Name           string `gorm:"size:255;not null" json:"name"`
	Email          string `gorm:"size:255;not null;uniqueIndex" json:"email"`
	PocketID       string `gorm:"size:255;uniqueIndex" json:"pocket_id"` // OIDC mapping from the pocketid
	OrganisationID uint   `gorm:"not null;index" json:"organisation_id"`
	Organisation   Organisation
	Tasks          []Task    `gorm:"foreignKey:CreatorID;constraint:OnDelete:CASCADE;" json:"tasks,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Task is owned by a user and scoped to an organisation.
type Task struct {
	ID             uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Task           string `gorm:"type:text" json:"description"`
	CreatorID      uint   `gorm:"not null;index" json:"creator_id"`
	Creator        User
	OrganisationID uint `gorm:"not null;index" json:"organisation_id"`
	Organisation   Organisation
	Completed      bool      `gorm:"default:false" json:"completed"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
