import type { GetDataSourceParamsType } from '@hi-ui/schema-core'
import { toValues } from '../../components/hiui-design-runtime/pro-list-page/hooks/use-fetch-list'

type SelectOption = {
  id: string
  title: string
}

type TableStatOverviewItem = {
  title: string
  value: number
}

type TableStatRow = {
  id: string
  engineerName: string
  timeRange: string
  createCount: number
  signCount: number
  completeCount: number
  rejectCount: number
  cancelCount: number
  cancelBeforeSignCount: number
  cancelAfterSignCount: number
  cancelRebuildCount: number
}

function includesText(value: string | undefined, keyword: string) {
  if (!keyword) return true
  return (value ?? '').toLowerCase().includes(keyword.toLowerCase())
}

function buildPagedResponse<T>(list: T[], params: GetDataSourceParamsType) {
  const current = params.pagination?.current ?? 1
  const pageSize = params.pagination?.pageSize ?? 20
  const start = (current - 1) * pageSize

  return {
    list: list.slice(start, start + pageSize),
    total: list.length,
    current,
    pageSize,
  }
}

const tableStatOverview: TableStatOverviewItem[] = [
  { title: '建单量', value: 1248 },
  { title: '签收量', value: 1096 },
  { title: '业务完成量', value: 972 },
  { title: '不予受理量', value: 41 },
  { title: '取消量', value: 133 },
]

const tableStatRows: TableStatRow[] = [
  {
    id: 'e-001',
    engineerName: '张晨',
    timeRange: '2026-04-01 至 2026-04-07',
    createCount: 138,
    signCount: 126,
    completeCount: 117,
    rejectCount: 3,
    cancelCount: 12,
    cancelBeforeSignCount: 5,
    cancelAfterSignCount: 4,
    cancelRebuildCount: 3,
  },
  {
    id: 'e-002',
    engineerName: '李岩',
    timeRange: '2026-04-01 至 2026-04-07',
    createCount: 122,
    signCount: 118,
    completeCount: 103,
    rejectCount: 5,
    cancelCount: 11,
    cancelBeforeSignCount: 4,
    cancelAfterSignCount: 3,
    cancelRebuildCount: 4,
  },
  {
    id: 'e-003',
    engineerName: '王硕',
    timeRange: '2026-04-01 至 2026-04-07',
    createCount: 114,
    signCount: 102,
    completeCount: 91,
    rejectCount: 2,
    cancelCount: 10,
    cancelBeforeSignCount: 3,
    cancelAfterSignCount: 4,
    cancelRebuildCount: 3,
  },
]

export const engineerOptions: SelectOption[] = [
  { id: 'e-001', title: '张晨' },
  { id: 'e-002', title: '李岩' },
  { id: 'e-003', title: '王硕' },
]

export async function getTableStatOverview() {
  return { list: tableStatOverview }
}

export function queryTableStatRows(params: GetDataSourceParamsType) {
  const { engineerId, keyword } = toValues((params.filters ?? []) as Required<GetDataSourceParamsType>['filters'])
  const normalizedKeyword = keyword != null ? String(keyword) : ''

  return tableStatRows.filter((row) => {
    const engineerMatched = !engineerId || row.id === engineerId
    const keywordMatched = !normalizedKeyword || includesText(row.engineerName, normalizedKeyword)
    return engineerMatched && keywordMatched
  })
}

export async function getTableStatList(params: GetDataSourceParamsType) {
  const list = queryTableStatRows(params)
  return buildPagedResponse(list, params)
}
