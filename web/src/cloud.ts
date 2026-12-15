import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { ElMessage } from 'element-plus'

export const httpsAccess = location.protocol === 'https:'
export const adminPortal = location.pathname === '/admin' || location.pathname === '/admin/'
const apiRoot = (httpsAccess ? '/huansan/api/' : '/api/') + (adminPortal ? 'admin/' : '')
document.title = adminPortal ? '幻三助手 · 管理后台' : '幻三助手 · 云端工作台'

export const flagNames = [
  '挤区',
  '自动升级',
  '跑环',
  '挖宝',
  '刷怪',
  '移动地图',
  '邮寄',
  '战斗策略',
  '批量管理',
]
export const roles: Record<string, string> = { admin: '超级管理员', agent: '代理商', user: '普通用户' }
export interface Account {
  ID: string
  Name: string
  Parent: string
  Plan: string
  Role: string
  Note: string
  PlanName: string
  Seats: number
  Slots: number
  Profiles: number
  Running: number
  Features: number
  Enabled: boolean
  Online: boolean
  Agents: boolean
  MustChange: boolean
  Created: string
  Login: string
  Expires: string
}
export interface Offer {
  ID: string
  Title: string
  Days: number
  Seats: number
  Slots: number
  Features: number
  Enabled: boolean
}
const empty = () => ({
  Users: [] as Account[],
  Offers: [] as Offer[],
  Cards: [] as any[],
  Events: [] as any[],
  Agents: false,
  Now: '',
})
export const day = (s: string) =>
  s ? new Date(new Date(s).getTime() + 28800000).toISOString().slice(0, 10) : '—'
export const stamp = (s: string) =>
  s ? new Date(new Date(s).getTime() + 28800000).toISOString().slice(0, 16).replace('T', ' ') : '—'
export function warn(e: any) {
  ElMessage({ type: 'error', message: e?.message || '暂时无法访问，请检查网络连接', duration: 4200 })
}
export async function api(path: string, body?: any) {
  const owner = useCloud().me?.ID || ''
  const r = await fetch(apiRoot + path, {
    signal: AbortSignal.timeout(60000),
    headers: { 'X-Huansan-User': owner, 'X-Huansan': '1', 'Content-Type': 'application/json' },
    ...(body !== undefined ? { method: 'POST', body: JSON.stringify(body) } : {}),
  })
  if (!r.ok) {
    if (r.status === 401 && path !== 'login') window.dispatchEvent(new Event('signed-out'))
    throw Error((await r.text()).trim() || '请求未成功')
  }
  return r.json()
}
export const useCloud = defineStore('cloud', () => {
  const me = ref<Account | null>(null),
    data = ref(empty()),
    stats = ref<any>({}),
    connected = ref(false),
    setup = ref(false),
    page = ref(''),
    busy = ref(false),
    loaded = ref(false)
  const admin = computed(() => me.value?.Role === 'admin')
  const expired = computed(
    () => !admin.value && !!me.value && new Date(me.value.Expires).getTime() <= Date.now(),
  )
  const manage = computed(
    () => admin.value || (me.value?.Role === 'agent' && me.value.Agents && !expired.value),
  )
  let channel: WebSocket | null = null,
    retry: any,
    poll: any,
    generation = 0
  function end() {
    ElMessage.closeAll()
    generation++
    clearTimeout(retry)
    clearInterval(poll)
    if (channel) {
      channel.onclose = null
      channel.close()
      channel = null
    }
    connected.value = false
    me.value = null
    data.value = empty()
    page.value = ''
    stats.value = {}
  }
  async function refresh() {
    if (!me.value || me.value.MustChange) return
    const id = generation
    const [a, b] = await Promise.all([api('me'), api('board')])
    if (id !== generation) return
    me.value = a
    data.value = b
    if (!manage.value && ['overview', 'members', 'agents', 'plans', 'cards', 'system'].includes(page.value))
      page.value = 'profile'
  }
  function listen() {
    if (!me.value || me.value.MustChange) return
    const s = (channel = new WebSocket((httpsAccess ? 'wss://' : 'ws://') + location.host + apiRoot + 'live'))
    s.onmessage = (e) => {
      if (channel !== s) return
      const x = JSON.parse(e.data)
      if (x.Exit || x.Me?.ID !== me.value?.ID) {
        end()
        return
      }
      connected.value = true
      me.value = x.Me
      if (x.Stats) stats.value = x.Stats
      if (!manage.value && ['overview', 'members', 'agents', 'plans', 'cards', 'system'].includes(page.value)) {
        data.value = empty()
        page.value = 'profile'
      }
    }
    s.onclose = () => {
      if (s === channel) {
        connected.value = false
        retry = setTimeout(listen, 4000)
      }
    }
  }
  async function accept(a: Account) {
    end()
    setup.value = false
    me.value = a
    if (a.MustChange) {
      page.value = 'change'
      return
    }
    page.value = manage.value ? 'overview' : 'profile'
    listen()
    poll = setInterval(() => {
      if (page.value === 'overview' || page.value === 'members' || page.value === 'agents')
        refresh().catch(() => {})
    }, 25000)
  }
  async function init() {
    try {
      const r = await api('status')
      setup.value = r.Setup
      if (!setup.value) {
        const check = await fetch(apiRoot + 'me')
        if (check.ok) await accept(await check.json())
        else await check.text()
      }
    } catch (e) {
      warn(e)
    } finally {
      loaded.value = true
    }
  }
  async function logout() {
    try {
      await api('logout', {})
      end()
    } catch (e) {
      warn(e)
    }
  }
  return {
    me,
    data,
    connected,
    stats,
    setup,
    page,
    loaded,
    busy,
    admin,
    manage,
    expired,
    end,
    refresh,
    accept,
    init,
    logout,
  }
})
