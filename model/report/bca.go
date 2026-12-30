package report

import "time"

type BCAReportRequest struct {
	StartDate string `form:"start_date" binding:"required"` // format: 2006-01-02
	EndDate   string `form:"end_date" binding:"required"`   // format: 2006-01-02
}

type BCAReportFilter struct {
	StartDate time.Time
	EndDate   time.Time
}

type BCAReport struct {
	LeadID           string
	SPAJCoverNoteNo  string
	BCANoReff        string
	NoCertificate    string
	ParticipantName  string
	HolderName       string
	BirthDate        string
	Age              string
	TypeMedis        string
	OrderDate        string
	CNStartDate      string
	CNExpiredDate    string
	EffectiveDate    string
	PolicyRelease    string
	MatureDate       string
	StatusPolis      string
	SumInsured       string
	Term             string
	StandardPremium  string
	Premium          string
	ExtraPremium     string
	TotalPremium     string
	DiscountPremium  string
	DiscountProgram  string
	DiscountACI      string
	DiscountPartner  string
	DiskonProgram    string
	Komisi           string
	PPN              string
	NetPremi         string
	StatusPaid       string
	PaidDate         string
	KodeCabang       string
	Cabang           string
	Campaign         string
}

type BCASchedulerConfig struct {
	Recipients []string
	CCList     []string
	Timezone   string
	RunHour    int
	RunMinute  int
}
