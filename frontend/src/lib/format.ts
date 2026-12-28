const thousands = new Intl.NumberFormat('id-ID')
const day = new Intl.DateTimeFormat('en-GB', { day: 'numeric', month: 'short', year: 'numeric' })
const dayTime = new Intl.DateTimeFormat('en-GB', { dateStyle: 'medium', timeStyle: 'short' })

export const formatNumber = (value: number) => thousands.format(value)

/** 1234567 → "Rp 1.234.567" */
export const formatRupiah = (value: number) => `Rp ${thousands.format(value)}`

export const formatDateTime = (iso: string) => dayTime.format(new Date(iso))

/** "just now", "5m ago", "2h ago", "3d ago", then a plain date after 30 days. */
export function timeAgo(iso: string | null, now = new Date()): string {
  if (iso === null) return 'Never'
  const then = new Date(iso)
  const minutes = Math.floor((now.getTime() - then.getTime()) / 60_000)
  if (minutes < 1) return 'just now' // also covers a slightly fast server clock
  if (minutes < 60) return `${minutes}m ago`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `${hours}h ago`
  const days = Math.floor(hours / 24)
  return days <= 30 ? `${days}d ago` : day.format(then)
}
