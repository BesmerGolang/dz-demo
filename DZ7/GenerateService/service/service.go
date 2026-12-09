package service

import (
	"crypto/rand"
	"dz7/GenerateService/models"
	"dz7/GenerateService/repository"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	mathrand "math/rand/v2"
	"time"
)

type CodeService struct {
	repo *repository.CodeRepo
}

func NewCodeService(repo *repository.CodeRepo) *CodeService {
	return &CodeService{repo: repo}
}
func GenerateSessionID() (string, error) {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
func (s *CodeService) Generate(phone string) (string, error) {
	newCode := fmt.Sprintf("%04d", mathrand.IntN(10000))
	sessionID, err := GenerateSessionID()
	expiresAt := time.Now().Add(5 * time.Minute)
	err = s.repo.SaveCode(sessionID, phone, newCode, expiresAt)
	if err != nil {
		log.Println("error to save code")
		return "", err
	}
	return sessionID, nil
}
func (s *CodeService) GetRecentCodes() ([]models.Code, error) {
	return s.repo.GetAll()
}
func (s *CodeService) Verify(sessionID string, userCode int) (string, error) {
	result, err := s.repo.GetBySessionID(sessionID)
	if err != nil {
		return "", err
	}
	if time.Now().After(result.ExpiresAt) {
		return "", errors.New("Code life time is gone")
	}
	inputCodeStr := fmt.Sprintf("%04d", userCode)
	if result.Code != inputCodeStr {
		return "", fmt.Errorf("неверный код")
	}
	return result.PhoneNumber, nil
}
