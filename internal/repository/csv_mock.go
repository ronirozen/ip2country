package repository

import (
	"encoding/csv"
	"errors"
	"os"
)

type CsvMockRepository struct {
	data map[string]*Location
}

func NewCsvMockRepository(filename string) (*CsvMockRepository, error) {
	repo := &CsvMockRepository{
		data: make(map[string]*Location),
	}

	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	for _, record := range records {
		// Expecting format: IP, Country, City
		if len(record) >= 3 {
			repo.data[record[0]] = &Location{
				Country: record[1],
				City:    record[2],
			}
		}
	}

	return repo, nil
}

func (r *CsvMockRepository) FindByIP(ip string) (*Location, error) {
	if loc, ok := r.data[ip]; ok {
		return loc, nil
	}
	return nil, errors.New("IP not found in database")
}