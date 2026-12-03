import assert from 'node:assert/strict'
import { test } from 'node:test'
import { basket } from '../src/basket.ts'
import {
  submitBasket,
  submittedCount,
  submittingReadings,
} from '../src/checkout.ts'

const session = { accessToken: 'token' }
function emptyBasket() {
  for (const { book } of basket.items.value)
    basket.remove(book.id, book.monasteryId)
}

test('checkout creates each quantity under its monastery with the authenticated requester', async (t) => {
  emptyBasket()
  const first = { id: 8, name: 'Prayer', price: 100, monasteryId: '12' }
  basket.add(first)
  basket.add(first)
  basket.add({ ...first, id: 9, monasteryId: '13' })
  const calls = []
  t.mock.method(globalThis, 'fetch', async (path, options) => {
    calls.push({ path, options })
    return Response.json({ Id: calls.length }, { status: 201 })
  })
  assert.equal(await submitBasket(session), 'success')
  assert.deepEqual(
    calls.map((c) => c.path),
    [
      '/api/v1/monasteries/12/readings',
      '/api/v1/monasteries/12/readings',
      '/api/v1/monasteries/13/readings',
    ],
  )
  assert.deepEqual(
    calls.map((c) => JSON.parse(c.options.body)),
    [{ book_id: 8 }, { book_id: 8 }, { book_id: 9 }],
  )
  assert.ok(
    calls.every(
      (c) =>
        c.options.method === 'POST' &&
        c.options.headers.Authorization === 'Bearer token',
    ),
  )
  assert.equal(submittedCount.value, 3)
  assert.equal(basket.count.value, 0)
})

test('partial failure retains only unconfirmed quantities and prevents concurrent submissions', async (t) => {
  emptyBasket()
  const book = { id: 8, name: 'Prayer', price: 100, monasteryId: '12' }
  basket.add(book)
  basket.add(book)
  let release
  let requests = 0
  t.mock.method(globalThis, 'fetch', async () => {
    requests++
    if (requests === 1) {
      await new Promise((resolve) => {
        release = resolve
      })
      return Response.json({ Id: 1 }, { status: 201 })
    }
    return Response.json({ title: 'error' }, { status: 500 })
  })
  const pending = submitBasket(session)
  assert.equal(submittingReadings.value, true)
  assert.equal(await submitBasket(session), undefined)
  release()
  assert.equal(await pending, 'error')
  assert.equal(requests, 2)
  assert.equal(submittedCount.value, 1)
  assert.equal(basket.quantityOf(8, '12'), 1)
  assert.equal(submittingReadings.value, false)
  emptyBasket()
})
