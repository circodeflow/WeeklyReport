import type { Report, User } from '../../types'
import { addWeek, weekOf } from '../../components/shared'

export type Entry = {
  user: User
  report?: Report
  previous?: Report
  start: string
}
export type Group = { name: string; entries: Entry[] }
export const sections = {
  both: '全部内容',
  progress: '仅看进展',
  plan: '仅看计划',
  compare: '跨周对照',
}
export type Section = keyof typeof sections
export const departmentOf = (entry: Entry) =>
  entry.report?.department ?? entry.user.department
export const displayName = (entry: Entry) =>
  entry.report?.name ?? entry.user.name
export function groupByDepartment(entries: Entry[]) {
  const groups = new Map<string, Entry[]>()
  for (const entry of entries) {
    const name = departmentOf(entry)
    if (!groups.has(name)) groups.set(name, [])
    groups.get(name)!.push(entry)
  }
  return Array.from(groups, ([name, entries]) => ({ name, entries })).sort(
    (a, b) =>
      a.name && b.name
        ? a.name.localeCompare(b.name, 'zh-CN')
        : Number(!a.name) - Number(!b.name),
  )
}

export function yearStart(year: number) {
  const d = new Date(Date.UTC(year, 0, 4))
  d.setUTCDate(4 - ((d.getUTCDay() + 6) % 7))
  return d.toISOString().slice(0, 10)
}

export function yearlyEntries(
  user: User,
  year: number,
  current: string,
  reports: Report[],
) {
  const byDate = new Map(reports.map((r) => [r.week_start, r]))
  const entries: Entry[] = []
  const next = yearStart(year + 1)
  for (
    let start = yearStart(year);
    start < next && start <= current;
    start = addWeek(start, 1)
  ) {
    const report = byDate.get(start)
    if (
      !report &&
      new Date(user.created_at) >=
        new Date(addWeek(start, 1) + 'T00:00:00+08:00')
    )
      continue
    entries.unshift({
      user,
      start,
      report,
      previous: byDate.get(addWeek(start, -1)),
    })
  }
  return entries
}

export function weekLabel(start: string) {
  const w = weekOf(start)
  return '第 ' + w.week + ' 周 · ' + start.slice(5) + ' 至 ' + w.end.slice(5)
}
