import {SubmittedTemplate,Grid,blankTables,checkTables,type Tables,type Template} from '../../components/ReportTemplate'
import {DepartmentSelect} from '../../components/Departments'
import {useEffect,useMemo,useState} from 'react'
import {useSearchParams} from 'react-router-dom'
import {Button,Input,Modal,PageHeader,Space} from '@hi-ui/hiui'
import {GS} from '@hi-ui/schema-core'
import {CheckCircle2,LockKeyhole,Clock3} from 'lucide-react'
import {Form,ProEditPage,ProEditPageProvider,SubmitButton,proEditPageShellStyles} from '../../components/hiui-design-runtime/pro-edit-page'
import {PageOwnedMountBoundary} from './page-owned-mount-support'
import {api,post} from '../../api/client'
import {useAuth} from '../../hooks/auth'
import Editor from '../../components/Editor'
import {ErrorBox,Notice,ReportContent,WeekNav,weekOf} from '../../components/shared'
import type {Report,Week} from '../../types'
import styles from './index.module.scss'

export function FullPageEditPage(){
 const [params,setParams]=useSearchParams();const [current,setCurrent]=useState<Week>();const [error,setError]=useState('')
 useEffect(()=>{api<Week>('/weeks/current').then(setCurrent).catch(e=>setError(e.message))},[])
 const selected=params.get('week')||current?.start||''
 const valid=/^\d{4}-\d{2}-\d{2}$/.test(selected)&&!Number.isNaN(new Date(selected).getTime())&&new Date(selected+'T12:00:00Z').getUTCDay()===1
 if(error)return <ErrorBox error={error} retry={()=>location.reload()}/>
 if(!current)return <div className="page-loading">正在定位本周…</div>
 const start=valid&&selected<=current.start?selected:current.start
 return <ReportWeek key={start} start={start} current={current} onWeek={s=>setParams({week:s})}/>
}
function ReportWeek({start,current,onWeek}:{start:string;current:Week;onWeek:(s:string)=>void}){
 const [t,set]=useState<Template>()
 const [error,fail]=useState('')
 useEffect(()=>{api<Template>('/report-template?start='+start).then(set).catch(e=>fail(e.message))},[start])
 if(error)return <ErrorBox error={error} retry={()=>location.reload()}/>
 if(!t)return <div className="page-loading">正在读取模板…</div>
 return <ReportForm {...{start,current,onWeek,t}}/>
}
function ReportForm({start,current,onWeek,t}:{start:string;current:Week;onWeek:(s:string)=>void;t:Template}){
 const {user}=useAuth();const key='weekly-draft-'+user.id+'-'+start+(t.id?'-v'+t.id:'')
 const [draft]=useState(()=>{try{return JSON.parse(localStorage.getItem(key)||'{}')}catch{return {}}})
 const [tables,setTables]=useState<Tables|undefined>(()=>t.id?draft.tables||blankTables(t):undefined)
 const hasRows=!!tables&&[tables.progress,tables.plan].some(rows=>rows.length>1||rows.some(row=>row.some(Boolean)))
 const [department,setDepartment]=useState<string>(draft.department??user.department)
 const [progress,setProgress]=useState<string>(draft.progress||'');const [plan,setPlan]=useState<string>(draft.next_plan||'')
 const [report,setReport]=useState<Report>();const [loading,setLoading]=useState(true);const [error,setError]=useState('');const [confirmation,setConfirmation]=useState(false);const [busy,setBusy]=useState(false);const [nextWeek,setNextWeek]=useState('')
 const load=()=>{setLoading(true);setError('');api<Report[]>('/reports/me?start='+start+'&end='+start).then(rows=>{setReport(rows[0]);if(rows[0])localStorage.removeItem(key)}).catch(e=>setError(e.message)).finally(()=>setLoading(false))}
 useEffect(load,[start])
 useEffect(()=>{if(!loading&&!report){try{if(hasRows||progress||plan||department!==user.department)localStorage.setItem(key,JSON.stringify({department,progress,next_plan:plan,tables}));else localStorage.removeItem(key)}catch{/* Private mode or quota limit. */}}},[department,progress,plan,tables,loading,report,key])
 const dirty=!report&&(hasRows||progress.trim()!==''||plan.trim()!=='')
 useEffect(()=>{const leave=(e:BeforeUnloadEvent)=>{if(dirty){e.preventDefault()}};window.addEventListener('beforeunload',leave);return()=>window.removeEventListener('beforeunload',leave)},[dirty])
 const groups=useMemo(()=>[
  GS('填写信息').Custom({render:()=> <div className="report-fields"><label className="field"><span>填写人 <em>*</em></span><Input aria-label="填写人" value={user.name} disabled/></label><DepartmentSelect value={department} onChange={setDepartment}/><div className="week-explanation"><Clock3 size={16}/>北京时间 · 周一至周日</div></div>}).CardProps({size:'lg'}).val,
  GS(tables?'本周工作总结 *':'本周进展 *').Custom({render:()=> <>{tables?<Grid cols={t.progress} rows={tables.progress} change={rows=>setTables({...tables,progress:rows})}/>:<><p className="field-description">记录本周完成的工作、关键成果和需要协同的事项。</p><Editor label="本周进展" value={progress} onChange={setProgress}/></>}</>}).CardProps({size:'lg'}).val,
  GS(tables?'下周工作预计 *':'下周计划 *').Custom({render:()=> <>{tables?<Grid cols={t.plan} rows={tables.plan} change={rows=>setTables({...tables,plan:rows})}/>:<><p className="field-description">写下下一周的重点目标与行动计划。</p><Editor label="下周计划" value={plan} onChange={setPlan}/></>}<div className="submission-note"><LockKeyhole size={16}/><span>提交后将永久保存，无法修改或删除。请确认内容和周次后再提交。</span></div><div className="muted draft-hint">草稿暂存在当前浏览器，清除浏览器数据将同时清除草稿。</div></>}).CardProps({size:'lg'}).val
 ],[department,progress,plan,tables,user.name])
 async function submit(){
  setBusy(true);setError('')
  try{const r=await post<Report>('/reports',{week_start:start,tables,department,progress,next_plan:plan});setReport(r);localStorage.removeItem(key);setConfirmation(false)}catch(e){setError((e as Error).message);setConfirmation(false);if((e as Error).message.includes('已提交'))load()}finally{setBusy(false)}
 }
 function requestSubmit(){if(tables){const message=checkTables(t,tables);setError(message);if(!message)setConfirmation(true);return false};if(!progress.replace(/[\s#*_~`>\[\]()!|+\-]/g,'')||!plan.replace(/[\s#*_~`>\[\]()!|+\-]/g,'')){setError('请填写本周进展和下周计划');return false};setConfirmation(true);return false}
 const w=weekOf(start)
 return <PageOwnedMountBoundary><div className={styles.editPageRoot}><PageHeader className={styles.pageHeader} title="我的周报" extra={<span className="header-caption">记录进展，规划下一步</span>}/><div className={styles.whiteBody}><div className="report-weekbar"><WeekNav start={start} current={current.start} onChange={s=>{if(dirty&&s!==start)setNextWeek(s);else onWeek(s)}}/><span className={'pill '+(report?'success':'')}>{report?<><CheckCircle2 size={13}/> 已提交</>:'待填写'}</span></div><ErrorBox error={error} retry={loading?undefined:load}/>{loading?<div className="page-loading">正在读取周报…</div>:report?<div className="readonly-scroll"><Notice>该周周报已提交，内容仅供查看。</Notice><ReportContent report={report}>{report.tables&&<SubmittedTemplate tables={report.tables}/>}</ReportContent></div>:<ProEditPageProvider submitRequest={async()=>{}}><ProEditPage groups={groups} beforeSubmit={requestSubmit}><div className={proEditPageShellStyles.formScrollBody}><Form formProps={{labelPlacement:'top'}} borderedGroups={false} gridProps={{columnCount:3,gutter:40}}/></div><div className={proEditPageShellStyles.inlineEditFooter}><Space><Button onClick={()=>{setError('');setProgress('');setPlan('');setTables(t.id?blankTables(t):undefined);localStorage.removeItem(key)}}>清空草稿</Button><SubmitButton>提交本周周报</SubmitButton></Space></div></ProEditPage></ProEditPageProvider>}</div><Modal title="确认提交周报" visible={confirmation} confirmText="确认提交，永久保存" cancelText="继续编辑" confirmLoading={busy} onConfirm={submit} onCancel={()=>!busy&&setConfirmation(false)}><div className="confirm-report"><strong>{w.year} 年第 {w.week} 周</strong><p>{w.start} — {w.end}</p><p>填写人　{user.name}</p><div className="notice warning">提交后将无法修改或删除，管理员也无法修改。请确认周次及内容准确无误。</div></div></Modal><Modal title="切换周次" visible={!!nextWeek} confirmText="保留草稿并切换" onConfirm={()=>{onWeek(nextWeek);setNextWeek('')}} onCancel={()=>setNextWeek('')}><p>当前内容尚未提交，已暂存在此浏览器。切换后可返回本周继续填写。</p></Modal></div></PageOwnedMountBoundary>
}
export default FullPageEditPage
