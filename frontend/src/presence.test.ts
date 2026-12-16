import assert from 'node:assert/strict'
import { test } from 'node:test'
import { byPresence, pickFriend, waitingCount } from './presence.ts'

const p = (username: string, online: boolean) => ({ id: username, username, online })

test('online friends come first, then by name, and the input is untouched', () => {
  const input = [p('zed', false), p('bo', true), p('al', false), p('cy', true)]
  assert.deepEqual(byPresence(input).map((f) => f.username), ['bo', 'cy', 'al', 'zed'])
  assert.equal(input[0].username, 'zed')
})

test('requests and invitations are counted together', () => {
  assert.equal(waitingCount({ requests: [p('a', true)], invites: [] }), 1)
  assert.equal(waitingCount({ requests: [], invites: [] }), 0)
})

test('picking a friend switches to friends mode; taking the pick back keeps the mode', () => {
  assert.deepEqual(pickFriend([], 'a', 1, 'ai'), { picked: ['a'], mode: 'friends' })
  assert.deepEqual(pickFriend(['a'], 'b', 1, 'friends'), { picked: ['b'], mode: 'friends' }) // one seat: replaces
  assert.deepEqual(pickFriend(['a', 'b', 'c'], 'd', 3, 'friends').picked, ['a', 'b', 'c']) // full: no fourth
  assert.deepEqual(pickFriend(['a'], 'a', 1, 'ai'), { picked: [], mode: 'ai' })
})
