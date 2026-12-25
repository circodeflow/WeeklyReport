import {createContext,useContext} from 'react'
import type {User} from '../types'
export const AuthContext=createContext<{user:User;logout:()=>Promise<void>}>({user:null as unknown as User,logout:async()=>{}})
export const useAuth=()=>useContext(AuthContext)
