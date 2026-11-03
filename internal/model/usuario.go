package model

type Usuario struct {
	ID       int
	Nombre   string
	SectorID int
}

type Sector struct {
	ID     int
	Nombre string
}
