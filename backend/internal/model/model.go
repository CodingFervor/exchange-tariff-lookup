package model

import "time"

// ---- Exchange rate responses ----

// LatestRates mirrors the Frankfurter latest endpoint envelope.
type LatestRates struct {
	Amount float64            `json:"amount"`
	Base   string             `json:"base"`
	Date   string             `json:"date"`
	Rates  map[string]float64 `json:"rates"`
}

// ConvertResult is the currency-conversion response.
type ConvertResult struct {
	From      string  `json:"from"`
	To        string  `json:"to"`
	Amount    float64 `json:"amount"`
	Rate      float64 `json:"rate"`
	Converted float64 `json:"converted"`
	Date      string  `json:"date"`
}

// HistoryRates mirrors the Frankfurter time-series envelope.
type HistoryRates struct {
	Amount float64                       `json:"amount"`
	Base   string                        `json:"base"`
	Start  string                        `json:"start_date"`
	End    string                        `json:"end_date"`
	Rates  map[string]map[string]float64 `json:"rates"`
}

// ---- Tariff request / response ----

// CalcRequest is the body of POST /tariff/calculate.
type CalcRequest struct {
	Hscode        string  `json:"hscode" binding:"required"`
	DutyValue     float64 `json:"duty_value" binding:"required"` // CIF dutiable value, in CNY
	OriginCountry string  `json:"origin_country"`                // ISO-2, e.g. US, JP (affects MFN eligibility)
}

// CalcResult is the full tax breakdown for an import.
type CalcResult struct {
	Hscode             string  `json:"hscode"`
	Description        string  `json:"description"`
	Category           string  `json:"category"`
	DutyValue          float64 `json:"duty_value"` // CIF input
	DutyRate           float64 `json:"duty_rate"`
	VATRate            float64 `json:"vat_rate"`
	ConsumptionTaxRate float64 `json:"consumption_tax_rate"`
	Duty               float64 `json:"duty"`            // 关税
	ConsumptionTax     float64 `json:"consumption_tax"` // 消费税
	VAT                float64 `json:"vat"`             // 增值税
	TotalTax           float64 `json:"total_tax"`       // 综合税
	TotalCost          float64 `json:"total_cost"`      // duty value + total tax
	Currency           string  `json:"currency"`
	OriginCountry      string  `json:"origin_country"`
	MFN                bool    `json:"mfn"` // whether MFN rate applied
	Note               string  `json:"note"`
	Formula            string  `json:"formula"`
}

// HealthResponse is the /health probe body.
type HealthResponse struct {
	Status string    `json:"status"`
	Time   time.Time `json:"time"`
}
