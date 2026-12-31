export type Rules = {
  name: string
  enabled: boolean
  days: number[]
  at: string
  weeks: number
  previous: boolean
  early: boolean
  late_days: number
  delay: number
  scope: string
  people: number[]
  departments: number[]
  exclude: number[]
  skip_admins: boolean
  format: string
  split: string
  directory: string
  folder: string
  filename: string
}
export const defaults: Rules = {
  name: '',
  enabled: true,
  days: [5],
  at: '18:00',
  weeks: 1,
  previous: false,
  early: true,
  late_days: 0,
  delay: 5,
  scope: 'all',
  people: [],
  departments: [],
  exclude: [],
  skip_admins: false,
  format: 'both',
  split: 'merged',
  directory: '',
  folder: '',
  filename: '',
}
export function toggle(ids: number[], id: number) {
  return ids.includes(id)
    ? ids.filter((i) => i !== id)
    : [...ids, id].sort((a, b) => a - b)
}

export function describeRules(r: Rules) {
  const days = r.days.map((d) => '一二三四五六日'[d - 1]).join('、')
  const period =
    r.weeks === 1
      ? r.previous
        ? '上周'
        : '本周'
      : `最近 ${r.weeks} 周（${r.previous ? '不含' : '包含'}本周）`
  const people =
    r.scope === 'all'
      ? '全员'
      : r.scope === 'department'
        ? `${r.departments.length} 个部门`
        : `指定 ${r.people.length} 人`
  const split =
    r.split === 'merged' ? '合并' : r.split === 'department' ? '按部门' : '按人'
  return [
    `每周${days} ${r.at}`,
    period,
    people,
    r.early ? '交齐提前导出' : '',
    split +
      ' · ' +
      (r.format === 'both' ? 'Excel + JSONL' : r.format.toUpperCase()),
  ]
    .filter(Boolean)
    .join(' · ')
}
