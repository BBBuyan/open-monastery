import assert from 'node:assert/strict'
import { test } from 'node:test'
import {
  ApiError,
  createBook,
  createCategory,
  addBookToCategory,
  getCategoriesByBookId,
} from '../src/api.ts'
import { canManageBooks } from '../src/session.ts'

test('book management is available only to managers linked to a monastery', () => {
  assert.equal(canManageBooks(null), false)
  for (const role of ['customer', 'monk', 'admin']) {
    assert.equal(canManageBooks({ role, monasteryId: 12 }), false)
  }
  assert.equal(canManageBooks({ role: 'manager' }), false)
  assert.equal(canManageBooks({ role: 'manager', monasteryId: 12 }), true)
})

test('book creation posts to the monastery and normalizes the created book', async (t) => {
  t.mock.method(globalThis, 'fetch', async (path, options) => {
    assert.equal(
      new URL(path, 'http://localhost').pathname,
      '/api/v1/monasteries/12/books',
    )
    assert.equal(options.method, 'POST')
    assert.equal(options.headers.Authorization, 'Bearer manager-token')
    assert.deepEqual(JSON.parse(options.body), {
      name: 'Prayer',
      description: 'Description',
      price: 2500,
    })
    return Response.json({
      Id: 8,
      Name: 'Prayer',
      Description: 'Description',
      Price: 2500,
      MonasteryId: 12,
    })
  })
  assert.deepEqual(
    await createBook(
      12,
      { name: 'Prayer', description: 'Description', price: 2500 },
      'manager-token',
    ),
    {
      id: 8,
      name: 'Prayer',
      description: 'Description',
      price: 2500,
      monasteryId: '12',
    },
  )
})

test('category creation and membership use scoped authenticated endpoints', async (t) => {
  const calls = []
  t.mock.method(globalThis, 'fetch', async (path, options) => {
    calls.push([
      new URL(path, 'http://localhost').pathname,
      JSON.parse(options.body),
    ])
    assert.equal(options.method, 'POST')
    assert.equal(options.headers.Authorization, 'Bearer manager-token')
    return calls.length === 1
      ? Response.json({ Id: 3, Name: 'Daily prayers', MonasteryId: 12 })
      : new Response(null, { status: 204 })
  })
  assert.deepEqual(await createCategory(12, 'Daily prayers', 'manager-token'), {
    id: 3,
    name: 'Daily prayers',
  })
  await addBookToCategory(12, 3, 8, 'manager-token')
  assert.deepEqual(calls, [
    ['/api/v1/monasteries/12/categories', { name: 'Daily prayers' }],
    ['/api/v1/monasteries/12/categories/3/books', { book_id: 8 }],
  ])
})

test('book category lookup is monastery scoped and rejects foreign categories', async (t) => {
  let monasteryId = 12
  t.mock.method(globalThis, 'fetch', async (path) => {
    assert.equal(
      new URL(path, 'http://localhost').pathname,
      '/api/v1/monasteries/12/books/8/categories',
    )
    return Response.json([
      { Id: 3, Name: 'Daily prayers', MonasteryId: monasteryId },
    ])
  })
  assert.deepEqual(await getCategoriesByBookId(12, 8), [
    { id: 3, name: 'Daily prayers' },
  ])
  monasteryId = 13
  await assert.rejects(getCategoriesByBookId(12, 8), /invalid category/)
})

test('category membership errors preserve forbidden and conflict status', async (t) => {
  for (const status of [403, 409]) {
    t.mock.method(globalThis, 'fetch', async () =>
      Response.json({ detail: 'Cannot add book' }, { status }),
    )
    await assert.rejects(
      addBookToCategory(12, 3, 8, 'token'),
      (error) => error instanceof ApiError && error.status === status,
    )
  }
})
