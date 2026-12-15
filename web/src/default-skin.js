// SPDX-License-Identifier: GPL-3.0-only
// Draw an independent set of tiles for the two canvas views. All labels are
// live text. The four tab strips and profile panel use logical source pixels
// because the renderer crops rectangles from those sheets.
export function defaultSkin(create = () => document.createElement('canvas')) {
  const skin = {}
  const gold = '#e8c38a'
  const jade = '#22544b'
  const ink = '#102623'
  const paper = '#ffedc4'

  function tile(id, w, h, top, bottom = top, scale = 3) {
    const canvas = create()
    canvas.width = w * scale
    canvas.height = h * scale
    skin[id] = canvas
    const ctx = canvas.getContext('2d')
    ctx.scale(scale, scale)
    if (top) {
      const g = ctx.createLinearGradient(0, 0, 0, h)
      g.addColorStop(0, top)
      g.addColorStop(1, bottom)
      ctx.fillStyle = g
      ctx.fillRect(0, 0, w, h)
    }
    return ctx
  }
  function label(ctx, value, x, y, size, color = paper) {
    ctx.fillStyle = color
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.font = 'bold ' + size + 'px "Microsoft YaHei","Noto Sans CJK SC",sans-serif'
    ctx.fillText(value, x, y)
  }
  function border(ctx, w, h, color = gold) {
    ctx.strokeStyle = color
    ctx.lineWidth = 1
    ctx.strokeRect(0.5, 0.5, w - 1, h - 1)
  }
  function disc(ctx, x, y, radius, color) {
    ctx.beginPath()
    ctx.arc(x, y, radius, 0, Math.PI * 2)
    ctx.fillStyle = color
    ctx.fill()
  }
  function shape(ctx, color, points) {
    ctx.beginPath()
    for (const [x, y] of points) ctx.lineTo(x, y)
    ctx.closePath()
    ctx.fillStyle = color
    ctx.fill()
  }
  for (const active of [true, false]) {
    const fill = active ? '#ffd48a' : '#2d5b51'
    const shade = active ? '#d29a4b' : ink
    const color = active ? '#412711' : paper
    const tab = tile(active ? 'gnk_s1' : 'gnk_1', 60, 30, fill, shade, 1)
    border(tab, 60, 30, active ? paper : '#658478')
    label(tab, '人物', 30, 15, 15, color)
    const h = active ? 22 : 19
    const w = active ? 54 : 51
    const strip = tile(active ? 'gnk_s' : 'gnk_n', w, 3 * h, null, null, 1)
    ;['设施', '移动', '功能'].forEach((name, i) => label(strip, name, w / 2, h * (i + 0.5), 15, color))
  }
  tile('tit_bg', 240, 26, jade, ink)
  tile('chat_bg1', 120, 85, '#263f42', '#15282d')
  tile('chat_bg2', 120, 85, '#263f42', '#15282d')
  border(tile('gln_but', 65, 24, paper, '#eaa546'), 65, 24, '#e2b364')
  border(tile('sc_bg_1', 107, 74, jade, ink, 1), 107, 74)
  for (const id of [2, 3, 4]) tile('sc_bg_' + id, 5, 5, gold, '#a07843')
  for (let i = 5; i <= 9; i++) {
    const band = tile('sc_bg_' + i, 133, 40, '#302419', '#281f19')
    band.fillStyle = '#826039'
    band.fillRect(0, 0, 1, 40)
    band.fillRect(132, 0, 1, 40)
  }
  ;['人物', '设施', '移动', '功能'].forEach((name, i) => {
    label(tile('sc_gn_' + (i + 1), 60, 20), name, 30, 10, 15, gold)
  })
  const mark = tile('sc_gn_i', 31, 20)
  shape(mark, '#984225', [[1, 1], [31, 1], [24, 18], [1, 18], [5, 10]])
  const ribbon = tile('sc_fjbg', 98, 26, '#275145', '#14352d')
  border(ribbon, 98, 26, '#8b9e76')
  label(ribbon, '◆   副 将   ◆', 49, 13, 11)
  border(tile('map_tit', 98, 24, paper, gold), 98, 24)
  const map = tile('map_wh', 98, 98, '#577456', '#294337')
  for (let i = 6; i < 98; i += 15) {
    map.fillStyle = '#b0c88755'
    map.fillRect(i, 0, 1, 98)
    map.fillRect(0, i, 98, 1)
  }
  shape(map, '#6ba6ac', [[20, 0], [44, 39], [42, 61], [68, 98], [78, 98], [50, 61], [51, 38], [30, 0]])
  disc(map, 49, 49, 6, paper)
  disc(map, 49, 49, 4, '#ab3122')
  for (const [id, name] of Object.entries({ 1: '医', 2: '驿', 3: '钱', 7: '市', 10: '广', 13: '战', 14: '官' })) {
    const icon = tile('ss_m_' + id, 23, 20)
    disc(icon, 11, 10, 9, gold)
    disc(icon, 11, 10, 8, jade)
    label(icon, name, 11, 10, 11)
  }

  // Seal-style portraits. The four palettes each have three distinct emblems.
  const colors = ['#9e3c2d', '#2a5f63', '#4b4177', '#805124']
  function seal(id, glyph, color) {
    const ctx = tile(id, 32, 32, color, ink)
    border(ctx, 32, 32)
    disc(ctx, 16, 16, 13, color)
    label(ctx, glyph, 16, 16, 17)
  }
  ;['n_h', '_h', 'n_h50', '_h50'].forEach((suffix, group) => {
    for (let n = 1; n <= 3; n++) {
      seal('r' + n + suffix, '风云雷日月星山川海龙虎凤'[3 * group + n - 1], colors[group])
    }
  })
  seal('npc_hgln', '客', jade)
  const trim = tile('gnl_bk', 22, 110, ink, jade)
  for (let y = 11; y < 110; y += 22) {
    shape(trim, '#7a825a', [[11, y - 9], [19, y], [11, y + 9], [3, y]])
    disc(trim, 11, y, 4, ink)
  }
  tile('cr_tit', 58, 28, jade, ink)
  label(tile('sa_tit_m', 68, 28), '选择分区', 34, 14, 14)
  label(tile('sr_tit_m', 124, 28), '选择角色', 62, 14, 14)
  label(tile('t_img2', 76, 27), '选择  ›', 38, 13, 13, gold)
  for (const i of [1, 2, 3]) tile('sr_i_' + i, 113, 84, '#21403c', ink)
  label(tile('sr_i_wh', 33, 59), '将', 16, 30, 22, gold)
  for (const key of ['fig_tit', 'fig_tit_flip']) tile(key, 120, 26, jade, ink)
  const scene = tile('battle_bg4', 240, 239, '#253b43', '#765033')
  disc(scene, 160, 32, 19, '#dca85d')
  shape(scene, '#344e47', [[0, 69], [57, 14], [112, 53], [186, 31], [240, 62], [240, 93], [0, 93]])
  shape(scene, '#172e2b', [[0, 53], [79, 79], [140, 64], [163, 73], [240, 48], [240, 113], [0, 113]])
  seal('battle_n1_1', '敌', colors[0])
  seal('battle_r1_0_flip', '我', jade)
  label(tile('f_jt_flip', 11, 11), '▶', 5, 5, 10, gold)
  border(tile('ftg_ibg', 137, 25, jade, ink), 137, 25)
  return skin
}
