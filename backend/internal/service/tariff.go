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

// Calculate applies the China Customs composite-tax formula:
//
//	duty            = CIF × dutyRate
//	consumptionTax  = (CIF + duty) / (1 − ctRate) × ctRate        (0 if ctRate == 0)
//	vat             = (CIF + duty + consumptionTax) × vatRate
//	totalTax        = duty + consumptionTax + vat
//
// Returns an error if the HS code is unknown or the dutiable value is invalid.
func (s *TariffService) Calculate(req model.CalcRequest) (*model.CalcResult, error) {
	if req.DutyValue <= 0 {
		return nil, fmt.Errorf("duty_value must be positive")
	}
	hs := data.FindByCode(req.Hscode)
	if hs == nil {
		return nil, fmt.Errorf("hscode %q not found in dataset", req.Hscode)
	}

	cif := req.DutyValue
	duty := round2(cif * hs.DutyRate)

	// Consumption tax only applies when its rate is non-zero; guard the
	// division-by-zero that the ad-valorem formula would otherwise hit.
	var ct float64
	if hs.ConsumptionTax > 0 {
		ct = round2((cif + duty) / (1 - hs.ConsumptionTax) * hs.ConsumptionTax)
	}

	vat := round2((cif + duty + ct) * hs.VATRate)
	total := round2(duty + ct + vat)

	mfn := true
	note := hs.Note
	origin := strings.ToUpper(req.OriginCountry)
	if origin != "" {
		// WTO members enjoy MFN rates. A handful of origins are flagged in the
		// note for transparency; the dataset already stores MFN rates, so this
		// is informational only.
		note = appendOriginNote(note, origin)
	}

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
		Note:               note,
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

func appendOriginNote(note, origin string) string {
	if note == "" {
		return fmt.Sprintf("origin: %s (MFN rate applied)", origin)
	}
	return note + fmt.Sprintf("; origin: %s (MFN rate applied)", origin)
}
