package repository

type Location struct {
	Country string
	City    string
}

type GeoRepository interface {
	FindByIP(ip string) (*Location, error)
}