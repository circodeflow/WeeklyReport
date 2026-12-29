import React,{useEffect,useState} from 'react'
import ReactDOM from 'react-dom/client'
import {BrowserRouter,Navigate,Route,Routes,useNavigate} from 'react-router-dom'
import '@hi-ui/patch-for-react'
import './components/hiui-design-runtime/styles.css'
import './styles.css'
import BusinessAppFrame from './business-shell/app-frame'
import {businessRoutes} from './business-shell/routes'
import AuthPage, {type AuthResult} from './pages/Auth'
import {AuthContext} from './hooks/auth'
import {api,post,setCSRF} from './api/client'
import {ErrorBox} from './components/shared'
function App(){
 const [initialized,setInitialized]=useState<boolean>();const [session,setSession]=useState<AuthResult>();const [loading,setLoading]=useState(true);const [error,setError]=useState('');const navigate=useNavigate()
 async function load(){
  setError('')
  try{const s=await api<{initialized:boolean}>('/setup/status');setInitialized(s.initialized);if(s.initialized){try{const me=await api<AuthResult>('/auth/me');setCSRF(me.csrf_token);setSession(me)}catch{setSession(undefined)}}}catch(e){setError((e as Error).message)}finally{setLoading(false)}
 }
 useEffect(()=>{load();const expired=()=>{setSession(undefined);setCSRF('')};const refresh=()=>load();window.addEventListener('session-expired',expired);window.addEventListener('auth-changed',refresh);return()=>{window.removeEventListener('session-expired',expired);window.removeEventListener('auth-changed',refresh)}},[])
 if(loading)return <div className="initial-loading"><div className="loading-mark">W</div><p>正在打开周报空间…</p></div>
 if(error)return <div className="initial-loading"><ErrorBox error={error} retry={load}/></div>
 if(!session)return <AuthPage setup={!initialized} onSuccess={r=>{setCSRF(r.csrf_token);setSession(r);setInitialized(true);navigate('/reports')}}/>
 const routes=session.user.role==='admin'?businessRoutes:businessRoutes.filter(r=>r.path==='reports'||(r.path==='admin/reports'&&session.can_browse_reports))
 async function logout(){try{await post('/auth/logout',{});setSession(undefined);setCSRF('');navigate('/')}catch(e){setError((e as Error).message)}}
 return <AuthContext.Provider value={{user:session.user,logout}}><BusinessAppFrame routes={routes} shellOptions={{brandTitle:'WeeklyReport',profileName:session.user.name,profileEmail:session.user.role==='admin'?'管理员':'员工'}}><Routes><Route path="/" element={<Navigate to="/reports" replace/>}/>{routes.map(r=><Route path={'/'+r.path} element={r.element} key={r.path}/>)}<Route path="*" element={<Navigate to="/reports" replace/>}/></Routes></BusinessAppFrame></AuthContext.Provider>
}
ReactDOM.createRoot(document.getElementById('root')!).render(<React.StrictMode><BrowserRouter><App/></BrowserRouter></React.StrictMode>)
