package service

import (
	"fmt"
	"strings"

	"github.com/CodingFervor/exchange-tariff-lookup/backend/internal/data"
	"github.com/CodingFervor/exchange-tariff-lookup/backend/internal/model"
)

// TariffService computes China import duties using the official composite-tax
// formula. Rates come from the embedded HS-code dataset.
type TariffService struct{}

func NewTariffService() *TariffService { return &TariffService{} }

// wtoMembers is an indicative set of WTO member economies (ISO-2 codes).
// Members of the WTO are entitled to China's Most-Favored-Nation (MFN) import
// duty rates; non-members fall under higher "ordinary" rates that are not
// captured in this dataset. The list is kept short and is informational — the
// authoritative source is China Customs.
var wtoMembers = map[string]bool{
	"US": true, "JP": true, "KR": true, "DE": true, "FR": true, "GB": true,
	"AU": true, "CA": true, "BR": true, "IN": true, "TH": true, "VN": true,
	"SG": true, "MY": true, "ID": true, "PH": true, "IT": true, "ES": true,
	"NL": true, "BE": true, "CH": true, "SE": true, "MX": true, "AR": true,
	"NZ": true, "RU": true, "ZA": true, "TR": true, "SA": true, "AE": true,
}

// Calculate applies the China Customs composite-tax formula:
//
//	duty            = CIF × dutyRate
//	consumptionTax  = (CIF + duty) / (1 − ctRate) × ctRate        (0 if ctRate == 0)
//	vat             = (CIF + duty + consumptionTax) × vatRate
//	totalTax        = duty + consumptionTax + vat
//
// Returns an error if the HS code is unknown or the dutiable value is invalid.
// MFN eligibility is determined from origin_country against an indicative WTO
// membership set; the dataset stores MFN rates, so results for non-MFN origins
// are flagged as estimates.
func (s *TariffService) Calculate(req model.CalcRequest) (*model.CalcResult, error) {
	if req.DutyValue <= 0 {
		return nil, fmt.Errorf("duty_value must be positive")
	}
	hs := data.FindByCode(req.Hscode)
	if hs == nil {
		return nil, fmt.Errorf("hscode %q not found in dataset", req.Hscode)
	}

	origin := strings.ToUpper(strings.TrimSpace(req.OriginCountry))
	mfn := true
	if origin != "" {
		mfn = wtoMembers[origin]
	}

	cif := req.DutyValue
	duty := round2(cif * hs.DutyRate)

	// Consumption tax only applies when its rate is positive and below 1;
	// the guard prevents both the no-consumption-tax case and a division by
	// (1 - ctRate) that would be zero (or negative) if ctRate >= 1.
	var ct float64
	if hs.ConsumptionTax > 0 && hs.ConsumptionTax < 1 {
		ct = round2((cif + duty) / (1 - hs.ConsumptionTax) * hs.ConsumptionTax)
	}

	vat := round2((cif + duty + ct) * hs.VATRate)
	total := round2(duty + ct + vat)

	return &model.CalcResult{
		Hscode:             hs.Code,
		Description:        hs.Description,
		Category:           hs.Category,
		DutyValue:          cif,
		DutyRate:           hs.DutyRate,
		VATRate:            hs.VATRate,
		ConsumptionTaxRate: hs.ConsumptionTax,
		Duty:               duty,
		ConsumptionTax:     ct,
		VAT:                vat,
		TotalTax:           total,
		TotalCost:          round2(cif + total),
		Currency:           "CNY",
		OriginCountry:      origin,
		MFN:                mfn,
		Note:               buildNote(hs.Note, origin, mfn),
		Formula:            "duty = CIF × dutyRate; ct = (CIF+duty)/(1-ctRate) × ctRate; vat = (CIF+duty+ct) × vatRate",
	}, nil
}

// Search delegates to the dataset search.
func (s *TariffService) Search(q string) []data.HsCode {
	return data.Search(q)
}

// Categories delegates to the dataset category list.
func (s *TariffService) Categories() []string {
	return data.Categories()
}

// buildNote composes the dataset note with an honest origin/MFN qualifier.
func buildNote(dsNote, origin string, mfn bool) string {
	parts := []string{}
	if dsNote != "" {
		parts = append(parts, dsNote)
	}
	switch {
	case origin == "":
		// No origin supplied: state the rate basis explicitly.
		parts = append(parts, "rate basis: MFN (origin not specified)")
	case mfn:
		parts = append(parts, fmt.Sprintf("origin: %s — MFN rate applied", origin))
	default:
		parts = append(parts, fmt.Sprintf("origin: %s — non-WTO; MFN rate shown as estimate, verify ordinary rate with Customs", origin))
	}
	return strings.Join(parts, "; ")
}
