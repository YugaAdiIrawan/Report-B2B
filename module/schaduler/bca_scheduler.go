package schaduler

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	report2 "github.com/YugaAdiIrawan/model/report"
	"github.com/YugaAdiIrawan/module/report"
	"github.com/rs/zerolog/log"
)

type BCAScheduler struct {
	usecase  report.ReportUsecase
	config   report2.BCASchedulerConfig
	stopChan chan struct{}
	doneChan chan struct{}
	stopOnce sync.Once
	paused   atomic.Bool
}

func NewBCAScheduler(uc report.ReportUsecase, cfg report2.BCASchedulerConfig) (*BCAScheduler, error) {
	if _, err := time.LoadLocation(cfg.Timezone); err != nil {
		return nil, fmt.Errorf("bca_scheduler: load timezone %s: %w", cfg.Timezone, err)
	}

	return &BCAScheduler{
		usecase:  uc,
		config:   cfg,
		stopChan: make(chan struct{}),
		doneChan: make(chan struct{}),
	}, nil
}

func (s *BCAScheduler) Start() {
	go s.loop()
}

func (s *BCAScheduler) Stop() {
	s.stopOnce.Do(func() {
		close(s.stopChan)
		<-s.doneChan
	})
}

func (s *BCAScheduler) Pause() {
	s.paused.Store(true)
	log.Info().Msg("bca_scheduler: paused")
}

func (s *BCAScheduler) Resume() {
	s.paused.Store(false)
	log.Info().Msg("bca_scheduler: resumed")
}

func (s *BCAScheduler) IsPaused() bool {
	return s.paused.Load()
}

func (s *BCAScheduler) loop() {
	defer close(s.doneChan)

	for {
		next := s.nextRunTime()
		timer := time.NewTimer(time.Until(next))

		select {
		case <-s.stopChan:
			timer.Stop()
			return

		case <-timer.C:
			s.runScheduledReports()
		}
	}
}

func (s *BCAScheduler) nextRunTime() time.Time {
	loc, _ := time.LoadLocation(s.config.Timezone)
	now := time.Now().In(loc)

	next := time.Date(now.Year(), now.Month(), now.Day(), s.config.RunHour, s.config.RunMinute, 0, 0, loc)
	if !next.After(now) {
		next = time.Date(now.Year(), now.Month(), now.Day()+1, s.config.RunHour, s.config.RunMinute, 0, 0, loc)
	}

	log.Debug().
		Str("now", now.Format("2006-01-02 15:04:05 MST")).
		Str("next_run", next.Format("2006-01-02 15:04:05 MST")).
		Dur("wait_duration", time.Until(next)).
		Msgf("bca_scheduler: next run scheduled %s", next)
	return next
}

func (s *BCAScheduler) runScheduledReports() {
	if s.paused.Load() {
		log.Info().Msg("bca_scheduler: skipped, scheduler is paused")
		return
	}

	loc, _ := time.LoadLocation(s.config.Timezone)
	now := time.Now().In(loc)

	// Weekly: setiap Rabu jam 03:00 WIB -> 7 hari ke belakang (Rabu lalu s/d Selasa kemarin)
	if now.Weekday() == time.Wednesday {
		endDate := time.Date(now.Year(), now.Month(), now.Day()-1, 0, 0, 0, 0, loc)
		startDate := endDate.AddDate(0, 0, -6)

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()

		filter := report2.BCAReportFilter{
			StartDate: startDate,
			EndDate:   endDate,
		}
		if err := s.usecase.SendBCAReport(ctx, filter, "Weekly", s.config.Recipients); err != nil {
			log.Error().
				Err(err).
				Str("start_date", startDate.Format("2006-01-02")).
				Str("end_date", endDate.Format("2006-01-02")).
				Msg("bca_scheduler: failed to send weekly report")
		} else {
			log.Info().
				Str("start_date", startDate.Format("2006-01-02")).
				Str("end_date", endDate.Format("2006-01-02")).
				Msg("bca_scheduler: weekly report sent successfully")
		}
	}

	// Monthly: setiap tanggal 1 jam 03:00 WIB -> periode bulan sebelumnya (1 s/d akhir bulan lalu)
	if now.Day() == 1 {
		endDate := time.Date(now.Year(), now.Month(), 0, 0, 0, 0, 0, loc)
		startDate := time.Date(endDate.Year(), endDate.Month(), 1, 0, 0, 0, 0, loc)

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()

		filter := report2.BCAReportFilter{
			StartDate: startDate,
			EndDate:   endDate,
		}
		if err := s.usecase.SendBCAReport(ctx, filter, "Monthly", s.config.Recipients); err != nil {
			log.Error().
				Err(err).
				Str("start_date", startDate.Format("2006-01-02")).
				Str("end_date", endDate.Format("2006-01-02")).
				Msg("bca_scheduler: failed to send monthly report")
		} else {
			log.Info().
				Str("start_date", startDate.Format("2006-01-02")).
				Str("end_date", endDate.Format("2006-01-02")).
				Msg("bca_scheduler: monthly report sent successfully")
		}
	}
}
