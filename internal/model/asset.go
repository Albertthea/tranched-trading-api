package model

import (
	"github.com/google/uuid"
)

type Asset struct {
	UserID uuid.UUID
	Type   AssetType
	Amount float64
}

type AssetType string

const (
	AssetEUR AssetType = "EUR"
	AssetUSD AssetType = "USD"
)

type AssetPair string

const (
	PairEURtoUSD AssetPair = "EUR-USD"
)
