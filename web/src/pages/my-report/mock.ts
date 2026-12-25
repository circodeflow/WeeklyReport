type SelectOption = {
  id: string
  title: string
}

export const ticketStatusOptions: SelectOption[] = [
  { id: 'pending', title: '待受理' },
  { id: 'processing', title: '处理中' },
  { id: 'completed', title: '已完成' },
]

export const ticketTypeOptions: SelectOption[] = [
  { id: 'repair', title: '维修工单' },
  { id: 'install', title: '安装工单' },
  { id: 'consult', title: '咨询工单' },
]

export const serviceMethodOptions: SelectOption[] = [
  { id: 'door', title: '上门服务' },
  { id: 'station', title: '到店服务' },
  { id: 'remote', title: '远程协助' },
]

export const purchaseChannelOptions: SelectOption[] = [
  { id: 'mi-mall', title: '小米商城' },
  { id: 'jd', title: '京东' },
  { id: 'offline', title: '线下门店' },
]

export const userTagOptions: SelectOption[] = [
  { id: 'vip', title: '高净值' },
  { id: 'member', title: '会员用户' },
  { id: 'new', title: '新用户' },
]

export const serviceOrgOptions: SelectOption[] = [
  { id: 'bj-door', title: '北京上门中心' },
  { id: 'sh-store', title: '上海门店中心' },
  { id: 'gz-remote', title: '广州远程中心' },
]

export const serviceEngineerOptions: SelectOption[] = [
  { id: 'eng-001', title: '张晨' },
  { id: 'eng-002', title: '李岩' },
  { id: 'eng-003', title: '王硕' },
]

export async function getWorkOrderEditDetail() {
  return {
    ticketNo: 'WO20260418001',
    status: 'processing',
    ticketType: 'repair',
    serviceMethod: 'door',
    relatedProduct: 'Xiaomi 16 Pro',
    purchaseChannel: 'mi-mall',
    warrantyStart: '2025-08-01',
    warrantyEnd: '2027-08-01',
    visitReason: '整机无法正常开机',
    userName: '赵冉',
    userTags: ['vip', 'member'],
    userPhone: '13900000088',
    serviceOrg: 'bj-door',
    serviceEngineer: 'eng-001',
    acceptedAt: '2026-04-17 15:20:00',
    description: '客户反馈设备夜间升级后无法开机，已做基础排查，需安排工程师上门进一步检测。',
  }
}

export async function submitExampleWorkOrder(formData: Record<string, unknown>) {
  return {
    status: 'success',
    action: 'submit',
    formData,
  }
}

export async function stashExampleWorkOrder(formData: Record<string, unknown>) {
  return {
    status: 'success',
    action: 'stash',
    formData,
  }
}
