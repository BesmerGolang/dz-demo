package service

import (
	"dz7/GenerateService/models"
	"dz7/GenerateService/repository"
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"time"
)

type CodeService struct {
	repo *repository.CodeRepo
}

func NewCodeService(repo *repository.CodeRepo) *CodeService {
	return &CodeService{repo: repo}
}
func (s *CodeService) Generate(phone string) error {
	newCode := fmt.Sprintf("%04d", rand.IntN(10000))
	expiresAt := time.Now().Add(5 * time.Minute)
	err := s.repo.SaveCode(phone, newCode, expiresAt)
	if err != nil {
		log.Println("error to save code")
		return err
	}
	return nil
}
func (s *CodeService) GetRecentCodes() ([]models.Code, error) {
	return s.repo.GetAll()
}
func (s *CodeService) Verify(phone string, userCode string) error {
	result, err := s.repo.GetByPhone(phone)
	if err != nil {
		return err
	}
	if time.Now().After(result.ExpiresAt) {
		return errors.New("Code life time is gone")
	}
	if result.Code != userCode {
		return errors.New("invalid code")
	}
	return nil
}
