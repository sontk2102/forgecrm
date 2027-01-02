package domain

import (
	"strings"
	"time"

	"forgecrm/internal/shared/apperr"
)

type DealStage string

const (
	StageNew         DealStage = "new"
	StageQualified   DealStage = "qualified"
	StageProposal    DealStage = "proposal"
	StageNegotiation DealStage = "negotiation"
	StageWon         DealStage = "won"
	StageLost        DealStage = "lost"
)

// StageProbability is the default win probability per stage; the pipeline
// forecast multiplies value by probability.
var StageProbability = map[DealStage]int{
	StageNew: 10, StageQualified: 25, StageProposal: 50,
	StageNegotiation: 75, StageWon: 100, StageLost: 0,
}

func (s DealStage) Valid() bool {
	_, ok := StageProbability[s]
	return ok
}

func (s DealStage) IsClosed() bool { return s == StageWon || s == StageLost }

type Deal struct {
	ID                string
	TenantID          string
	CompanyID         string
	ContactID         string
	OwnerID           string
	Title             string
	Stage             DealStage
	Value             int64
	Probability       int
	ExpectedCloseDate *time.Time
	LostReason        string
	ClosedAt          *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (d *Deal) Normalize() {
	d.Title = strings.TrimSpace(d.Title)
	if d.Stage == "" {
		d.Stage = StageNew
	}
	if d.Probability == 0 {
		d.Probability = StageProbability[d.Stage]
	}
}

func (d Deal) Validate() error {
	if d.Title == "" {
		return apperr.Validation("tên deal là bắt buộc")
	}
	if !d.Stage.Valid() {
		return apperr.Validation("giai đoạn deal không hợp lệ")
	}
	if d.Value < 0 {
		return apperr.Validation("giá trị deal không được âm")
	}
	if d.Probability < 0 || d.Probability > 100 {
		return apperr.Validation("xác suất phải từ 0 đến 100")
	}
	return nil
}
