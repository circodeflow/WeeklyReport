import { test, expect } from '@playwright/test'

test('管理员配置部门，员工提交，管理员连续阅读并跨年对照', async ({
  page,
  browser,
  baseURL,
}) => {
  const errors: string[] = []
  page.on('pageerror', (e) => errors.push(e.message))
  await page.goto('/')
  await page.getByText('开始初始化').click()
  await page.getByLabel('用户名').fill('admin')
  await page.getByLabel('真实姓名').fill('管理员')
  await page.getByLabel('密码', { exact: true }).fill('test-pass-123')
  await page.getByLabel('确认密码').fill('test-pass-123')
  await page.getByText('创建并进入系统').click()
  await expect(page.locator('.week-title')).toBeVisible()
  await page.goto('/admin/settings?tab=departments')
  await page.getByText('新增部门', { exact: true }).click()
  await page.getByLabel('部门名称').fill('研发部')
  await page.getByText('保存', { exact: true }).click()
  await expect(page.getByText('新增部门成功')).toBeVisible()
  const staff = await browser.newPage({ baseURL })
  await staff.goto('/')
  await staff.getByText('立即注册').click()
  await staff.getByLabel('用户名').fill('staff')
  await staff.getByLabel('真实姓名').fill('张三')
  await staff.getByLabel('所属部门').selectOption('研发部')
  await staff.getByLabel('密码', { exact: true }).fill('test-pass-123')
  await staff.getByLabel('确认密码').fill('test-pass-123')
  await staff.getByText('注册并登录').click()
  await expect(staff.locator('.week-title')).toBeVisible()
  for (const [date, progress, plan] of [
    ['2024-12-23', '完成调研', '交付原型'],
    ['2024-12-30', '原型已交付', '安排评审'],
  ]) {
    await staff.goto('/reports?week=' + date)
    await expect(staff.getByLabel('所属部门')).toHaveValue('研发部')
    await staff.getByRole('textbox', { name: '本周进展' }).fill(progress)
    await staff.getByRole('textbox', { name: '下周计划' }).fill(plan)
    await staff.getByText('提交本周周报').click()
    await staff.getByText('确认提交，永久保存').click()
    await expect(
      staff.getByText('该周周报已提交，内容仅供查看。'),
    ).toBeVisible()
  }
  await staff.close()
  await page.goto('/admin/reports?week=2024-12-30')
  await page.locator('.wr-branch strong').getByText('研发部').click()
  const feed = page.locator('.wr-feed')
  await expect(feed.getByText('原型已交付')).toBeVisible()
  await expect(feed.getByText('安排评审')).toBeVisible()
  await page.getByText('仅看计划').click()
  await expect(feed.getByText('原型已交付')).toHaveCount(0)
  await page.getByText('跨周对照').click()
  await expect(feed.getByText('交付原型', { exact: true })).toBeVisible()
  await expect(feed.getByText('原型已交付')).toBeVisible()
  await page.getByText('个人历史').click()
  await expect(page.getByLabel('浏览年度')).toHaveValue('2025')
  await expect(feed.getByText('交付原型', { exact: true })).toBeVisible()
  await page.getByLabel('浏览年度').selectOption('2024')
  await expect(feed.getByText('上周未提交，暂无计划可对照')).toBeVisible()
  await page.getByText('按周阅读').click()
  await page.getByText('导出数据').click()
  await page.getByText('预览导出范围').click()
  await expect(page.locator('.preview-card')).toContainText('张三-2025-W01')
  expect(errors).toEqual([])
})
