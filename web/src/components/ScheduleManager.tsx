import { defaults, toggle, describeRules, type Rules } from './scheduleRules'
import { useEffect, useState } from 'react'
import { Button, Drawer, Modal } from '@hi-ui/hiui'
import { Plus } from 'lucide-react'
import { api, post } from '../api/client'
import { Empty, ErrorBox, Notice, weekOf } from './shared'
import type { Job, User } from '../types'
import './schedules.css'

const base = '/admin/export-schedules'
const weekdays = Array.from('一二三四五六日')
type Item = { id: number; name: string }
type Preview = {
  next: string
  start: string
  end: string
  expected: number
  count: number
  missing: string[]
  path: string
  files: string[]
}
type Plan = {
  id: number
  rules: Rules
  preview: Preview
  last?: Job
  error?: string
}
const status: Record<string, string> = {
  completed: '已完成',
  running: '导出中',
  failed: '失败',
  queued: '排队中',
  skipped: '已跳过',
}
const source: Record<string, string> = {
  manual: '立即执行',
  early: '提前交齐',
  late: '补交更新',
  timed: '定时执行',
}
const date = (v: string) =>
  new Date(v).toLocaleString('zh-CN', {
    timeZone: 'Asia/Shanghai',
    hour12: false,
  })
function Editor({
  users,
  plan,
  close,
  saved,
}: {
  users: User[]
  plan: Pick<Plan, 'id' | 'rules'>
  close: () => void
  saved: () => void
}) {
  const [r, set] = useState({
    ...plan.rules,
    exclude: plan.rules.exclude ?? [],
    people: plan.rules.people ?? [],
    departments: plan.rules.departments ?? [],
  })
  const [range, setRange] = useState(r.weeks !== 1)
  const [late, setLate] = useState(r.late_days > 0)
  const [departments, setDepartments] = useState<Item[]>([])
  const [preview, show] = useState<Preview>()
  const [error, fail] = useState('')
  const [busy, wait] = useState(false)
  const change = (patch: Partial<Rules>) => {
    set({ ...r, ...patch })
    show(undefined)
    fail('')
  }
  useEffect(() => {
    api<Item[]>('/departments')
      .then(setDepartments)
      .catch((e) => fail(e.message))
  }, [])
  useEffect(() => {
    let active = true
    const timer = setTimeout(
      () =>
        post<Preview>(base + '/preview', { ...r, name: r.name || '计划名称' })
          .then((p) => {
            if (active) show(p)
          })
          .catch((e) => {
            if (active) fail(e.message)
          }),
      350,
    )
    return () => {
      active = false
      clearTimeout(timer)
    }
  }, [r])
  async function save() {
    if (range && r.weeks < 2) {
      fail('最近 N 周至少选择 2 周')
      return
    }
    if (late && r.late_days < 1) {
      fail('监听天数至少为 1 天')
      return
    }
    wait(true)
    try {
      await api(base + (plan.id ? '/' + plan.id : ''), {
        method: plan.id ? 'PUT' : 'POST',
        body: JSON.stringify(r),
      })
      saved()
    } catch (e) {
      fail((e as Error).message)
    } finally {
      wait(false)
    }
  }
  function checklist(key: 'departments' | 'people' | 'exclude', items: Item[]) {
    return (
      <div className="people-checklist">
        {!items.length && <small>暂无可选项</small>}
        {items.map((i) => (
          <label key={i.id}>
            <input
              type="checkbox"
              checked={r[key].includes(i.id)}
              onChange={() => change({ [key]: toggle(r[key], i.id) })}
            />
            {i.name}
            {'username' in i && <small>{String(i.username)}</small>}
          </label>
        ))}
      </div>
    )
  }
  function field(
    key: 'name' | 'directory' | 'folder' | 'filename',
    title: string,
    placeholder: string,
  ) {
    return (
      <label className="field">
        {title}
        <input
          value={r[key]}
          placeholder={placeholder}
          onChange={(e) => change({ [key]: e.target.value })}
        />
      </label>
    )
  }
  return (
    <Drawer
      title={plan.id ? '编辑导出计划' : '新建导出计划'}
      width={660}
      visible
      onClose={close}
      footer={
        <div className="export-footer">
          <Button onClick={close}>取消</Button>
          <Button type="primary" loading={busy} onClick={save}>
            保存计划
          </Button>
        </div>
      }
    >
      <div className="schedule-form export-panel">
        {field('name', '计划名称', '例如 研发部每周归档')}
        <label>
          <input
            type="checkbox"
            checked={r.enabled}
            onChange={() => change({ enabled: !r.enabled })}
          />{' '}
          启用计划
        </label>
        <h3>执行规则</h3>
        <div className="schedule-actions">
          {weekdays.map((d, i) => (
            <button
              key={d}
              type="button"
              aria-pressed={r.days.includes(i + 1)}
              onClick={() => change({ days: toggle(r.days, i + 1) })}
            >
              周{d}
            </button>
          ))}
        </div>
        <div className="two-fields">
          <label className="field">
            执行时间（北京时间）
            <input
              type="time"
              value={r.at}
              onChange={(e) => change({ at: e.target.value })}
            />
          </label>
          <label className="field">
            导出周期
            <select
              value={range ? 'range' : r.previous ? 'previous' : 'current'}
              onChange={(e) => {
                setRange(e.target.value === 'range')
                change({
                  weeks: e.target.value === 'range' ? 4 : 1,
                  previous: e.target.value === 'previous',
                  early: e.target.value !== 'range',
                })
              }}
            >
              <option value="current">本周</option>
              <option value="previous">上周</option>
              <option value="range">最近 N 周</option>
            </select>
          </label>
        </div>
        {!range ? (
          <label>
            <input
              type="checkbox"
              checked={r.early}
              onChange={() => change({ early: !r.early })}
            />{' '}
            全员交齐后提前导出，到点不重复执行
            {r.days.length > 1 ? '（仅提前每周首次执行）' : ''}
          </label>
        ) : (
          <div className="two-fields">
            <label className="field">
              周数（2–104）
              <input
                type="number"
                min={2}
                max={104}
                value={r.weeks || ''}
                onChange={(e) => change({ weeks: +e.target.value })}
              />
            </label>
            <label>
              <input
                type="checkbox"
                checked={!r.previous}
                onChange={() => change({ previous: !r.previous })}
              />{' '}
              包含本周
            </label>
          </div>
        )}
        <p className="muted">到点导出已提交的周报，无数据时跳过。</p>
        <h3>人员范围</h3>
        <label className="field">
          应交及导出人员
          <select
            value={r.scope}
            onChange={(e) => change({ scope: e.target.value })}
          >
            <option value="all">全员</option>
            <option value="department">按账号所属部门</option>
            <option value="people">指定人员</option>
          </select>
        </label>
        {r.scope === 'department' && checklist('departments', departments)}
        {r.scope === 'people' && checklist('people', users)}
        <label>
          <input
            type="checkbox"
            checked={r.skip_admins}
            onChange={() => change({ skip_admins: !r.skip_admins })}
          />{' '}
          排除管理员
        </label>
        <details>
          <summary>排除指定人员（{r.exclude.length}）</summary>
          {checklist('exclude', users)}
        </details>
        <h3>文件与存储</h3>
        <div className="two-fields">
          <label className="field">
            文件格式
            <select
              value={r.format}
              onChange={(e) => change({ format: e.target.value })}
            >
              <option value="both">Excel + JSONL</option>
              <option value="xlsx">Excel</option>
              <option value="jsonl">JSONL</option>
            </select>
          </label>
          <label className="field">
            拆分方式
            <select
              value={r.split}
              onChange={(e) => change({ split: e.target.value })}
            >
              <option value="merged">合并导出</option>
              <option value="department">按账号部门拆分</option>
              <option value="person">按人拆分</option>
            </select>
          </label>
        </div>
        {field('directory', 'NAS 子目录', '例如 {year}/{weekly}')}
        {field('folder', '批次文件夹', '留空继承全局设置')}
        {field('filename', '文件名（自动添加扩展名）', '留空继承全局设置')}
        <div className="placeholder-help">
          {'task user department year week weekly start end date time count version'
            .split(' ')
            .map((k) => (
              <code key={k}>{'{' + k + '}'}</code>
            ))}
        </div>
        <h3>补交更新</h3>
        <label>
          <input
            type="checkbox"
            checked={late}
            onChange={() => {
              setLate(!late)
              change({ late_days: late ? 0 : 7 })
            }}
          />{' '}
          补交后生成新版，保留原批次
        </label>
        {late && (
          <div className="two-fields">
            <label className="field">
              监听天数（1–90）
              <input
                type="number"
                min={1}
                max={90}
                value={r.late_days || ''}
                onChange={(e) => change({ late_days: +e.target.value })}
              />
            </label>
            <label className="field">
              合并等待（分钟）
              <input
                type="number"
                min={0}
                max={1440}
                value={r.delay}
                onChange={(e) => change({ delay: +e.target.value })}
              />
            </label>
          </div>
        )}
        <ErrorBox error={error} />
        {preview && (
          <div className="preview-card">
            <strong>下次计划 · {date(preview.next)}</strong>
            <p>
              {preview.start} 至 {weekOf(preview.end).end}　已交 {preview.count}{' '}
              / {preview.expected} 份
            </p>
            {preview.missing.length > 0 && (
              <details>
                <summary>查看未交名单</summary>
                {preview.missing.join('、')}
              </details>
            )}
            <code>{preview.path || '当前范围没有人员'}</code>
            {preview.files?.slice(0, 5).map((f) => (
              <code key={f}>{f}</code>
            ))}
          </div>
        )}
      </div>
    </Drawer>
  )
}
export function ScheduleManager({ users }: { users: User[] }) {
  const [plans, list] = useState<Plan[]>([])
  const [edit, open] = useState<Pick<Plan, 'rules' | 'id'>>()
  const [history, view] = useState<Plan>()
  const [jobs, records] = useState<Job[]>([])
  const [filter, select] = useState('')
  const [day, setDay] = useState('')
  const [remove, confirm] = useState<Plan>()
  const [error, fail] = useState('')
  const [notice, tell] = useState('')
  const [busy, wait] = useState(false)
  const [revision, refresh] = useState(0)
  useEffect(() => {
    let live = true
    const load = () => {
      api<Plan[]>(base)
        .then((v) => {
          if (live) list(v)
        })
        .catch((e) => {
          if (live) fail(e.message)
        })
      if (history)
        api<Job[]>(
          base + '/' + history.id + '/history?status=' + filter + '&day=' + day,
        )
          .then((v) => {
            if (live) records(v)
          })
          .catch((e) => {
            if (live) fail(e.message)
          })
    }
    load()
    const timer = setInterval(load, history ? 3000 : 15000)
    return () => {
      live = false
      clearInterval(timer)
    }
  }, [history, filter, day, revision])
  function done(message: string) {
    open(undefined)
    confirm(undefined)
    fail('')
    tell(message)
    refresh((i) => i + 1)
  }
  async function act(p: Plan, action: string) {
    wait(true)
    fail('')
    tell('')
    try {
      await api(
        base + '/' + p.id + (action.startsWith('/') ? action : ''),
        action === 'toggle'
          ? {
              method: 'PUT',
              body: JSON.stringify({ ...p.rules, enabled: !p.rules.enabled }),
            }
          : { method: action === 'delete' ? 'DELETE' : 'POST' },
      )
      done(
        action === 'delete'
          ? '计划已删除'
          : action === 'toggle'
            ? '计划状态已更新'
            : '已提交执行，请查看执行记录',
      )
    } catch (e) {
      fail((e as Error).message)
    } finally {
      wait(false)
    }
  }
  return (
    <div className="settings-section schedules">
      <div className="settings-intro">
        <p>按北京时间自动保存到 NAS。关闭浏览器后计划仍会运行。</p>
        <Button type="primary" onClick={() => open({ id: 0, rules: defaults })}>
          <Plus size={15} />
          新建计划
        </Button>
      </div>
      {!history && <ErrorBox error={error} />}
      {notice && <Notice>{notice}</Notice>}
      {!plans.length && <Empty>暂无自动导出计划</Empty>}
      {plans.map((p) => {
        const r = p.rules
        return (
          <section className="job-card" key={p.id}>
            <div className="job-title">
              <strong>{r.name}</strong>
              <span className={'pill ' + (r.enabled ? 'success' : 'neutral')}>
                {r.enabled ? '已启用' : '已暂停'}
              </span>
            </div>
            <p>{describeRules(r)}</p>
            <p className="muted">
              {r.enabled ? '下次定时 ' + date(p.preview.next) + '　' : ''}已交{' '}
              {p.preview.count} / {p.preview.expected} 份　最近执行{' '}
              {p.last ? status[p.last.status] : '暂无'}
            </p>
            {p.preview.missing?.length > 0 && (
              <details>
                <summary>未交明细（{p.preview.missing.length}）</summary>
                {p.preview.missing.join('、')}
              </details>
            )}
            <ErrorBox error={p.error || ''} />
            <div className="schedule-actions">
              <Button size="sm" disabled={busy} onClick={() => act(p, '/run')}>
                立即执行
              </Button>
              <Button
                size="sm"
                onClick={() => {
                  records([])
                  select('')
                  setDay('')
                  view(p)
                }}
              >
                执行记录
              </Button>
              <Button size="sm" onClick={() => open(p)}>
                编辑
              </Button>
              <Button
                size="sm"
                onClick={() =>
                  open({
                    id: 0,
                    rules: { ...r, name: r.name + ' 副本', enabled: false },
                  })
                }
              >
                复制
              </Button>
              <Button
                size="sm"
                disabled={busy}
                onClick={() => act(p, 'toggle')}
              >
                {r.enabled ? '暂停' : '启用'}
              </Button>
              <Button size="sm" appearance="link" onClick={() => confirm(p)}>
                删除
              </Button>
            </div>
          </section>
        )
      })}
      {edit && (
        <Editor
          users={users}
          plan={edit}
          close={() => open(undefined)}
          saved={() => done('导出计划已保存')}
        />
      )}
      {history && (
        <Drawer
          visible
          title={history.rules.name + ' · 执行记录'}
          width={580}
          onClose={() => view(undefined)}
        >
          <ErrorBox error={error} />
          <label className="field">
            最近 100 条记录
            <select value={filter} onChange={(e) => select(e.target.value)}>
              <option value="">全部状态</option>
              {Object.entries(status).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </select>
          </label>
          <label className="field">
            执行日期（北京时间）
            <input
              type="date"
              value={day}
              onChange={(e) => setDay(e.target.value)}
            />
          </label>
          {!jobs.length && <Empty>暂无记录</Empty>}
          {jobs.map((j) => (
            <div className="job-card" key={j.id}>
              <div className="job-title">
                <strong>
                  {source[j.trigger]} · {j.count} 份 · V{j.version}
                </strong>
                <span>{status[j.status]}</span>
              </div>
              <p className="muted">
                {date(j.created_at)} ·{' '}
                {['completed', 'failed'].includes(j.status) &&
                  '耗时 ' +
                    Math.max(
                      0,
                      (Date.parse(j.updated_at) - Date.parse(j.created_at)) /
                        1000,
                    ).toFixed(1) +
                    ' 秒 · '}
                重试 {j.attempt} 次
              </p>
              <code>{j.path}</code>
              <p>{j.error}</p>
              {j.status === 'failed' && (
                <Button
                  disabled={busy}
                  onClick={() => act(history, '/retry/' + j.id)}
                >
                  重试
                </Button>
              )}
            </div>
          ))}
        </Drawer>
      )}
      <Modal
        visible={!!remove}
        title="删除导出计划"
        onCancel={() => confirm(undefined)}
        onConfirm={() => remove && act(remove, 'delete')}
        confirmLoading={busy}
        confirmText="删除"
      >
        确定删除「{remove?.rules.name}」？已导出的文件会保留。
      </Modal>
    </div>
  )
}
