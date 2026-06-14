package repository

import (
	"gorm.io/gorm"

	"papers-agent/backend/internal/model"
)

type PaperRepository struct {
	db *gorm.DB
}

func NewPaperRepository(db *gorm.DB) *PaperRepository {
	return &PaperRepository{db: db}
}

func (r *PaperRepository) Create(paper *model.Paper) error {
	return r.db.Create(paper).Error
}

func (r *PaperRepository) FindByID(id uint) (*model.Paper, error) {
	var paper model.Paper
	if err := r.db.First(&paper, id).Error; err != nil {
		return nil, err
	}
	return &paper, nil
}

func (r *PaperRepository) List(offset, limit int) ([]model.Paper, int64, error) {
	var papers []model.Paper
	var total int64

	if err := r.db.Model(&model.Paper{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := r.db.Offset(offset).Limit(limit).Order("id DESC").Find(&papers).Error; err != nil {
		return nil, 0, err
	}

	return papers, total, nil
}

func (r *PaperRepository) Search(query string, offset, limit int) ([]model.Paper, int64, error) {
	var papers []model.Paper
	var total int64

	q := r.db.Model(&model.Paper{}).Where(
		"title LIKE ? OR abstract LIKE ? OR authors LIKE ?",
		"%"+query+"%", "%"+query+"%", "%"+query+"%",
	)

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := q.Offset(offset).Limit(limit).Order("id DESC").Find(&papers).Error; err != nil {
		return nil, 0, err
	}

	return papers, total, nil
}

func (r *PaperRepository) Update(paper *model.Paper) error {
	return r.db.Save(paper).Error
}

func (r *PaperRepository) Delete(id uint) error {
	return r.db.Delete(&model.Paper{}, id).Error
}
