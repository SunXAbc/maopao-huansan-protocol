import { computed, ref, onMounted, onUnmounted, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { api, useCloud } from './cloud'

export const taskNames = ['挤区', '自动升级', '跑环', '挖宝', '刷怪', '移动地图', '邮寄']
export const copy = (v) => JSON.parse(JSON.stringify(v))
export const canUse = (u, i) => u.Role === 'admin' || !!(u.Features & (1 << i))
export function openPlayer(id) {
  const link = new URL(location.origin + location.pathname)
  link.hash = 'play/' + id
  const child = window.open(
    link.href,
    'huansan_' + id,
    'popup=yes,width=438,height=790,resizable=yes,scrollbars=yes',
  )
  if (!child) ElMessage.warning('请允许当前站点弹出小窗，或在浏览器中打开被拦截的窗口。')
  else child.focus()
}

const channel = 'BroadcastChannel' in window ? new BroadcastChannel('huansan-workspace') : null
export function notifyWorkspace(owner, revision) {
  if (owner) channel?.postMessage({ owner, revision })
}

export function useDesk(loaded, catalog = false, canReload = () => true) {
  const s = useCloud(),
    state = ref(null),
    busy = ref(false),
    error = ref(''),
    book = ref(null)
  const people = computed(() => state.value?.Profiles || [])
  const accounts = computed(() => state.value?.GameAccounts || [])
  const loginFor = (id) => accounts.value.find((a) => a.ID === id)?.Login || '未关联账号'
  async function load() {
    if (busy.value) return false
    busy.value = true
    error.value = ''
    try {
      const [data, library] = await Promise.all([
        api('workspace'),
        catalog ? book.value || api('catalog') : null,
      ])
      state.value = data
      book.value = library
      if (loaded) loaded()
      return true
    } catch (e) {
      error.value = e.message
      return false
    } finally {
      busy.value = false
    }
  }
  async function update(action, data = {}, message = '已保存') {
    if (!state.value || busy.value) return false
    busy.value = true
    error.value = ''
    try {
      state.value = await api('update', { Revision: state.value.Revision, Action: action, ...data })
      notifyWorkspace(s.me?.ID, state.value.Revision)
      if (message) ElMessage.success(message)
      s.refresh().catch(() => {})
      return true
    } catch (e) {
      error.value = e.message
      return false
    } finally {
      busy.value = false
    }
  }
  const pending = ref(0)
  function changed({ data }) {
    if (data?.owner === s.me?.ID && Number.isSafeInteger(data.revision))
      pending.value = Math.max(pending.value, data.revision)
  }
  watch([pending, busy, canReload], () => {
    if (busy.value || !state.value || pending.value <= state.value.Revision) return
    if (!canReload()) {
      error.value = '其他窗口已更新，已保留当前编辑内容。请在重新编辑前刷新数据。'
      return
    }
    pending.value = 0
    load()
  })
  onMounted(() => {
    channel?.addEventListener('message', changed)
    load()
  })
  onUnmounted(() => channel?.removeEventListener('message', changed))
  return { s, state, people, accounts, loginFor, busy, error, load, update, book }
}
