package model

import "time"

type Paper struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Title     string    `json:"title" gorm:"size:512;not null;index"`
	Authors   string    `json:"authors" gorm:"size:512"`
	Abstract  string    `json:"abstract" gorm:"type:text"`
	Year      int       `json:"year"`
	Venue     string    `json:"venue" gorm:"size:256"`
	URL       string    `json:"url" gorm:"size:1024"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Paper) TableName() string {
	return "papers"
}
