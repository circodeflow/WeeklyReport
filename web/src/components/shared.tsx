import {useState,type ReactNode} from 'react'
import {Button,Modal} from '@hi-ui/hiui'
import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import {CalendarDays,CheckCircle2,Inbox,AlertCircle} from 'lucide-react'
import type {Report,Week} from '../types'
export function ErrorBox({error,retry}:{error:string;retry?:()=>void}){return error?<div role="alert" className="notice error"><AlertCircle size={17}/><span>{error}</span>{retry&&<Button onClick={retry}>重试</Button>}</div>:null}
export function Notice({children}:{children:ReactNode}){return <div role="status" className="notice"><CheckCircle2 size={17}/>{children}</div>}
export function Empty({children}:{children:ReactNode}){return <div className="empty"><Inbox size={36}/><p>{children}</p></div>}
export function Markdown({text}:{text:string}){return <div className="markdown"><ReactMarkdown remarkPlugins={[remarkGfm]}>{text}</ReactMarkdown></div>}
export function ReportContent({report}:{report:Report}){return <article className="report-content"><div className="report-meta"><span className="avatar">{report.name.slice(0,1)}</span><div><strong>{report.name}</strong><div className="muted">{report.department||'未填写部门'}</div></div><span className="pill success">已提交 · 只读</span></div><div className="muted report-date">{report.year} 年第 {report.week} 周 · {report.week_start} — {report.week_end}<br/>提交于 {new Date(report.submitted_at).toLocaleString('zh-CN',{timeZone:'Asia/Shanghai',hour12:false})}</div><h3>本周进展</h3><Markdown text={report.progress}/><h3>下周计划</h3><Markdown text={report.next_plan}/></article>}
export function addWeek(start:string,offset:number){const d=new Date(start+'T12:00:00Z');d.setUTCDate(d.getUTCDate()+offset*7);return d.toISOString().slice(0,10)}
export function weekOf(start:string):Week{const d=new Date(start+'T12:00:00Z');const end=new Date(d);end.setUTCDate(end.getUTCDate()+6);d.setUTCDate(d.getUTCDate()+3);const year=d.getUTCFullYear();const jan=new Date(Date.UTC(year,0,4));const first=new Date(jan);first.setUTCDate(jan.getUTCDate()-((jan.getUTCDay()+6)%7));const week=1+Math.round((new Date(start+'T00:00:00Z').getTime()-first.getTime())/604800000);return {year,week,start,end:end.toISOString().slice(0,10)}}
export function WeekNav({start,current,onChange}:{start:string;current:string;onChange:(s:string)=>void}){
 const [date,setDate]=useState('');const [open,setOpen]=useState(false);const w=weekOf(start)
 return <div className="week-nav"><Button aria-label="上一周" onClick={()=>onChange(addWeek(start,-1))}>‹</Button><button className="week-title" onClick={()=>setOpen(true)}><CalendarDays size={18}/><strong>{w.year} 年第 {w.week} 周</strong><span>{start.slice(5)} — {w.end.slice(5)}</span></button><Button aria-label="下一周" disabled={start>=current} onClick={()=>onChange(addWeek(start,1))}>›</Button><Button appearance="link" onClick={()=>onChange(current)}>回到本周</Button><Modal title="定位到指定周" visible={open} onCancel={()=>setOpen(false)} onConfirm={()=>{if(date){const d=new Date(date+'T12:00:00Z');d.setUTCDate(d.getUTCDate()-((d.getUTCDay()+6)%7));onChange(d.toISOString().slice(0,10));setOpen(false)}}}><label className="field">选择该周内任意日期<input type="date" value={date} max={weekOf(current).end} onChange={e=>setDate(e.target.value)}/></label></Modal></div>
}
