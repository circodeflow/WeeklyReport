let csrf=''
export function setCSRF(value:string){csrf=value}
export async function api<T>(path:string,options:RequestInit={}):Promise<T>{
 const response=await fetch('/api'+path,{...options,credentials:'same-origin',headers:{'Content-Type':'application/json','X-CSRF-Token':csrf,...options.headers}})
 if(!response.ok){
  const body=await response.json().catch(()=>({error:'服务暂不可用，请重试'}))
  if(response.status===401&&!path.startsWith('/auth/'))window.dispatchEvent(new Event('session-expired'))
  throw new Error(body.error||'请求失败')
 }
 return response.json()
}
export function post<T>(path:string,data:unknown){return api<T>(path,{method:'POST',body:JSON.stringify(data)})}
export function query(values:Record<string,string|number|undefined>){const p=new URLSearchParams();Object.entries(values).forEach(([k,v])=>{if(v!==undefined&&v!=='')p.set(k,String(v))});return p.toString()}
