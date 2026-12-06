import assert from 'node:assert/strict'
import { test } from 'node:test'
import { getUserReadings } from '../src/api.ts'
import { requestStatus, requestDate } from '../src/prayer-requests.ts'

test('request status does not imply a scheduled date or silently invent pending', () => {
  assert.equal(requestStatus('scheduled').label, 'Scheduled')
  assert.equal(requestStatus('').label, 'Status unavailable')
  assert.equal(requestStatus('completed').label, 'Status unavailable')
  assert.equal(requestDate('0001-01-01T00:00:00Z'), null)
  assert.equal(requestDate('invalid'), null)
  assert.equal(requestDate(), null)
  assert.equal(requestDate('2026-01-05T12:30:00'), '05.01.2026')
  assert.equal(requestDate('2026-12-31T23:59:00'), '31.12.2026')
})

test('user request pages use bearer auth, preserve cursors, and reject other users', async (t) => {
  let reading = {
    Id: 5,
    BookId: 158,
    CustomerId: 7,
    MonasteryId: 12,
    MonkId: null,
    Status: '',
    CreatedAt: null,
    AssignedAt: null,
  }
  let url
  let authorization
  t.mock.method(globalThis, 'fetch', async (value, options) => {
    url = new URL(value, 'http://localhost')
    authorization = options.headers.Authorization
    return Response.json({
      data: [reading],
      pagination: { hasMore: false, nextCursor: null },
    })
  })
  const result = await getUserReadings(7, 'token', { cursor: 'opaque/+=' })
  assert.equal(authorization, 'Bearer token')
  assert.equal(url.pathname, '/api/v1/users/me/readings')
  assert.equal(url.searchParams.has('user_id'), false)
  assert.equal(url.searchParams.get('cursor'), 'opaque/+=')
  assert.equal(result.data[0].status, 'unknown')
  reading = { ...reading, CustomerId: 8 }
  await assert.rejects(getUserReadings(7, 'token'), /invalid prayer request/)
  await assert.rejects(getUserReadings(0, 'token'), /Invalid user ID/)
})
