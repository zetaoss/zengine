import { writable } from 'svelte/store'

export type ConfirmVariant = 'outline' | 'default' | 'ghost' | 'destructive'

const defaultOptions = {
  okText: '확인',
  okVariant: 'default' as ConfirmVariant,
  cancelText: '취소',
  closable: true,
  details: [] as string[],
}

export type ConfirmState = typeof defaultOptions & {
  show: boolean
  message: string
}

export const confirmState = writable<ConfirmState>({
  show: false,
  message: '',
  ...defaultOptions,
})

let resolver: ((v: boolean) => void) | null = null

function resolve(v: boolean) {
  confirmState.update((state) => ({ ...state, show: false }))
  resolver?.(v)
  resolver = null
}

export function showConfirm(message: string, options: Partial<ConfirmState> = {}) {
  confirmState.set({
    ...defaultOptions,
    ...options,
    message,
    show: true,
  })
  return new Promise<boolean>((resolve) => {
    resolver = resolve
  })
}

export function handleConfirmOk() {
  resolve(true)
}

export function handleConfirmCancel() {
  resolve(false)
}
