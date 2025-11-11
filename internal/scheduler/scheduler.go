package scheduler

import (
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/nicklangstone/watering/internal/config"
	"github.com/robfig/cron/v3"
)

// valveManager is the interface for controlling valves.
// Following coding standards: interfaces defined where they are used.
type valveManager interface {
	OpenValveForDuration(id int, duration time.Duration, triggeredBy string) error
}

// Scheduler manages scheduled watering tasks using cron expressions.
type Scheduler struct {
	cron      *cron.Cron
	manager   valveManager
	schedules map[string]*Schedule
	mu        sync.RWMutex
}

// Schedule represents a single scheduled task.
type Schedule struct {
	ID       string
	Name     string
	ValveID  int
	Cron     string
	Duration time.Duration
	Enabled  bool
	entryID  cron.EntryID
}

// New creates a new scheduler instance.
func New(manager valveManager) *Scheduler {
	return &Scheduler{
		cron:      cron.New(),
		manager:   manager,
		schedules: make(map[string]*Schedule),
	}
}

// LoadSchedules loads schedules from configuration and adds them to the cron scheduler.
func (s *Scheduler) LoadSchedules(cfg *config.Config) error {
	for _, scheduleCfg := range cfg.Schedules {
		schedule := &Schedule{
			ID:       scheduleCfg.ID,
			Name:     scheduleCfg.Name,
			ValveID:  scheduleCfg.ValveID,
			Cron:     scheduleCfg.Cron,
			Duration: time.Duration(scheduleCfg.Duration) * time.Second,
			Enabled:  scheduleCfg.Enabled,
		}

		if err := s.AddSchedule(schedule); err != nil {
			return fmt.Errorf("failed to add schedule %s: %v", schedule.ID, err)
		}
	}

	return nil
}

// AddSchedule adds a new schedule to the scheduler.
func (s *Scheduler) AddSchedule(schedule *Schedule) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.schedules[schedule.ID]; exists {
		return fmt.Errorf("schedule %s already exists", schedule.ID)
	}

	if !schedule.Enabled {
		slog.Info("schedule disabled, not adding to cron",
			slog.String("schedule_id", schedule.ID),
			slog.String("schedule_name", schedule.Name))
		s.schedules[schedule.ID] = schedule
		return nil
	}

	// Create the cron job function
	jobFunc := func() {
		slog.Info("executing scheduled task",
			slog.String("schedule_id", schedule.ID),
			slog.String("schedule_name", schedule.Name),
			slog.Int("valve_id", schedule.ValveID),
			slog.Duration("duration", schedule.Duration))

		err := s.manager.OpenValveForDuration(
			schedule.ValveID,
			schedule.Duration,
			fmt.Sprintf("scheduled:%s", schedule.ID),
		)
		if err != nil {
			slog.Error("failed to execute scheduled task",
				slog.String("schedule_id", schedule.ID),
				slog.String("error", err.Error()))
		}
	}

	// Add to cron
	entryID, err := s.cron.AddFunc(schedule.Cron, jobFunc)
	if err != nil {
		return fmt.Errorf("failed to add cron job: %v", err)
	}

	schedule.entryID = entryID
	s.schedules[schedule.ID] = schedule

	slog.Info("schedule added",
		slog.String("schedule_id", schedule.ID),
		slog.String("schedule_name", schedule.Name),
		slog.String("cron", schedule.Cron),
		slog.Int("valve_id", schedule.ValveID),
		slog.Duration("duration", schedule.Duration))

	return nil
}

// RemoveSchedule removes a schedule from the scheduler.
func (s *Scheduler) RemoveSchedule(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	schedule, exists := s.schedules[id]
	if !exists {
		return fmt.Errorf("schedule %s not found", id)
	}

	if schedule.Enabled {
		s.cron.Remove(schedule.entryID)
	}

	delete(s.schedules, id)

	slog.Info("schedule removed",
		slog.String("schedule_id", id))

	return nil
}

// EnableSchedule enables a previously disabled schedule.
func (s *Scheduler) EnableSchedule(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	schedule, exists := s.schedules[id]
	if !exists {
		return fmt.Errorf("schedule %s not found", id)
	}

	if schedule.Enabled {
		return nil // Already enabled
	}

	// Re-add to cron
	jobFunc := func() {
		slog.Info("executing scheduled task",
			slog.String("schedule_id", schedule.ID),
			slog.String("schedule_name", schedule.Name),
			slog.Int("valve_id", schedule.ValveID),
			slog.Duration("duration", schedule.Duration))

		err := s.manager.OpenValveForDuration(
			schedule.ValveID,
			schedule.Duration,
			fmt.Sprintf("scheduled:%s", schedule.ID),
		)
		if err != nil {
			slog.Error("failed to execute scheduled task",
				slog.String("schedule_id", schedule.ID),
				slog.String("error", err.Error()))
		}
	}

	entryID, err := s.cron.AddFunc(schedule.Cron, jobFunc)
	if err != nil {
		return fmt.Errorf("failed to enable schedule: %v", err)
	}

	schedule.entryID = entryID
	schedule.Enabled = true

	slog.Info("schedule enabled",
		slog.String("schedule_id", id))

	return nil
}

// DisableSchedule disables a schedule without removing it.
func (s *Scheduler) DisableSchedule(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	schedule, exists := s.schedules[id]
	if !exists {
		return fmt.Errorf("schedule %s not found", id)
	}

	if !schedule.Enabled {
		return nil // Already disabled
	}

	s.cron.Remove(schedule.entryID)
	schedule.Enabled = false

	slog.Info("schedule disabled",
		slog.String("schedule_id", id))

	return nil
}

// GetSchedules returns all schedules.
func (s *Scheduler) GetSchedules() []Schedule {
	s.mu.RLock()
	defer s.mu.RUnlock()

	schedules := make([]Schedule, 0, len(s.schedules))
	for _, schedule := range s.schedules {
		schedules = append(schedules, *schedule)
	}
	return schedules
}

// Start starts the cron scheduler.
func (s *Scheduler) Start() error {
	slog.Info("starting scheduler",
		slog.Int("schedule_count", len(s.schedules)))

	s.cron.Start()
	return nil
}

// Stop stops the cron scheduler.
func (s *Scheduler) Stop() error {
	slog.Info("stopping scheduler")

	ctx := s.cron.Stop()
	<-ctx.Done()

	return nil
}

