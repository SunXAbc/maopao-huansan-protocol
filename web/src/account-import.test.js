import { test } from 'node:test'
import assert from 'node:assert/strict'
import { parseAccounts } from './account-import.js'

test('accept both delimiters and preserve spaces in passwords', () => {
  const rows = parseAccounts('\uFEFF账号---密码\r\nfirst---Pass#1 \r\nsecond---- xY2\r\n\n')
  assert.deepEqual(
    rows.map(({ Login, Password, reason }) => ({ Login, Password, reason })),
    [
      { Login: 'first', Password: 'Pass#1 ', reason: '' },
      { Login: 'second', Password: ' xY2', reason: '' },
    ],
  )
})
test('malformed rows never become usernames and duplicate imports do not replace passwords', () => {
  const rows = parseAccounts(
    'first---abc\nFIRST---different\nmissing\nno-pass---\nwith-controls---x\ty\nexisting---hello',
    [{ Login: 'EXISTING' }],
  )
  assert.equal(rows.filter((a) => !a.reason).length, 1)
  assert.match(rows[1].reason, /重复/)
  for (const i of [2, 3, 4]) assert.match(rows[i].reason, /格式有误/)
  assert.match(rows[5].reason, /重复/)
})
