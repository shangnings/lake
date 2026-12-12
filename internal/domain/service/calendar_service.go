package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/shangnings/lake/internal/domain/entity"
)

// CalendarService 财经日历服务
type CalendarService struct {
	httpClient *http.Client
	store      CalendarEventStore
}

type CalendarEventStore interface {
	UpsertBatch(ctx context.Context, events []*entity.CalendarEvent) error
	GetByDateRange(ctx context.Context, start, end time.Time) ([]*entity.CalendarEvent, error)
	Count(ctx context.Context) (int64, error)
}

// NewCalendarService 创建财经日历服务
func NewCalendarService() *CalendarService {
	return &CalendarService{
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func NewCalendarServiceWithStore(store CalendarEventStore) *CalendarService {
	svc := NewCalendarService()
	svc.store = store
	return svc
}

// FetchEvents 获取指定日期范围内的财经日历事件
// startDate 和 endDate 格式: "2006-01-02"
// 返回按日期分组的事件列表，按日期升序排列，每组内按开始时间升序排列
func (s *CalendarService) FetchEvents(ctx context.Context, startDate, endDate string) ([]entity.CalendarEventsByDate, error) {
	start, end, err := parseCalendarRange(startDate, endDate)
	if err != nil {
		return nil, err
	}

	if s.store != nil {
		cached, cacheErr := s.store.GetByDateRange(ctx, start, end)
		if cacheErr != nil {
			log.Warn().Err(cacheErr).Msg("failed to read cached calendar events")
		} else if len(cached) > 0 {
			return groupCalendarEvents(fromCalendarPointers(cached), start, end), nil
		}
	}

	events, err := s.fetchRemoteEvents(ctx, start, end)
	if err != nil {
		return nil, err
	}
	if s.store != nil {
		if err := s.store.UpsertBatch(ctx, toCalendarPointers(events)); err != nil {
			log.Warn().Err(err).Msg("failed to cache calendar events")
		}
	}
	return groupCalendarEvents(events, start, end), nil
}

// SyncEvents 强制从东方财富同步指定范围并写入数据库。
func (s *CalendarService) SyncEvents(ctx context.Context, startDate, endDate string) (int, error) {
	start, end, err := parseCalendarRange(startDate, endDate)
	if err != nil {
		return 0, err
	}
	events, err := s.fetchRemoteEvents(ctx, start, end)
	if err != nil {
		return 0, err
	}
	if s.store != nil && len(events) > 0 {
		if err := s.store.UpsertBatch(ctx, toCalendarPointers(events)); err != nil {
			return 0, fmt.Errorf("failed to store calendar events: %w", err)
		}
	}
	return len(events), nil
}

// SyncUpcoming 同步过去30天到未来180天的财经日历。
func (s *CalendarService) SyncUpcoming(ctx context.Context) (int, error) {
	now := time.Now()
	return s.SyncEvents(
		ctx,
		now.AddDate(0, 0, -30).Format("2006-01-02"),
		now.AddDate(0, 0, 180).Format("2006-01-02"),
	)
}

func parseCalendarRange(startDate, endDate string) (time.Time, time.Time, error) {
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid startDate format %q: %w", startDate, err)
	}
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid endDate format %q: %w", endDate, err)
	}
	if end.Before(start) {
		return time.Time{}, time.Time{}, fmt.Errorf("endDate %q is before startDate %q", endDate, startDate)
	}
	return start, end, nil
}

func (s *CalendarService) fetchRemoteEvents(ctx context.Context, start, end time.Time) ([]entity.CalendarEvent, error) {
	endDatePlusOne := end.AddDate(0, 0, 1).Format("2006-01-02")
	filter := fmt.Sprintf("(END_DATE>='%s')(START_DATE<'%s')", start.Format("2006-01-02"), endDatePlusOne)

	page := 1
	totalPages := 1
	var rawData []map[string]interface{}
	for page <= totalPages {
		apiURL := fmt.Sprintf(
			"https://datacenter-web.eastmoney.com/api/data/v1/get?reportName=RPT_CPH_FECALENDAR&pageSize=500&pageNumber=%d&sortColumns=START_DATE&sortTypes=1&columns=START_DATE,END_DATE,FE_CODE,FE_NAME,FE_TYPE,CONTENT,STD_TYPE_CODE,SPONSOR_NAME,CITY&filter=%s&source=WEB&client=WEB",
			page,
			url.QueryEscape(filter),
		)

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}
		resp, err := s.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("failed to call East Money API: %w", err)
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("East Money API returned status %d", resp.StatusCode)
		}

		var apiResp entity.EastMoneyAPIResponse
		decodeErr := json.NewDecoder(resp.Body).Decode(&apiResp)
		resp.Body.Close()
		if decodeErr != nil {
			return nil, fmt.Errorf("failed to decode API response: %w", decodeErr)
		}
		if !apiResp.Success {
			return nil, fmt.Errorf("East Money API returned error: code=%d, message=%s", apiResp.Code, apiResp.Message)
		}

		rawData = append(rawData, apiResp.Result.Data...)
		totalPages = apiResp.Result.Pages
		if totalPages < 1 {
			break
		}
		page++
	}

	log.Debug().Int("raw_count", len(rawData)).Msg("received calendar events from API")
	return parseEvents(rawData), nil
}

func groupCalendarEvents(events []entity.CalendarEvent, start, end time.Time) []entity.CalendarEventsByDate {
	dateMap := make(map[string][]entity.CalendarEvent)
	for _, event := range events {
		days := expandEventDays(event, start, end)
		dayStrings := make([]string, 0, len(days))
		for _, day := range days {
			dayStrings = append(dayStrings, day.Format("2006-01-02"))
		}
		event.EventDays = dayStrings
		for _, dayStr := range dayStrings {
			dateMap[dayStr] = append(dateMap[dayStr], event)
		}
	}

	result := make([]entity.CalendarEventsByDate, 0, len(dateMap))
	for dateStr, evts := range dateMap {
		sort.Slice(evts, func(i, j int) bool {
			return evts[i].StartDate.Before(evts[j].StartDate)
		})
		result = append(result, entity.CalendarEventsByDate{Date: dateStr, Events: evts})
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Date < result[j].Date
	})
	return result
}

func toCalendarPointers(events []entity.CalendarEvent) []*entity.CalendarEvent {
	result := make([]*entity.CalendarEvent, 0, len(events))
	for index := range events {
		result = append(result, &events[index])
	}
	return result
}

func fromCalendarPointers(events []*entity.CalendarEvent) []entity.CalendarEvent {
	result := make([]entity.CalendarEvent, 0, len(events))
	for _, event := range events {
		if event != nil {
			result = append(result, *event)
		}
	}
	return result
}

// parseEvents 解析原始数据为 CalendarEvent 列表
func parseEvents(rawData []map[string]interface{}) []entity.CalendarEvent {
	events := make([]entity.CalendarEvent, 0, len(rawData))
	for _, item := range rawData {
		event, err := parseEvent(item)
		if err != nil {
			log.Warn().Err(err).Interface("raw", item).Msg("failed to parse calendar event, skipping")
			continue
		}
		if event.EventCode == "" {
			log.Warn().Interface("raw", item).Msg("calendar event has empty code, skipping")
			continue
		}
		events = append(events, event)
	}
	return events
}

// parseEvent 解析单个事件原始数据为 CalendarEvent
func parseEvent(item map[string]interface{}) (entity.CalendarEvent, error) {
	var event entity.CalendarEvent

	// 解析开始时间
	startDateStr, _ := item["START_DATE"].(string)
	if startDateStr == "" {
		startDateStr, _ = item["start_date"].(string)
	}
	if startDateStr == "" {
		return event, fmt.Errorf("missing START_DATE field")
	}

	startDate, err := time.ParseInLocation("2006-01-02 15:04:05", startDateStr, time.Local)
	if err != nil {
		// 尝试只解析日期部分
		startDate, err = time.ParseInLocation("2006-01-02", startDateStr, time.Local)
		if err != nil {
			return event, fmt.Errorf("failed to parse START_DATE %q: %w", startDateStr, err)
		}
	}
	event.StartDate = startDate

	// 解析结束时间
	endDateStr, _ := item["END_DATE"].(string)
	if endDateStr == "" {
		endDateStr, _ = item["end_date"].(string)
	}
	if endDateStr == "" {
		// 默认与开始时间相同
		event.EndDate = startDate
	} else {
		endDate, err := time.ParseInLocation("2006-01-02 15:04:05", endDateStr, time.Local)
		if err != nil {
			endDate, err = time.ParseInLocation("2006-01-02", endDateStr, time.Local)
			if err != nil {
				return event, fmt.Errorf("failed to parse END_DATE %q: %w", endDateStr, err)
			}
		}
		event.EndDate = endDate
	}

	// 解析其他字段
	event.EventCode = getStringField(item, "FE_CODE", "fe_code")
	event.EventName = getStringField(item, "FE_NAME", "fe_name")
	event.EventType = getStringField(item, "FE_TYPE", "fe_type")
	event.Content = getStringField(item, "CONTENT", "content")
	event.SponsorName = getStringField(item, "SPONSOR_NAME", "sponsor_name")
	event.City = getStringField(item, "CITY", "city")

	return event, nil
}

// getStringField 从 map 中获取字符串字段，按 key 优先级依次查找
func getStringField(item map[string]interface{}, keys ...string) string {
	for _, key := range keys {
		if v, ok := item[key].(string); ok {
			return v
		}
	}
	return ""
}

// PushDailyEvents 推送当天+未来3天的财经日历事件，返回格式化消息字符串
func (s *CalendarService) PushDailyEvents(ctx context.Context) (string, error) {
	now := time.Now()
	startDate := now.Format("2006-01-02")
	endDate := now.AddDate(0, 0, 3).Format("2006-01-02")

	// Fetch events
	eventsByDate, err := s.FetchEvents(ctx, startDate, endDate)
	if err != nil {
		return "", fmt.Errorf("failed to fetch calendar events: %w", err)
	}

	if len(eventsByDate) == 0 {
		return "📅 今天及未来3天暂无财经日历事件", nil
	}

	// Build formatted message
	var sb strings.Builder
	sb.WriteString("📅 **财经日历推送**\n\n")

	weekdayNames := []string{"日", "一", "二", "三", "四", "五", "六"}
	today := time.Now()

	for _, day := range eventsByDate {
		dt, _ := time.Parse("2006-01-02", day.Date)
		prefix := ""
		if dt.Equal(today) {
			prefix = "（今天）"
		} else if dt.Equal(today.AddDate(0, 0, 1)) {
			prefix = "（明天）"
		}
		weekday := weekdayNames[dt.Weekday()]

		sb.WriteString(fmt.Sprintf("━━━ %s 周%s %s ━━━\n", day.Date, weekday, prefix))

		for _, evt := range day.Events {
			st := evt.StartDate
			et := evt.EndDate

			// Determine time display
			timeStr := "全天"
			if !st.IsZero() {
				hour, min, sec := st.Clock()
				if hour > 0 || min > 0 || sec > 0 {
					timeStr = st.Format("15:04")
				}
			}

			// Cross-day indicator
			dayRange := ""
			if !st.IsZero() && !et.IsZero() {
				startDay := st.Format("2006-01-02")
				endDay := et.Format("2006-01-02")
				if startDay != endDay {
					dayRange = fmt.Sprintf("(%s~%s)", startDay, endDay)
				}
			}

			// Type emoji
			typeEmoji := "⚪"
			if evt.EventType == "经济数据" {
				typeEmoji = "🟢"
			} else if evt.EventType == "行业会议" {
				typeEmoji = "🔵"
			} else if evt.EventType == "高峰论坛" {
				typeEmoji = "🟣"
			} else if evt.EventType == "赛事活动" {
				typeEmoji = "🔴"
			}

			// City/location
			location := ""
			if evt.City != "" {
				location = " | " + evt.City
			}

			sb.WriteString(fmt.Sprintf("%s %s %s%s%s\n", typeEmoji, timeStr, evt.EventName, dayRange, location))
		}
		sb.WriteString("\n")
	}

	return sb.String(), nil
}

// expandEventDays 计算事件覆盖的日期范围中落在 [rangeStart, rangeEnd] 内的所有日期
func expandEventDays(event entity.CalendarEvent, rangeStart, rangeEnd time.Time) []time.Time {
	startDay := time.Date(event.StartDate.Year(), event.StartDate.Month(), event.StartDate.Day(), 0, 0, 0, 0, time.UTC)
	endDay := time.Date(event.EndDate.Year(), event.EndDate.Month(), event.EndDate.Day(), 0, 0, 0, 0, time.UTC)

	// 如果结束日期早于开始日期，修正为开始日期
	if endDay.Before(startDay) {
		endDay = startDay
	}

	var days []time.Time
	for d := startDay; !d.After(endDay); d = d.AddDate(0, 0, 1) {
		// 只保留落在请求范围内的日期
		if !d.Before(rangeStart) && !d.After(rangeEnd) {
			days = append(days, d)
		}
	}
	return days
}
