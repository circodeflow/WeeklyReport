import { useEffect, useState } from 'react'
import { Button, Modal } from '@hi-ui/hiui'
import { api, post } from '../api/client'
import { ErrorBox, Notice } from './shared'
import type { Week } from '../types'
import './report-template.css'

const types = {
  text: '文本',
  file: '文件地址或编号',
  date: '日期',
  select: '下拉选择',
}
type Column = {
  name: string
  type: keyof typeof types
  required: boolean
  options?: string[]
}
const modes = {
  table: '表格填写',
  markdown: '自由填写（Markdown）',
  inherit: '跟随全公司',
}
export type Template = {
  id: number
  department_id: number
  start: string
  mode: keyof typeof modes
  progress: Column[]
  plan: Column[]
}
const column = (
  name: string,
  required = false,
  type: Column['type'] = 'text',
  options?: string[],
): Column => ({ name, type, required, options })
const defaults = {
  progress: [
    column('项目编号'),
    column('工作内容', true),
    column('结论'),
    column('文件地址', false, 'file'),
    column('完成情况', true, 'select', ['已经完成', '正在进行', '暂缓']),
  ],
  plan: [
    column('项目编号'),
    column('工作内容', true),
    column('预期目标'),
    column('预计完成时间', false, 'date'),
    column('备注'),
  ],
}
const fields = ['progress', 'plan'] as const
const labels = { progress: '本周工作总结', plan: '下周工作预计' }
function Columns({
  cols,
  change,
}: {
  cols: Column[]
  change: (v: Column[]) => void
}) {
  function move(i: number, j: number) {
    const a = [...cols]
    a.splice(j, 0, ...a.splice(i, 1))
    change(a)
  }
  return (
    <>
      {cols.map((c, i) => {
        const update = (patch: Partial<Column>) =>
          change(cols.map((v, j) => (i === j ? { ...v, ...patch } : v)))
        return (
          <div className="rt-line" key={i}>
            <input
              aria-label={'列名' + (i + 1)}
              placeholder="列名"
              value={c.name}
              onChange={(e) => update({ name: e.target.value })}
            />
            <select
              aria-label="字段类型"
              value={c.type}
              onChange={(e) =>
                update({ type: e.target.value as Column['type'] })
              }
            >
              {Object.entries(types).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </select>
            <label>
              <input
                type="checkbox"
                checked={c.required}
                onChange={(e) => update({ required: e.target.checked })}
              />{' '}
              必填
            </label>
            <Button disabled={!i} onClick={() => move(i, i - 1)}>
              上移
            </Button>
            <Button
              disabled={i === cols.length - 1}
              onClick={() => move(i, i + 1)}
            >
              下移
            </Button>
            <Button
              appearance="link"
              disabled={cols.length === 1}
              onClick={() => change(cols.filter((_, j) => j !== i))}
            >
              删除
            </Button>
            {c.type === 'select' && (
              <input
                className="rt-options"
                aria-label="选项"
                placeholder="用逗号分隔各选项"
                value={c.options?.join('，') || ''}
                onChange={(e) =>
                  update({ options: e.target.value.split(/[,，]/) })
                }
              />
            )}
          </div>
        )
      })}
      <Button
        disabled={cols.length >= 20}
        onClick={() => change([...cols, column('')])}
      >
        ＋ 添加列
      </Button>
    </>
  )
}

export function TemplateManager() {
  const [list, setList] = useState<Template[]>([])
  const [deps, setDeps] = useState<{ id: number; name: string }[]>([])
  const [form, set] = useState<Template>({
    id: 0,
    start: '',
    department_id: 0,
    mode: 'table',
    ...defaults,
  })
  const [error, fail] = useState(''),
    [notice, notify] = useState(''),
    [busy, wait] = useState(false),
    [confirm, ask] = useState(false)
  useEffect(() => {
    Promise.all([
      api<Template[]>('/admin/report-templates'),
      api<typeof deps>('/departments'),
      api<Week>('/weeks/current'),
    ])
      .then(([l, d, w]) => {
        setList(l)
        setDeps(d)
        set((f) => ({ ...f, start: w.start }))
      })
      .catch((e) => fail(e.message))
  }, [])
  const scope = (id: number) =>
    id ? deps.find((d) => d.id === id)?.name || '已删除部门' : '全公司'
  function edit(p: Partial<Template>) {
    notify('')
    fail('')
    set({ ...form, ...p })
  }
  async function publish() {
    wait(true)
    fail('')
    notify('')
    try {
      const t = await post<Template>('/admin/report-templates', form)
      setList(
        [t, ...list].sort(
          (a, b) => b.start.localeCompare(a.start) || b.id - a.id,
        ),
      )
      notify(
        '已下发至' + scope(t.department_id) + '，自 ' + t.start + ' 起生效',
      )
    } catch (e) {
      fail((e as Error).message)
    } finally {
      wait(false)
      ask(false)
    }
  }
  return (
    <div className="rt">
      <p className="muted">
        部门模板优先于全公司模板。按账号所属部门和周报周次匹配，已提交的周报保持原样。
      </p>
      <div className="rt-line">
        <label>
          下发范围{' '}
          <select
            value={form.department_id}
            onChange={(e) =>
              edit({
                department_id: +e.target.value,
                mode:
                  !+e.target.value && form.mode === 'inherit'
                    ? 'table'
                    : form.mode,
              })
            }
          >
            <option value={0}>全公司</option>
            {deps.map((d) => (
              <option key={d.id} value={d.id}>
                {d.name}
              </option>
            ))}
          </select>
        </label>
        <label>
          生效周一{' '}
          <input
            type="date"
            step={7}
            min="1970-01-05"
            value={form.start}
            onChange={(e) => edit({ start: e.target.value })}
          />
        </label>
        <label>
          填写方式{' '}
          <select
            value={form.mode}
            onChange={(e) => edit({ mode: e.target.value as Template['mode'] })}
          >
            {Object.entries(modes)
              .filter(([k]) => k !== 'inherit' || form.department_id)
              .map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
          </select>
        </label>
        <Button
          type="primary"
          disabled={!form.start || busy}
          onClick={() => ask(true)}
        >
          下发模板
        </Button>
      </div>
      <ErrorBox error={error} />
      {notice && <Notice>{notice}</Notice>}
      {form.mode === 'table' &&
        fields.map((k) => (
          <section key={k}>
            <h3>{labels[k]}</h3>
            <Columns cols={form[k]} change={(v) => edit({ [k]: v })} />
          </section>
        ))}
      <Modal
        title="确认下发模板"
        visible={confirm}
        confirmText="确认下发"
        confirmLoading={busy}
        onConfirm={publish}
        onCancel={() => ask(false)}
      >
        {scope(form.department_id)} · {form.start} 起 · {modes[form.mode]}
        。相同范围和生效周以最新版本为准。切换版本后，原草稿不会自动带入。
      </Modal>
      <h3>下发记录</h3>
      {list.length === 0 && <p className="muted">暂无记录，默认自由填写。</p>}
      {list.map((t) => (
        <div className="rt-line" key={t.id}>
          <strong>{scope(t.department_id)}</strong> {t.start} 起 ·{' '}
          {modes[t.mode]} · 版本 {t.id}
          <Button
            appearance="link"
            disabled={
              !!t.department_id && !deps.some((d) => d.id === t.department_id)
            }
            onClick={(event) => {
              event.currentTarget
                .closest('.rt')
                ?.scrollIntoView({ block: 'start' })
              edit({
                ...t,
                progress: t.progress || defaults.progress,
                plan: t.plan || defaults.plan,
              })
              notify('已载入版本 ' + t.id + '，请检查下发范围和生效周')
            }}
          >
            载入编辑
          </Button>
        </div>
      ))}
    </div>
  )
}

export function blankTables(t: Template) {
  return {
    template_id: t.id,
    progress: [t.progress.map(() => '')],
    plan: [t.plan.map(() => '')],
  }
}
export type Tables = ReturnType<typeof blankTables>
export function checkTables(t: Template, data: Tables) {
  for (const k of fields)
    for (const [i, row] of data[k].entries()) {
      const missing = t[k].find((c, j) => c.required && !row[j].trim())
      if (missing || row.every((v) => !v.trim()))
        return (
          labels[k] + '第 ' + (i + 1) + ' 行请填写' + (missing?.name || '内容')
        )
    }
  return ''
}
export function Grid({
  cols,
  rows,
  change,
  readOnly = false,
}: {
  cols: Column[]
  rows: string[][]
  change?: (rows: string[][]) => void
  readOnly?: boolean
}) {
  return (
    <div className="rt">
      <div className="rt-scroll">
        <table>
          <thead>
            <tr>
              {cols.map((c) => (
                <th key={c.name}>
                  {c.name}
                  {c.required ? ' *' : ''}
                </th>
              ))}
              {!readOnly && <th>操作</th>}
            </tr>
          </thead>
          <tbody>
            {rows.map((row, i) => (
              <tr key={i}>
                {cols.map((c, j) => {
                  const props = {
                    'aria-label': c.name + ' ' + (i + 1),
                    value: row[j],
                    onChange: (
                      e: React.ChangeEvent<
                        HTMLInputElement | HTMLSelectElement
                      >,
                    ) =>
                      change?.(
                        rows.map((r, a) =>
                          a === i
                            ? r.map((v, b) => (b === j ? e.target.value : v))
                            : r,
                        ),
                      ),
                  }
                  return (
                    <td key={j}>
                      {readOnly ? (
                        <span className="rt-value">{row[j] || '—'}</span>
                      ) : c.type === 'select' ? (
                        <select {...props}>
                          <option value="">请选择</option>
                          {c.options?.map((v) => (
                            <option key={v}>{v}</option>
                          ))}
                        </select>
                      ) : (
                        <input
                          {...props}
                          type={c.type === 'date' ? 'date' : 'text'}
                          placeholder={
                            c.type === 'file' ? '地址或编号' : '请输入'
                          }
                        />
                      )}
                    </td>
                  )
                })}
                {!readOnly && <td>
                  <Button
                    appearance="link"
                    disabled={rows.length >= 200}
                    onClick={() => change?.([...rows, [...row]])}
                  >
                    复制
                  </Button>
                  <Button
                    appearance="link"
                    disabled={rows.length === 1}
                    onClick={() => change?.(rows.filter((_, j) => j !== i))}
                  >
                    删除
                  </Button>
                </td>}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {!readOnly && <Button
        disabled={rows.length >= 200}
        onClick={() => change?.([...rows, cols.map(() => '')])}
      >
        ＋ 添加行
      </Button>}
    </div>
  )
}

export function SubmittedTable({ rows }: { rows: string[][] }) {
  return <Grid readOnly cols={(rows[0] || []).map(name => ({ name, type: 'text', required: false }))} rows={rows.slice(1)} />
}

export function SubmittedTemplate({ tables }: { tables: Tables }) {
  return <>{fields.map(k => <section key={k}>
    <h3>{labels[k]}</h3>
    <SubmittedTable rows={tables[k]} />
  </section>)}</>
}
