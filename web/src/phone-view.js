// The device view uses a 240 x 320 logical grid. The captured game viewport
// is 719 x 1220 after the Android status bar is excluded. No device data or
// network requests are used. The default skin is drawn locally.
import { newPageState, subAction, drawSubpage } from './phone-pages.js'
const shortcuts = [
  '好友',
  '物品',
  '消息',
  '排行',
  '任务',
  '副将',
  '邮件',
  '宝库',
  '玩家',
  '更多',
  '频道',
  '发言',
]
const shortcutKeys = '123456789*0#'
export function shortcutAction(key) {
  const name = shortcuts[shortcutKeys.indexOf(key)]
  return { 更多: '聊天', 频道: '频道列表', 发言: '提示:发言' }[name] || name
}
export const width = 719,
  height = 1220
const white = '#fff',
  gold = '#ffed00',
  red = '#f00',
  blue = '#1313ff',
  navy = '#000031',
  purple = '#310031'
const tabs = ['人物', '设施', '移动', '功能']
const npcs = ['刮刮卡大使', '三国名将', '称号使者', '陈群']
const places = ['医馆', '钱庄', '馆驿', '市场', '广场', '官府', '战场']
const icons = [1, 3, 2, 7, 10, 14, 13]
const commands = '状态 物品 副将 组队 排行 好友 邮件 任务 擂台 帮派 训练 宝库 公告 攻略 登出'.split(' ')
const faces = ['r1n_h', 'r1_h50', 'r1_h', 'r1_h', 'r1n_h50', 'r1n_h50', 'r1_h']
const players = ['江枫', '小将', '行云', '九州', '萤火', '临风', '江月']
const tasks = ['逐虎驱狼', '赏金猎人', '称号任务', '合成矿石', '斩杀逃兵', '招贤纳士', '赏金猎人', '英雄救美']
// The two bounty rows have the same caption but different objectives.
const objectives = [
  ['24级后与陈群交谈', '级别大于24级', '许昌', '陈群'],
  ['击败50个草寇后交给捕头复核。', '击败50个草寇', '村东竹林', '捕头'],
  ['招降一名打手，再找称号使者。', '拥有打手副将', '下邳', '称号使者'],
  ['到铁匠铺，将两份1级金矿合为2级金矿，交给淘金者。', '持有一份2级金矿'],
  ['击败30名逃兵，前往萧县找监军御史。', '无'],
  ['找到山贼，与他交谈。', '无', '新手村', '山贼'],
  ['达到12级后向捕头领取悬赏令。', '无'],
  ['前往村北山林，找老鸨交谈。', '无'],
]
const channels = ['区', '派', '商', '世']
const chats = [
  [
    ['20:13', '江枫', '许昌的陈群就在人物列表里，点名字能查看资料。'],
    ['20:09', '行云', '我先去看看任务。'],
  ],
  [['20:10', '临风', '今晚在许昌集合。']],
  [['19:50', '江月', '大家可以在市场查看物品。']],
  [['19:42', '小将', '初到许昌，请多关照！']],
]
const inventories = {
  药品: [
    ['金创药(绑)', '(40)'],
    ['麻沸散', '(25)'],
    ['回春汤(绑)', '(20)'],
    ['回春汤', '(5)'],
    ['清泉液(绑)', '(12)'],
    ['花蜜酒(绑)', '(40)'],
    ['清泉液', '(16)'],
  ],
  装备: [
    ['如意手环(绑)', '(1级)', '精力 +200'],
    ['草鞋', '(1级)', '速度 +10'],
    ['家传宝衣', '(1级)', ''],
  ],
  矿石: [['铁矿石', '(6)']],
  杂物: [['行囊', '(1)']],
}
export function phoneState() {
  return { ...newPageState(), tab: 0, stack: [], channel: 0, quick: false, tip: '', bag: '药品', heroPart: 0 }
}
export function mapQuery(page) {
  if (page === '许昌郊外') return page
  const [op, val] = (page || '').split(':')
  if (op === '指引') return objectives[Number(val)]?.[2] || ''
  if (op === '地点') return val.replace(/^向.*往/, '').replace(/区$/, '')
  if (op === '跑环详情') return val
  return ''
}
export function phoneAction(s, a) {
  s.tip = ''
  if (a === '关闭') return
  if (a === '返回') {
    if (s.quick) s.quick = false
    else s.stack.pop()
    return
  }
  s.quick = false
  const [op, val] = a.split(':')
  if (subAction(s, op, val)) return
  if (op === '页签') {
    s.tab = Number(val)
    return
  }
  if (op === '系统菜单' && s.stack.at(-1) === a) {
    s.stack.pop()
    return
  }
  if (op === '选频道') {
    s.channel = Number(val)
    s.stack.pop()
    return
  }
  if (op === '频道') {
    s.channel = Number(val)
    return
  }
  if (op === '分类') {
    s.bag = val
    return
  }
  if (op === '资料页') {
    s.heroPart = Number(val)
    return
  }
  if (op === '提示') {
    s.tip = '离线演示 · ' + val + '未执行'
    return
  }
  if (op === '快捷键') {
    s.quick = true
    return
  }
  if (op === '状态') s.heroPart = 0
  if (op === '物品') s.bag = '药品'
  if (op === '首页') {
    s.stack = []
    s.tab = 0
    return
  }
  if (op === '登出' || op === '工作台') return 'desk'
  if (op === '战斗预览') return 'battle'
  if (op === '计划进度') return 'tasks'
  if (op === '查看地图') return 'maps'
  if (s.stack.at(-1) !== a) s.stack.push(a)
}
export function drawPhone(canvas, skin, s, catalog) {
  const c = canvas.getContext('2d')
  c.setTransform(width / 240, 0, 0, height / 320, 0, 0)
  c.imageSmoothingEnabled = false
  const hits = []
  const page = s.stack.at(-1) || ''
  const image = (id, ...args) => c.drawImage(skin[id], ...args)
  const box = (fill, x, y, w, h) => {
    c.fillStyle = fill
    c.fillRect(x, y, w, h)
  }
  function frame(x, y, w, h, top, bottom = top, weight = 0.6) {
    box(top, x, y, w, weight)
    box(top, x, y, weight, h)
    box(bottom, x, y + h - weight, w, weight)
    box(bottom, x + w - weight, y, weight, h)
  }
  function hit(label, action, x, y, w, h, pressed) {
    hits.push({
      label,
      action,
      pressed,
      style: { left: x / 2.4 + '%', width: w / 2.4 + '%', top: y / 3.2 + '%', height: h / 3.2 + '%' },
    })
  }
  function text(v, x, y, w, size = 12, color = white, centred = false, stroke = '', bold = false) {
    c.font = (bold ? 'bold ' : '') + size + 'px SimHei, "Microsoft YaHei", sans-serif'
    c.textAlign = centred ? 'center' : 'left'
    c.textBaseline = 'middle'
    const xx = centred ? x + w / 2 : x
    if (stroke) {
      c.lineJoin = 'round'
      c.lineWidth = 1.35
      c.strokeStyle = stroke
      c.strokeText(v, xx, y, w)
    }
    c.fillStyle = color
    c.fillText(v, xx, y, w)
  }
  function multiline(v, x, y, w, size = 12, color = white, step = 15) {
    const letters = Array.from(v),
      max = Math.floor(w / size)
    while (letters.length) {
      let length = Math.min(max, letters.length)
      if (letters.length > length && '。，、！：？'.includes(letters[length])) length++
      text(letters.splice(0, length).join(''), x, y, w, size, color)
      y += step
    }
  }
  function block(label, act, x, y, w, h, base = '#b520bd', color = white, size = 12) {
    box(base, x, y, w, h)
    frame(x, y, w, h, '#ffffff99', '#19002788')
    text(label, x + 1, y + h / 2, w - 2, size, color, true)
    hit(label, act, x, y, w, h)
  }
  function goldButton(label, act, x, y, w = 65, h = 24) {
    image('gln_but', x, y, w, h)
    text(label, x + 2, y + h / 2, w - 4, 14, '#ff1400', true, '#ffffe7', true)
    hit(label, act, x, y, w, h)
  }
  function banner() {
    image('tit_bg', 0, 0, 240, 20)
    text('许昌', 40, 10, 160, 12, white, true, '#233534')
    text('系', 219, 10, 20, 14, '#ed2311', true, '#fff1a3', true)
    hit('系统菜单', '系统菜单', 215, 0, 25, 21)
    // Persistent disclosure and a direct route back to the user's own archive.
    box('#0b1c22dc', 1, 2, 47, 16)
    frame(1, 2, 47, 16, '#d3af63')
    text('离线演示', 2, 10, 45, 10, '#ffe492', true)
    hit('离线演示 · 返回档案', '工作台', 0, 0, 50, 20)
  }
  function hud() {
    image('sc_bg_1', 0, 24, 107, 74)
    image('sc_bg_2', 0, 98, 3, 80)
    image('sc_bg_3', 102, 98, 5, 80)
    image('sc_bg_4', 3, 173, 99, 5)
    image(s.avatar, 4, 38, 30, 28)
    text('许昌小将', 38, 35, 60, 12, white, false, '#100900')
    for (const [y, fill, v] of [
      [44, '#ea2005', 1913 / 2139],
      [54, '#200bfc', 1],
    ]) {
      box('#1e0024', 36, y, 64, 6)
      box(fill, 36, y, 64 * v, 6)
      box('#ffffff40', 36, y + 0.4, 64 * v, 1)
      box('#0004', 36, y + 5, 64 * v, 1)
    }
    hit('人物资料', '状态', 3, 27, 99, 39)
    if (s.tab === 2) {
      image('map_tit', 3, 79, 99, 18)
      text('豫州', 12, 88, 81, 12, '#232022', true)
      miniMap()
      hit('地图索引', '查看地图', 3, 79, 99, 94)
    } else {
      image('sc_fjbg', 4, 67, 98, 26)
      hit('副将列表', '副将', 4, 67, 98, 26)
      box('#211400', 3, 99, 99, 74)
      frame(3, 99, 99, 74, '#ffdf24', '#a18f3b', 1)
      text('职业:23级武士', 10, 109, 88, 12)
      text('银:0', 10, 123, 87, 12)
      text('金:0', 10, 137, 87, 12, gold)
      text('升级还需经验:', 10, 152, 87, 12, '#c2d1e9')
      text('5108', 30, 166, 64, 12, '#c2d1e9')
      hit('查看状态', '状态', 3, 99, 99, 74)
    }
  }
  function miniMap() {
    // Local, schematic province map. Vary terrain by region, then paint roads and marker.
    const fields = [
      ['#70894d', '#809753', '#799251', '#788d52'],
      ['#47774d', '#457841', '#4b7c48', '#52814e'],
      ['#47713f', '#4b7642', '#507445', '#426c43'],
    ]
    let seed = 24
    for (let y = 0; y < 73; y++) {
      for (let x = 0; x < 98; x++) {
        seed = (seed * 16807) % 2147483647
        const ridge = 3 * Math.sin(x * 0.14) + 2 * Math.cos(y * 0.35) + Math.sin((x + y) * 0.32)
        const region = x < 19 + ridge || x > 76 + ridge || y > 44 + ridge ? (x + y > 111 ? 2 : 1) : 0
        const tone = seed % 4
        const fill =
          y + x < 14 + ridge ? '#999690' : x < 26 && y > 61 + ridge ? '#787450' : fields[region][tone]
        box(fill, 3 + x, 99 + y, 1.15, 1.2)
      }
    }
    const lines = [
      [
        [4, 146],
        [14, 142],
        [24, 143],
        [30, 139],
        [37, 144],
        [47, 144],
        [56, 137],
        [59, 128],
        [73, 128],
        [79, 120],
        [87, 100],
      ],
      [
        [31, 99],
        [26, 107],
        [22, 112],
        [27, 119],
        [28, 126],
        [33, 129],
        [34, 137],
        [30, 139],
      ],
      [
        [59, 101],
        [50, 108],
        [40, 112],
        [30, 115],
        [26, 117],
      ],
      [
        [97, 100],
        [89, 110],
        [86, 117],
        [81, 122],
        [81, 132],
        [87, 138],
        [101, 145],
      ],
      [
        [81, 121],
        [91, 120],
        [101, 114],
      ],
      [
        [4, 148],
        [16, 152],
        [25, 158],
        [26, 165],
        [40, 172],
      ],
      [
        [45, 172],
        [52, 167],
        [61, 167],
        [66, 162],
        [79, 163],
        [86, 156],
        [94, 156],
        [101, 161],
      ],
    ]
    for (const points of lines) {
      c.beginPath()
      for (const [x, y] of points) c.lineTo(x, y)
      c.lineJoin = 'round'
      c.lineWidth = 2.2
      c.strokeStyle = '#aeb59d'
      c.stroke()
    }
    box('#0bd1ea', 52, 130, 10, 8)
    box('#153474', 53, 127, 8, 5)
    for (const [size, color] of [
      [16, '#002f64'],
      [14, white],
      [11, '#ef1309'],
    ]) {
      c.beginPath()
      c.moveTo(57 - size * 0.4, 134 - size * 0.35)
      c.lineTo(57 + size * 0.4, 134 - size * 0.35)
      c.lineTo(57, 134 + size * 0.53)
      c.closePath()
      c.fillStyle = color
      c.fill()
    }
    frame(3, 99, 99, 74, '#ffef4a', '#ac8a18', 1)
  }
  function exitSymbol() {
    c.beginPath()
    for (const [x, y] of [
      [118, 29],
      [126, 29],
      [126, 36],
      [130, 36],
      [122, 46],
      [114, 36],
      [118, 36],
    ])
      c.lineTo(x, y)
    c.closePath()
    const grad = c.createLinearGradient(0, 29, 0, 46)
    grad.addColorStop(0, '#ff4c00')
    grad.addColorStop(1, '#ffed00')
    c.fillStyle = grad
    c.fill()
    c.lineWidth = 0.9
    c.strokeStyle = white
    c.stroke()
    box('#36522b', 138, 42, 21, 6)
    for (let i = 0; i < 6; i++) {
      box('#b5a06d', 145 + Math.round(Math.sin(i * 0.7) * 2), 42 + i, 4 + i * 0.4, 1.2)
    }
    for (const [x, y] of [
      [142, 36],
      [155, 41],
      [141, 44],
    ]) {
      box('#5b3915', x, y, 1.5, 6)
      box('#124c19', x - 3, y - 3, 6, 6)
      box('#418831', x - 2, y - 4, 4, 5)
      box('#69a93c', x - 1, y - 4, 2, 2)
    }
  }
  function diamond(x, y) {
    c.beginPath()
    c.moveTo(x, y - 15)
    c.lineTo(x + 16, y)
    c.lineTo(x, y + 15)
    c.lineTo(x - 16, y)
    c.closePath()
    const g = c.createLinearGradient(x, y - 15, x, y + 15)
    g.addColorStop(0, '#ff9c00')
    g.addColorStop(0.45, '#fff000')
    g.addColorStop(1, '#ff9900')
    c.fillStyle = g
    c.fill()
    c.strokeStyle = '#1d1000'
    c.lineWidth = 0.9
    c.stroke()
    text('对话', x - 14, y, 28, 13, '#0808ff', true, white, true)
  }
  function menu() {
    for (const [num, y, h] of [
      [5, 26, 40],
      [6, 66, 40],
      [7, 106, 40],
      [8, 146, 8],
      [9, 154, 25],
    ])
      image('sc_bg_' + num, 106, y, 133, h)
    image('sc_gn_' + (s.tab + 1), 162, 154, 60, 20)
    const step = s.tab === 0 ? 17 : 24
    for (let y = 25 + step; y < 152; y += step) box('#b28c56', 109, y, 126, 1)
    if (s.tab === 0) {
      npcs.forEach((n, i) => {
        const mid = 35 + i * 17,
          dx = i % 2 ? 218 : 192
        text(n, 115, mid, 62, 12, white, false, '#1a0c08')
        hit(n, '人物:' + n, 109, mid - 8, 66, 16)
        diamond(dx, mid)
        hit('对话 ' + n, '对话:' + n, dx - 15, mid - 8, 30, 16)
      })
    } else if (s.tab === 1) {
      places.forEach((name, i) => {
        const x = 112 + (i % 2) * 62,
          y = 37 + Math.floor(i / 2) * 24
        image('ss_m_' + icons[i], x, y - 10, 23, 20)
        text(name, x + 22, y, 36, 12, white, false, '#211c12')
        hit(name, name, x - 2, y - 11, 61, 22)
      })
    } else if (s.tab === 2) {
      exitSymbol()
      text('许昌郊外', 170, 37, 60, 12, white, false, '#182580')
      hit('许昌郊外', '许昌郊外', 110, 26, 125, 23)
    } else {
      commands.forEach((name, i) => {
        const x = 112 + (i % 3) * 44,
          mid = 38 + Math.floor(i / 3) * 24
        image('sc_gn_i', x + 6, mid - 10, 31, 20)
        text(name, x, mid, 31, 12, white, false, '#251402')
        hit(name, name, x - 3, mid - 11, 42, 22)
      })
    }
  }
  function tabbar() {
    tabs.forEach((name, i) => {
      const on = s.tab === i,
        x = i * 60,
        base = on ? 'gnk_s1' : 'gnk_1'
      if (!i) image(base, x, 178, 60, 30)
      else {
        image(base, 4, 0, 1, 30, x, 178, 60, 30)
        image(base, 0, 0, 3, 30, x, 178, 3, 30)
        image(base, 57, 0, 3, 30, x + 57, 178, 3, 30)
        const w = on ? 54 : 51,
          h = on ? 22 : 19
        image(on ? 'gnk_s' : 'gnk_n', 0, (i - 1) * h, w, h, x + (60 - w) / 2, 178 + (30 - h) / 2, w, h)
      }
      hit(name, '页签:' + i, x, 178, 60, 30, on)
    })
    box('#000', 0, 208, 240, 28)
    faces.forEach((face, i) => {
      image(face, 4 + i * 24, 211, 21, 21)
      hit('附近玩家 ' + players[i], '玩家:' + players[i], 3 + i * 24, 209, 23, 26)
    })
    text('更多(7)', 177, 223, 62, 12, '#acb5ff')
    hit('更多玩家', '玩家', 175, 208, 65, 28)
  }
  function chat(full) {
    const top = full ? 21 : 236
    for (let y = top; y < 320; y += 85) {
      image('chat_bg1', 0, y, 120, 85)
      image('chat_bg2', 120, y, 120, 85)
    }
    box('#172426aa', 0, top + 3, 240, 16)
    if (!full) {
      c.beginPath()
      c.moveTo(0, 239)
      c.lineTo(69, 239)
      c.lineTo(62, 255)
      c.lineTo(0, 255)
      c.closePath()
      const sheen = c.createLinearGradient(0, 239, 0, 255)
      sheen.addColorStop(0, '#fee07a')
      sheen.addColorStop(0.36, '#eeb04e')
      sheen.addColorStop(0.52, '#bd6416')
      sheen.addColorStop(1, '#d08b18')
      c.fillStyle = sheen
      c.fill()
      c.lineWidth = 0.8
      c.strokeStyle = '#ffe981'
      c.stroke()
      text('快捷键', 2, 247, 59, 12, '#fff89f', true, '#653400', true)
      hit('快捷键', '快捷键', 0, 236, 70, 20)
    }
    channels.forEach((label, i) => {
      const x = 119 + i * 30
      if (s.channel === i) {
        c.beginPath()
        c.moveTo(x, top + 3)
        c.lineTo(x + 25, top + 3)
        c.lineTo(x + 33, top + 19)
        c.lineTo(x + 8, top + 19)
        c.closePath()
        c.fillStyle = '#aaa9af'
        c.fill()
      }
      text(label, x + 3, top + 11, 28, 12, i < 2 || i === s.channel ? white : red, true)
      hit(label + '频道', '频道:' + i, x, top + 1, 30, 19, i === s.channel)
    })
    let y = top + 29
    for (const [time, name, msg] of chats[s.channel]) {
      text(time, 6, y, 40, 12)
      text(name, 47, y, 27, 12, gold)
      text(':' + msg.slice(0, 11), 73, y, 160, 12)
      if (msg.length > 11) {
        y += 14
        text(msg.slice(11), 6, y, 226, 12)
      }
      y += 14
    }
    if (full) {
      goldButton('返回', '返回', 8, 291)
      goldButton('刷新', '提示:刷新', 89, 291)
      goldButton('发言', '提示:发言', 168, 291)
    } else {
      text('发', 215, 278, 22, 14, '#91a4a5', true, '#263b40')
      text('言', 215, 294, 22, 14, '#91a4a5', true, '#263b40')
      hit('发言', '提示:发言', 213, 262, 26, 53)
      hit('聊天记录', '聊天', 1, 257, 211, 62)
    }
  }
  function quick() {
    hits.length = 0
    box('#000', 21, 60, 198, 179)
    frame(21, 60, 198, 179, '#919191', '#404040', 1)
    text('快捷键列表', 25, 76, 190, 12, white, true)
    shortcuts.forEach((v, i) => {
      const x = 35 + 60 * (i % 3),
        y = 87 + 30 * Math.floor(i / 3)
      block(shortcutKeys[i] + '-' + v, shortcutAction(shortcutKeys[i]), x, y, 51, 21, '#686cff')
      if (!i) frame(x - 1, y - 1, 53, 23, gold)
    })
    goldButton('返回', '返回', 24, 211)
  }

  function panel(title, color = purple) {
    for (let y = 21; y < 320; y += 110) {
      image('gnl_bk', 0, y, 22, 110)
      image('gnl_bk', 218, y, 22, 110)
    }
    box(color, 22, 21, 196, 299)
    text(title, 25, 32, 190, 13, white, true, red, true)
    goldButton('返回', '返回', 8, 291)
  }
  function row(v, a, i, color = white, start = 53, band = '#634163') {
    const y = start + i * 20
    if (i % 2 === 0) box(band, 22, y, 196, 20)
    text(v, 30, y + 10, 180, 12, color, false, color === white ? '#af0000' : '')
    if (a) hit(v, a, 23, y, 192, 20)
  }
  function tasksMenu() {
    panel('剧情任务')
    ;['区服公告', '活动公告', '游戏规则'].forEach((title, i) => {
      row('', null, i)
      text('（新）', 26, 63 + i * 20, 32, 12, red)
      text(title, 62, 63 + i * 20, 146, 12, gold)
      hit(title, '公告', 23, 53 + i * 20, 192, 20)
    })
    tasks.forEach((name, i) => row((!i ? '(主) ' : '') + name, '剧情:' + i, i + 3))
  }
  function details(i) {
    panel('任务')
    text('任务: ' + tasks[i], 30, 48, 178)
    text('任务提示:', 30, 66, 178)
    if (i === 0) {
      text('24级后，与', 30, 84, 61)
      text('【许昌】', 93, 84, 47, 12, red, false, white)
      text('陈群对话', 143, 84, 64)
      block('开启寻路', '寻路', 30, 92, 65, 17)
      text('任务要求: 级别大于24级', 30, 121, 178)
    } else {
      const [hint, need, place, npc] = objectives[i]
      multiline(hint, 30, 85, 178, 12, white, 17)
      if (place) {
        text('【' + place + '】', 30, 122, 76, 12, red, false, white)
        text(npc, 108, 122, 93)
        block('开启寻路', '指引:' + i, 30, 132, 65, 17)
      }
      multiline('任务要求: ' + need, 30, place ? 164 : 137, 178)
      block('查看计划进度', '计划进度', 30, 218, 95, 18)
    }
  }
  function npc(kind, name) {
    if (kind === '对话') {
      for (const y of [21, 263]) {
        image('chat_bg1', 0, y, 120, 58)
        image('chat_bg2', 120, y, 120, 58)
      }
      box('#000624', 0, 84, 240, 169)
      box('#000', 4, 88, 232, 138)
      frame(4, 88, 232, 162, '#b3aabb')
      image('npc_hgln', 11, 27, 50, 50)
      text(name, 64, 33, 150, 13, white, false, red)
      image(s.avatar, 179, 272, 45, 46)
      text('许昌小将', 119, 270, 56, 12, white, false, red)
      const msg = name === '陈群' ? '陈群：等你升到24级，再来许昌找我。' : '离线演示，当前没有可读取的对话。'
      multiline(msg, 10, 114, 213)
      text('➤ 返回', 74, 237, 92, 12, gold, true)
      hit('结束对话', '返回', 5, 226, 230, 24)
      goldButton('返回', '返回', 8, 291)
    } else {
      panel(name, '#002425')
      image('npc_hgln', 159, 43, 51, 51)
      text('级别: 未知', 30, 49, 120)
      text('生命: 0', 30, 67, 120)
      text('介绍:', 30, 85, 120)
      multiline(
        name === '陈群'
          ? '陈群，字长文，颍川人。曾任曹魏司空。达到主线任务要求后，可在许昌与他交谈。'
          : '演示人物。返回场景后，点姓名右边的对话按钮可打开交谈界面。',
        30,
        107,
        172,
        12,
        '#d2d4d6',
      )
    }
  }
  function bag() {
    panel(s.bag, navy)
    box('#182052', 22, 53, 196, 20)
    block('我的装备', '我的装备', 30, 54, 65, 17)
    text('负重64/260', 123, 63, 85, 12, gold)
    let x = 30
    for (const cat of Object.keys(inventories)) {
      if (cat === s.bag) {
        text(cat, x, 83, 26)
        x += 27
      } else {
        block(cat, '分类:' + cat, x, 74, 41, 17, '#ccb000', '#79005f')
        x += 43
      }
    }
    box('#bbb', 32, 96, 176, 1)
    const meds = s.bag === '药品'
    if (meds) {
      box('#182052', 22, 101, 196, 20)
      block('快速恢复', '提示:快速恢复', 30, 102, 65, 17, '#fa0000')
    }
    inventories[s.bag].forEach(([v, num, extra], i) => {
      const y = (meds ? 121 : 102) + i * (extra !== undefined ? 40 : 20)
      if (i % 2) box('#182052', 22, y, 196, 20)
      const w = Math.min(90, v.length * 11)
      text(v, 30, y + 10, w, 12, white, false, i < 2 ? red : blue)
      text(num, 32 + w, y + 10, 40)
      hit(v, '物品资料:' + i, 27, y, 115, 19)
      block(
        meds ? '使用' : s.bag === '装备' ? '装备' : '查看',
        meds || s.bag === '装备' ? '提示:操作物品' : '物品资料:' + i,
        147,
        y + 1,
        41,
        17,
      )
      if (extra) text(extra, 30, y + 30, 135, 12, gold)
    })
  }
  function hero() {
    panel('山海关区-许昌小将（演示）', navy)
    if (!s.heroPart) image(s.avatar, 162, 44, 44, 48)
    const lines = s.heroPart
      ? [
          '击败: 0人',
          '配偶: 无',
          '',
          '魅力值: 0',
          '属性点分配:0未分配',
          '副将: 无',
          '坐骑: 无',
          '气血:1913/2139',
          '精力:1124/1124',
          '攻击:2017',
          '速度:43',
          '防御:466',
          '负重:64/260',
          '个人信息（演示）',
        ]
      : [
          '职业:23级武士',
          '称号: 村民',
          '',
          '升级: 需5108经验',
          '升级效率:200.0%',
          '体力值:0      (无体力中)',
          '钱:0金 0两',
          '绑定银: 0两',
          '活力值:0',
          '摊位: 无',
          '居住地: 新手村',
          '房产: 无',
          '帮派: 无',
          '击败: 0人',
        ]
    lines.forEach((v, i) =>
      text(
        v,
        30,
        48 + 18 * i,
        i < 3 ? 120 : 180,
        12,
        !s.heroPart && i === 6 ? gold : white,
        false,
        s.heroPart
          ? i === 8
            ? blue
            : [3, 7, 13].includes(i)
              ? red
              : ''
          : [4, 5, 7, 8, 9, 11].includes(i)
            ? red
            : '',
      ),
    )
    if (!s.heroPart) block('更换头像', '头像列表', 30, 74, 65, 17, '#696aff')
    else {
      block('查看技能', '技能', 30, 75, 65, 17, '#696aff')
      block('查看', '提示:属性点分配', 147, 111, 41, 17, '#696aff')
      block('坐骑配置', '提示:坐骑配置', 80, 147, 65, 17, '#696aff')
    }
    box('#000', 214, 45, 3, 235)
    box(gold, 214, s.heroPart ? 172 : 45, 3, 108)
    goldButton(s.heroPart ? '↑' : '↓', '资料页:' + (s.heroPart ? 0 : 1), 89, 291)
  }
  function other() {
    const [kind, arg] = page.split(':')
    if (
      drawSubpage(
        page,
        s,
        { panel, block, text, box, frame, hit, image, multiline, goldButton },
        catalog,
        inventories,
      )
    )
      return
    if (kind === '指引') {
      const [hint, , place, npc] = objectives[Number(arg)]
      panel('任务寻路')
      text('地点', 30, 54, 50, 12, gold)
      text(place, 80, 54, 123)
      text('人物', 30, 74, 50, 12, gold)
      text(npc, 80, 74, 123)
      multiline(hint, 30, 100, 178)
      block('地图索引', '查看地图', 30, 154, 65, 17)
      return
    }
    if (kind === '剧情') {
      details(Number(arg))
      return
    }
    if (kind === '人物' || kind === '对话') {
      npc(kind, arg)
      return
    }
    if (page === '物品') {
      bag()
      return
    }
    if (page === '状态') {
      hero()
      return
    }
    if (page === '任务') {
      tasksMenu()
      return
    }
    if (page === '聊天') {
      chat(true)
      return
    }
    if (page === '副将') {
      panel('副将', navy)
      box('#182052', 22, 53, 196, 20)
      ;['名将录', '将魂', '一键奖赏'].forEach((v, i) =>
        block(v, '提示:' + v, [30, 85, 127][i], 54, [52, 40, 64][i], 17, '#f00000'),
      )
      ;['(20级)兵长.武', '(30级)军官.武'].forEach((v, i) => {
        if (i) box('#182052', 22, 93, 196, 20)
        text(v, 30, 83 + i * 20, 140, 12, white, false, blue)
        block('战', '提示:出战', 179, 74 + i * 20, 29, 17, '#686cff')
      })
      text('获取能学技能的历史副将', 30, 124, 176, 12, white, false, red)
      return
    }
    if (page === '医馆') {
      panel('医馆')
      block('全员治疗', '提示:全员治疗', 30, 38, 65, 17, '#f00000')
      ;['补气血药品', '补精力药品'].forEach((v, i) => {
        text(v, 30, 62 + 18 * i, 100, 12, white, false, red)
        hit(v, '提示:' + v, 29, 54 + 18 * i, 120, 17)
      })
      box('#c5c5c5', 32, 89, 174, 1)
      block('药品回收', '提示:药品回收', 30, 93, 65, 17)
      return
    }
    if (page === '战场') {
      panel('战场')
      block('宝洞', '提示:进入宝洞', 30, 38, 41, 17)
      multiline('宝洞内有矿藏，挖矿时也可能遇到敌人。', 30, 66, 179)
      block('赛季制排位赛', '提示:参加排位赛', 30, 88, 89, 17)
      multiline('与其他玩家切磋，争夺赛季排名。', 30, 117, 176)
      block('战斗预览', '战斗预览', 30, 161, 85, 19, '#6762d9')
      return
    }
    if (page === '寻路' || page === '许昌郊外') {
      panel(page === '寻路' ? '任务寻路' : '移动')
      multiline(
        page === '寻路'
          ? '当前23级。升至24级后，在许昌找到陈群，点击右边的对话。'
          : '许昌 → 许昌郊外。离线演示只提供地图索引，不会改变实际位置。',
        30,
        63,
        176,
      )
      block(
        page === '寻路' ? '查看陈群' : '地图索引',
        page === '寻路' ? '人物:陈群' : '查看地图',
        30,
        123,
        85,
        18,
      )
      return
    }
    if (page === '系统菜单') {
      panel('系统菜单')
      ;[
        ['返回档案', '工作台'],
        ['计划进度', '计划进度'],
        ['地图索引', '查看地图'],
        ['战斗预览', '战斗预览'],
        ['快捷键', '快捷键'],
      ].forEach(([v, a], i) => row(v, a, i))
      multiline('这是离线演示，人物、背包和聊天均为示例。', 30, 180, 175, 12, '#ffd780')
      return
    }
    if (page === '玩家') {
      panel('附近玩家(7)')
      players.forEach((v, i) => {
        row('', null, i)
        image(faces[i], 29, 54 + i * 20, 18, 18)
        text(v, 54, 63 + i * 20, 137)
        hit(v, '玩家:' + v, 24, 53 + i * 20, 190, 20)
      })
      return
    }
    if (page === '频道列表') {
      panel('选择频道')
      channels.forEach((v, i) => row(v + '频道', '选频道:' + i, i))
      return
    }
    panel(arg || page)
    multiline('当前为离线演示，这一页需要游戏实时数据。', 30, 65, 173)
  }
  box('#00002f', 0, 0, 240, 320)
  banner()
  if (!page) {
    box('#5e2500', 0, 21, 240, 158)
    hud()
    menu()
    tabbar()
    chat(false)
  } else other()
  if (s.quick) quick()
  if (s.tip) {
    box('#050423f0', 20, 257, 200, 25)
    frame(20, 257, 200, 25, '#996638')
    text(s.tip, 22, 270, 196, 11, gold, true)
    hit('关闭提示', '关闭', 20, 257, 200, 25)
  }
  return hits
}
