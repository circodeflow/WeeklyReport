import {test,expect} from '@playwright/test'
test.use({baseURL:'http://127.0.0.1:4175'})
test('initialization and report workflow',async({page})=>{
 await page.goto('/');await expect(page.getByText('欢迎创建团队的周报空间')).toBeVisible();await page.getByRole('button',{name:/开始初始化/}).click()
 await page.getByLabel('用户名').fill('admin');await page.getByLabel('真实姓名').fill('管理员');await page.getByLabel('所属部门').fill('管理部');await page.getByLabel('密码',{exact:true}).fill('test-pass-123');await page.getByLabel('确认密码').fill('test-pass-123');await page.getByRole('button',{name:/创建并进入系统/}).click()
 await expect(page.getByRole('main').getByText('我的周报')).toBeVisible();await expect(page.getByText('记录进展，规划下一步')).toBeVisible();await expect(page.getByText(/北京时间/)).toBeVisible()
 await page.getByRole('textbox',{name:'本周进展'}).fill('完成初始化和接口测试');await page.getByRole('textbox',{name:'下周计划'}).fill('完成数据导出功能');await page.getByRole('button',{name:'提交本周周报'}).click();await expect(page.getByText('确认提交周报')).toBeVisible();await page.getByRole('button',{name:/确认提交/}).click();await expect(page.getByText('该周周报已提交，内容仅供查看')).toBeVisible()
 await page.goto('/admin/reports');await expect(page.getByText('周报浏览')).toBeVisible();await expect(page.getByText('已提交')).toBeVisible()
 await page.goto('/admin/settings?tab=templates');await expect(page.getByText('导出文件名')).toBeVisible();await expect(page.getByText('{weeky}')).toBeVisible()
})
