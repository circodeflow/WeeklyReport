import {BookOpen,Library,Settings} from 'lucide-react'
import MyReport from '../pages/my-report'
import Browse from '../pages/browse'
import SystemSettings from '../pages/settings'
export const businessShellOptions={brandTitle:'WeeklyReport'}
export const businessRoutes=[
 {title:'我的周报',path:'reports',icon:<BookOpen size={20}/>,element:<MyReport/>},
 {title:'周报浏览',path:'admin/reports',icon:<Library size={20}/>,element:<Browse/>},
 {title:'系统设置',path:'admin/settings',icon:<Settings size={20}/>,element:<SystemSettings/>}
]
export default businessRoutes
