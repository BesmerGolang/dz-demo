package repository

import (
	"dz7/GenerateService/models"
	"time"

	"gorm.io/gorm"
)

type CodeRepo struct {
	db *gorm.DB
}

func NewCodeRepo(database *gorm.DB) *CodeRepo {
	return &CodeRepo{
		db: database,
	}
}

func (r *CodeRepo) SaveCode(phone, code, sessionId string, expiresAt time.Time) error {
	newCode := models.Code{
		PhoneNumber: phone,
		Code:        code,
		ExpiresAt:   expiresAt,
		SessionID:   sessionId,
	}
	result := r.db.Create(&newCode)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func (r *CodeRepo) GetAll() ([]models.Code, error) {
	var codes []models.Code
	result := r.db.Order("created_at desc").Limit(20).Find(&codes)
	if result.Error != nil {
		return nil, result.Error
	}
	return codes, nil
}
func (r *CodeRepo) GetBySessionID(sessionID string) (*models.Code, error) {
	var code models.Code
	result := r.db.Where("session_id = ?", sessionID).First(&code)
	if result.Error != nil {
		return nil, result.Error
	}
	return &code, nil
}
