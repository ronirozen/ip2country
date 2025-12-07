package service

import "ip2country/internal/repository"

type IPService struct {
	repo repository.GeoRepository
}

func NewIPService(repo repository.GeoRepository) *IPService {
	return &IPService{repo: repo}
}

func (s *IPService) GetLocation(ip string) (*repository.Location, error) {
	return s.repo.FindByIP(ip)
}