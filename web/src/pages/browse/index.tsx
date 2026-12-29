import { useEffect, useMemo, useRef, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { Button, Input, Space } from '@hi-ui/hiui'
import {
  ChevronDown,
  ChevronRight,
  Download,
  RefreshCw,
  Users,
  PanelLeft,
  Maximize2,
} from 'lucide-react'
import { ProListPageProvider } from '../../components/hiui-design-runtime/pro-list-page'
import { TreeSplitPageFrame } from '../../components/hiui-design-runtime/pro-tree-split-page'
import { PageOwnedMountBoundary } from './page-owned-mount-support'
import { api } from '../../api/client'
import {
  Empty,
  ErrorBox,
  WeekNav,
  addWeek,
  weekOf,
} from '../../components/shared'
import { useAuth } from '../../hooks/auth'
import ExportPanel from '../../components/ExportPanel'
import type { Report, Stats, User, Week } from '../../types'
import {
  displayName,
  groupByDepartment,
  sections,
  yearlyEntries,
  yearStart,
  type Entry,
  type Section,
} from './reader'
import { ReadingPane } from './ReadingPane'
import { FullscreenReader } from './FullscreenReader'
import './reader.css'

const ALL = 'all'
const groupID = (name: string) => 'department:' + name
const matched = (text: string, q: string) =>
  text.toLowerCase().includes(q.trim().toLowerCase())

function useData<T>(url: string, version: number) {
  const [state, setState] = useState<{ url: string; data?: T; error?: string }>(
    { url: '' },
  )
  useEffect(() => {
    if (!url) return
    const abort = new AbortController()
    setState({ url })
    api<T>(url, { signal: abort.signal })
      .then((data) => {
        if (!abort.signal.aborted) setState({ url, data })
      })
      .catch((e) => {
        if (!abort.signal.aborted) setState({ url, error: e.message })
      })
    return () => abort.abort()
  }, [url, version])
  return state.url === url ? state : { url }
}

export function TableStatPage() {
  const isAdmin = useAuth().user.role === 'admin'
  const [params, setParams] = useSearchParams()
  const [version, setVersion] = useState(0)
  const [selected, setSelected] = useState<number[]>([])
  const [exportOpen, setExportOpen] = useState(false)
  const [fullscreen, setFullscreen] = useState(false)
  const [toggles, setToggles] = useState<Map<string, boolean>>(new Map())
  const [active, setActive] = useState('')
  const [focus, setFocus] = useState('')
  const [showDirectory, setShowDirectory] = useState(false)
  const nav = useRef<HTMLDivElement>(null)
  const personal = params.get('view') === 'person'
  const sectionValue = params.get('section') || 'both'
  const section: Section = Object.hasOwn(sections, sectionValue)
    ? (sectionValue as Section)
    : 'both'
  const query = params.get('q') || ''
  const keyword = params.get('text') || ''
  const scope = params.get('dept') || ALL
  const status = params.get('status') || 'all'
  function update(values: Record<string, string | number>, replace = false) {
    setParams(
      (p) => {
        const n = new URLSearchParams(p)
        for (const [key, value] of Object.entries(values)) {
          if (value === '') n.delete(key)
          else n.set(key, String(value))
        }
        return n
      },
      { replace },
    )
  }
  const clock = useData<Week>('/weeks/current', version)
  const directory = useData<User[]>('/browse/users', version)
  const current = clock.data
  const users = directory.data
  const raw = params.get('week') || ''
  const start =
    current &&
    /^\d{4}-\d{2}-\d{2}$/.test(raw) &&
    new Date(raw + 'T12:00:00Z').getUTCDay() === 1 &&
    raw <= current.start
      ? raw
      : current?.start || ''
  const person =
    users?.find((u) => u.id === Number(params.get('person'))) || users?.[0]
  const yearParam = Number(params.get('year'))
  const year =
    Number.isInteger(yearParam) &&
    yearParam >= 1970 &&
    yearParam <= (current?.year || 0)
      ? yearParam
      : current?.year || 1970
  const stats = useData<Stats>(
    !personal && start ? '/browse/reports/statistics?start=' + start : '',
    version,
  )
  const prev = start ? addWeek(start, -1) : ''
  const previous = useData<Report[]>(
    !personal && section === 'compare' && prev
      ? '/browse/reports?start=' + prev + '&end=' + prev
      : '',
    version,
  )
  const history = useData<Report[]>(
    personal && person && current
      ? '/browse/reports?user_ids=' +
          person.id +
          '&start=' +
          addWeek(yearStart(year), -1) +
          '&end=' +
          addWeek(yearStart(year + 1), -1)
      : '',
    version,
  )
  const error =
    clock.error ||
    directory.error ||
    stats.error ||
    history.error ||
    previous.error ||
    ''
  const loading =
    !users ||
    !current ||
    (personal
      ? !history.data
      : !stats.data || (section === 'compare' && !previous.data))
  const entries = useMemo<Entry[]>(() => {
    if (personal)
      return person && current && history.data
        ? yearlyEntries(person, year, current.start, history.data)
        : []
    if (!stats.data) return []
    const reports = new Map(stats.data.reports.map((r) => [r.user_id, r]))
    const last = new Map(previous.data?.map((r) => [r.user_id, r]))
    return stats.data.users.map((user) => ({
      user,
      start,
      report: reports.get(user.id),
      previous: last.get(user.id),
    }))
  }, [
    personal,
    person,
    current,
    history.data,
    year,
    stats.data,
    start,
    previous.data,
  ])
  const groups = useMemo(() => {
    const base: Entry[] = personal
      ? (users || []).map((user) => ({ user, start }))
      : entries
    return groupByDepartment(
      base.filter((e) =>
        matched(
          displayName(e) +
            ' ' +
            e.user.username +
            ' ' +
            (e.report?.department ?? e.user.department),
          query,
        ),
      ),
    )
  }, [personal, users, start, entries, query])
  const visible = useMemo(() => {
    const filtered = personal
      ? [{ name: (person?.name || '') + ' · ' + year + ' 年', entries }]
      : groups.filter((g) => scope === ALL || groupID(g.name) === scope)
    return filtered
      .map((g) => ({
        ...g,
        total: g.entries.length,
        submitted: g.entries.filter((e) => e.report).length,
        entries: g.entries.filter(
          (e) =>
            (status === 'missing'
              ? !e.report
              : status !== 'submitted' || !!e.report) &&
            (!keyword ||
              (!!e.report &&
                matched(
                  e.report.progress + ' ' + e.report.next_plan,
                  keyword,
                ))),
        ),
      }))
      .filter((g) => g.entries.length > 0)
  }, [groups, personal, person, year, entries, scope, status, keyword])
  const scoped = personal
    ? entries
    : groups
        .filter((g) => scope === ALL || groupID(g.name) === scope)
        .flatMap((g) => g.entries)
  const submitted = scoped.filter((e) => e.report).length
  const ids = visible.flatMap((g) => g.entries.map((e) => e.user.id))
  const allSelected = ids.length > 0 && ids.every((id) => selected.includes(id))
  const exportIDs =
    personal && person
      ? [person.id]
      : selected.length
        ? selected
        : scope !== ALL || query || keyword || status !== 'all'
          ? ids
          : []
  function openHistory(id: number) {
    update({ view: 'person', person: id, year: weekOf(start).year, status: '' })
    setShowDirectory(false)
    setFocus('')
  }
  function chooseDepartment(name: string) {
    setToggles(new Map())
    update({ dept: groupID(name), status: '' })
    setShowDirectory(false)
    setFocus('')
  }
  function jump(e: Entry) {
    if (personal) {
      update({ person: e.user.id, status: '' })
      setShowDirectory(false)
      return
    }
    const key = String(e.user.id)
    const target = groupID(e.report?.department ?? e.user.department)
    if (scope !== ALL && scope !== target) update({ dept: target, status: '' })
    else if (status === 'missing') update({ status: '' })
    setFocus(key)
    setShowDirectory(false)
    requestAnimationFrame(() => {
      const el = document.querySelector<HTMLElement>(
        '.wr-feed [data-entry="' + key + '"]',
      )
      if (el) el.scrollIntoView({ block: 'start' })
    })
  }
  useEffect(() => {
    const root = nav.current
    const row = root?.querySelector<HTMLElement>('[aria-current="true"]')
    if (!root || !row) return
    const box = root.getBoundingClientRect(),
      item = row.getBoundingClientRect()
    if (item.top < box.top || item.bottom > box.bottom)
      root.scrollTop += item.top - box.top - box.height / 2
  }, [active, person, personal])
  const left = (
    <div className="wr-directory">
      <div className="wr-search">
        <Input
          aria-label="搜索人员或部门"
          placeholder="搜索人员或部门"
          clearable
          value={query}
          onChange={(_, q) => {
            setToggles(new Map())
            update({ q, dept: '' }, true)
            setFocus('')
          }}
        />
        <Input
          aria-label="搜索周报正文"
          placeholder="搜索进展或计划"
          clearable
          value={keyword}
          onChange={(_, text) => update({ text }, true)}
        />
      </div>
      <div className="wr-tree" ref={nav}>
        {!personal && (
          <button
            className={'wr-all ' + (scope === ALL ? 'chosen' : '')}
            onClick={() => {
              setToggles(new Map())
              update({ dept: '', status: '' })
              setShowDirectory(false)
            }}
          >
            <Users size={16} />
            全部部门
            <span>{groups.reduce((n, g) => n + g.entries.length, 0)}</span>
          </button>
        )}
        {!groups.length && !loading && <Empty>暂无匹配人员</Empty>}
        {groups.map((g) => {
          const isCurrent = g.entries.some(e=>personal?e.user.id===person?.id:String(e.user.id)===active)
          const closed = toggles.get(g.name) ?? (!query && !isCurrent && (personal || scope!==groupID(g.name)))
          return (
            <div key={g.name}>
              <div
                className={
                  'wr-branch ' +
                  (!personal && scope === groupID(g.name) ? 'chosen' : '')
                }
              >
                <button
                  aria-expanded={!closed}
                  aria-label={
                    (closed ? '展开' : '收起') + (g.name || '未分配部门')
                  }
                  onClick={() =>
                    setToggles((old) => new Map(old).set(g.name, !closed))
                  }
                >
                  {closed ? (
                    <ChevronRight size={15} />
                  ) : (
                    <ChevronDown size={15} />
                  )}
                </button>
                <button
                  onClick={() =>
                    personal
                      ? update({ person: g.entries[0].user.id })
                      : chooseDepartment(g.name)
                  }
                >
                  <strong>{g.name || '未分配部门'}</strong>
                  <small>
                    {!personal &&
                      g.entries.filter((e) => e.report).length + '/'}
                    {g.entries.length}
                  </small>
                </button>
              </div>
              {!closed &&
                g.entries.map((e) => (
                  <div className="wr-leaf" key={e.user.id}>
                    {isAdmin && !personal && (
                      <input
                        type="checkbox"
                        aria-label={'选择' + displayName(e)}
                        checked={selected.includes(e.user.id)}
                        onChange={() =>
                          setSelected((old) =>
                            old.includes(e.user.id)
                              ? old.filter((id) => id !== e.user.id)
                              : [...old, e.user.id],
                          )
                        }
                      />
                    )}
                    <button
                      aria-current={
                        personal
                          ? person?.id === e.user.id
                          : active === String(e.user.id)
                      }
                      title={'@' + e.user.username}
                      onClick={() =>
                        e.report || personal ? jump(e) : openHistory(e.user.id)
                      }
                    >
                      {displayName(e)}
                      {!personal &&
                        (e.report ? (
                          <i aria-label="已提交" />
                        ) : (
                          <small>未交</small>
                        ))}
                    </button>
                  </div>
                ))}
            </div>
          )
        })}
      </div>
      {isAdmin && !personal && (
        <div className="wr-select">
          <label>
            <input
              type="checkbox"
              checked={allSelected}
              disabled={!ids.length}
              onChange={() =>
                setSelected((old) =>
                  allSelected
                    ? old.filter((id) => !ids.includes(id))
                    : [...new Set([...old, ...ids])],
                )
              }
            />
            全选当前范围
          </label>
          {selected.length > 0 && (
            <Button appearance="link" onClick={() => setSelected([])}>
              清空 ({selected.length})
            </Button>
          )}
        </div>
      )}
    </div>
  )
  const right = (
    <div className="wr-reader">
      <div className="wr-controls">
        <div className="wr-line">
          <button className="wr-mobile" onClick={() => setShowDirectory(true)}>
            <PanelLeft size={16} />
            目录
          </button>
          <div className="segmented">
            <button
              className={!personal ? 'active' : ''}
              onClick={() => {
                setFocus('')
                update({ view: '', status: '' })
              }}
            >
              按周阅读
            </button>
            <button
              className={personal ? 'active' : ''}
              onClick={() => {
                if (!personal && person)
                  openHistory(Number(active) || person.id)
              }}
            >
              按人阅读
            </button>
          </div>
          {current &&
            (personal ? (
              <div className="person-select">
                <strong>{person?.name}</strong>
                <select
                  aria-label="浏览年度"
                  value={year}
                  onChange={(e) => update({ year: e.target.value })}
                >
                  {Array.from(
                    { length: current.year - 1969 },
                    (_, i) => current.year - i,
                  ).map((y) => (
                    <option key={y} value={y}>
                      {y} 年
                    </option>
                  ))}
                </select>
              </div>
            ) : (
              <WeekNav
                start={start}
                current={current.start}
                onChange={(week) => {
                  update({ week })
                  setFocus('')
                }}
              />
            ))}
        </div>
        <div className="wr-line">
          <div className="wr-stats">
            {[
              ['all', personal ? '全部周次' : '全部人员', scoped.length],
              ['submitted', '已提交', submitted],
              ['missing', '未提交', scoped.length - submitted],
            ].map(([key, label, n]) => (
              <button
                key={key}
                aria-pressed={status === key}
                onClick={() => update({ status: key })}
              >
                {label} <b>{loading ? '—' : n}</b>
              </button>
            ))}
          </div>
          <div className="segmented">
            {Object.entries(sections).map(([key, label]) => (
              <button
                key={key}
                className={section === key ? 'active' : ''}
                onClick={() => {
                  setFocus(active)
                  update({ section: key })
                }}
              >
                {label}
              </button>
            ))}
          </div>
        </div>
      </div>
      {error ? (
        <ErrorBox error={error} retry={() => setVersion((v) => v + 1)} />
      ) : loading ? (
        <div className="page-loading">正在加载周报…</div>
      ) : (
        <ReadingPane
          personal={personal}
          section={section}
          groups={visible}
          onActive={setActive}
          focus={focus}
          history={openHistory}
        />
      )}
    </div>
  )
  return (
    <PageOwnedMountBoundary
      className={'wr-browser ' + (showDirectory ? 'directory-open' : '')}
      suppressSharedHeader={false}
    >
      <ProListPageProvider>
        <TreeSplitPageFrame
          title="周报浏览"
          queryFields={[]}
          tableFields={[]}
          searchPlaceholder=""
          leftPane={left}
          rightPane={fullscreen ? null : right}
          defaultLeftWidth={238}
          minLeftWidth={200}
          maxLeftWidth={360}
          storageKey="weekly-directory-width"
          extra={
            <Space>
              <Button data-fullscreen-trigger disabled={!!error || loading} onClick={() => {
                setShowDirectory(false)
                setFocus(active)
                setFullscreen(true)
              }}>
                <Maximize2 size={15} />全屏阅读
              </Button>
              <Button
                aria-label="刷新周报"
                onClick={() => setVersion((v) => v + 1)}
              >
                <RefreshCw size={15} />
              </Button>
              {isAdmin && <Button
                type="primary"
                disabled={
                  !!error ||
                  loading ||
                  (!personal && !selected.length && !ids.length)
                }
                onClick={() => setExportOpen(true)}
              >
                <Download size={15} />
                {!personal && selected.length
                  ? '导出选中 ' + selected.length + ' 人'
                  : '导出数据'}
              </Button>}
            </Space>
          }
        >
          {fullscreen && (
            <FullscreenReader onClose={() => {
              setFocus(active)
              setFullscreen(false)
              requestAnimationFrame(() => {
                document.querySelector<HTMLButtonElement>('[data-fullscreen-trigger]')?.focus()
              })
            }}>
              {right}
            </FullscreenReader>
          )}
          {showDirectory && (
            <button
              className="wr-mask"
              aria-label="关闭目录"
              onClick={() => setShowDirectory(false)}
            />
          )}
          {isAdmin && start && users && exportOpen && (
            <ExportPanel
              open
              onClose={() => setExportOpen(false)}
              users={users}
              selected={exportIDs}
              start={start}
              initialYear={personal ? year : undefined}
              preferWeek={!personal}
            />
          )}
        </TreeSplitPageFrame>
      </ProListPageProvider>
    </PageOwnedMountBoundary>
  )
}
export default TableStatPage
