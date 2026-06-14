package model

import "time"

// PaperUploadedEvent is published when a new paper is uploaded.
type PaperUploadedEvent struct {
	PaperID  uint   `json:"paper_id"`
	Title    string `json:"title"`
	Filename string `json:"filename"`
	UserID   uint   `json:"user_id"`
}

// PaperIndexedEvent is published when a paper has been indexed for search.
type PaperIndexedEvent struct {
	PaperID uint   `json:"paper_id"`
	Status  string `json:"status"`
}

// PaperDownloadedEvent is published when a paper is downloaded.
type PaperDownloadedEvent struct {
	PaperID uint      `json:"paper_id"`
	UserID  uint      `json:"user_id"`
	Time    time.Time `json:"time"`
}
