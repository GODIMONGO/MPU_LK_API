package mpulk

import "context"

// CovidVaccine — сведения о вакцинации от COVID-19.
type CovidVaccine struct {
	Vac1Date     FlexString `json:"vac1_date"`
	Vac1Org      FlexString `json:"vac1_org"`
	Vac1File     bool       `json:"vac1_file"`
	Vac2Date     FlexString `json:"vac2_date"`
	Vac2Org      FlexString `json:"vac2_org"`
	Vac2File     bool       `json:"vac2_file"`
	HasMedotvod  bool       `json:"has_medotvod"`
	MedotvodDate FlexString `json:"medotvod_date"`
	MedotvodFile bool       `json:"medotvod_file"`
	HasPrpok     bool       `json:"has_prpok"`
	PrpokDate    FlexString `json:"prpok_date"`
	PrpokFile    bool       `json:"prpok_file"`
}

// GrippVaccine — сведения о вакцинации от гриппа.
type GrippVaccine struct {
	VacDate   FlexString `json:"vac_date"`
	VacName   FlexString `json:"vac_name"`
	VacFile   bool       `json:"vac_file"`
	HasPrpok  bool       `json:"has_prpok"`
	PrpokDate FlexString `json:"prpok_date"`
	PrpokFile bool       `json:"prpok_file"`
	Otkaz     bool       `json:"otkaz"`
}

// VaccineRecord — медицинские сведения пользователя (lk_api.php?getVaccines).
type VaccineRecord struct {
	OMS   FlexString   `json:"oms"`
	Covid CovidVaccine `json:"covid19"`
	Gripp GrippVaccine `json:"gripp"`
}

// GetVaccines возвращает сведения о прививках и полисе ОМС.
func (c *Client) GetVaccines(ctx context.Context) ([]VaccineRecord, error) {
	var out []VaccineRecord
	if err := c.lkGetJSON(ctx, "getVaccines", "getVaccines", &out); err != nil {
		return nil, err
	}
	return out, nil
}
