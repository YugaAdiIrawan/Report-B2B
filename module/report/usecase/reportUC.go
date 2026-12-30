package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/YugaAdiIrawan/client"
	"github.com/YugaAdiIrawan/helpers"
	report2 "github.com/YugaAdiIrawan/model/report"
	"github.com/YugaAdiIrawan/module/report"
	"github.com/rs/zerolog/log"
)

const (
	generateReportMaxRetry    = 3
	generateReportInitialWait = 2 * time.Second
	generateReportMaxWait     = 15 * time.Second
)

type reportUsecase struct {
	reportRepo   report.ReportRepository
	emailService client.EmailService
}

func NewReportUsecase(repo report.ReportRepository, email client.EmailService) *reportUsecase {
	return &reportUsecase{
		reportRepo:   repo,
		emailService: email,
	}
}

func (uc *reportUsecase) GenerateReport(ctx context.Context, filter report2.ReportFilter) ([]byte, string, error) {
	data, err := uc.reportRepo.FetchReportData(ctx, filter)
	if err != nil {
		return nil, "", fmt.Errorf("report_usecase: fetch report data: %w", err)
	}

	//excelBytes, err := helpers.GenerateAutoUWExel(data, filter.StartDate)
	excelBytes, err := helpers.GenerateAutoUWExcelHTML(data, filter.StartDate)
	if err != nil {
		return nil, "", fmt.Errorf("report_usecase: generate excel: %w", err)
	}
	fileName := fmt.Sprintf("AutoUW_Report_%s_%s.xls", filter.StartDate.Format("2006-01-02"), filter.EndDate.Format("2006-01-02"))
	return excelBytes, fileName, nil
}

func (uc *reportUsecase) SendDailyReport(ctx context.Context, targetDate time.Time, recipients []string) error {
	startOfDay := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), 0, 0, 0, 0, targetDate.Location())
	endOfDay := time.Date(targetDate.Year(), targetDate.Month(), targetDate.Day(), 23, 59, 59, 999999999, targetDate.Location())

	filter := report2.ReportFilter{
		StartDate: startOfDay,
		EndDate:   endOfDay,
	}

	excelBytes, filename, err := generateReportWithRetry(ctx, uc, filter)
	if err != nil {
		return fmt.Errorf("report_usecase: send daily: generate report: %w", err)
	}

	subject := fmt.Sprintf(
		"[Auto UW] Daily Report - %s",
		targetDate.Format("02 January 2006"),
	)

	htmlBody := buildEmailHTML(targetDate, len(excelBytes))

	emailReq := report2.SendReportEmailRequest{
		To:       recipients,
		Subject:  subject,
		HTMLBody: htmlBody,
		Attachment: report2.EmailAttachment{
			Filename:    filename,
			ContentType: "application/vnd.ms-excel",
			Data:        excelBytes,
		},
	}

	if err := uc.emailService.SendReportEmail(ctx, emailReq); err != nil {
		return fmt.Errorf("report_usecase: send daily: send email: %w", err)
	}

	return nil
}

func buildEmailHTML(reportDate time.Time, fileSizeBytes int) string {
	return fmt.Sprintf(`
<html>
<body style="font-family: Arial, sans-serif; color: #333;">
  <h3 style="color: #1F4E79;">Auto UW Daily Report</h3>
  <p>Terlampir adalah <strong>Report Auto UW</strong> untuk tanggal <strong>%s</strong>.</p>
  <p>File Excel terlampir berisi data seluruh pengajuan Auto UW pada hari tersebut.</p>
  <br/>
  <p style="color: #888; font-size: 10px;">Email ini dikirim otomatis oleh sistem. Mohon tidak membalas email ini.</p>
</body>
</html>`,
		reportDate.Format("02 January 2006"),
	)
}

func generateReportWithRetry(ctx context.Context, ux *reportUsecase, filter report2.ReportFilter) ([]byte, string, error) {
	var lastErr error
	var excelBytes []byte
	var fileName string

	wait := generateReportInitialWait
	for attempt := 1; attempt <= generateReportMaxRetry; attempt++ {
		excelBytes, fileName, lastErr = ux.GenerateReport(ctx, filter)
		if lastErr == nil {
			if attempt > 1 {

				log.Info().Int("attempt", attempt).Msg("report_usecase: generate report successed after retry")
			}
			return excelBytes, fileName, nil
		}
		log.Warn().Err(lastErr).Int("attempt", attempt).Int("max retry", generateReportMaxRetry).Msg("report_usecase: generate report failed, will retry")

		if attempt == generateReportMaxRetry {
			break
		}
		select {
		case <-ctx.Done():
			return nil, "", fmt.Errorf("report_usecase: generate report: context canceled duryng retry: %w", ctx.Err())
		case <-time.After(wait):
		}

		wait *= 2
		if wait > generateReportMaxWait {
			wait = generateReportMaxWait
		}
	}
	return nil, "", fmt.Errorf("report_usecase: generate report: failed after %d attempts: %w", generateReportMaxRetry, lastErr)

}

func (uc *reportUsecase) GenerateBCAReport(ctx context.Context, filter report2.BCAReportFilter) ([]byte, string, error) {
	data, err := uc.reportRepo.FetchBCAReportData(ctx, filter)
	if err != nil {
		return nil, "", fmt.Errorf("report_usecase: fetch bca report data: %w", err)
	}

	excelBytes, err := helpers.GenerateBCAReportExcelHTML(data, filter.StartDate, filter.EndDate)
	if err != nil {
		return nil, "", fmt.Errorf("report_usecase: generate bca excel: %w", err)
	}

	fileName := fmt.Sprintf("BCA_Report_Production_%s_%s.xls", filter.StartDate.Format("2006-01-02"), filter.EndDate.Format("2006-01-02"))
	return excelBytes, fileName, nil
}

func (uc *reportUsecase) SendBCAReport(ctx context.Context, filter report2.BCAReportFilter, periodLabel string, recipients []string) error {
	excelBytes, filename, err := generateBCAReportWithRetry(ctx, uc, filter)
	if err != nil {
		return fmt.Errorf("report_usecase: send bca %s: generate report: %w", periodLabel, err)
	}

	subject := fmt.Sprintf(
		"[BCA] %s Report Production - %s s/d %s",
		periodLabel,
		filter.StartDate.Format("02 January 2006"),
		filter.EndDate.Format("02 January 2006"),
	)

	htmlBody := fmt.Sprintf(`
<html>
<body style="font-family: Arial, sans-serif; color: #333;">
  <h3 style="color: #1F4E79;">BCA Report Production (%s)</h3>
  <p>Terlampir adalah <strong>BCA Report Production (%s)</strong> untuk periode <strong>%s s/d %s</strong>.</p>
  <p>File Excel terlampir berisi data produksi BCA pada periode tersebut.</p>
  <br/>
  <p style="color: #888; font-size: 10px;">Email ini dikirim otomatis oleh sistem. Mohon tidak membalas email ini.</p>
</body>
</html>`,
		periodLabel,
		periodLabel,
		filter.StartDate.Format("02 January 2006"),
		filter.EndDate.Format("02 January 2006"),
	)

	emailReq := report2.SendReportEmailRequest{
		RequestIDPrefix: "bca-report",
		To:              recipients,
		Subject:         subject,
		HTMLBody:        htmlBody,
		Attachment: report2.EmailAttachment{
			Filename:    filename,
			ContentType: "application/vnd.ms-excel",
			Data:        excelBytes,
		},
	}

	if err := uc.emailService.SendReportEmail(ctx, emailReq); err != nil {
		return fmt.Errorf("report_usecase: send bca %s: send email: %w", periodLabel, err)
	}

	return nil
}

func generateBCAReportWithRetry(ctx context.Context, uc *reportUsecase, filter report2.BCAReportFilter) ([]byte, string, error) {
	var lastErr error
	var excelBytes []byte
	var fileName string

	wait := generateReportInitialWait
	for attempt := 1; attempt <= generateReportMaxRetry; attempt++ {
		excelBytes, fileName, lastErr = uc.GenerateBCAReport(ctx, filter)
		if lastErr == nil {
			if attempt > 1 {
				log.Info().Int("attempt", attempt).Msg("report_usecase: generate bca report succeeded after retry")
			}
			return excelBytes, fileName, nil
		}
		log.Warn().Err(lastErr).Int("attempt", attempt).Int("max_retry", generateReportMaxRetry).Msg("report_usecase: generate bca report failed, will retry")

		if attempt == generateReportMaxRetry {
			break
		}
		select {
		case <-ctx.Done():
			return nil, "", fmt.Errorf("report_usecase: generate bca report: context canceled during retry: %w", ctx.Err())
		case <-time.After(wait):
		}

		wait *= 2
		if wait > generateReportMaxWait {
			wait = generateReportMaxWait
		}
	}
	return nil, "", fmt.Errorf("report_usecase: generate bca report: failed after %d attempts: %w", generateReportMaxRetry, lastErr)
}
