package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/YugaAdiIrawan/model/report"
	"github.com/rs/zerolog/log"
)

type reportRepo struct {
	db *sql.DB
}

func NewReportRepo(db *sql.DB) *reportRepo {
	return &reportRepo{db: db}
}

func (repo *reportRepo) FetchReportData(ctx context.Context, filter report.ReportFilter) ([]report.AutoUWReport, error) {

	query, args, err := repo.buildQueryData(filter)
	if err != nil {
		return nil, fmt.Errorf("repoReport: build query: %w", err)
	}
	rows, err := repo.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("repoReport: select: %w", err)
	}
	defer rows.Close()

	var result []report.AutoUWReport
	for rows.Next() {
		var item report.AutoUWReport
		var dateOfBirth sql.NullTime
		var statusSentCN sql.NullString
		var isAutoAccepted sql.NullBool

		err := rows.Scan(
			&item.LeadID,
			&item.NoRef,
			&item.OrderID,
			&item.Partner,
			&item.NameOfInsurance,
			&dateOfBirth,
			&item.Gender,
			&item.MCUPackage,
			&isAutoAccepted,
			&item.Tenor,
			&item.UP,
			&item.TanggalOrder,
			&item.Source,
			&statusSentCN,
		)
		if err != nil {
			return nil, fmt.Errorf("repoReport: scan: %w", err)
		}

		if dateOfBirth.Valid {
			item.DateOfBirth = &dateOfBirth.Time
		}
		if statusSentCN.Valid {
			item.StatusSentCN = &statusSentCN.String
		}
		item.IsAutoAccepted = isAutoAccepted.Valid && isAutoAccepted.Bool

		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repoReport: rows.Err: %w", err)
	}
	return result, nil
}

func (repo *reportRepo) buildQueryData(filter report.ReportFilter) (string, []interface{}, error) {
	var (
		condition []string
		args      []interface{}
	)

	condition = append(condition, "FROM_UNIXTIME(created_at / 1000) >= ?") // fixing filter
	args = append(args, filter.StartDate)

	endOfDay := time.Date(filter.EndDate.Year(), filter.EndDate.Month(), filter.EndDate.Day(), 23, 59, 59, 999999999, filter.EndDate.Location())
	condition = append(condition, "FROM_UNIXTIME(created_at / 1000) <= ?")
	args = append(args, endOfDay)

	if filter.CNReleaseStatus != nil {
		if *filter.CNReleaseStatus == report.CNStatusNull {
			condition = append(condition, "status_sent_cn IS NULL")
		} else {
			condition = append(condition, fmt.Sprintf("status_sent_cn = ?"))
			args = append(args, string(*filter.CNReleaseStatus))
		}
	}

	if filter.SubmissionSource != nil {
		switch *filter.SubmissionSource {
		case report.SubmissionSourceUpload:
			condition = append(condition, fmt.Sprintf("source = ?"))
			args = append(args, 0)

		case report.SubmissionSourceESubmission:
			condition = append(condition, fmt.Sprintf("source = ?"))
			args = append(args, 1)
			condition = append(condition, fmt.Sprintf("order_id LIKE ?"))
			args = append(args, "018-%")

		case report.SubmissionSourceExternal:
			condition = append(condition, fmt.Sprintf("source = ?"))
			args = append(args, 1)
			condition = append(condition, fmt.Sprintf("order_id NOT LIKE ?"))
			args = append(args, "018-%")
		}
	}

	if filter.IsAutoAccepted != nil {
		condition = append(condition, fmt.Sprintf("is_auto_accepted = ?"))
		args = append(args, *filter.IsAutoAccepted)
	}

	query := `
		SELECT
			lead_id,
			no_ref,
			order_id,
			partner,
			name_of_insurance,
			date_of_birth,
			gender,
			mcu_package,
			is_auto_accepted,
			tenor,
			up,
			tanggal_order,
			source,
			status_sent_cn
		FROM vw_report
		WHERE ` + strings.Join(condition, " AND ") + ` 
		ORDER BY created_at ASC`

	//log.Debug().Interface("args", args).Msg("repoReport: build query data")
	return query, args, nil
}

func (repo *reportRepo) Insert(ctx context.Context, entry report.AutomailReportLog) error {
	query := `
        INSERT INTO automail_report_logs (
            request_id,
            activity_id,
            from_email,
            to_emails,
            cc_emails,
            subject,
            has_attachment,
            attachment_name,
            attachment_size,
            http_status,
            response_body,
            error_message,
            status,
            sent_at
        ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	data, err := repo.db.ExecContext(ctx, query,
		entry.RequestID,
		entry.ActivityID,
		entry.FromEmail,
		entry.ToEmails,
		entry.CcEmails,
		entry.Subject,
		entry.HasAttachment,
		entry.AttachmentName,
		entry.AttachmentSize,
		entry.HTTPStatus,
		entry.ResponseBody,
		entry.ErrorMessage,
		string(entry.Status),
		entry.SentAt,
	)
	if err != nil {
		return fmt.Errorf("automail_log_repo: insert: %w", err)
	}

	log.Debug().Msgf("automail_log_repo: insert: %v", data)
	return nil
}

func (repo *reportRepo) FetchBCAReportData(ctx context.Context, filter report.BCAReportFilter) ([]report.BCAReport, error) {
	endOfDay := time.Date(filter.EndDate.Year(), filter.EndDate.Month(), filter.EndDate.Day(), 23, 59, 59, 999999999, filter.EndDate.Location())

	query := `
		SELECT
			lead_id,
			` + "`SPAJ / Cover Note No`" + `,
			` + "`BCA No Reff`" + `,
			` + "`No Certificate`" + `,
			` + "`Participant Name`" + `,
			` + "`Holder Name`" + `,
			` + "`Birth Date`" + `,
			` + "`Age`" + `,
			` + "`Type Medis`" + `,
			` + "`Order Date`" + `,
			` + "`CN Start Date`" + `,
			` + "`CN Expired Date`" + `,
			` + "`Effective Date`" + `,
			` + "`Policy Release`" + `,
			` + "`Mature Date`" + `,
			` + "`Status Polis`" + `,
			` + "`Sum Insured`" + `,
			` + "`Term`" + `,
			` + "`Standard Premium`" + `,
			` + "`Premium`" + `,
			` + "`Extra Premium`" + `,
			` + "`Total Premium`" + `,
			` + "`Discount Premium`" + `,
			` + "`Discount Program`" + `,
			` + "`Discount (ACI)`" + `,
			` + "`Discount (Partner)`" + `,
			` + "`Diskon Program`" + `,
			` + "`Komisi`" + `,
			` + "`PPN`" + `,
			` + "`Net Premi`" + `,
			` + "`Status Paid`" + `,
			` + "`Paid Date`" + `,
			` + "`Kode Cabang`" + `,
			` + "`Cabang`" + `,
			` + "`Campaign`" + `
		FROM vw_report_bca
		WHERE ` + "`Order Date`" + ` >= ? AND ` + "`Order Date`" + ` <= ?
		ORDER BY ` + "`Order Date`" + ` ASC`

	rows, err := repo.db.QueryContext(ctx, query, filter.StartDate, endOfDay)
	if err != nil {
		return nil, fmt.Errorf("repoReport: fetch bca report: %w", err)
	}
	defer rows.Close()

	nullStr := func(ns sql.NullString) string {
		if ns.Valid {
			return ns.String
		}
		return ""
	}

	var result []report.BCAReport
	for rows.Next() {
		var (
			leadID          sql.NullString
			spajCoverNoteNo sql.NullString
			bcaNoReff       sql.NullString
			noCertificate   sql.NullString
			participantName sql.NullString
			holderName      sql.NullString
			birthDate       sql.NullString
			age             sql.NullString
			typeMedis       sql.NullString
			orderDate       sql.NullString
			cnStartDate     sql.NullString
			cnExpiredDate   sql.NullString
			effectiveDate   sql.NullString
			policyRelease   sql.NullString
			matureDate      sql.NullString
			statusPolis     sql.NullString
			sumInsured      sql.NullString
			term            sql.NullString
			standardPremium sql.NullString
			premium         sql.NullString
			extraPremium    sql.NullString
			totalPremium    sql.NullString
			discountPremium sql.NullString
			discountProgram sql.NullString
			discountACI     sql.NullString
			discountPartner sql.NullString
			diskonProgram   sql.NullString
			komisi          sql.NullString
			ppn             sql.NullString
			netPremi        sql.NullString
			statusPaid      sql.NullString
			paidDate        sql.NullString
			kodeCabang      sql.NullString
			cabang          sql.NullString
			campaign        sql.NullString
		)

		if err := rows.Scan(
			&leadID,
			&spajCoverNoteNo,
			&bcaNoReff,
			&noCertificate,
			&participantName,
			&holderName,
			&birthDate,
			&age,
			&typeMedis,
			&orderDate,
			&cnStartDate,
			&cnExpiredDate,
			&effectiveDate,
			&policyRelease,
			&matureDate,
			&statusPolis,
			&sumInsured,
			&term,
			&standardPremium,
			&premium,
			&extraPremium,
			&totalPremium,
			&discountPremium,
			&discountProgram,
			&discountACI,
			&discountPartner,
			&diskonProgram,
			&komisi,
			&ppn,
			&netPremi,
			&statusPaid,
			&paidDate,
			&kodeCabang,
			&cabang,
			&campaign,
		); err != nil {
			return nil, fmt.Errorf("repoReport: scan bca report: %w", err)
		}

		result = append(result, report.BCAReport{
			LeadID:          nullStr(leadID),
			SPAJCoverNoteNo: nullStr(spajCoverNoteNo),
			BCANoReff:       nullStr(bcaNoReff),
			NoCertificate:   nullStr(noCertificate),
			ParticipantName: nullStr(participantName),
			HolderName:      nullStr(holderName),
			BirthDate:       nullStr(birthDate),
			Age:             nullStr(age),
			TypeMedis:       nullStr(typeMedis),
			OrderDate:       nullStr(orderDate),
			CNStartDate:     nullStr(cnStartDate),
			CNExpiredDate:   nullStr(cnExpiredDate),
			EffectiveDate:   nullStr(effectiveDate),
			PolicyRelease:   nullStr(policyRelease),
			MatureDate:      nullStr(matureDate),
			StatusPolis:     nullStr(statusPolis),
			SumInsured:      nullStr(sumInsured),
			Term:            nullStr(term),
			StandardPremium: nullStr(standardPremium),
			Premium:         nullStr(premium),
			ExtraPremium:    nullStr(extraPremium),
			TotalPremium:    nullStr(totalPremium),
			DiscountPremium: nullStr(discountPremium),
			DiscountProgram: nullStr(discountProgram),
			DiscountACI:     nullStr(discountACI),
			DiscountPartner: nullStr(discountPartner),
			DiskonProgram:   nullStr(diskonProgram),
			Komisi:          nullStr(komisi),
			PPN:             nullStr(ppn),
			NetPremi:        nullStr(netPremi),
			StatusPaid:      nullStr(statusPaid),
			PaidDate:        nullStr(paidDate),
			KodeCabang:      nullStr(kodeCabang),
			Cabang:          nullStr(cabang),
			Campaign:        nullStr(campaign),
		})
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repoReport: bca rows.Err: %w", err)
	}
	return result, nil
}
