package service

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"papers-agent/backend/internal/model"
	"papers-agent/backend/internal/mq"
	"papers-agent/backend/internal/repository"
)

type PaperService struct {
	repo      *repository.PaperRepository
	publisher *mq.Publisher
}

func NewPaperService(repo *repository.PaperRepository, publisher *mq.Publisher) *PaperService {
	return &PaperService{repo: repo, publisher: publisher}
}

type UploadPaperRequest struct {
	Title    string `json:"title" binding:"required"`
	Authors  string `json:"authors"`
	Abstract string `json:"abstract"`
	Year     int    `json:"year"`
	Venue    string `json:"venue"`
	URL      string `json:"url"`
}

var (
	ErrPaperNotFound = errors.New("paper not found")
)

func (s *PaperService) Upload(req UploadPaperRequest, userID uint) (*model.Paper, error) {
	paper := &model.Paper{
		Title:    req.Title,
		Authors:  req.Authors,
		Abstract: req.Abstract,
		Year:     req.Year,
		Venue:    req.Venue,
		URL:      req.URL,
	}

	if err := s.repo.Create(paper); err != nil {
		return nil, err
	}

	// publish event
	_ = s.publisher.Publish(context.Background(), "paper:uploaded", model.PaperUploadedEvent{
		PaperID: paper.ID,
		Title:   paper.Title,
		UserID:  userID,
	})

	return paper, nil
}

func (s *PaperService) GetPaper(id uint) (*model.Paper, error) {
	paper, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPaperNotFound
		}
		return nil, err
	}
	return paper, nil
}

func (s *PaperService) ListPapers(page, pageSize int) ([]model.Paper, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	return s.repo.List(offset, pageSize)
}

func (s *PaperService) SearchPapers(query string, page, pageSize int) ([]model.Paper, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	return s.repo.Search(query, offset, pageSize)
}

func (s *PaperService) DeletePaper(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrPaperNotFound
		}
		return err
	}
	return s.repo.Delete(id)
}
