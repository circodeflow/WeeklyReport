import { memo, useEffect, useLayoutEffect, useRef } from 'react'
import { Button } from '@hi-ui/hiui'
import { ArrowRight, NotebookText, CalendarCheck2 } from 'lucide-react'
import { SubmittedTable } from '../../components/ReportTemplate'
import type { Report } from '../../types'
import { Empty, Markdown } from '../../components/shared'
import {
  departmentOf,
  displayName,
  weekLabel,
  type Entry,
  type Group,
  type Section,
} from './reader'

type Props = {
  groups: (Group & { total: number; submitted: number })[]
  section: Section
  personal: boolean
  history: (id: number) => void
  onActive: (key: string) => void
  focus: string
}
function ReportSection({ report, field }: { report: Report; field: 'progress' | 'plan' }) {
  return report.tables
    ? <SubmittedTable rows={report.tables[field]} />
    : <Markdown text={field === 'progress' ? report.progress : report.next_plan} />
}

const ReportBody = memo(function ReportBody({
  entry,
  section,
}: {
  entry: Entry
  section: Section
}) {
  const r = entry.report!
  return (
    <div
      className={
        'wr-columns ' +
        (section === 'progress' || section === 'plan' ? 'single' : '')
      }
    >
      {section === 'compare' && (
        <section>
          <h4>
            <CalendarCheck2 size={15} />
            上周计划
          </h4>
          {entry.previous ? (
            <ReportSection report={entry.previous} field="plan" />
          ) : (
            <p className="muted">上周未提交，暂无计划可对照</p>
          )}
        </section>
      )}
      {section !== 'plan' && (
        <section>
          <h4>
            <NotebookText size={15} />
            {r.tables ? '本周工作总结' : '本周进展'}
          </h4>
          <ReportSection report={r} field="progress" />
        </section>
      )}
      {(section === 'both' || section === 'plan') && (
        <section>
          <h4>
            <CalendarCheck2 size={15} />
            {r.tables ? '下周工作预计' : '下周计划'}
          </h4>
          <ReportSection report={r} field="plan" />
        </section>
      )}
    </div>
  )
})

export function ReadingPane({
  groups,
  section,
  personal,
  history,
  onActive,
  focus,
}: Props) {
  const container = useRef<HTMLDivElement>(null)
  useLayoutEffect(() => {
    const el = container.current!
    const cards = Array.from(el.querySelectorAll<HTMLElement>('[data-entry]'))
    function sync() {
      const top = el.getBoundingClientRect().top + 55
      const active = cards.find(
        (card) => card.getBoundingClientRect().bottom > top,
      )
      onActive(active?.dataset.entry || '')
    }
    el.scrollTop = 0
    sync()
    el.addEventListener('scroll', sync)
    return () => el.removeEventListener('scroll', sync)
  }, [groups, onActive])
  useEffect(() => {
    const el = container.current!
    const target = el.querySelector<HTMLElement>('[data-entry="' + focus + '"]')
    if (target)
      el.scrollTop +=
        target.getBoundingClientRect().top - el.getBoundingClientRect().top - 44
  }, [focus, section])
  const count = groups.reduce((n, g) => n + g.entries.length, 0)
  return (
    <div className="wr-feed" ref={container} aria-label="周报正文">
      {!count && <Empty>没有符合条件的周报</Empty>}
      {groups.map((group) => {
        const submitted = group.entries.filter((e) => e.report)
        const missing = group.entries.filter((e) => !e.report)
        return (
          <section key={group.name} className="wr-group">
            <div className="wr-group-title">
              <strong>{group.name || '未分配部门'}</strong>
              <span>
                已提交 {group.submitted} / {group.total}
              </span>
            </div>
            {missing.length > 0 && (
              <details className="wr-missing" open={!submitted.length}>
                <summary>
                  未提交 {missing.length} {personal ? '周' : '人'}
                </summary>
                <div>
                  {missing.map((e) => (
                    <span key={personal ? e.start : e.user.id}>
                      {personal ? weekLabel(e.start) : e.user.name}
                    </span>
                  ))}
                </div>
              </details>
            )}
            {submitted.map((entry) => {
              const { user, report: r } = entry
              return (
                <article
                  key={r!.id}
                  data-entry={personal ? entry.start : user.id}
                  className="wr-article"
                >
                  <header>
                    <span className="avatar small">
                      {displayName(entry).slice(0, 1)}
                    </span>
                    <strong>
                      <span className="wr-normal-name">{personal ? weekLabel(entry.start) : displayName(entry)}</span>
                      <span className="wr-fullscreen-name">{displayName(entry)}</span>
                    </strong>
                    <span className="wr-stamp">
                      {personal
                        ? departmentOf(entry) || '未分配部门'
                        : '@' + user.username}{' '}
                      ·{' '}
                      {new Date(r!.submitted_at).toLocaleString('zh-CN', {
                        month: '2-digit',
                        day: '2-digit',
                        hour: '2-digit',
                        minute: '2-digit',
                        timeZone: 'Asia/Shanghai',
                        hour12: false,
                      })}{' '}
                      提交
                    </span>
                    {!personal && (
                      <Button
                        appearance="link"
                        onClick={() => history(user.id)}
                      >
                        个人历史 <ArrowRight size={13} />
                      </Button>
                    )}
                  </header>
                  <ReportBody entry={entry} section={section} />
                </article>
              )
            })}
          </section>
        )
      })}
    </div>
  )
}
