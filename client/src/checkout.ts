import { ref } from 'vue'
import { ApiError, createReading } from './api.ts'
import { basket } from './basket.ts'
import type { Session } from './session'

export const submittingReadings = ref(false)
export const submissionError = ref('')
export const submittedCount = ref(0)

export async function submitBasket(
  session: Session,
): Promise<'success' | 'error' | 'unauthorized' | undefined> {
  if (submittingReadings.value) return
  const items = basket.items.value.map((item) => ({ ...item }))
  if (!items.length) return
  submissionError.value = ''
  submittedCount.value = 0
  if (
    items.some(
      (item) =>
        !Number.isSafeInteger(Number(item.book.monasteryId)) ||
        Number(item.book.monasteryId) <= 0,
    )
  ) {
    submissionError.value =
      'Some books have no valid monastery. Remove them and add them again from the catalog.'
    return 'error'
  }
  submittingReadings.value = true
  try {
    // Each quantity creates a reading. Persist every confirmed success so
    // a later failure leaves only the remaining quantities in the basket.
    for (const { book, quantity } of items) {
      for (let i = 0; i < quantity; i++) {
        await createReading(
          Number(book.monasteryId),
          book.id,
          session.accessToken,
        )
        submittedCount.value++
        const remaining = basket.quantityOf(book.id, book.monasteryId)
        if (remaining > 0)
          basket.setQuantity(book.id, remaining - 1, book.monasteryId)
      }
    }
    return 'success'
  } catch (failure) {
    if (failure instanceof ApiError && failure.status === 401) {
      submissionError.value =
        'Your session expired. Log in to submit the remaining readings.'
      return 'unauthorized'
    }
    submissionError.value =
      failure instanceof ApiError && failure.status < 500
        ? 'The reading could not be created. Review the remaining books and try again.'
        : 'The submission could not be confirmed. Check My Readings before submitting again to avoid duplicates.'
    return 'error'
  } finally {
    submittingReadings.value = false
  }
}
