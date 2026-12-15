import { defaultSkin } from './default-skin.js'

// The original GameViewport, GameSurface and GameSkin use a 240-unit width
// and 14-unit status line. Render once at 3x and scale the whole viewport.
export const H = 1280 / 3
export async function loadSkin() {
  const files = import.meta.glob('./game-skin/*.bmp', { eager: true, import: 'default', query: '?url' })
  const skin = defaultSkin()
  await Promise.all(
    Object.entries(files).map(async ([path, url]) => {
      const key = path.split('/').pop().slice(0, -4)
      const img = new Image()
      img.src = url
      await img.decode()
      // GameSkin::Slice and transparent Draw use the original magenta color key.
      if (/^(gnk_|sc_gn_|ss_m_|sr_i_(1|wh)$|r[123]n?_h|t_img2|battle_[nr]|f_jt|ftg_ibg)/.test(key)) {
        const c = document.createElement('canvas')
        c.width = img.width
        c.height = img.height
        const ctx = c.getContext('2d')
        ctx.drawImage(img, 0, 0)
        const pixels = ctx.getImageData(0, 0, img.width, img.height)
        const a = pixels.data
        for (let p = 0; p < a.length; p += 4)
          if (a[p] === 255 && a[p + 1] === 0 && a[p + 2] === 255) a[p + 3] = 0
        ctx.putImageData(pixels, 0, 0)
        skin[key] = c
      } else skin[key] = img
    }),
  )
  return skin
}
export function area(x, y, w, h) {
  return { left: x / 2.4 + '%', top: (y / H) * 100 + '%', width: w / 2.4 + '%', height: (h / H) * 100 + '%' }
}
export const tabs = ['人物', '设施', '移动', '功能']
export const functions = '状态 物品 副将 组队 排行 好友 邮件 任务 擂台 帮派 训练 宝库 公告 攻略 登出'.split(' ')
const facilities = { 医馆: 1, 馆驿: 2, 钱庄: 3, 市场: 7, 广场: 10, 官府: 14, 战场: 13 }
const channels = ['区', '派', '商', '系']
const white = '#fff',
  yellow = '#fff500'
export function drawGame(canvas, skin, m) {
  const c = canvas.getContext('2d')
  c.setTransform(3, 0, 0, 3, 0, 0)
  c.imageSmoothingEnabled = false
  const hits = []
  const rect = (color, x, y, w, h) => {
    c.fillStyle = color
    c.fillRect(x, y, w, h)
  }
  const img = (key, ...args) => c.drawImage(skin[key], ...args)
  function hit(label, action, x, y, w, h, pressed, disabled = false) {
    hits.push({ label, action, style: area(x, y, w, h), pressed, disabled })
  }
  function line(value, x, y, w, size = 14, color = white, center = false, outline = '', bold = false) {
    c.font = (bold ? 'bold ' : '') + size + 'px SimHei,"Microsoft YaHei",sans-serif'
    c.textBaseline = 'middle'
    c.textAlign = center ? 'center' : 'left'
    const left = center ? x + w / 2 : x
    if (outline) {
      c.lineWidth = 1.4
      c.strokeStyle = outline
      c.lineJoin = 'round'
      c.strokeText(value, left, y, w)
    }
    c.fillStyle = color
    c.fillText(value, left, y, w)
  }
  function frame(x, y, w, h, light, dark) {
    rect(light, x, y, w, 1 / 3)
    rect(light, x, y, 1 / 3, h)
    rect(dark, x + w - 1 / 3, y, 1 / 3, h)
    rect(dark, x, y + h - 1 / 3, w, 1 / 3)
  }
  function polygon(points, color, border) {
    c.beginPath()
    for (const [x, y] of points) c.lineTo(x, y)
    c.closePath()
    c.fillStyle = color
    c.fill()
    c.lineWidth = 1
    c.strokeStyle = border
    c.stroke()
  }
  function button(label, action, x, y, w, h, disabled = false) {
    img('gln_but', x, y, w, h)
    line(label, x + 4, y + h / 2, w - 8, 14, disabled ? '#817a84' : '#ff1000', true, '#ffffeb', true)
    hit(label, action, x, y, w, h, undefined, disabled)
  }
  function title() {
    img('tit_bg', 0, 0, 240, 26)
    line(m.title, 34, 13, 181, 14, white, true)
    line('刷新', 3, 13, 34)
    hit('刷新', 'refresh', 3, 1, 34, 23)
    line('系', 216, 13, 24)
    hit('系统菜单', 'menu', 216, 1, 24, 24)
    line(m.status, 4, 34, 232, 11, m.preview ? '#ffdf76' : white)
    hit(m.status, m.preview ? 'clear' : m.page ? 'menu' : 'zones', 4, 27, 232, 14)
  }
  function profile() {
    const d = m.data || {}
    img('sc_bg_1', 0, 44, 107, 74)
    img('sc_bg_1', 0, 50, 107, 24, 0, 118, 107, 24)
    img('sc_fjbg', 4, 98, 98, 29)
    if (m.fixture) img('r1n_h', 6, 58, 23, 25)
    else {
      c.save()
      c.beginPath()
      c.arc(17.5, 70.5, 12.5, 0, 2 * Math.PI)
      c.clip()
      img('npc_hgln', 5, 58, 25, 25)
      c.restore()
    }
    line(m.name || '未进角色', 35, 52.5, 65, 12)
    for (const [key, y, color] of [
      ['HP', 64, '#ed2011'],
      ['MP', 74, '#1b20f1'],
    ]) {
      rect('#1e0024', 35, y, 65, 5)
      const max = d[key + 'Max']
      if (max > 0 && d[key] > 0) rect(color, 35, y, Math.floor(195 * Math.min(1, d[key] / max)) / 3, 5)
    }
    hit('人物资料', 'status', 4, 44, 98, 49)
    if (m.tab === 2) {
      img('map_tit', 4, 111, 98, 24)
      line('当前地图', 22, 125, 64, 14, '#202020')
      img('map_wh', 4, 141, 98, 98)
      hit('地图索引', 'maps', 4, 111, 98, 128)
      return
    }
    hit('副将列表', 'nav:副将', 4, 98, 98, 29)
    rect('#1a1100', 4, 141, 98, 97)
    frame(4, 141, 98, 97, '#f9db2f', '#a48a23')
    line('职业:' + (d.Level ? d.Level + '级' : '—') + (d.Job || ''), 9, 157, 91, 13)
    line('银:' + (d.Wallet ?? '—'), 9, 179, 90, 13)
    line('金:' + (d.Gold ?? '—'), 9, 201, 90, 13, '#e8e800')
    line('升级还需:' + (d.Experience ?? '未读取'), 9, 223, 91, 11, '#cad8ee')
    hit('查看状态', 'status', 4, 141, 98, 97)
  }
  function badge(text, x, y, w, h, size = 14) {
    img('sc_gn_i', x + w / 4, y + h / 7, (w * 3) / 4, (h * 5) / 7)
    line(text, x, y + h / 2, w, size)
  }
  function sceneMenu() {
    for (const [i, y, h] of [
      [5, 46, 40],
      [6, 86, 80],
      [7, 166, 40],
      [8, 206, 8],
      [9, 214, 26],
    ])
      img('sc_bg_' + i, 107, y, 133, h)
    img('sc_gn_' + (m.tab + 1), 163, 219, 60, 20)
    const cols = [1, 2, 1, 3][m.tab],
      row = cols === 1 ? 26 : 30
    for (let top = row; top < 168; top += row) rect('#a07942', 110, 49 + top, 126, 1)
    const list = [
      m.fixture ? ['双十一使者'] : [],
      m.data?.Facilities || [],
      m.data?.Exits?.map((e) => e.Name) || [],
      functions,
    ][m.tab]
    if (!list.length) {
      const lines = m.data ? ['暂无场景数据', '读取资料'] : ['请先选择角色', '选择分区']
      line(lines[0], 113, 62, 120, 14, '#e1d7e6')
      line(lines[1], 113, 89, 120, 14, '#ffdf76')
      hit(lines[1], m.data ? 'file' : 'zones', 109, 75, 128, 26)
      if (m.tab === 2) {
        line('地图索引', 113, 115, 120, 14, '#ffdf76')
        hit('地图索引', 'maps', 109, 101, 128, 26)
      }
      return
    }
    const pages = Math.ceil(list.length / (cols * Math.floor(168 / row)))
    const per = cols * Math.floor(168 / row)
    list.slice(m.offset * per, (m.offset + 1) * per).forEach((label, i) => {
      const col = i % cols,
        x = 109 + Math.floor((col * 128) / cols),
        y = 51 + Math.floor(i / cols) * row
      const w = 109 + Math.floor(((col + 1) * 128) / cols) - x,
        h = row - 2,
        mid = y + h / 2
      if (m.tab === 3) badge(label, x, y, w, h)
      if (m.tab === 1) {
        if (facilities[label]) img('ss_m_' + facilities[label], x, mid - 10, 23, 20)
        line(label, x + 24, mid, w - 24)
      }
      if (m.tab === 2) {
        polygon(
          [
            [x + 2, mid - 3],
            [x + 12, mid - 3],
            [x + 12, mid - 10],
            [x + 22, mid],
            [x + 12, mid + 10],
            [x + 12, mid + 3],
            [x + 2, mid + 3],
          ],
          '#ffcb00',
          white,
        )
        line(label, x + 26, mid, w - 28, 14, '#6382ff')
      }
      if (m.tab === 0) {
        line(label, x, mid, w - 35)
        line('对话', x + w - 34, mid, 33, 14, '#6396ff', false, '#bed3ff')
      }
      hit(label, m.tab === 2 ? 'exit:' + (m.offset * per + i) : 'nav:' + label, x, y, w, h)
    })
    if (pages > 1) {
      line(m.offset + 1 + '/' + pages + ' ›', 111, 229, 49, 11, yellow)
      hit('下一页场景', 'more', 109, 217, 51, 23)
    }
  }
  function scene() {
    title()
    profile()
    sceneMenu()
    tabs.forEach((label, i) => {
      const x = i * 60,
        on = m.tab === i,
        base = on ? 'gnk_s1' : 'gnk_1'
      img(base, 4, 0, 1, 30, x, 242, 60, 37)
      img(base, 0, 0, 3, 30, x, 242, 3, 37)
      img(base, 57, 0, 3, 30, x + 57, 242, 3, 37)
      const w = i === 0 || on ? 54 : 51,
        h = i === 0 ? 24 : on ? 22 : 19
      img(
        i === 0 ? base : on ? 'gnk_s' : 'gnk_n',
        i === 0 ? 3 : 0,
        i === 0 ? 3 : (i - 1) * h,
        w,
        h,
        x + (60 - w) / 2,
        242 + (37 - h) / 2,
        w,
        h,
      )
      hit(label, 'tab:' + i, x, 242, 60, 37, on)
    })
    rect('#000', 0, 280, 240, 32)
    line('更多(0)', 174, 296, 63)
    hit('附近玩家', 'nav:附近玩家', 174, 284, 63, 24)
    for (let y = 312; y < H; y += 85) {
      img('chat_bg1', 0, y, 120, 85)
      img('chat_bg2', 120, y, 120, 85)
    }
    badge('快捷键', 1, 312, 67, 23, 11)
    hit('快捷键', 'menu', 1, 312, 67, 23)
    line('发言', 72, 323.5, 30, 11)
    hit('发言', 'nav:发言', 72, 312, 30, 23)
    channels.forEach((label, i) => {
      line(label, 108 + 33 * i, 323.5, 31, 11, m.channel === i ? yellow : white)
      hit(label + '频道', 'chat:' + i, 108 + 33 * i, 312, 31, 23, m.channel === i)
    })
    rect('#203032', 4, 337, 232, H - 341)
    line(m.message || (m.fixture ? '电脑版演示 · 聊天记录为示例' : '登录角色后可读取聊天。'), 6, 346, 228, 11)
    if (m.fixture && m.channel < 2) {
      line('[' + channels[m.channel] + '] 人工角色 10:43', 6, 361, 228, 11, '#7ff8de')
      line('内部画面测试，非游戏发言。', 6, 376, 228, 11)
    } else if (!m.preview) {
      line('离线预览 · 未连接游戏服务器', 6, 362, 228, 11, '#bbd4d6')
      line('许昌实机版演示', 6, 385, 118, 12, '#ffdf76')
      hit('许昌实机版演示', 'phone', 4, 372, 118, 25)
      line('战斗预览', 133, 385, 95, 12, '#ffdf76')
      hit('战斗预览', 'battle', 128, 372, 108, 25)
    }
  }
  function selection() {
    const zones = m.page === 'zones'
    for (let left = 0; left < 240; left += 58) img('cr_tit', left, 0, 58, 28)
    if (zones) {
      img('sa_tit_m', 86, 0, 68, 28)
      m.rows.forEach((z, i) => {
        const y = 40 + i * 41,
          selected = m.zone === z.name
        rect('#212a21', 6, y, 228, 33)
        frame(6, y, 228, 33, selected ? white : '#949494', '#5a5a5a')
        img('t_img2', 155, y + 3, 76, 27)
        line(z.name, 22, y + 16.5, 132, 14, selected ? white : '#cfcfcf')
        hit(z.name, 'zone:' + i, 6, y, 228, 33, selected)
      })
    } else {
      img('sr_tit_m', 58, 0, 124, 28)
      for (let i = 0; i < 3; i++) {
        const y = 40 + i * 96,
          p = m.rows[i],
          selected = !!p && p.ID === m.chosen
        img('sr_i_2', 7, y, 113, 84)
        img('sr_i_3', 120, y, 113, 84)
        img('sr_i_1', 8, y + 1, 61, 82)
        img('sr_i_wh', 20, y + 10, 33, 59)
        frame(6, y, 228, 84, selected ? white : '#7d8095', '#7e7e7e')
        if (p) {
          line(p.Name, 76, y + 22, 150)
          line('第' + p.Position + '位', 76, y + 51, 62)
          line(p.Level + '级' + (p.Job || ''), 144, y + 44, 84, 14, '#e9e100')
        } else {
          line('空', 95, y + 41, 30, 14, '#b4b4d2')
          line('暂无角色', 147, y + 41, 84, 14, '#c8c8e0')
        }
        hit(p?.Name || '空角色位', 'role:' + i, 6, y, 228, 84, selected, !p)
      }
    }
    if (zones || m.count > 1) {
      const y = zones ? H - 127 : H - 109
      button('↑', 'prev', 10, y, 62, 28, m.index === 0)
      button('↓', 'next', 168, y, 62, 28, m.index + 1 >= m.count)
      line('第' + (m.index + 1) + '/' + m.count + '页', 74, y + 14, 92, 14, white, true)
    }
    line(m.note, 6, H - 74, 228, 11, '#ffdf76', true)
    button(zones ? '进入分区' : '进入游戏', 'enter', 77, H - 65, 99, 31, zones ? !m.zone : !m.chosen)
    button('返回', 'back', 8, H - 34, 64, 30)
  }
  function subpage() {
    title()
    for (let y = 27; y < H; y += 110) {
      img('gnl_bk', 0, y, 22, 110)
      img('gnl_bk', 218, y, 22, 110)
    }
    rect(m.page === '物品' ? '#000031' : '#310031', 22, 27, 196, H - 27)
    line(m.heading, 25, 64, 190, 17, '#ff0000', true, '#ffebeb', true)
    button('返回', 'back', 8, H - 34, 64, 30)
    button('↑', 'up', 78, H - 32, 36, 27)
    button('↓', 'down', 118, H - 32, 36, 27)
    button('完整输出', 'output', 160, H - 32, 72, 27)
  }
  function battle() {
    // GameBattleVerify.inc has a deterministic local scene, with no network actions.
    rect('#0d1217', 0, 0, 240, H)
    img('tit_bg', 0, 0, 240, 26)
    line('返回', 2, 13, 32, 12)
    hit('返回', 'back', 0, 0, 34, 26)
    line('战斗', 34, 13, 172, 14, white, true)
    line('战斗演示 · 离线预览', 3, 34, 234, 11, '#ffdf76')
    img('fig_tit', 0, 46, 120, 26)
    img('fig_tit_flip', 120, 46, 120, 26)
    line('流民', 4, 59, 84, 12, '#ff2814', true, white)
    line('对阵', 91, 59, 57, 14, '#283cff', true, white)
    line('小将', 153, 59, 83, 12, '#ff2814', true, white)
    img('battle_bg4', 0, 78, 240, 239)
    ;[
      [5, 122],
      [45, 142],
      [5, 162],
      [192, 152],
    ].forEach(([x, y], i) => {
      const hero = i === 3
      img(hero ? 'battle_r1_0_flip' : 'battle_n1_1', x - 4, y, 32, 40)
      for (let j = 0; j < 2; j++) {
        rect('#ffffeb', x - 1, y - 10 + j * 5, 29, 5)
        rect('#1e1723', x, y - 9 + j * 5, 27, 3)
        rect(j ? '#1428f5' : '#f5140c', x, y - 9 + j * 5, hero && !j ? (27 * 1461) / 1721 : 27, 3)
      }
      if (hero) img('f_jt_flip', x - 14, y + 16, 11, 11)
      if (i === m.target) {
        c.beginPath()
        c.ellipse(x + 12.5, y + 38, 14.5, 4, 0, 0, 2 * Math.PI)
        c.strokeStyle = yellow
        c.lineWidth = 1
        c.stroke()
      }
      hit(hero ? '小将' : '流民 ' + (i + 1), 'target:' + i, x - 3, y - 11, 32, 54, m.target === i)
    })
    ;['攻击', '技能', '招降', '物品', '招将', '逃跑', '防御'].forEach((label, i) => {
      const x = 89 + (i % 2) * 32,
        y = 121 + i * 20.5
      polygon(
        [
          [x + 15, y],
          [x + 30, y + 19.5],
          [x + 15, y + 39],
          [x, y + 19.5],
        ],
        '#ffc100',
        '#322411',
      )
      line(label, x + 1, y + 19.5, 28, 14, m.command === i ? '#ff230a' : white, true, '#322411')
      hit(label, 'cmd:' + i, x, y, 30, 39, m.command === i)
    })
    img('ftg_ibg', 51, 288, 137, 25)
    line('第3回合 小将-出招', 54, 301, 131, 12, white, true)
    rect('#545454', 193, 290, 44, 21)
    frame(193, 290, 44, 21, '#aaa', '#1e1e1e')
    line('自动', 194, 301, 42, 12, white, true)
    img('tit_bg', 0, 317, 240, 23)
    ;['战斗过程', '聊天', ...channels].forEach((label, i) => {
      const x = i < 2 ? 3 + i * 52 : 132 + (i - 2) * 27,
        w = i < 2 ? 47 : 25
      line(label, x, 328, w, i < 2 ? 11 : 14, i === m.battleTab ? yellow : white, true)
      hit(label, 'battleChat:' + i, x, 317, w, 22, m.battleTab === i)
    })
    rect('#203032', 0, 340, 240, H - 340)
    line(!m.battleTab ? m.battleText : '离线预览，暂无聊天消息。', 5, 352, 230, 11)
  }
  rect('#00002f', 0, 0, 240, H)
  if (m.page === 'zones' || m.page === 'roles') selection()
  else if (m.page === 'battle') battle()
  else if (m.page) subpage()
  else scene()
  return hits
}
