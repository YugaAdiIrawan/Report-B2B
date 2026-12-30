package report

import (
	"context"
	"time"

	"github.com/YugaAdiIrawan/model/report"
)

type ReportUsecase interface {
	GenerateReport(ctx context.Context, filter report.ReportFilter) ([]byte, string, error)
	SendDailyReport(ctx context.Context, targetDate time.Time, recipients []string) error
	GenerateBCAReport(ctx context.Context, filter report.BCAReportFilter) ([]byte, string, error)
	SendBCAReport(ctx context.Context, filter report.BCAReportFilter, periodLabel string, recipients []string) error
}
