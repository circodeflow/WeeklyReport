import { expect, test } from 'vitest'
import { defaults, describeRules, toggle } from './scheduleRules'

test('选择星期保持周一到周日排序，原计划不受编辑影响', () => {
  const days = toggle(defaults.days, 1)
  expect(days).toEqual([1, 5])
  expect(toggle(days, 5)).toEqual([1])
  expect(defaults.days).toEqual([5])
})
test('计划摘要区分滚动范围、人员和拆分方式', () => {
  expect(describeRules(defaults)).toContain(
    '每周五 18:00 · 本周 · 全员 · 交齐提前导出',
  )
  expect(
    describeRules({
      ...defaults,
      weeks: 4,
      previous: true,
      early: false,
      scope: 'department',
      departments: [1, 2],
      split: 'person',
      format: 'jsonl',
    }),
  ).toContain('最近 4 周（不含本周） · 2 个部门 · 按人 · JSONL')
})
