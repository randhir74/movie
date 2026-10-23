package service

import "backend/internal/user/repository"

type KYCService struct {
	kycRepo *repository.KYCRepository
}

func NewKYCService(kycRepo *repository.KYCRepository) *KYCService {
	return &KYCService{kycRepo: kycRepo}
}


