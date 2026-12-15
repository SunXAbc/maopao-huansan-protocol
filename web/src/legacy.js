// Read only the most recent matching desktop log record. No file contents are posted.
export function parseLog(raw) {
  const markers = Array.from(raw.replace(/\r/g, '').matchAll(/^区服：([^；\n]+)；角色：([^\n]+)$/gm))
  const last = markers.at(-1)
  if (!last) throw Error('没有找到桌面版区服与角色记录。请选用原版的 UTF-8 角色日志。')
  const field = (x) => x.replace(/（\d+）$/, '').trim()
  const values = { Zone: field(last[1]), Name: field(last[2]) }
  if (!values.Name || values.Zone === '尚未选择') throw Error('这条记录没有可用的区服和角色名。')
  const lines = last.input.slice(last.index).split('\n').slice(1, 4)
  const progress = lines.find((l) => l.startsWith('进度：')) || ''
  const summary = lines.find((l) => l.startsWith('现场：')) || ''
  const fields = {
    Level: progress.match(/当前(\d+)级/) || summary.match(/^现场：(\d+)级/),
    Position: progress.match(/角色位置(\d+)/),
    Stamina: summary.match(/体力(\d+)/),
    Wallet: summary.match(/银两(\d+)/),
    Map: summary.match(/地图：.+（(\d+)）/),
  }
  for (const [k, m] of Object.entries(fields)) if (m) values[k] = Number(m[1])
  return values
}
