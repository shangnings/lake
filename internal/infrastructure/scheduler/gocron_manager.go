package scheduler

import (
	"context"
	"fmt"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/rs/zerolog/log"
	"github.com/shangnings/lake/internal/domain/entity"
	"github.com/shangnings/lake/internal/domain/service"
)

type GocronManager struct {
	scheduler   gocron.Scheduler
	taskService *service.TaskService
	jobIDs      map[uint]gocron.Job
	stopChan    chan struct{}
}

func NewGocronManager(taskService *service.TaskService) *GocronManager {
	s, err := gocron.NewScheduler(gocron.WithLocation(time.Local))
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to create scheduler")
	}

	return &GocronManager{
		scheduler:   s,
		taskService: taskService,
		jobIDs:      make(map[uint]gocron.Job),
		stopChan:    make(chan struct{}),
	}
}

func (m *GocronManager) Start(ctx context.Context) error {
	m.scheduler.Start()
	go m.refreshTasksLoop(ctx)
	log.Info().Msg("Scheduler started")
	return nil
}

func (m *GocronManager) refreshTasksLoop(ctx context.Context) {
	m.refreshTasks()

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-m.stopChan:
			return
		case <-ticker.C:
			m.refreshTasks()
		}
	}
}

func (m *GocronManager) refreshTasks() {
	tasks, err := m.taskService.GetEnabledTasks(context.Background())
	if err != nil {
		log.Error().Err(err).Msg("Failed to get enabled tasks")
		return
	}

	active := make(map[uint]bool)
	for _, task := range tasks {
		active[task.ID] = true
		if _, exists := m.jobIDs[task.ID]; !exists {
			m.registerJob(task)
		}
	}

	for id, job := range m.jobIDs {
		if !active[id] {
			m.scheduler.RemoveJob(job.ID())
			delete(m.jobIDs, id)
			log.Info().Uint("taskID", id).Msg("Task removed from scheduler")
		}
	}
}

func (m *GocronManager) registerJob(task *service.TaskInfo) {
	var (
		job gocron.Job
		err error
	)

	var definition gocron.JobDefinition
	cronExpr := task.CronExpr
	if cronExpr == "" {
		cronExpr = "0 10 * * *"
	}
	definition = gocron.CronJob(cronExpr, false)

	taskID := task.ID
	job, err = m.scheduler.NewJob(
		definition,
		gocron.NewTask(func() {
			log.Info().Uint("taskID", taskID).Msg("Starting task execution")
			start := time.Now()
			if err := m.taskService.ExecuteTask(context.Background(), uint64(taskID)); err != nil {
				log.Error().Uint("taskID", taskID).Err(err).Msg("Task execution failed")
			} else {
				log.Info().Uint("taskID", taskID).Str("duration", time.Since(start).String()).Msg("Task completed")
			}
		}),
		gocron.WithName(fmt.Sprintf("task-%d", taskID)),
	)
	if err != nil {
		log.Error().Err(err).Uint("taskID", taskID).Msg("Failed to register job")
		return
	}

	m.jobIDs[taskID] = job
	log.Info().Uint("taskID", taskID).Msg("Task registered in scheduler")
}

// RegisterCalendarPushJob 注册每日09:00的财经日历推送任务
func (m *GocronManager) RegisterCalendarPushJob(calendarSvc *service.CalendarService, alertSvc *service.AlertService) {
	_, err := m.scheduler.NewJob(
		gocron.CronJob("0 9 * * *", false),
		gocron.NewTask(func() {
			ctx := context.Background()
			msg, err := calendarSvc.PushDailyEvents(ctx)
			if err != nil {
				log.Error().Err(err).Msg("Calendar push failed")
				alertSvc.Create(ctx, &entity.Alert{
					Type:    "system",
					Level:   "error",
					Title:   "📅 财经日历推送失败",
					Message: fmt.Sprintf("获取事件失败: %v", err),
					Source:  "calendar",
				})
				return
			}
			alertSvc.Create(ctx, &entity.Alert{
				Type:    "system",
				Level:   "info",
				Title:   "📅 财经日历推送",
				Message: msg,
				Source:  "calendar",
			})
			log.Info().Msg("Calendar push completed")
		}),
		gocron.WithName("calendar-push"),
		gocron.WithSingletonMode(gocron.LimitModeReschedule),
	)
	if err != nil {
		log.Error().Err(err).Msg("Failed to register calendar push job")
	}
}

// RegisterCalendarSyncJob 每6小时同步财经日历到数据库。
func (m *GocronManager) RegisterCalendarSyncJob(calendarSvc *service.CalendarService) {
	_, err := m.scheduler.NewJob(
		gocron.CronJob("15 */6 * * *", false),
		gocron.NewTask(func() {
			ctx := context.Background()
			count, err := calendarSvc.SyncUpcoming(ctx)
			if err != nil {
				log.Error().Err(err).Msg("Calendar sync failed")
				return
			}
			log.Info().Int("count", count).Msg("Calendar sync completed")
		}),
		gocron.WithName("calendar-sync"),
		gocron.WithSingletonMode(gocron.LimitModeReschedule),
	)
	if err != nil {
		log.Error().Err(err).Msg("Failed to register calendar sync job")
	}
}

func (m *GocronManager) Stop(ctx context.Context) error {
	close(m.stopChan)
	return m.scheduler.Shutdown()
}
