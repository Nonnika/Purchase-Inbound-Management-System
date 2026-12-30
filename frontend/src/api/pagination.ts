import type { PageParams, Paginated } from '@/types/pagination'

/**
 * The backend caps `page_size` at 100 (see pagination.go `maxPageSize`). We
 * request the maximum on every auto-page call to minimize round-trips.
 */
const MAX_PAGE_SIZE = 100

/** Guard against a misbehaving server that never terminates. */
const MAX_PAGES = 10000

/**
 * Bounded parallelism for follow-up pages. Page 1 discovers `total`; the
 * remaining pages are then fetched in parallel (up to this many at once)
 * instead of one round-trip after another — e.g. 1000 rows drops from 10
 * sequential RTTs to ~3 with 4 workers.
 */
const MAX_PARALLEL_PAGES = 4

/**
 * Auto-page through a paginated `selectAll`-style endpoint and collect every
 * record into a single array.
 *
 * Use this for callers that need the **full** set — tree views (departments /
 * categories, which must rebuild parent-child adjacency) and picker/name-
 * resolution loads (role/department/category/warehouse dropdowns, detail-page
 * id→name lookups). For these the server-side `page`/`page_size` navigation is
 * meaningless; they just need every row.
 *
 * For growing flat lists that the user pages through interactively, call the
 * resource API's `selectAll({ page, page_size })` directly and render a pager —
 * do NOT route those through `fetchAll`.
 */
export async function fetchAll<T>(
  load: (params: PageParams) => Promise<Paginated<T>>,
): Promise<T[]> {
  const first = await load({ page: 1, page_size: MAX_PAGE_SIZE })
  const acc = [...first.list]
  if (first.list.length === 0 || acc.length >= first.total) return acc

  const totalPages = Math.min(Math.ceil(first.total / MAX_PAGE_SIZE), MAX_PAGES)
  if (totalPages <= 1) return acc

  const pages = new Array<T[]>(totalPages - 1)
  let nextPage = 2
  const worker = async (): Promise<void> => {
    for (;;) {
      const page = nextPage
      nextPage += 1
      if (page > totalPages) return
      const { list } = await load({ page, page_size: MAX_PAGE_SIZE })
      pages[page - 2] = list
    }
  }

  const workerCount = Math.min(MAX_PARALLEL_PAGES, totalPages - 1)
  await Promise.all(Array.from({ length: workerCount }, () => worker()))

  for (const list of pages) {
    if (list && list.length > 0) acc.push(...list)
  }
  return acc
}
