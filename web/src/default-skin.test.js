import { test } from 'node:test'
import assert from 'node:assert/strict'
import { defaultSkin } from './default-skin.js'
import { drawPhone, phoneState, phoneAction } from './phone-view.js'
import { drawGame } from './game-renderer.js'

test('both views render without optional BMP artwork', () => {
  const noop = () => {}
  const ctx = new Proxy({
    createLinearGradient: () => ({ addColorStop: noop }),
    drawImage: (img, ...args) => {
      assert.ok(img?.width && img?.height, 'a tile is missing')
      if (args.length === 8) {
        assert.ok(args[0] + args[2] <= img.width)
        assert.ok(args[1] + args[3] <= img.height)
      }
    },
  }, { get: (target, key) => target[key] ?? noop })
  const create = () => ({ getContext: () => ctx })
  const skin = defaultSkin(create)
  const canvas = create()
  for (let tab = 0; tab < 4; tab++) {
    const state = phoneState()
    phoneAction(state, '页签:' + tab)
    drawPhone(canvas, skin, state, {})
    drawGame(canvas, skin, { tab, data: {}, title: '预览', status: '档案', channel: 0, offset: 0 })
  }
  for (const page of ['roles', 'zones', 'battle']) {
    drawGame(canvas, skin, { page, rows: [], channel: 0, title: '预览', status: '档案' })
  }
})
