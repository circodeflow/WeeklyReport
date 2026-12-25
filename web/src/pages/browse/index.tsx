import {useEffect,useMemo,useState} from 'react'
import {useSearchParams} from 'react-router-dom'
import {Button,Drawer,Space} from '@hi-ui/hiui'
import {F,ReadonlyFieldCreator,extendDsl,type GetDataSourceParamsType} from '@hi-ui/schema-core'
import {Download,RefreshCw,Users,FileCheck2,Clock3} from 'lucide-react'
import {TypicalPageFieldMapProvider} from '../../components/hiui-design-runtime'
import {ProListPageProvider,useProListPageContext} from '../../components/hiui-design-runtime/pro-list-page'
import {StatListPageFrame} from '../../components/hiui-design-runtime/pro-stat-page'
import {PageOwnedMountBoundary} from './page-owned-mount-support'
import {api} from '../../api/client'
import {ErrorBox,ReportContent,WeekNav,addWeek,weekOf} from '../../components/shared'
import ExportPanel from '../../components/ExportPanel'
import type {Report,Stats,User,Week} from '../../types'
const T=extendDsl(ReadonlyFieldCreator,{})
interface Row {id:number;user_id:number;name:string;department:string;label:string;state:string;submitted_at:string;summary:string;report?:Report}
function TableState({initialPage,onPage}:{initialPage:number;onPage:(n:number)=>void}){
 const {subscription}=useProListPageContext()
 useEffect(()=>{subscription.mergeValue({pagination:{current:initialPage,pageSize:20}})},[])
 void onPage;return null
}
export function TableStatPage(){
 const [params,setParams]=useSearchParams()
 const [current,setCurrent]=useState<Week>();const [users,setUsers]=useState<User[]>([]);const [stats,setStats]=useState<Stats>();const [personal,setPersonal]=useState<Report[]>([])
 const [loading,setLoading]=useState(true);const [error,setError]=useState('');const [version,setVersion]=useState(0);const [detail,setDetail]=useState<Report>();const [exportOpen,setExportOpen]=useState(false)
 const [selected,setSelected]=useState<number[]>([])
 const mode=params.get('view')==='person'?'person':'week'
 const raw=params.get('week')||current?.start||''
 const start=/^\d{4}-\d{2}-\d{2}$/.test(raw)&&new Date(raw+'T12:00:00Z').getUTCDay()===1&&(!current||raw<=current.start)?raw:current?.start||''
 const person=Number(params.get('person'))||users[0]?.id||0;const year=Number(params.get('year'))||current?.year||new Date().getFullYear()
 function update(values:Record<string,string|number>){setParams(p=>{const n=new URLSearchParams(p);Object.entries(values).forEach(([k,v])=>n.set(k,String(v)));n.set('page','1');return n})}
 useEffect(()=>{let active=true;Promise.all([api<Week>('/weeks/current'),api<User[]>('/admin/users')]).then(([w,u])=>{if(active){setCurrent(w);setUsers(u)}}).catch(e=>{if(active)setError(e.message)});return()=>{active=false}},[version])
 useEffect(()=>{
  if(!start||!current||!person)return
  let active=true;setLoading(true);setError('');setDetail(undefined)
  const work=mode==='week'?api<Stats>('/admin/reports/statistics?start='+start).then(v=>{if(active)setStats(v)}):api<Report[]>('/admin/reports?year='+year+'&user_ids='+person).then(v=>{if(active)setPersonal(v)})
  work.catch(e=>{if(active)setError(e.message)}).finally(()=>{if(active)setLoading(false)})
  return()=>{active=false}
 },[start,mode,year,person,current?.start,version])
 const rows:Row[]=useMemo(()=>{
  if(loading||error)return []
  if(mode==='week'){const map=new Map(stats?.reports.map(r=>[r.user_id,r]));return(stats?.users||[]).map(u=>{const r=map.get(u.id);return{id:u.id,user_id:u.id,name:u.name,department:r?.department??u.department,label:'',state:r?'已提交':'未提交',submitted_at:r?.submitted_at||'',summary:r?.progress||'',report:r}})}
  const u=users.find(u=>u.id===person);if(!u)return []
  const found=new Map(personal.map(r=>[r.week_start,r]));const jan=new Date(Date.UTC(year,0,4,12));jan.setUTCDate(jan.getUTCDate()-((jan.getUTCDay()+6)%7));let s=jan.toISOString().slice(0,10);const all:Row[]=[]
  for(let n=1;n<=53&&s<=current!.start;n++,s=addWeek(s,1)){
   const w=weekOf(s);if(w.year!==year)break;const r=found.get(s)
   if(!r&&new Date(u.created_at)>new Date(w.end+'T23:59:59+08:00'))continue
   all.unshift({id:n,user_id:u.id,name:u.name,department:r?.department??u.department,label:'第 '+w.week+' 周 · '+s.slice(5)+' — '+w.end.slice(5),state:r?'已提交':'未提交',submitted_at:r?.submitted_at||'',summary:r?.progress||'',report:r})
  };return all
 },[loading,error,mode,stats,personal,person,year,users,current?.start])
 const [visibleRows,setVisibleRows]=useState<Row[]>([])
 const request=useMemo(()=>async(p:GetDataSourceParamsType)=>{
  let list=rows
  for(const f of p.filters||[]){const v=String(f.value??'');if(!v)continue
   if(f.id==='keyword')list=list.filter(r=>(r.name+' '+r.summary).toLowerCase().includes(v.toLowerCase()))
   if(f.id==='department')list=list.filter(r=>r.department===v)
   if(f.id==='state')list=list.filter(r=>r.state===v)
  }
  setVisibleRows(list)
  const pageSize=p.pagination?.pageSize||20;const requested=p.pagination?.current||1;const page=Math.min(requested,Math.max(1,Math.ceil(list.length/pageSize)))
  return{list:list.slice((page-1)*pageSize,page*pageSize),total:list.length,current:page,pageSize}
 },[rows])
 const departments=[...new Set(rows.map(r=>r.department).filter(Boolean))]
 const queryFields=useMemo(()=>[F('部门','department').Select({data:departments.map(d=>({id:d,title:d})),clearable:true}).val,F('提交状态','state').Select({data:[{id:'已提交',title:'已提交'},{id:'未提交',title:'未提交'}],clearable:true}).val],[departments.join('|')])
 const toggle=(id:number)=>setSelected(s=>s.includes(id)?s.filter(n=>n!==id):[...s,id])
 const columns=useMemo(()=>[
  ...(mode==='week'?[T('选择','_select').W(62).renderCell((_,ctx)=>{const r=ctx.rawData as Row;return <input aria-label={'选择'+r.name} type="checkbox" checked={selected.includes(r.user_id)} onChange={()=>toggle(r.user_id)}/>}).val]:[]),
  T(mode==='week'?'填写人':'周次',mode==='week'?'name':'label').W(mode==='week'?160:250).renderCell((v,ctx)=>{const r=ctx.rawData as Row;return <button className="person-link" onClick={()=>r.report?setDetail(r.report):mode==='week'&&update({view:'person',person:r.user_id})}>{mode==='week'&&<span className="avatar small">{r.name.slice(0,1)}</span>}{String(v)}</button>}).val,
  T('所属部门','department').W(150).renderCell(v=>String(v||'—')).val,
  T('提交状态','state').W(120).renderCell(v=><span className={'pill '+(v==='已提交'?'success':'neutral')}>{String(v)}</span>).val,
  T('进展摘要','summary').W(280).renderCell(v=><span className="summary-text">{String(v||'尚未提交周报').replace(/[#*_`]/g,'').slice(0,90)}</span>).val,
  T('提交时间','submitted_at').W(180).renderCell(v=>v?new Date(String(v)).toLocaleString('zh-CN',{timeZone:'Asia/Shanghai',hour12:false}):'—').val,
  T('操作','_actions').W(150).Control({fixed:'right'}).renderCell((_,ctx)=>{const r=ctx.rawData as Row;return <Space><Button appearance="link" disabled={!r.report} onClick={()=>setDetail(r.report)}>查看</Button>{mode==='week'&&<Button appearance="link" onClick={()=>update({view:'person',person:r.user_id})}>历史</Button>}</Space>}).val
 ],[mode,selected.join(',')])
 const readable=visibleRows.flatMap(r=>r.report?[r.report]:[]);const detailIndex=readable.findIndex(r=>r.id===detail?.id)
 const submitted=rows.filter(r=>r.report).length
 const metrics=[{label:mode==='week'?'应填人员':'可填周次',value:rows.length,icon:Users},{label:'已提交',value:submitted,icon:FileCheck2},{label:'未提交',value:rows.length-submitted,icon:Clock3}]
 return <PageOwnedMountBoundary><ProListPageProvider request={request}><TypicalPageFieldMapProvider><TableState initialPage={Number(params.get('page'))||1} onPage={()=>{}}/><ErrorBox error={error} retry={()=>setVersion(v=>v+1)}/><StatListPageFrame title="周报浏览" extra={<Space><Button aria-label="刷新周报" onClick={()=>setVersion(v=>v+1)}><RefreshCw size={15}/></Button><Button type="primary" onClick={()=>setExportOpen(true)}><Download size={15}/>导出数据</Button></Space>} queryFields={queryFields} searchPlaceholder="搜索姓名或进展关键词" tableFields={columns} tableProps={{fieldKey:'id',emptyContent:loading?'正在读取周报…':'暂无符合条件的记录',paginationProps:{onChange:n=>setParams(p=>{p.set('page',String(n));return p},{replace:true})}}} statSection={<div className="browse-overview"><div className="browse-toolbar"><div className="segmented"><button className={mode==='week'?'active':''} onClick={()=>update({view:'week'})}>按周浏览</button><button className={mode==='person'?'active':''} onClick={()=>update({view:'person'})}>按人员浏览</button></div>{mode==='week'&&current?<WeekNav start={start} current={current.start} onChange={s=>update({week:s})}/>:<div className="person-select"><select aria-label="选择人员" value={person} onChange={e=>update({person:e.target.value})}>{users.map(u=><option key={u.id} value={u.id}>{u.name} · {u.department||u.username}</option>)}</select><input aria-label="浏览年度" type="number" min={1970} max={9998} value={year} onChange={e=>update({year:e.target.value})}/><span>年</span></div>}</div><div className="metric-grid">{metrics.map(({label,value,icon:Icon})=><div className="metric-card" key={label}><div className="metric-icon"><Icon size={21}/></div><div><span>{label}</span><strong>{loading?'—':value}<small>{mode==='week'?'人':'周'}</small></strong></div></div>)}</div>{mode==='week'&&<div className="selection-bar"><label><input type="checkbox" aria-label="选择当前筛选全部人员" checked={visibleRows.length>0&&visibleRows.every(r=>selected.includes(r.user_id))} onChange={e=>setSelected(e.target.checked?[...new Set([...selected,...visibleRows.map(r=>r.user_id)])]:selected.filter(id=>!visibleRows.some(r=>r.user_id===id)))}/>选择当前筛选人员</label><span className="muted">已选 {selected.length} 人</span>{selected.length>0&&<><Button appearance="link" onClick={()=>setExportOpen(true)}>导出选中人员</Button><Button appearance="link" onClick={()=>setSelected([])}>清空选择</Button></>}</div>}</div>}/><Drawer title={detail?detail.name+' · '+detail.year+' 年第 '+detail.week+' 周':'周报详情'} visible={!!detail} onClose={()=>setDetail(undefined)} width={780} footer={<div className="detail-footer"><span className="muted">{detailIndex+1} / {readable.length} 份已提交周报</span><Space><Button disabled={detailIndex<=0} onClick={()=>setDetail(readable[detailIndex-1])}>上一份</Button><Button disabled={detailIndex<0||detailIndex>=readable.length-1} onClick={()=>setDetail(readable[detailIndex+1])}>下一份</Button></Space></div>}>{detail&&<ReportContent report={detail}/>}</Drawer>{start&&<ExportPanel open={exportOpen} onClose={()=>setExportOpen(false)} users={users} selected={mode==='person'?[person]:selected} start={start}/>}</TypicalPageFieldMapProvider></ProListPageProvider></PageOwnedMountBoundary>
}
export default TableStatPage
