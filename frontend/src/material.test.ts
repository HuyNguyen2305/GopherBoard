import assert from 'node:assert/strict'
import { test } from 'node:test'
import { points } from './material.ts'

test('points add up each piece at its standard value', () => {
  assert.equal(points({}), 0)
  assert.equal(points({ q: 1, r: 1, b: 1, n: 1, p: 1 }), 9 + 5 + 3 + 3 + 1)
  assert.equal(points({ p: 3, n: 1 }), 6)
  assert.equal(points({ m: 4 }), 4) // checkers pieces are worth 1
})
