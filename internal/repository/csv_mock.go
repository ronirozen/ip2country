package repository

import "errors"

type CsvMockRepository struct{}

func NewCsvMockRepository() *CsvMockRepository {
	return &CsvMockRepository{}
}

func (r *CsvMockRepository) FindByIP(ip string) (*Location, error) {
	// Simulation of retrieval
	if ip == "2.22.233.255" {
		return &Location{Country: "United States", City: "New York"}, nil
	}
	return nil, errors.New("IP not found in database")
}