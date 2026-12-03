import assert from 'node:assert/strict'
import { test } from 'node:test'
import {
  ApiError,
  getManagerReadings,
  getMonkReadings,
  getMonks,
  claimReading,
  assignReading,
  getReadingBookName,
} from '../src/api.ts'
import { canManageReadings, sessionFromToken } from '../src/session.ts'

const reading = {
  Id: 4,
  BookId: 8,
  CustomerId: 3,
  MonasteryId: 12,
  MonkId: null,
  Status: 'pending',
  CreatedAt: '2026-12-01T10:00:00Z',
  AssignedAt: null,
}

test('manager readings use the manager route and preserve opaque cursors without filters', async (t) => {
  let url, headers
  t.mock.method(globalThis, 'fetch', async (path, options) => {
    url = new URL(path, 'http://localhost')
    headers = options.headers
    return Response.json({
      data: [reading],
      pagination: { hasMore: true, nextCursor: 'next/+=' },
    })
  })
  const page = await getManagerReadings('staff-token', {
    cursor: 'previous/+=',
  })
  assert.equal(url.pathname, '/api/v1/manager/readings')
  assert.equal(headers.Authorization, 'Bearer staff-token')
  assert.equal(url.searchParams.get('cursor'), 'previous/+=')
  assert.equal(url.searchParams.has('monk_id'), false)
  assert.equal(url.searchParams.has('status'), false)
  assert.deepEqual(page.data[0], {
    id: 4,
    book_id: 8,
    customer_id: 3,
    monastery_id: 12,
    monk_id: null,
    status: 'pending',
    created_at: reading.CreatedAt,
    assigned_at: undefined,
  })
  await assert.rejects(
    getManagerReadings('staff-token', { cursor: 'next/+=' }),
    /invalid reading page/,
  )
})

test('monk route returns both pending and assigned readings with cursor pagination', async (t) => {
  let url, authorization
  t.mock.method(globalThis, 'fetch', async (path, options) => {
    url = new URL(path, 'http://localhost')
    authorization = options.headers.Authorization
    return Response.json({
      data: [
        reading,
        {
          ...reading,
          Id: 5,
          MonkId: 7,
          Status: 'scheduled',
          AssignedAt: '2026-12-01T11:00:00Z',
        },
      ],
      pagination: { hasMore: false, nextCursor: null },
    })
  })
  const page = await getMonkReadings('monk-token', { cursor: 'opaque/+=' })
  assert.equal(url.pathname, '/api/v1/monk/readings')
  assert.equal(authorization, 'Bearer monk-token')
  assert.equal(url.searchParams.get('cursor'), 'opaque/+=')
  assert.equal(page.data.length, 2)
  assert.equal(page.data[1].monk_id, 7)
  assert.equal(page.data[1].status, 'scheduled')
})

test('claim and assignment accept 204 responses and preserve conflict status', async (t) => {
  const calls = []
  t.mock.method(globalThis, 'fetch', async (path, options) => {
    calls.push({ path, options })
    return new Response(null, { status: 204 })
  })
  assert.equal(await claimReading(4, 'token'), undefined)
  assert.equal(await assignReading(4, 9, 'token'), undefined)
  assert.equal(calls[0].path, '/api/v1/monk/readings/4/claim')
  assert.equal(calls[0].options.method, 'POST')
  assert.equal(calls[0].options.body, undefined)
  assert.equal(calls[1].path, '/api/v1/manager/readings/4/assign')
  assert.deepEqual(JSON.parse(calls[1].options.body), { monk_id: 9 })
  assert.ok(
    calls.every((c) => c.options.headers.Authorization === 'Bearer token'),
  )
  t.mock.method(globalThis, 'fetch', async () =>
    Response.json({ title: 'reading.already_claimed' }, { status: 409 }),
  )
  await assert.rejects(
    claimReading(4, 'token'),
    (error) => error instanceof ApiError && error.status === 409,
  )
})

test('monk pages preserve email and continuation cursor', async (t) => {
  let url
  const monk = {
    id: 9,
    first_name: 'A',
    last_name: 'B',
    email: 'a@example.com',
  }
  t.mock.method(globalThis, 'fetch', async (path) => {
    url = new URL(path, 'http://localhost')
    return Response.json({
      data: [monk],
      pagination: { hasMore: false, nextCursor: null },
    })
  })
  const page = await getMonks('token', { cursor: 'opaque/+=', query: ' Ariun ' })
  assert.equal(url.pathname, '/api/v1/manager/monks')
  assert.equal(url.searchParams.get('q'), 'Ariun')
  assert.equal(url.searchParams.get('cursor'), 'opaque/+=')
  assert.deepEqual(page.data, [monk])
})

test('book lookup uses the reading monastery and keeps missing books visible', async (t) => {
  const paths = []
  t.mock.method(globalThis, 'fetch', async (path) => {
    paths.push(path)
    return path.endsWith('/8')
      ? Response.json({ Name: 'Prayer' })
      : new Response(null, { status: 404 })
  })
  assert.equal(
    await getReadingBookName({ monastery_id: 12, book_id: 8 }),
    'Prayer',
  )
  assert.equal(
    await getReadingBookName({ monastery_id: 13, book_id: 99 }),
    'Book #99',
  )
  assert.deepEqual(paths, [
    '/api/v1/monasteries/12/books/8',
    '/api/v1/monasteries/13/books/99',
  ])
})

test('management navigation requires a monk or manager with a monastery claim', () => {
  const session = (role) =>
    sessionFromToken(
      `header.${Buffer.from(JSON.stringify({ sub: '7', exp: Math.floor(Date.now() / 1000) + 600, roles: role, monastery_id: 12 })).toString('base64url')}.signature`,
      'a@example.com',
    )
  assert.equal(canManageReadings(session('monk')), true)
  assert.equal(canManageReadings(session('manager')), true)
  assert.equal(canManageReadings(session('customer')), false)
  assert.equal(
    canManageReadings({ ...session('manager'), monasteryId: undefined }),
    false,
  )
  assert.equal(canManageReadings(null), false)
})
