// runbox.ts
import { mount } from 'svelte'
import { get, type Writable, writable } from 'svelte/store'

import getRLCONF from '#lib/utils/rlconf.ts'
import httpy from '#shared/utils/httpy.ts'

import BoxApex from './BoxApex.svelte'
import { buildLangPayload, buildNotebookPayload, enqueue, sha256 } from './runbox.helpers'
import { type Box, BoxType, type Job, type JobPhase, JobType } from './types'

const pageId = getRLCONF().wgArticleId

// Status checks of a job: the first after 1 s, each next one 1.1x later, for at most 999 s. Kept per job: a
// single delay shared by all jobs grew on every check of any job, so a page with many blocks waited minutes.
// The server runs jobs one at a time, so a page right after an edit can wait long; once a job has a result,
// later views show it at once. Past 999 s a reload checks again.
const firstPollDelay = 1000
const pollTimeout = 999_000
const polls = new WeakMap<JobStore, { delay: number; deadline: number }>()

// nextPollDelay returns the wait before the next check, or null once the job's 999 s are up.
function nextPollDelay(store: JobStore): number | null {
  const now = Date.now()
  const poll = polls.get(store) ?? { delay: firstPollDelay, deadline: now + pollTimeout }
  if (now >= poll.deadline) return null
  polls.set(store, { delay: poll.delay * 1.1, deadline: poll.deadline })
  return poll.delay
}

interface JobStatus {
  phase: JobPhase
  outs?: string | null
  updated_at?: string | null
}

function isJobPhase(value: unknown): value is JobPhase {
  return (
    value === 'pending' ||
    value === 'running' ||
    value === 'succeeded' ||
    value === 'failed' ||
    value === 'none' ||
    value === 'error'
  )
}

function parseOuts(raw: string | null): unknown {
  if (raw == null || raw.trim() === '') return null
  try {
    return JSON.parse(raw)
  } catch {
    return null
  }
}

function normalizeLangOuts(parsed: unknown): { logs: string[]; images: string[] } {
  const obj = parsed && typeof parsed === 'object' ? (parsed as Record<string, unknown>) : {}
  const logsRaw = obj.logs
  const imagesRaw = obj.images

  const logs = Array.isArray(logsRaw) ? logsRaw.map((v) => String(v)) : []
  const images = Array.isArray(imagesRaw) ? imagesRaw.map((v) => String(v)) : []
  return { logs, images }
}

function normalizeFailureReason(parsed: unknown): string | null {
  if (!parsed || typeof parsed !== 'object') return null
  const reason = (parsed as Record<string, unknown>).error
  return typeof reason === 'string' && reason.trim() !== '' ? reason : null
}

function normalizeNotebookOuts(parsed: unknown): Job['notebookOuts'] {
  const outputsList =
    parsed && typeof parsed === 'object' && 'outputsList' in parsed ? (parsed as Record<string, unknown>).outputsList : parsed

  if (!Array.isArray(outputsList)) {
    return []
  }

  return outputsList.map((cell) => (Array.isArray(cell) ? cell : [])) as Job['notebookOuts']
}

type JobStore = Writable<Job>

const updateJob = (store: JobStore, updater: (job: Job) => void) => {
  store.update((job) => {
    updater(job)
    return job
  })
}

async function getJob(store: JobStore): Promise<void> {
  const job = get(store)
  const [data, err] = await httpy.get<JobStatus>(`/api/runbox/${job.hash}`)
  if (err) {
    console.error(err)
    updateJob(store, (j) => {
      j.isLoading = false
      j.phase = 'error'
    })
    return
  }

  if (
    !data ||
    !isJobPhase(data.phase) ||
    (data.phase !== 'none' && data.outs !== undefined && data.outs !== null && typeof data.outs !== 'string')
  ) {
    console.error('Invalid runbox job response', data)
    updateJob(store, (j) => {
      j.isLoading = false
      j.phase = 'error'
    })
    return
  }

  const { phase, outs = null } = data
  const parsedOuts = parseOuts(outs)
  updateJob(store, (j) => {
    j.isLoading = false
    j.phase = phase
    j.updatedAt = typeof data.updated_at === 'string' ? data.updated_at : null
    j.failureReason = phase === 'failed' ? normalizeFailureReason(parsedOuts) : null
  })

  if (phase === 'none') {
    enqueue((j) => postJob(j), store)
    return
  }

  if (phase === 'pending' || phase === 'running') {
    const wait = nextPollDelay(store)
    if (wait === null) {
      updateJob(store, (j) => {
        j.phase = 'failed'
        j.failureReason = `no result in ${pollTimeout / 1000} s; reload the page to check again`
      })
      return
    }
    console.log(`Job ${job.id}: ${phase}, refresh in ${Math.round(wait)}ms`)
    setTimeout(() => enqueue((j) => getJob(j), store), wait)
    return
  }

  if (phase === 'failed') {
    updateJob(store, (j) => {
      if (j.type === JobType.Lang && j.langOuts == null && !j.failureReason) {
        j.langOuts = { logs: ['2Runbox job failed.'], images: [] }
      }
      if (
        j.type === JobType.Notebook &&
        (!Array.isArray(j.notebookOuts) || j.notebookOuts.length === 0) &&
        !j.failureReason
      ) {
        j.notebookOuts = [[{ output_type: 'stream', text: ['Runbox job failed.'] }]]
      }
    })
    return
  }

  if (phase === 'succeeded') {
    const jobType = get(store).type
    if (jobType === JobType.Lang) {
      updateJob(store, (j) => {
        j.langOuts = normalizeLangOuts(parsedOuts)
      })
    } else if (jobType === JobType.Notebook) {
      updateJob(store, (j) => {
        j.notebookOuts = normalizeNotebookOuts(parsedOuts)
      })
    }
  }
}

async function postJob(store: JobStore): Promise<void> {
  const job = get(store)
  const [, err] = await httpy.post('/api/runbox', {
    hash: job.hash,
    user_id: 0,
    page_id: job.pageId,
    type: job.type,
    payload: job.payload,
  })
  if (err) {
    console.error(err)
    updateJob(store, (j) => {
      j.phase = 'error'
    })
    return
  }

  updateJob(store, (j) => {
    j.phase = 'pending'
  })
  enqueue((j) => getJob(j), store)
}

export async function rerunJob(store: JobStore): Promise<void> {
  const job = get(store)
  const [, err] = await httpy.post(`/api/runbox/${job.hash}/rerun`, {})
  if (err) {
    console.error(err)
    updateJob(store, (j) => {
      j.phase = 'error'
    })
    return
  }

  polls.delete(store)
  updateJob(store, (j) => {
    j.phase = 'pending'
  })
  enqueue((j) => getJob(j), store)
}

export function mountRunbox() {
  const highlights = document.querySelectorAll<HTMLElement>('.mw-highlight')
  if (!highlights.length) return

  const jobsById = new Map<string, Job>()

  highlights.forEach((el, idx) => {
    const lang = el.className.match(/mw-highlight-lang-([a-z0-9]+)/)?.[1] || ''
    const run = el.getAttribute('run')
    const notebookAttr = el.getAttribute('notebook')
    const notebook = notebookAttr === '' ? 'noname' : notebookAttr

    let boxType = BoxType.Zero
    let jobId = `none-${idx}`

    if (run != null) {
      boxType = BoxType.Run
      jobId = `run-${run || `single-${idx}`}`
    } else if (notebookAttr != null) {
      boxType = BoxType.Notebook
      jobId = `notebook-${lang}-${notebook}`
    }

    const box: Box = {
      type: boxType,
      jobId,
      lang,
      file: el.getAttribute('file') || '',
      title: el.getAttribute('title') || '',
      isMain: el.hasAttribute('main'),
      isAsciinema: el.hasAttribute('asciinema'),
      outResize: el.hasAttribute('outresize'),
      text: el.textContent || '',
      el,
    }

    let job = jobsById.get(jobId)
    if (!job) {
      job = {
        id: jobId,
        type: JobType.Zero,
        hash: '',
        boxes: [],
        pageId,
        main: -1,
        phase: null,
        isLoading: false,
        updatedAt: null,
        failureReason: null,
        payload: null,
        langOuts: null,
        notebookOuts: [],
        outResize: box.outResize,
      }
      jobsById.set(jobId, job)
    }

    job.boxes.push(box)
  })

  const jobStores = [...jobsById.values()].map((job) => writable(job))

  jobStores.forEach(async (store) => {
    const job = get(store)
    if (!job.boxes.length) return

    const mainIdx = job.boxes.findIndex((b) => b.isMain)
    job.main = mainIdx !== -1 ? mainIdx : job.boxes.length - 1

    const mainBox = job.boxes[job.main]
    if (!mainBox) return

    if (mainBox.type === BoxType.Run) {
      if (['javascript', 'html', 'css'].includes(mainBox.lang)) {
        job.type = JobType.Front
      } else {
        job.type = JobType.Lang
        job.payload = buildLangPayload(job)
      }
    } else if (mainBox.type === BoxType.Notebook) {
      job.type = JobType.Notebook
      job.payload = buildNotebookPayload(job)
    } else {
      job.type = JobType.Zero
    }

    if (job.type === JobType.Lang || job.type === JobType.Notebook) {
      job.hash = await sha256(job.id, job.pageId, job.type, job.payload)
      job.isLoading = true
    }

    store.set(job)

    job.boxes.forEach((box, seq) => {
      mountBox(store, box.el, seq)
    })

    if (job.type === JobType.Lang || job.type === JobType.Notebook) {
      enqueue((j) => getJob(j), store)
    }
  })
}

function mountBox(store: JobStore, el: Element, seq: number) {
  const originalHTML = el.innerHTML
  el.innerHTML = ''

  mount(BoxApex, {
    target: el as HTMLElement,
    props: {
      job: store,
      seq,
      content: originalHTML,
    },
  })
}
