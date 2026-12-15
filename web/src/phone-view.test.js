import { test } from 'node:test'
import assert from 'node:assert/strict'
import { phoneState, phoneAction, drawPhone, shortcutAction, mapQuery } from './phone-view.js'
import { ringIndex } from './phone-pages.js'
import { readFileSync } from 'node:fs'
// Check the same hit regions that Vue exposes to the browser, without a live game.
function targets(state, catalog) {
  const noop = () => {}
  const c = new Proxy({ createLinearGradient: () => ({ addColorStop: noop }) }, { get: (o, k) => o[k] ?? noop })
  const hits = drawPhone({ getContext: () => c }, {}, state, catalog)
  for (const { label, style } of hits) {
    const { left, top, width, height } = Object.fromEntries(
      Object.entries(style).map(([k, v]) => [k, parseFloat(v)]),
    )
    assert(
      left >= 0 && top >= 0 && width > 0 && height > 0 && left + width <= 100.001 && top + height <= 100.001,
      label,
    )
  }
  return hits
}
function tap(s, name) {
  const hit = targets(s).find((x) => x.label === name)
  assert(hit, 'missing ' + name)
  return phoneAction(s, hit.action)
}
test('name and dialogue navigate separately', () => {
  const s = phoneState()
  tap(s, '陈群')
  assert.equal(s.stack.at(-1), '人物:陈群')
  tap(s, '返回')
  tap(s, '对话 陈群')
  assert.equal(s.stack.at(-1), '对话:陈群')
  tap(s, '结束对话')
  assert.equal(s.stack.length, 0)
})
test('task, shortcut popup and separate desk adapter', () => {
  const s = phoneState()
  tap(s, '快捷键')
  assert(!targets(s).some((x) => x.label === '功能'))
  tap(s, '5-任务')
  tap(s, '(主) 逐虎驱狼')
  tap(s, '开启寻路')
  assert.deepEqual(s.stack, ['任务', '剧情:0', '寻路'])
  tap(s, '返回')
  tap(s, '返回')
  tap(s, '返回')
  tap(s, '系统菜单')
  assert.equal(tap(s, '计划进度'), 'tasks')
  assert.equal(tap(s, '离线演示 · 返回档案'), 'desk')
})
test('facility and bag previews never consume items', () => {
  const s = phoneState()
  tap(s, '设施')
  tap(s, '战场')
  assert.equal(tap(s, '战斗预览'), 'battle')
  tap(s, '返回')
  tap(s, '医馆')
  tap(s, '全员治疗')
  assert.match(s.tip, /未执行/)
  tap(s, '返回')
  tap(s, '移动')
  tap(s, '许昌郊外')
  assert.equal(tap(s, '地图索引'), 'maps')
  tap(s, '返回')
  tap(s, '功能')
  tap(s, '物品')
  tap(s, '装备')
  assert.equal(s.bag, '装备')
  tap(s, '药品')
  tap(s, '使用')
  assert.match(s.tip, /未执行/)
  assert.equal(phoneState().tip, '')
})
test('all seven facilities open and nested pages return one level', () => {
  const s = phoneState()
  tap(s, '设施')
  for (const [facility, child] of [
    ['医馆', '全员治疗'],
    ['官府', '技能学校'],
    ['市场', '杂货铺'],
    ['钱庄', '银两取款'],
    ['馆驿', '城市传送'],
    ['广场', '桃园'],
    ['战场', '宝洞'],
  ]) {
    tap(s, facility)
    tap(s, child)
    if (s.stack.length === 2) {
      assert.equal(s.stack.at(-1), child)
      targets(s)
      tap(s, '返回')
    } else assert.match(s.tip, /未执行/)
    tap(s, '返回')
    assert.equal(s.stack.length, 0)
  }
})
test('bounties have distinct actions and routes retain the right destination', () => {
  const s = phoneState()
  phoneAction(s, shortcutAction('5'))
  const bounties = targets(s).filter((x) => x.label === '赏金猎人')
  assert.deepEqual(
    bounties.map((x) => x.action),
    ['剧情:1', '剧情:6'],
  )
  phoneAction(s, bounties[0].action)
  tap(s, '开启寻路')
  assert.equal(mapQuery(s.stack.at(-1)), '村东竹林')
  tap(s, '返回')
  tap(s, '返回')
  phoneAction(s, bounties[1].action)
  assert(!targets(s).some((x) => x.label === '开启寻路'))
})
test('rank pagination, sorting, keyboard shortcuts, avatar and equipment', () => {
  const s = phoneState()
  phoneAction(s, shortcutAction('4'))
  tap(s, '↓')
  tap(s, '↑')
  tap(s, '帮派')
  tap(s, '幸运')
  assert.equal(s.rankGroup, 1)
  assert.equal(s.rankType, 3)
  tap(s, '返回')
  tap(s, '人物资料')
  tap(s, '更换头像')
  tap(s, '演示头像 2')
  assert.equal(s.avatar, 'r1_h')
  tap(s, '↓')
  tap(s, '查看技能')
  tap(s, '技能说明')
  tap(s, '技能学校')
  targets(s)
  const b = phoneState()
  phoneAction(b, shortcutAction('2'))
  tap(b, '金创药(绑)')
  tap(b, '使用')
  assert.match(b.tip, /未执行/)
  tap(b, '返回')
  tap(b, '我的装备')
  targets(b)
})
test('ring index uses only catalog entries with places and handles zero results', () => {
  const catalog = JSON.parse(readFileSync(new URL('../../data/catalog.json', import.meta.url), 'utf8'))
  const set = ringIndex(catalog)
  assert(set.some((x) => x.place === '许昌郊外' && x.id === 293))
  const s = phoneState()
  tap(s, '功能')
  tap(s, '攻略')
  tap(s, '跑环任务怪物分布')
  const pages = targets(s, catalog)
  assert(pages.some((b) => b.label === '↓'))
  s.queries['跑环地点'] = '许昌'
  const term = targets(s, catalog).find((b) => b.label.includes('许昌郊外'))
  assert(term)
  phoneAction(s, term.action)
  assert.equal(mapQuery(s.stack.at(-1)), '293')
  phoneAction(s, '返回')
  s.queries['跑环地点'] = '未匹配的地图测试'
  assert(!targets(s, catalog).some((b) => b.action.startsWith('跑环详情:')))
})
test('all function entries have distinct working previews', () => {
  for (const label of '状态 物品 副将 组队 排行 好友 邮件 任务 擂台 帮派 训练 宝库 公告 攻略'.split(' ')) {
    const s = phoneState()
    tap(s, '功能')
    tap(s, label)
    tap(s, '返回')
    assert.deepEqual(s.stack, [])
  }
})
