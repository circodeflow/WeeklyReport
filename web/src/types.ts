export interface User { id:number;username:string;name:string;department:string;role:'admin'|'employee';created_at:string }
export interface Week { year:number;week:number;start:string;end:string }
export interface Report { tables?: {template_id:number;progress:string[][];plan:string[][]}; id:number;user_id:number;name:string;department:string;year:number;week:number;week_start:string;week_end:string;progress:string;next_plan:string;submitted_at:string }
export interface Stats {week:Week;users:User[];reports:Report[];total:number;submitted:number;missing:number}
export interface SMB {host:string;port:number;share:string;domain:string;username:string;password?:string;path:string;dialect:string;has_password?:boolean}
export interface Settings {reports_visible_to_members:boolean;smb:SMB;templates:Record<string,string>}
export interface Filter {kind:string;year?:number;start?:string;end?:string;user_ids?:number[];department?:string;search?:string}
export interface Job {schedule_id:number;trigger:string;attempt:number;version:number;updated_at:string;id:string;status:string;progress:number;count:number;path:string;error:string;created_at:string}
export interface Preview {filter:Filter;users:number;reports:number;filename:string;folder:string;path:string}
