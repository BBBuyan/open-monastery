export type UserRole = 'customer' | 'monk' | 'manager' | 'admin'

export type User = {
  id: number
  first_name: string
  last_name: string
  user_type: UserRole
  monastery_id?: number | null
}

export type UserRegistration = {
  first_name: string
  last_name: string
  email: string
  password: string
}

export function registerUser(user: UserRegistration, signal?: AbortSignal) {
  return request<User>('/auth/register', {
    method: 'POST',
    body: JSON.stringify(user),
    signal,
  })
}

export async function logIn(
  email: string,
  password: string,
  signal?: AbortSignal,
) {
  const response = await request<{ access_token: string; token_type: string }>(
    '/auth/login',
    { method: 'POST', body: JSON.stringify({ email, password }), signal },
  )
  if (
    typeof response?.access_token !== 'string' ||
    !response.access_token ||
    response.token_type !== 'Bearer'
  ) {
    throw new Error('The server returned an invalid login response.')
  }
  return response.access_token
}

// A catalog prayer or ritual; Book is the existing API name.
export type Book = {
  id: number
  name: string
  description: string
  price: number
  monasteryId?: string
}

export type Category = {
  id: number
  name: string
}

export type BookResponse = {
  id: number
  name: string
  description: string
  price: number
  monastery_id: number
}

export type ManagerBookResponse = BookResponse & {
  created_by: string | null
  created_at: string
  categories: {
    Id: number
    Name: string
    MonasteryId: number
    CreatedBy: string | null
    CreatedAt: string
  }[]
}

export type ManagerBook = Book & {
  created_by: string | null
  created_at: string
  categories: Category[]
}

export type CreateBookRequest = {
  name: string
  description: string
  price: number
}

export async function createBook(
  monasteryId: number,
  book: CreateBookRequest,
  accessToken: string,
) {
  const payload = await request<BookResponse>(
    `/monasteries/${monasteryId}/books`,
    {
      method: 'POST',
      headers: { Authorization: `Bearer ${accessToken}` },
      body: JSON.stringify(book),
    },
  )
  return bookFromResponse(payload, monasteryId)
}

export async function updateBook(
  monasteryId: number,
  bookId: number,
  book: CreateBookRequest,
  accessToken: string,
) {
  const payload = await request<BookResponse>(
    `/monasteries/${monasteryId}/books/${bookId}`,
    {
      method: 'PUT',
      headers: { Authorization: `Bearer ${accessToken}` },
      body: JSON.stringify(book),
    },
  )
  return bookFromResponse(payload, monasteryId)
}

export function deleteBook(
  monasteryId: number,
  bookId: number,
  accessToken: string,
) {
  return request<void>(`/monasteries/${monasteryId}/books/${bookId}`, {
    method: 'DELETE',
    headers: { Authorization: `Bearer ${accessToken}` },
  })
}

function bookFromResponse(value: unknown, monasteryId: number): Book {
  const book = value as BookResponse | null
  if (
    !book ||
    !Number.isSafeInteger(book.id) ||
    book.id <= 0 ||
    book.monastery_id !== monasteryId ||
    typeof book.name !== 'string' ||
    typeof book.description !== 'string' ||
    !Number.isSafeInteger(book.price) ||
    book.price < 0
  ) {
    throw new Error('The server returned an invalid book.')
  }
  return {
    id: book.id,
    name: book.name,
    description: book.description,
    price: book.price,
    monasteryId: String(monasteryId),
  }
}

export type ReadingStatus = 'pending' | 'scheduled' | 'cancelled' | 'refunded'

// A request for monks to recite a prayer, rather than a text-reading session.
export type Reading = {
  id: number
  book_id: number
  monk_id: number | null
  customer_id: number
  monastery_id: number
  status: ReadingStatus | 'unknown'
  created_at?: string
  assigned_at?: string
}

export function createReading(
  monasteryId: number,
  bookId: number,
  accessToken: string,
) {
  return request<unknown>(`/monasteries/${monasteryId}/readings`, {
    method: 'POST',
    headers: { Authorization: `Bearer ${accessToken}` },
    body: JSON.stringify({ book_id: bookId }),
  })
}

export async function getUserReadings(
  userId: number,
  accessToken: string,
  options: { cursor?: string; signal?: AbortSignal } = {},
): Promise<Paginated<Reading>> {
  if (!Number.isSafeInteger(userId) || userId <= 0)
    throw new Error('Invalid user ID.')
  const params = new URLSearchParams({ limit: '20' })
  if (options.cursor) params.set('cursor', options.cursor)
  const raw = await request<Paginated<unknown>>(
    `/users/me/readings?${params}`,
    {
      signal: options.signal,
      headers: { Authorization: `Bearer ${accessToken}` },
    },
  )
  const page = readingPage(raw, options.cursor)
  if (
    !Array.isArray(page?.data) ||
    typeof page.pagination?.hasMore !== 'boolean' ||
    !(
      page.pagination.nextCursor === null ||
      (typeof page.pagination.nextCursor === 'string' &&
        page.pagination.nextCursor.length > 0)
    ) ||
    (page.pagination.hasMore &&
      (!page.data.length ||
        page.pagination.nextCursor === null ||
        page.pagination.nextCursor === options.cursor))
  ) {
    throw new Error('The server returned an unexpected prayer request page.')
  }
  const statuses: string[] = ['pending', 'scheduled', 'cancelled', 'refunded']
  return {
    ...page,
    data: page.data.map((reading) => {
      if (
        !reading ||
        reading.customer_id !== userId ||
        !Number.isSafeInteger(reading.id) ||
        reading.id <= 0 ||
        !Number.isSafeInteger(reading.book_id) ||
        reading.book_id <= 0
      ) {
        throw new Error('The server returned an invalid prayer request.')
      }
      return {
        ...reading,
        status: statuses.includes(reading.status) ? reading.status : 'unknown',
      }
    }),
  }
}

const API_BASE_URL = (import.meta.env?.VITE_API_BASE_URL || '/api/v1').replace(
  /\/$/,
  '',
)

export class ApiError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

function pickCollection(payload: unknown, key: string): unknown[] {
  if (Array.isArray(payload)) return payload
  const wrapped = payload as Record<string, unknown> | null
  const candidate = wrapped?.[key] ?? wrapped?.data ?? wrapped?.items
  if (!Array.isArray(candidate))
    throw new Error('The server returned an unexpected response.')
  return candidate
}

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const response = await fetch(`${API_BASE_URL}${path}`, {
    ...options,
    headers: {
      Accept: 'application/json',
      ...(options?.body ? { 'Content-Type': 'application/json' } : {}),
      ...options?.headers,
    },
  })

  if (!response.ok) {
    let message = `The server responded with ${response.status}.`
    try {
      const body = (await response.json()) as {
        error?: string
        message?: string
        detail?: string
        title?: string
      }
      message =
        body.detail || body.message || body.error || body.title || message
    } catch {
      // Keep the status-based fallback for non-JSON errors.
    }
    throw new ApiError(response.status, message)
  }

  if (response.status === 204) return undefined as T
  return response.json() as Promise<T>
}

export type Paginated<T> = {
  data: T[]
  pagination: {
    nextCursor: string | null
    hasMore: boolean
  }
}

export type BookPage = Paginated<Book>

export type Monastery = { id: number; name: string }

function monasteryFromResponse(value: unknown): Monastery {
  const item = value as { Id?: number; Name?: string } | null
  if (
    !item ||
    !Number.isSafeInteger(item.Id) ||
    !item.Id ||
    item.Id <= 0 ||
    typeof item.Name !== 'string'
  ) {
    throw new Error('The server returned an invalid monastery.')
  }
  return { id: item.Id, name: item.Name }
}

export async function getMonasteries(
  options: { signal?: AbortSignal } = {},
): Promise<Paginated<Monastery>> {
  const page = await request<Paginated<unknown>>('/monasteries', {
    signal: options.signal,
  })
  if (
    !Array.isArray(page?.data) ||
    typeof page.pagination?.hasMore !== 'boolean' ||
    !(
      page.pagination.nextCursor === null ||
      (typeof page.pagination.nextCursor === 'string' &&
        page.pagination.nextCursor.length > 0)
    ) ||
    (page.pagination.hasMore &&
      (!page.data.length || !page.pagination.nextCursor))
  ) {
    throw new Error('The server returned an unexpected monastery page.')
  }
  return {
    data: page.data.map(monasteryFromResponse),
    pagination: page.pagination,
  }
}

export async function getMonastery(
  id: number,
  signal?: AbortSignal,
): Promise<Monastery> {
  const monastery = monasteryFromResponse(
    await request<unknown>(`/monasteries/${id}`, { signal }),
  )
  if (monastery.id !== id)
    throw new Error('The server returned a different monastery.')
  return monastery
}

export type BookListOptions = {
  limit?: number
  cursor?: string
  query?: string
  signal?: AbortSignal
}

// Omit categoryId to search across the catalog. Both endpoints are paginated.
export async function getBooks(
  monasteryId: number,
  categoryId?: number,
  options: BookListOptions = {},
): Promise<BookPage> {
  const path =
    categoryId === undefined
      ? `/monasteries/${monasteryId}/books`
      : `/monasteries/${monasteryId}/categories/${categoryId}/books`
  const params = new URLSearchParams({ limit: String(options.limit ?? 20) })
  if (options.cursor !== undefined) params.set('cursor', options.cursor)
  if (options.query?.trim()) params.set('q', options.query.trim())
  const payload = await request<Paginated<BookResponse>>(`${path}?${params}`, {
    signal: options.signal,
  })
  if (
    !payload ||
    !Array.isArray(payload.data) ||
    !payload.pagination ||
    typeof payload.pagination.hasMore !== 'boolean' ||
    !(
      payload.pagination.nextCursor === null ||
      (typeof payload.pagination.nextCursor === 'string' &&
        payload.pagination.nextCursor.length > 0)
    ) ||
    (payload.pagination.hasMore && payload.pagination.nextCursor === null)
  ) {
    throw new Error('The server returned an unexpected book page.')
  }
  const books = payload.data.map((value) =>
    bookFromResponse(value, monasteryId),
  )
  return { data: books, pagination: payload.pagination }
}

export async function getManagerBooks(
  monasteryId: number,
  accessToken: string,
  options: BookListOptions & {
    categoryId?: number
    categoryIds?: number[]
  } = {},
): Promise<Paginated<ManagerBook>> {
  const params = new URLSearchParams({ limit: String(options.limit ?? 20) })
  if (options.cursor !== undefined) params.set('cursor', options.cursor)
  if (options.query?.trim()) params.set('q', options.query.trim())
  const categoryIds =
    options.categoryIds ??
    (options.categoryId === undefined ? [] : [options.categoryId])
  for (const id of categoryIds) params.append('category_id', String(id))
  const page = await request<Paginated<ManagerBookResponse>>(
    `/manager/books?${params}`,
    {
      headers: { Authorization: `Bearer ${accessToken}` },
      signal: options.signal,
    },
  )
  if (
    !Array.isArray(page?.data) ||
    typeof page.pagination?.hasMore !== 'boolean' ||
    !(
      page.pagination.nextCursor === null ||
      (typeof page.pagination.nextCursor === 'string' &&
        page.pagination.nextCursor.length > 0)
    ) ||
    (page.pagination.hasMore &&
      (!page.data.length ||
        !page.pagination.nextCursor ||
        page.pagination.nextCursor === options.cursor))
  ) {
    throw new Error('The server returned an invalid manager book page.')
  }
  return {
    pagination: page.pagination,
    data: page.data.map((value) => {
      const book = bookFromResponse(value, monasteryId)
      if (
        !(value.created_by === null || typeof value.created_by === 'string') ||
        typeof value.created_at !== 'string' ||
        !Array.isArray(value.categories)
      ) {
        throw new Error('The server returned an invalid manager book.')
      }
      const categories = categoriesFromResponse(value.categories, monasteryId)
      if (
        categoryIds.length > 0 &&
        !categories.some((category) => categoryIds.includes(category.id))
      ) {
        throw new Error(
          'The server returned a book outside the selected category.',
        )
      }
      return {
        ...book,
        created_by: value.created_by,
        created_at: value.created_at,
        categories,
      }
    }),
  }
}

export async function getCategories(
  monasteryId: number,
  signal?: AbortSignal,
): Promise<Category[]> {
  const payload = await request<unknown>(
    `/monasteries/${monasteryId}/categories`,
    { signal },
  )
  return categoriesFromResponse(payload, monasteryId)
}

function categoriesFromResponse(
  payload: unknown,
  monasteryId: number,
): Category[] {
  if (payload === null) return []
  return pickCollection(payload, 'categories').map((value) => {
    const category = value as {
      Id: number
      Name: string
      MonasteryId: number
    } | null
    const id = category?.Id
    if (
      !Number.isSafeInteger(id) ||
      !id ||
      id <= 0 ||
      typeof category?.Name !== 'string' ||
      category.MonasteryId !== monasteryId
    ) {
      throw new Error('The server returned an invalid category.')
    }
    return { id, name: category.Name }
  })
}

export async function getCategoriesByBookId(
  monasteryId: number,
  bookId: number,
  signal?: AbortSignal,
): Promise<Category[]> {
  const payload = await request<unknown>(
    `/monasteries/${monasteryId}/books/${bookId}/categories`,
    { signal },
  )
  return categoriesFromResponse(payload, monasteryId)
}

export async function createCategory(
  monasteryId: number,
  name: string,
  accessToken: string,
): Promise<Category> {
  const payload = await request<unknown>(
    `/monasteries/${monasteryId}/categories`,
    {
      method: 'POST',
      headers: { Authorization: `Bearer ${accessToken}` },
      body: JSON.stringify({ name }),
    },
  )
  return categoriesFromResponse([payload], monasteryId)[0]!
}

export function addBookToCategory(
  monasteryId: number,
  categoryId: number,
  bookId: number,
  accessToken: string,
) {
  return request<void>(
    `/monasteries/${monasteryId}/categories/${categoryId}/books`,
    {
      method: 'POST',
      headers: { Authorization: `Bearer ${accessToken}` },
      body: JSON.stringify({ book_id: bookId }),
    },
  )
}

export function removeBookFromCategory(
  monasteryId: number,
  categoryId: number,
  bookId: number,
  accessToken: string,
) {
  return request<void>(
    `/monasteries/${monasteryId}/categories/${categoryId}/books/${bookId}`,
    {
      method: 'DELETE',
      headers: { Authorization: `Bearer ${accessToken}` },
    },
  )
}

export function getUser(id: number): Promise<User> {
  return request<User>(`/users/${id}`)
}

export function createCustomer(
  firstName: string,
  lastName: string,
): Promise<User> {
  return request<User>('/users', {
    method: 'POST',
    body: JSON.stringify({
      first_name: firstName,
      last_name: lastName,
      user_type: 'customer',
    }),
  })
}

function readingPage(
  page: Paginated<unknown>,
  previousCursor?: string,
): Paginated<Reading> {
  if (
    !Array.isArray(page?.data) ||
    typeof page.pagination?.hasMore !== 'boolean' ||
    !(
      page.pagination.nextCursor === null ||
      typeof page.pagination.nextCursor === 'string'
    ) ||
    (page.pagination.hasMore &&
      (!page.data.length ||
        !page.pagination.nextCursor ||
        page.pagination.nextCursor === previousCursor))
  ) {
    throw new Error('The server returned an invalid reading page.')
  }
  return {
    pagination: page.pagination,
    data: page.data.map((value) => {
      const r = value as Record<string, unknown> | null
      const positiveId = (id: unknown): id is number =>
        typeof id === 'number' && Number.isSafeInteger(id) && id > 0
      if (
        !r ||
        !positiveId(r.Id) ||
        !positiveId(r.BookId) ||
        !positiveId(r.CustomerId) ||
        !positiveId(r.MonasteryId) ||
        !(r.MonkId === null || positiveId(r.MonkId)) ||
        typeof r.Status !== 'string' ||
        !(r.CreatedAt === null || typeof r.CreatedAt === 'string') ||
        !(r.AssignedAt === null || typeof r.AssignedAt === 'string')
      ) {
        throw new Error('The server returned an invalid reading.')
      }
      return {
        id: r.Id,
        book_id: r.BookId,
        customer_id: r.CustomerId,
        monastery_id: r.MonasteryId,
        monk_id: r.MonkId,
        status: (['pending', 'scheduled', 'cancelled', 'refunded'].includes(
          r.Status,
        )
          ? r.Status
          : 'unknown') as Reading['status'],
        created_at: r.CreatedAt ?? undefined,
        assigned_at: r.AssignedAt ?? undefined,
      }
    }),
  }
}

type ReadingListOptions = { cursor?: string; signal?: AbortSignal }

export function getMonkReadings(
  accessToken: string,
  options: ReadingListOptions = {},
) {
  return getStaffReadings('/monk/readings', accessToken, options)
}

export function getManagerReadings(
  accessToken: string,
  options: ReadingListOptions = {},
) {
  return getStaffReadings('/manager/readings', accessToken, options)
}

async function getStaffReadings(
  path: '/monk/readings' | '/manager/readings',
  accessToken: string,
  options: ReadingListOptions,
) {
  const params = new URLSearchParams({ limit: '20' })
  if (options.cursor) params.set('cursor', options.cursor)
  return readingPage(
    await request<Paginated<unknown>>(`${path}?${params}`, {
      headers: { Authorization: `Bearer ${accessToken}` },
      signal: options.signal,
    }),
    options.cursor,
  )
}

export type Monk = {
  id: number
  first_name: string
  last_name: string
  email: string
}

export async function getMonks(
  accessToken: string,
  options: { cursor?: string; query?: string; signal?: AbortSignal } = {},
) {
  const params = new URLSearchParams({ limit: '20' })
  if (options.cursor) params.set('cursor', options.cursor)
  if (options.query?.trim()) params.set('q', options.query.trim())
  const page = await request<Paginated<Monk>>(`/manager/monks?${params}`, {
    headers: { Authorization: `Bearer ${accessToken}` },
    signal: options.signal,
  })
  if (
    !Array.isArray(page?.data) ||
    typeof page.pagination?.hasMore !== 'boolean' ||
    !(
      page.pagination.nextCursor === null ||
      typeof page.pagination.nextCursor === 'string'
    ) ||
    (page.pagination.hasMore &&
      (!page.data.length ||
        !page.pagination.nextCursor ||
        page.pagination.nextCursor === options.cursor)) ||
    page.data.some(
      (m) =>
        !m ||
        !Number.isSafeInteger(m.id) ||
        m.id <= 0 ||
        typeof m.first_name !== 'string' ||
        typeof m.last_name !== 'string' ||
        typeof m.email !== 'string',
    )
  ) {
    throw new Error('The server returned an invalid monk page.')
  }
  return page
}

export function claimReading(
  readingId: number,
  accessToken: string,
): Promise<void> {
  return request(`/monk/readings/${readingId}/claim`, {
    method: 'POST',
    headers: { Authorization: `Bearer ${accessToken}` },
  })
}

export function assignReading(
  readingId: number,
  monkId: number,
  accessToken: string,
): Promise<void> {
  return request(`/manager/readings/${readingId}/assign`, {
    method: 'POST',
    headers: { Authorization: `Bearer ${accessToken}` },
    body: JSON.stringify({ monk_id: monkId }),
  })
}

const bookNames = new Map<string, string>()
export async function getReadingBookName(
  reading: Reading,
  signal?: AbortSignal,
) {
  const key = `${reading.monastery_id}/${reading.book_id}`
  if (bookNames.has(key)) return bookNames.get(key)!
  try {
    const book = await request<{ name: string }>(
      `/monasteries/${reading.monastery_id}/books/${reading.book_id}`,
      { signal },
    )
    if (typeof book.name === 'string' && book.name) {
      bookNames.set(key, book.name)
      return book.name
    }
  } catch {
    /* Keep the reading visible if its book cannot be loaded. */
  }
  return `Book #${reading.book_id}`
}
