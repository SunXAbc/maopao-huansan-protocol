import { test } from 'node:test'
import assert from 'node:assert/strict'
import { zoneList, filterZones, zoneName } from './zones.js'
test('desktop order, legacy overlap and personal zones', () => {
  const list = zoneList()
  assert.equal(list.length, 48)
  assert.equal(list.filter((x) => x.id).length, 16)
  assert.deepEqual(
    list.slice(0, 3).map((x) => x.id),
    [159, 153, 162],
  )
  assert.equal(list.filter((x) => x.name === '汜水关').length, 1)
  assert.equal(zoneName(' 山海关(新)（爆满） '), '山海关(新)')
  assert.equal(zoneList([{ Zone: '襄阳(爆满)' }, { Zone: '新区' }, { Zone: '新区' }]).length, 49)
  assert.equal(filterZones(list, '162')[0].name, '山海关(新)')
  assert.equal(filterZones(list, '山海关').length, 2)
  assert.equal(filterZones(zoneList(), '新区').length, 0)
})
