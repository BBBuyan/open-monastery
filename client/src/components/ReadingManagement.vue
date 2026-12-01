<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
import {
  ApiError,
  assignReading,
  claimReading,
  getMonks,
  getReadings,
  getReadingBookName,
  type Monk,
  type Reading,
  type ReadingStatus,
} from '../api'
import { requestDate, requestStatus } from '../prayer-requests'
import type { Session } from '../session'
import SelectDropdown from './SelectDropdown.vue'

const props = defineProps<{ session: Session }>()
const emit = defineEmits<{ sessionExpired: [] }>()
const manager = computed(() => props.session.role === 'manager')
const records = ref<(Reading & { book_name: string })[]>([])
const status = ref<ReadingStatus | ''>('')
const monkId = ref<number>()
const loading = ref(false)
const loaded = ref(false)
const error = ref('')
const forbidden = ref(false)
const notice = ref('')
const hasMore = ref(false)
const busyId = ref<number>()
const monks = ref<Monk[]>([])
const monksLoading = ref(false)
const monksError = ref('')
const monksMore = ref(false)
const monksLoaded = ref(false)
const dialog = ref<HTMLDialogElement>()
const assigning = ref<Reading>()
const selectedMonk = ref<number>()
const assignmentError = ref('')
let cursor: string | undefined
let monkCursor: string | undefined
let controller: AbortController | undefined
const monkController = new AbortController()
let generation = 0
let disposed = false
const monkOptions = computed(() =>
  monks.value.map((m) => ({
    id: m.id,
    name: `${m.first_name} ${m.last_name} (${m.email})`,
  })),
)
const monkName = (id: number | null) => {
  if (!id) return 'Unassigned'
  const monk = monks.value.find((m) => m.id === id)
  return monk ? `${monk.first_name} ${monk.last_name}` : `Monk #${id}`
}

function handleAuth(failure: unknown) {
  if (failure instanceof ApiError && failure.status === 401) {
    emit('sessionExpired')
    return true
  }
  return false
}

async function load(append = false) {
  if (loading.value || forbidden.value) return
  const current = generation
  controller = new AbortController()
  const signal = controller.signal
  loading.value = true
  error.value = ''
  try {
    const page = await getReadings(props.session.accessToken, {
      cursor: append ? cursor : undefined,
      status: manager.value ? status.value || undefined : undefined,
      monkId: manager.value ? monkId.value : undefined,
      signal,
    })
    const next = await Promise.all(
      page.data.map(async (r) => ({
        ...r,
        book_name: await getReadingBookName(r, signal),
      })),
    )
    if (signal.aborted || current !== generation) return
    const existing = new Set(append ? records.value.map((r) => r.id) : [])
    records.value = [
      ...(append ? records.value : []),
      ...next.filter((r) => !existing.has(r.id)),
    ]
    cursor = page.pagination.nextCursor ?? undefined
    hasMore.value = page.pagination.hasMore
    loaded.value = true
  } catch (failure) {
    if (signal.aborted || current !== generation || handleAuth(failure)) return
    if (failure instanceof ApiError && failure.status === 403) {
      forbidden.value = true
      records.value = []
      hasMore.value = false
      error.value = 'You no longer have access to reading management.'
    } else error.value = 'Readings could not be loaded. Please try again.'
  } finally {
    if (current === generation) loading.value = false
  }
}

function reset() {
  generation++
  controller?.abort()
  loading.value = false
  records.value = []
  hasMore.value = false
  loaded.value = false
  cursor = undefined
  void load()
}

async function loadMonks() {
  if (monksLoading.value || disposed) return
  monksLoading.value = true
  monksError.value = ''
  try {
    const page = await getMonks(props.session.accessToken, {
      cursor: monkCursor,
      signal: monkController.signal,
    })
    if (disposed) return
    const existing = new Set(monks.value.map((m) => m.id))
    monks.value.push(...page.data.filter((m) => !existing.has(m.id)))
    monkCursor = page.pagination.nextCursor ?? undefined
    monksMore.value = page.pagination.hasMore
    monksLoaded.value = true
  } catch (failure) {
    if (!disposed && !handleAuth(failure))
      monksError.value = 'Monks could not be loaded. Please try again.'
  } finally {
    monksLoading.value = false
  }
}

async function openAssignment(reading: Reading) {
  assigning.value = reading
  selectedMonk.value = undefined
  assignmentError.value = ''
  await nextTick()
  dialog.value?.showModal()
  if (!monksLoaded.value) void loadMonks()
}

async function submit(reading: Reading, monk?: number) {
  if (busyId.value || loading.value || forbidden.value) return
  busyId.value = reading.id
  notice.value = ''
  assignmentError.value = ''
  try {
    if (manager.value) {
      if (!monk) return
      await assignReading(reading.id, monk, props.session.accessToken)
    } else await claimReading(reading.id, props.session.accessToken)
    if (disposed) return
    dialog.value?.close()
    notice.value = manager.value
      ? `Reading #${reading.id} assigned.`
      : `Reading #${reading.id} claimed.`
    // Drop the stale queue and refresh after every mutation.
    reset()
  } catch (failure) {
    if (disposed || handleAuth(failure)) return
    if (
      failure instanceof ApiError &&
      (failure.status === 409 || failure.status === 404)
    ) {
      dialog.value?.close()
      notice.value =
        'This reading is no longer available for assignment. The list has been refreshed.'
      reset()
    } else if (failure instanceof ApiError && failure.status === 403) {
      dialog.value?.close()
      forbidden.value = true
      records.value = []
      hasMore.value = false
      error.value = 'You no longer have permission to perform this action.'
    } else {
      const message = 'The reading could not be assigned. Please try again.'
      if (manager.value) assignmentError.value = message
      else notice.value = 'The reading could not be claimed. Please try again.'
    }
  } finally {
    busyId.value = undefined
  }
}

watch([status, monkId], reset)
void load()
if (manager.value) void loadMonks()
onUnmounted(() => {
  disposed = true
  generation++
  controller?.abort()
  monkController.abort()
  dialog.value?.close()
})
</script>

<template>
  <section class="management-page" aria-labelledby="management-title">
    <div class="requests-heading">
      <div>
        <h1 id="management-title">Reading Management</h1>
        <p>
          {{
            manager
              ? 'Review and assign readings in your monastery.'
              : 'Claim a pending reading in your monastery.'
          }}
        </p>
      </div>
      <button
        class="button secondary"
        :disabled="loading || !!busyId || forbidden"
        @click="reset"
      >
        {{ loading ? 'Refreshing…' : 'Refresh' }}
      </button>
    </div>

    <div v-if="manager && !forbidden" class="management-filters">
      <label class="management-status"
        >Status
        <select v-model="status" :disabled="!!busyId">
          <option value="">All statuses</option>
          <option value="pending">Pending</option>
          <option value="scheduled">Assigned</option>
          <option value="cancelled">Cancelled</option>
          <option value="refunded">Refunded</option>
        </select>
      </label>
      <div class="management-monk-filter">
        <label id="filter-monk-label">Assigned monk</label>
        <SelectDropdown
          id="filter-monk"
          label-id="filter-monk-label"
          v-model="monkId"
          :options="[{ name: 'All monks' }, ...monkOptions]"
          placeholder="All monks"
          :disabled="!!busyId"
        />
      </div>
      <button
        v-if="monksMore || monksError || monksLoading"
        class="button secondary"
        :disabled="monksLoading || !!busyId"
        @click="loadMonks"
      >
        {{
          monksLoading
            ? 'Loading monks…'
            : monksError
              ? 'Retry loading monks'
              : 'Load more monks'
        }}
      </button>
      <p v-if="monksError" role="status">{{ monksError }}</p>
    </div>

    <p v-if="notice" role="status" aria-live="polite">{{ notice }}</p>
    <div v-if="error" class="state-panel" role="alert">
      <p>{{ error }}</p>
      <button
        v-if="!forbidden"
        class="button secondary"
        :disabled="loading"
        @click="load(records.length > 0 && hasMore)"
      >
        Try again
      </button>
    </div>
    <div :aria-busy="loading">
      <ul
        v-if="loading && !records.length"
        class="reading-list catalog-skeleton"
        aria-hidden="true"
      >
        <li v-for="i in 3" :key="i">
          <article>
            <span class="skeleton-line skeleton-title"></span
            ><span class="skeleton-line"></span>
          </article>
        </li>
      </ul>
      <div v-else-if="records.length" class="management-table-wrap">
        <table class="management-table">
          <caption class="visually-hidden">
            {{
              manager ? 'Monastery readings' : 'Available readings'
            }}
          </caption>
          <thead>
            <tr>
              <th scope="col">Reading</th>
              <th scope="col">Status</th>
              <th scope="col">Requester</th>
              <th scope="col">Monk</th>
              <th scope="col">Dates</th>
              <th scope="col">Action</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in records" :key="r.id">
              <td data-label="Reading">
                <strong lang="mn">{{ r.book_name }}</strong
                ><small>Reading #{{ r.id }}</small>
              </td>
              <td data-label="Status">
                <span class="request-status">{{
                  requestStatus(r.status).label
                }}</span>
              </td>
              <td data-label="Requester">User #{{ r.customer_id }}</td>
              <td data-label="Monk">{{ monkName(r.monk_id) }}</td>
              <td data-label="Dates">
                <span>Requested {{ requestDate(r.created_at) ?? '—' }}</span
                ><small v-if="r.assigned_at"
                  >Assigned {{ requestDate(r.assigned_at) ?? '—' }}</small
                >
              </td>
              <td data-label="Action">
                <button
                  v-if="r.status === 'pending' && r.monk_id === null"
                  class="button primary"
                  :disabled="!!busyId || loading"
                  :aria-label="`${manager ? 'Assign monk to' : 'Claim'} reading ${r.id}`"
                  @click="manager ? openAssignment(r) : submit(r)"
                >
                  {{
                    busyId === r.id
                      ? 'Saving…'
                      : manager
                        ? 'Assign monk'
                        : 'Claim reading'
                  }}
                </button>
                <span v-else>—</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else-if="loaded && !error" class="state-panel">
        <h2>
          {{
            manager ? 'No matching readings' : 'No readings waiting for a monk'
          }}
        </h2>
        <p>
          {{
            manager
              ? 'Try another filter or refresh later.'
              : 'Refresh later to check for new requests.'
          }}
        </p>
      </div>
      <div v-if="hasMore" class="catalog-pagination">
        <button
          class="button secondary"
          :disabled="loading || !!busyId"
          @click="load(true)"
        >
          {{ loading ? 'Loading…' : 'Load more readings' }}
        </button>
      </div>
    </div>

    <dialog
      ref="dialog"
      class="assignment-dialog"
      aria-labelledby="assign-title"
      @cancel="busyId ? $event.preventDefault() : undefined"
      @close="assigning = undefined"
    >
      <form v-if="assigning" @submit.prevent="submit(assigning, selectedMonk)">
        <h2 id="assign-title">Assign reading #{{ assigning.id }}</h2>
        <p>Select a monk from your monastery.</p>
        <label id="assignment-monk-label">Monk</label>
        <div id="assignment-options-root"></div>
        <SelectDropdown
          id="assignment-monk"
          label-id="assignment-monk-label"
          v-model="selectedMonk"
          :options="monkOptions"
          placeholder="Select a monk"
          :disabled="!!busyId"
          teleport-to="#assignment-options-root"
        />
        <p v-if="monksLoaded && !monks.length && !monksError">
          No monks are registered in your monastery.
        </p>
        <p v-if="monksError" role="alert">{{ monksError }}</p>
        <button
          v-if="monksMore || monksError || monksLoading"
          type="button"
          class="button secondary"
          :disabled="monksLoading || !!busyId"
          @click="loadMonks"
        >
          {{
            monksLoading
              ? 'Loading monks…'
              : monksError
                ? 'Try again'
                : 'Load more monks'
          }}
        </button>
        <p v-if="assignmentError" role="alert">{{ assignmentError }}</p>
        <div class="assignment-actions">
          <button
            type="button"
            class="button secondary"
            :disabled="!!busyId"
            @click="dialog?.close()"
          >
            Cancel
          </button>
          <button
            type="submit"
            class="button primary"
            :disabled="!selectedMonk || !!busyId || loading"
          >
            {{ busyId ? 'Assigning…' : 'Assign monk' }}
          </button>
        </div>
      </form>
    </dialog>
  </section>
</template>

<style scoped>
.management-page {
  width: 100%;
}
.management-filters {
  display: flex;
  flex-wrap: wrap;
  align-items: end;
  gap: 1rem;
  margin: 1.5rem 0;
}
.management-status,
.management-monk-filter {
  display: grid;
  gap: 0.5rem;
  min-width: 180px;
}
.management-monk-filter {
  flex: 1;
  max-width: 420px;
}
.management-status select {
  font: inherit;
  color: inherit;
  background: var(--surface, Canvas);
  border: 1px solid currentColor;
  border-radius: 0.6rem;
  padding: 0.8rem;
}
.management-table-wrap {
  width: 100%;
  overflow-x: auto;
}
.management-table {
  width: 100%;
  border-collapse: collapse;
  text-align: left;
}
.management-table th,
.management-table td {
  padding: 1rem 0.75rem;
  border-bottom: 1px solid color-mix(in srgb, currentColor 18%, transparent);
  vertical-align: middle;
}
.management-table th {
  font-size: 0.85rem;
}
.management-table td:first-child {
  min-width: 170px;
}
.management-table small {
  display: block;
  opacity: 0.7;
  margin-top: 0.4rem;
}
.assignment-dialog {
  color: inherit;
  background: var(--surface, Canvas);
  border: 1px solid color-mix(in srgb, currentColor 25%, transparent);
  border-radius: 1rem;
  padding: 2rem;
  width: min(480px, calc(100vw - 2rem));
}
.assignment-dialog::backdrop {
  background: rgb(0 0 0 / 0.6);
}
.assignment-dialog form {
  display: grid;
  gap: 1rem;
}
.assignment-dialog h2,
.assignment-dialog p {
  margin: 0;
}
.assignment-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.75rem;
  margin-top: 1rem;
}
@media (max-width: 700px) {
  .management-table thead {
    display: none;
  }
  .management-table,
  .management-table tbody {
    display: block;
  }
  .management-table tr {
    display: block;
    border: 1px solid color-mix(in srgb, currentColor 18%, transparent);
    border-radius: 1rem;
    margin-bottom: 1rem;
    padding: 0.75rem;
  }
  .management-table td {
    display: grid;
    grid-template-columns: 90px minmax(0, 1fr);
    gap: 0.4rem;
    border: 0;
    padding: 0.5rem;
    overflow-wrap: anywhere;
  }
  .management-table td::before {
    content: attr(data-label);
    font-size: 0.85rem;
    opacity: 0.7;
  }
  .management-table td small {
    grid-column: 2;
  }
  .management-table td .button {
    justify-self: start;
  }
}
</style>
