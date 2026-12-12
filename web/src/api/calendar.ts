import client from './client'
import type { CalendarEventsByDate } from '../types'

export async function fetchCalendarEvents(
  start: string,
  end: string,
  refresh = false,
): Promise<CalendarEventsByDate[]> {
  const res: { items: CalendarEventsByDate[]; total: number; refreshed?: boolean } = await client.get('/calendar/events', {
    params: { start, end, refresh: refresh ? 1 : undefined },
  })
  return res.items
}
