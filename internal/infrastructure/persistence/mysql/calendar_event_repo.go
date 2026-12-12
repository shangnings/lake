package mysql

import (
	"context"
	"time"

	"github.com/shangnings/lake/internal/domain/entity"
	persistence "github.com/shangnings/lake/internal/infrastructure/persistence"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CalendarEventRepositoryImpl struct {
	db *gorm.DB
}

func NewCalendarEventRepository(db *gorm.DB) persistence.CalendarEventRepository {
	return &CalendarEventRepositoryImpl{db: db}
}

func (r *CalendarEventRepositoryImpl) UpsertBatch(ctx context.Context, events []*entity.CalendarEvent) error {
	if len(events) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "event_code"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"start_date",
			"end_date",
			"event_name",
			"event_type",
			"content",
			"sponsor_name",
			"city",
			"updated_at",
		}),
	}).CreateInBatches(events, 200).Error
}

func (r *CalendarEventRepositoryImpl) GetByDateRange(ctx context.Context, start, end time.Time) ([]*entity.CalendarEvent, error) {
	endExclusive := end.AddDate(0, 0, 1)
	var events []*entity.CalendarEvent
	err := r.db.WithContext(ctx).
		Where("end_date >= ? AND start_date < ?", start, endExclusive).
		Order("start_date ASC").
		Find(&events).Error
	return events, err
}

func (r *CalendarEventRepositoryImpl) Count(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entity.CalendarEvent{}).Count(&count).Error
	return count, err
}
