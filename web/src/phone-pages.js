// Device-style pages. Only bundled catalog data and local examples belong here.
// Online commands are inert: they can open a preview but never write to the workspace.
const white = '#fff',
  red = '#f00',
  gold = '#ffe900',
  navy = '#000031',
  plum = '#310031',
  green = '#003300',
  violet = '#b520bd',
  corn = '#ccad00',
  ink = '#70004b',
  blue = '#696aff'
const rosters = [
  '江枫',
  '行云',
  '九州',
  '萤火',
  '临风',
  '江月',
  '远山',
  '青衣',
  '飞雪',
  '小将',
  '清溪',
  '浮云',
  '落日',
  '星河',
  '千秋',
  '北辰',
]
const guilds = ['山河', '临江', '九州', '剑阁', '夜雨', '清风', '长歌', '六艺', '观澜', '微澜', '春晓', '南山']
const groups = ['玩家', '帮派', '副将', '抗性']
const rankings = ['高手', '富豪', '排位', '幸运', '美女', '恶人']
const money = ['银两取款', '银两存款', '金砖取款', '金砖存款', '求购金砖', '出售金砖', '订单记录', '金砖充值']
const menus = {
  馆驿: [
    '夺宝商店',
    '寄存物品',
    '提取物品',
    '城市传送',
    '副将留守',
    '副将招领',
    '解雇找回',
    '设置物品锁',
    '功能设置',
    '副将合成',
  ],
  市场: ['杂货铺', '铁匠铺', '武器店', '跳蚤市场', '当铺'],
  杂货铺: ['购买物品', '物品回收'],
  官府: ['校军场', '招贤馆', '技能学校', '军马场', '佣兵大营', '县府'],
}
const goods = {
  宝物: [
    ['将军令', 50],
    ['大将军令', 280],
    ['护身符', 280],
    ['宝箱钥匙', 30],
    ['高级宝箱钥匙', 60],
    ['特级宝箱钥匙', 180],
    ['体力丹', 90],
    ['易容装', 980],
    ['铁锤', 60],
  ],
  经验书: [['经验书', null]],
  副将: [['副将用品', null]],
  招贤: [['招贤令', null]],
}
const medicine = {
  金创药: ['气血值 +1500', '等级 3', '用于恢复气血。绑定的药品只能由本角色使用。'],
  麻沸散: ['恢复气血', '药品', '在物品列表中可查看随身数量。'],
  回春汤: ['恢复精力', '药品', '用于补充精力。'],
  清泉液: ['恢复精力', '药品', '用于补充精力。'],
  花蜜酒: ['恢复精力', '药品', '用于补充精力。'],
}
const gears = [
  ['头盔', '纶巾'],
  ['项饰', '狼牙链坠'],
  ['武器', '宣化斧'],
  ['护腕', '符文手环'],
  ['铠甲', '赤铜甲'],
  ['战靴', '草鞋'],
]
const stats = ['气血:1913/2139', '精力:1124/1124', '攻击:2017', '速度:43', '防御:466', '负重:64/260']
const articles = [
  ['跑环任务怪物分布', '跑环地点来自电脑版任务目录，可用名称或地点查找。'],
  ['组队系统说明', '在功能中选择组队，可查看队伍和剩余位置。离线小窗只列出示例队伍。'],
  ['体力值说明', '在人物状态页查看体力。没有体力时，先确认角色状态再安排任务。'],
  ['副将基础操作', '在功能页选择副将，查看随身副将。在官府可找到技能学校。'],
  [
    '许昌城内指引',
    '馆驿提供传送入口，官府有技能学校。要找陈群，切到人物页，点姓名看资料，点对话查看交谈内容。',
  ],
  ['任务与计划', '剧情任务位于功能页。工作台的手动进度在右上角的系统菜单中，两者分别展示。'],
  ['快捷键说明', '按数字键 1 到 9 选择对应功能，0 切换频道，星号展开聊天。按 Esc 逐层返回。'],
]
const notices = [
  ['许昌小窗更新', '设施、人物资料、背包和攻略已扩展。所有示例内容都留在当前小窗。'],
  ['活动公告', '演示不参加线上活动。实时活动和奖励请在原客户端查看。'],
  ['游戏规则', '小窗不发送游戏指令，也不会扣除物品或货币。'],
  ['区服公告', '区服目录包含电脑版和旧脚本提供的名称，当前开放情况以游戏内为准。'],
  ['地图查询', '点移动页的地图可以打开地图索引，输入地图编号或名称进行查询。'],
]
export function newPageState() {
  return {
    offsets: {},
    rankGroup: 0,
    rankType: 0,
    sort: '声望',
    training: 0,
    shop: '宝物',
    queries: {},
    avatar: 'r1n_h',
  }
}
export function subAction(s, op, v) {
  const page = s.stack.at(-1)
  if (op === '刷新列表') {
    s.tip = '已刷新示例队伍'
    return true
  }
  if (op === '轮换排行') {
    s.rankType = (s.rankType + 1) % rankings.length
    s.offsets[page] = 0
    return true
  }
  if (op === '排行尾') {
    op = '排行项'
    v = 4 + Number(v)
  }
  if (op === '排序项') {
    op = '排序'
    v = ['声望', '活力', '人数'][Number(v)]
  }
  if (op === '翻页') {
    s.offsets[page] = Number(v)
    return true
  }
  const fields = { 榜单: 'rankGroup', 排行项: 'rankType', 排序: 'sort', 训练页: 'training', 商品: 'shop' }
  if (Object.hasOwn(fields, op)) {
    s[fields[op]] = op === '排序' || op === '商品' ? v : Number(v)
    s.offsets[page] = 0
    if (op === '榜单') s.rankType = 0
    return true
  }
  if (op === '头像') {
    s.avatar = v
    s.stack.pop()
    return true
  }
  if (op === '查询') {
    s.offsets[page] = 0
    return true
  }
  return false
}
export function searchField(page) {
  return {
    帮派: { label: '帮派名称', x: 88, y: 54, w: 37, h: 17 },
    好友: { label: '昵称或编号', x: 78, y: 54, w: 68, h: 17 },
    跑环地点: { label: '目标或地点', x: 28, y: 45, w: 115, h: 17 },
  }[page]
}
export function ringIndex(catalog) {
  const maps = new Map((catalog?.Maps || []).map(({ ID, Name }) => [ID, Name]))
  return (catalog?.Rings || [])
    .filter((item) => item.Map > 0)
    .map((item) => ({ name: item.Name, place: maps.get(item.Map) || '地图 ' + item.Map, id: item.Map }))
}
export function drawSubpage(page, s, ui, catalog, inventory) {
  const { panel, block, text, box, frame, hit, image, multiline, goldButton } = ui
  const [kind, arg] = page.split(':')
  const query = (s.queries[page] || '').trim().toLowerCase()
  const match = (value) => String(value).toLowerCase().includes(query)
  const stripe = (i, y, band = '#634163', h = 20) => {
    if (i % 2 === 0) box(band, 22, y, 196, h)
  }
  function command(label, x, y, w = 65, bg = violet, a = '提示:' + label) {
    block(label, a, x, y, w, 17, bg, bg === corn ? ink : white, 12)
  }
  function link(label, action, x, y, w = 178, color = white, stroke = red) {
    text(label, x, y + 9, w, 12, color, false, stroke)
    hit(label, action, x, y, w, 18)
  }
  function pager(data, per, draw) {
    const count = Math.ceil(data.length / per)
    const idx = Math.min(Math.max(0, count - 1), Math.max(0, s.offsets[page] || 0))
    if (!data.length) text('没有匹配的记录', 30, 146, 174, 12, '#d6d7f0', true)
    data.slice(idx * per, (idx + 1) * per).forEach((e, i) => draw(e, i, i + idx * per))
    if (count < 2) return
    const h = 230 / count
    box('#000', 214, 45, 2.5, 230)
    box(gold, 214, 45 + h * idx, 2.5, h)
    if (idx + 1 < count) goldButton('↓', '翻页:' + (idx + 1), 89, 291)
    if (idx > 0) goldButton('↑', '翻页:' + (idx - 1), 168, 291)
  }
  function info(title, lines, color = plum) {
    panel(title, color)
    multiline(lines, 30, 61, 176, 12, white, 16)
  }
  function statLines(y) {
    stats.forEach((v, i) =>
      text(v, 30, y + i * 18, 176, 12, white, false, i === 0 ? red : i === 1 ? '#0000ef' : ''),
    )
  }
  function tabs(labels, active, action, y, base = corn, x = 30) {
    labels.forEach((v, i) => {
      const w = (v.length + 1) * 12 + 5
      if (active === i) {
        text(v, x, y + 9, w - 5)
        x += w - 11
      } else {
        command(v, x, y, w, base, action + ':' + i)
        x += w + 2
      }
    })
  }
  if (Object.hasOwn(menus, page)) {
    panel(page)
    menus[page].forEach((v, i) => {
      const y = 53 + i * 20
      stripe(i, y)
      const next = ['城市传送', '技能学校', '杂货铺'].includes(v) ? v : '提示:' + v
      command(v, 30, y + 1, 17 + v.length * 12, page === '馆驿' && !i ? red : violet, next)
    })
  } else if (page === '钱庄') {
    panel(page)
    text('您目前有0两0金砖', 30, 47, 173, 12, gold)
    money.forEach((v, i) =>
      command(v, 30 + 90 * (i % 2), 56 + 18 * Math.floor(i / 2), 65, i === 7 ? red : violet),
    )
  } else if (page === '广场') {
    panel(page)
    ;[['寺庙'], ['桃园', '孔庙'], ['比武场', '副本']].forEach((list, i) => {
      const y = 53 + i * 20
      stripe(i, y)
      list.forEach((v, j) => command(v, 30 + j * 90, y + 1, v.length * 12 + 17))
    })
  } else if (page === '城市传送') {
    panel('馆驿›城市传送')
    text('本州传送', 30, 48, 176)
    link('汝南', '地点:汝南', 30, 57)
    text('去往其它州', 30, 84, 176)
    ;['向东往徐州区', '向北往兖州区', '向西北往司隶区', '向南往淮南区'].forEach((v, i) =>
      link(v, '地点:' + v, 30, 93 + i * 18),
    )
  } else if (kind === '地点') {
    info(arg, '仅供查看路线。打开地图索引可以查找地点，不会移动实际角色。')
    command('地图索引', 30, 130, 65, blue, '查看地图')
  } else if (page === '技能学校') {
    panel(page)
    ;[
      '舍命一击',
      '排山倒海',
      '固若金汤',
      '副将技能学习',
      '副将技能升级',
      '研习神将技',
      '主将独技能',
      '副将独技能',
    ].forEach((v, i) => {
      const y = 38 + i * 18
      link(v, i === 0 ? '技能说明' : '提示:' + v, 30, y, 116)
      if (!i) text('(1级)', 82, y + 9, 43)
      if (i < 3) command(i ? '学习' : '升级', 152, y, 41)
    })
  } else if (page === '我的装备') {
    panel('装备物品', navy)
    text('我的装备(负重64/260)', 30, 48, 172, 12, gold)
    gears.forEach(([slot, v], i) => {
      const y = 56 + 18 * i
      text(slot + ':', 30, y + 9, 36)
      link(v + '(绑)', '装备资料:' + i, 67, y, 85)
      command('卸下', 155, y, 41, blue)
    })
    statLines(174)
  } else if (kind === '装备资料') {
    const [slot, v] = gears[Number(arg)]
    info(v, '部位　' + slot + '。该物品已装备。', navy)
    command('卸下', 30, 120, 45, blue)
  } else if (kind === '物品资料') {
    const [v, num, extra] = inventory[s.bag][Number(arg)]
    const [effect, level, desc] = medicine[v.replace('(绑)', '')] || [
      extra || s.bag,
      '数量 ' + num,
      '背包中的示例物品。',
    ]
    panel(v, navy)
    box('#d1cec2', 160, 43, 50, 50)
    frame(160, 43, 50, 50, '#120010')
    text('◆', 161, 68, 48, 47, '#64001c', true)
    text('?', 163, 68, 44, 28, white, true)
    text('名称:' + v, 30, 48, 124)
    text(effect, 30, 66, 124)
    text(level, 30, 84, 125)
    text('介绍:', 30, 102, 174)
    multiline(desc, 30, 121, 175, 12, '#d3d3e5', 16)
    command(s.bag === '装备' ? '装备' : '使用', 30, 169, 41)
  } else if (page === '头像列表') {
    panel('选择演示头像', navy)
    const faces = [
      'r1n_h',
      'r1_h',
      'r2n_h',
      'r2_h',
      'r3n_h',
      'r3_h',
      'r1n_h50',
      'r1_h50',
      'r2n_h50',
      'r2_h50',
      'r3n_h50',
      'r3_h50',
    ]
    faces.forEach((key, i) => {
      const x = 31 + (i % 4) * 45,
        y = 59 + Math.floor(i / 4) * 45
      box('#24244c', x, y, 38, 38)
      image(key, x + 3, y + 3, 32, 32)
      frame(x, y, 38, 38, s.avatar === key ? gold : '#8181b1')
      hit('演示头像 ' + (i + 1), '头像:' + key, x, y, 38, 38, s.avatar === key)
    })
    multiline('只更换当前小窗的演示头像，关闭后恢复。', 30, 210, 174, 12, '#c1d5ff')
  } else if (page === '技能') {
    panel(page, navy)
    stripe(0, 53, '#182052')
    text('1.', 30, 63, 16)
    link('舍命一击', '技能说明', 49, 54, 58)
    text('(1级)', 107, 63, 48)
    command('技能说明', 30, 74, 65, blue, '技能说明')
  } else if (page === '技能说明') {
    info('舍命一击', '当前技能等级为1级。可在许昌的官府进入技能学校查看学习和升级入口。', navy)
    command('技能学校', 30, 139, 65, blue, '技能学校')
  } else if (page === '训练') {
    panel(page)
    command('接受训练', 30, 38, 65, red)
    let x = 30
    ;['正在训练', '完成训练', '说明'].forEach((v, i) => {
      const w = v.length * 12 + 17
      if (i === s.training) {
        text(v, x, 65, w - 14)
        x += w - 13
      } else {
        command(v, x, 56, w, violet, '训练页:' + i)
        x += w + 2
      }
    })
    if (s.training === 2) {
      text('每次可选择1至10小时', 30, 84, 180)
      ;[
        ['15–40', 60, 100],
        ['41–70', 80, 150],
        ['71–99', 100, 200],
        ['100–119', 120, 300],
      ].forEach(([stage, cost, exp], i) => {
        text(stage + '级　每小时' + cost + '金砖', 30, 108 + i * 42, 175)
        text('可得' + exp + '次标准经验', 30, 124 + i * 42, 173, 12, gold)
      })
    } else text(s.training ? '暂无已完成的训练' : '目前没有人在修炼', 30, 84, 176)
  } else if (page === '擂台') {
    panel('')
    const events = [
      ['进入派战资格赛', '周一至周五 20:00–21:00'],
      ['进入赤壁大战', '周一 21:00–22:00'],
      ['进入个人斗将', '周三、周五 21:00–22:30'],
      ['进入帮派大战', '查看帮派对战安排'],
      ['赛季制排位赛', '周二、周四 21:00–23:00'],
    ]
    events.forEach(([v, desc], i) => {
      command(v, 30, 38 + 44 * i, 18 + v.length * 12, i === 4 ? red : violet)
      text(desc, 30, 65 + i * 44, 176, 11.5)
    })
    text('时间为演示样例', 30, 273, 176, 10, '#cfbfde')
  } else if (page === '组队') {
    panel(page, navy)
    stripe(0, 53, '#182052')
    command('建立队伍', 30, 54, 65, corn)
    command('刷新', 98, 54, 41, corn, '刷新列表')
    text('(建立队伍后玩家成为队长)', 30, 83, 179)
    stripe(2, 93, '#182052')
    link('(队) 江枫', '队伍详情', 30, 94, 95)
    text('(5/5)', 132, 103, 64)
  } else if (page === '队伍详情') {
    panel('队伍成员', navy)
    rosters.slice(0, 5).forEach((v, i) => {
      stripe(i, 53 + i * 20, '#182052')
      link((i ? '队员　' : '队长　') + v, '名片:' + v, 30, 54 + i * 20)
    })
  } else if (page === '排行') {
    panel('排行榜')
    stripe(0, 53)
    stripe(2, 93)
    tabs(groups, s.rankGroup, '榜单', 54)
    tabs(rankings.slice(0, 4), s.rankType, '排行项', 74, '#d95000')
    tabs(rankings.slice(4), s.rankType - 4, '排行尾', 94, '#d95000')
    box('#bca4b5', 30, 117, 176, 0.8)
    text('活力值低于30不在排行中', 30, 127, 175, 12, red)
    stripe(4, 133)
    command('更多', 30, 134, 41, violet, '轮换排行')
    const order = (s.rankGroup === 1 ? guilds : rosters).map(
      (_, i, a) => a[(i + s.rankType * 3 + s.rankGroup) % a.length],
    )
    pager(order, 6, (v, i, j) => {
      const y = 153 + i * 20
      stripe(i + 1, y)
      text(j + 1 + '.', 30, y + 10, 22)
      const label = s.rankGroup === 2 ? '副将' + v : v
      link(label, '名片:' + label, 53, y + 1, 84)
      text('(' + (98 - 2 * j) + '级)', 130, y + 10, 72)
    })
  } else if (page === '帮派' || page === '好友') {
    const guild = page === '帮派'
    panel(guild ? '帮派' : '好友(0/0)')
    stripe(0, 53)
    text(guild ? '帮派名称:' : '昵称/ID', 30, 63, guild ? 56 : 47)
    command('搜索', guild ? 127 : 151, 54, 41, violet, '查询')
    if (guild) {
      tabs(['声望', '活力', '人数'], ['声望', '活力', '人数'].indexOf(s.sort), '排序项', 74)
      box('#bca4b5', 30, 96, 176, 0.8)
      stripe(2, 101)
      command('受邀信息', 30, 102, 65, violet, '受邀信息')
    } else text('搜索示例玩家', 30, 88, 175, 11, gold)
    const list = (guild ? guilds : rosters)
      .map((name, i) => ({
        name,
        id: i + 101,
        声望: 890 - 42 * i,
        活力: 100 + ((i * 137) % 600),
        人数: 13 + ((i * 13) % 70),
      }))
      .filter((v) => match(v.name) || (!guild && match(v.id)))
    if (guild) list.sort((a, b) => b[s.sort] - a[s.sort])
    pager(list, 8, (v, i) => {
      const y = 121 + 20 * i
      stripe(i + 1, y)
      link(v.name + '(' + (guild ? v[s.sort] : v.id) + ')', '名片:' + v.name, 30, y + 1, 118)
      command(guild ? '加入' : '添加', 150, y + 1, 41)
    })
  } else if (kind === '名片' || (kind === '玩家' && arg)) {
    const name = arg || '玩家'
    const isGuild = guilds.includes(name)
    panel(isGuild ? '帮派资料' : '人物资料', navy)
    image('r2_h50', 160, 51, 41, 41)
    text(name, 30, 61, 115, 14, gold)
    text(isGuild ? '示例帮派' : '示例玩家', 30, 81, 110)
    text(isGuild ? '驻地:许昌' : '所在地:许昌', 30, 103, 160)
    command(isGuild ? '加入帮派' : '添加好友', 30, 127, 65)
  } else if (page === '受邀信息' || page === '邮件' || page === '消息') {
    panel(page)
    text('离线演示，暂无' + page, 30, 63, 175)
  } else if (page === '宝库') {
    panel('购买宝物')
    stripe(0, 53)
    command('获取金砖', 30, 54, 65, red)
    command('求助客服', 98, 54, 65)
    const cats = Object.keys(goods)
    let x = 30
    for (const v of cats) {
      if (v === s.shop) {
        text(v, x, 83, 35)
        x += v.length * 12 + 2
      } else {
        command(v, x, 74, 17 + 12 * v.length, v === '招贤' ? red : corn, '商品:' + v)
        x += 19 + v.length * 12
      }
    }
    box('#bca4b5', 30, 96, 176, 0.8)
    pager(goods[s.shop], 9, ([v, price], i) => {
      const y = 101 + 20 * i
      stripe(i, y)
      link(v + (price ? '(' + price + '金砖)' : ''), '宝物详情:' + v, 30, y + 1, 132)
      command('购买', 163, y + 1, 41)
    })
  } else if (kind === '宝物详情') {
    info(arg, '宝库仅展示示例物品，价格以游戏内为准。这里不会产生订单。')
  } else if (page === '公告' || page === '攻略') {
    const guide = page === '攻略'
    panel(page, guide ? green : plum)
    const list = guide ? articles : notices
    list.forEach(([title], i) => {
      const y = 53 + 20 * i
      stripe(i, y, guide ? '#426a39' : '#634163')
      text('新', 30, y + 10, 13, 12, red)
      text(title, 45, y + 10, 121, 11.8)
      const act = guide && !i ? '跑环地点' : page + '详情:' + i
      hit(title, act, 26, y + 1, 139, 18)
      command('查看', 171, y + 1, 39, '#8d0388', act)
    })
  } else if (kind === '公告详情' || kind === '攻略详情') {
    const [title, body] = (kind === '公告详情' ? notices : articles)[Number(arg)]
    info(title, body, kind === '公告详情' ? plum : green)
  } else if (page === '跑环地点') {
    panel('跑环任务怪物分布', green)
    command('查找', 149, 45, 55, violet, '查询')
    const matches = ringIndex(catalog).filter((v) => match(v.name) || match(v.place) || match(v.id))
    text('电脑版资料　共' + matches.length + '条', 30, 74, 175, 11, gold)
    pager(matches, 10, (v, i) => {
      const y = 83 + i * 20
      stripe(i, y, '#426a39')
      text(v.name, 29, y + 10, 83, 11.5)
      text(v.place, 115, y + 10, 91, 11.5, '#fff296')
      hit(v.name + ' · ' + v.place, '跑环详情:' + v.id, 25, y + 1, 186, 18)
    })
  } else if (kind === '跑环详情') {
    const entry = ringIndex(catalog).find((v) => String(v.id) === arg)
    info(entry?.place || '地点', '电脑版地图编号 ' + arg + '。以当前游戏内的任务描述和开放区域为准。', green)
    command('地图索引', 30, 142, 70, blue, '查看地图')
  } else return false
  return true
}
