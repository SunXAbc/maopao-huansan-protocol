// QueueZoneCatalog.h / initialQueueZoneCatalog, 2026-10-31. IDs are for lookup, not part of the profile name.
export const desktopZones = [
  [159, '绵竹关'],
  [153, '襄阳'],
  [162, '山海关(新)'],
  [161, '蜀山'],
  [160, '汉中'],
  [157, '都护府'],
  [156, '官渡'],
  [147, '洞庭湖'],
  [132, '铜雀台'],
  [119, '大名'],
  [233, '昆仑山'],
  [226, '太湖'],
  [190, '云梦泽'],
  [150, '汜水关'],
  [56, '建安'],
  [52, '长安'],
]
// Zname in f_Upgrade_Validate.lua. This older catalog used different IDs.
const legacyNames =
  '扶风区 山阳区 东平区 开封区 山海关 武胜关 平阳区 南安区 京兆区 江宁区 和龙区 大名区 荆州区 孟津区 司隶区 西平区 邺城区 宜都区 汝南区 襄平区 东海区 永昌区 汜水关 寿春区 白帝城 云南区 西凉区 襄阳区 建安区 长安区 合肥区 彭城区 夷陵区'.split(
    ' ',
  )
export const zoneName = (name) =>
  (name || '')
    .trim()
    .replace(/(?:（爆满）|\(爆满\))$/, '')
    .trim()
export function zoneList(people = []) {
  const seen = new Set(),
    items = []
  function add(raw, group, id) {
    const name = zoneName(raw)
    if (!name || seen.has(name)) return
    seen.add(name)
    items.push({ name, group, id })
  }
  desktopZones.forEach(([id, name]) => add(name, '电脑版区服', id))
  people.forEach((p) => add(p.Zone, '我的其他区服'))
  legacyNames.forEach((name) => add(name, '旧脚本区名 · 供参考'))
  return items
}
export function filterZones(list, text) {
  const q = text.trim().toLowerCase()
  return list.filter((z) => z.name.toLowerCase().includes(q) || String(z.id ?? '').includes(q))
}
