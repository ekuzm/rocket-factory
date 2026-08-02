package supplier

import (
	"github.com/google/uuid"
)

type Part struct {
	ID            uuid.UUID
	Name          string
	Description   string
	Price         float64
	StockQuantity int64
	Dimensions    *Dimensions
	Manufacturer  *Manufacturer
	Category      Category
	Tags          []string
	Metadata      map[string]*Value
}

type Dimensions struct {
	Length float64
	Width  float64
	Weight float64
	Height float64
}

type Manufacturer struct {
	Name    string
	Country string
	Website string
}

type Category int

const (
	CategoryUnknown Category = iota
	CategoryEngine
	CategoryFuel
	CategoryPorthole
	CategoryWing
)

type Filter struct {
	IDs                   uuid.UUIDs
	Names                 []string
	Categories            []Category
	ManufacturerCountries []string
	Tags                  []string
}

type Value struct {
	StringValue *string
	Int64Value  *int64
	DoubleValue *float64
	BoolValue   *bool
}
