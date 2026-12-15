<script setup lang="ts">
import { computed, onMounted, onBeforeUnmount, ref, watch } from 'vue'
import {
  Globe,
  ShieldCheck,
  KeyRound,
  RefreshCw,
  Power,
  Trash2,
  ArrowRight,
  Server,
  Wifi,
  Save,
  Activity,
  CheckCircle2,
  AlertCircle,
} from 'lucide-vue-next'
import { api, stamp } from './cloud'
defineProps<{ expired: boolean }>()
type Endpoint = {
  Revision: string
  Host: string
  Port: number
  Username: string
  HasPassword: boolean
  Enabled: boolean
  CheckedAt?: string
  ExitIP: string
  LatencyMS: number
}
const blank = (): Endpoint => ({
  Revision: '',
  Host: '',
  Port: 0,
  Username: '',
  HasPassword: false,
  Enabled: false,
  ExitIP: '',
  LatencyMS: 0,
})
const saved = ref<Endpoint>(blank()),
  result = ref<Endpoint | null>(null),
  auth = ref(true),
  loading = ref(''),
  loaded = ref(false)
const host = ref(''),
  port = ref<number | string>(''),
  username = ref(''),
  password = ref(''),
  message = ref(''),
  problem = ref('')
const hasConfig = computed(() => !!saved.value.Revision)
const useSavedPassword = computed(
  () =>
    auth.value &&
    saved.value.HasPassword &&
    host.value.trim().toLowerCase() === saved.value.Host &&
    Number(port.value) === saved.value.Port &&
    username.value.trim() === saved.value.Username,
)
const changed = computed(
  () =>
    host.value !== saved.value.Host ||
    Number(port.value) !== saved.value.Port ||
    !!password.value ||
    (auth.value ? username.value : '') !== saved.value.Username ||
    (hasConfig.value && auth.value !== saved.value.HasPassword),
)
const status = computed(() =>
  !loaded.value
    ? '读取中'
    : !hasConfig.value
      ? '未配置'
      : !saved.value.Enabled
        ? '已停用'
        : saved.value.CheckedAt && !saved.value.ExitIP
          ? '检测失败'
          : '已启用',
)
const testing = computed(() => ['test', 'enable', 'refresh'].includes(loading.value))
watch(
  [auth, host, port, username, password],
  () => {
    result.value = null
    message.value = ''
    problem.value = ''
  },
  { flush: 'sync' },
)
function useAllowlist() {
  auth.value = false
  password.value = ''
}
function restoreForm() {
  const row = saved.value
  host.value = row.Host
  port.value = row.Port || ''
  username.value = row.Username
  password.value = ''
  auth.value = !hasConfig.value || row.HasPassword
  result.value = null
  message.value = ''
  problem.value = ''
}
function sync(row: Endpoint) {
  saved.value = row
  loaded.value = true
  restoreForm()
}
const messages: Record<string, string> = {
  save: '代理已保存，当前未启用。',
  enable: '连接成功，已启用此账号的网络代理。',
  clear: '已清除已保存的代理参数。',
  disable: '已停用，代理参数仍保留。',
  refresh: '已更新出口检测结果。',
}
async function run(action: string) {
  if (loading.value) return
  if (action === 'clear' && !confirm('确认清除本账号的代理地址和认证信息？')) return
  if (action === 'disable' && changed.value && !confirm('停用已保存的代理并放弃未保存的更改？')) return
  if (action === 'reload' && changed.value && !confirm('放弃未保存的输入并重新读取配置？')) return
  if (
    action === 'save' &&
    saved.value.Enabled &&
    !confirm('新设置将以停用状态保存，原代理将停止使用。继续吗？')
  )
    return
  loading.value = action
  message.value = ''
  problem.value = ''
  result.value = null
  const revision = saved.value.Revision
  try {
    if (action === 'reload') {
      sync(await api('proxy'))
      return
    }
    const body: any = { Action: action, Revision: revision }
    if (['test', 'save', 'enable'].includes(action)) {
      if (
        !host.value.trim() ||
        !Number.isInteger(Number(port.value)) ||
        Number(port.value) < 1 ||
        Number(port.value) > 65535
      )
        throw Error('请填写代理地址和 1–65535 的端口。')
      if (auth.value && (!username.value.trim() || (!password.value && !useSavedPassword.value)))
        throw Error('请填写代理账号和密码，或选择免密认证。')
      Object.assign(body, {
        Host: host.value.trim(),
        Port: Number(port.value),
        Username: auth.value ? username.value.trim() : '',
        Password: auth.value ? password.value : '',
      })
    }
    const response = await api('proxy', body)
    if (action === 'test') {
      result.value = response
      message.value = '本次测试通过，尚未改变已保存的设置。'
      return
    }
    sync(response)
    message.value = messages[action] || ''
  } catch (e: any) {
    if (action === 'refresh') {
      try {
        sync(await api('proxy'))
      } catch {}
    }
    problem.value = e.message || '请求失败，请检查后台连接。'
  } finally {
    loading.value = ''
  }
}
onMounted(() => run('reload'))
onBeforeUnmount(() => {
  password.value = ''
})
</script>
<template>
  <div class="network-layout">
    <section class="card">
      <div class="bar">
        <Globe />
        <h2>我的 SOCKS5 代理</h2>
        <span class="grow"></span
        ><button title="重新读取代理配置" class="icon" :disabled="!!loading" @click="run('reload')">
          <RefreshCw />
        </button>
      </div>
      <form @submit.prevent="run('enable')">
        <div class="pad">
          <p>填写你从服务商购买的代理参数。每个平台账号独立配置一条线路。</p>
          <fieldset :disabled="!!loading || expired || !loaded">
            <div class="address-fields">
              <label
                >代理地址<input
                  required
                  autocomplete="off"
                  spellcheck="false"
                  v-model="host"
                  maxlength="253"
                  placeholder="公网 IP 或域名，不带协议"
              /></label>
              <label
                >端口<input
                  type="number"
                  v-model.number="port"
                  min="1"
                  max="65535"
                  required
                  placeholder="如 1080"
              /></label>
            </div>
            <div class="method-label">认证方式</div>
            <div class="methods">
              <button type="button" :aria-pressed="auth" @click="auth = true"><KeyRound />账号密码</button>
              <button type="button" :aria-pressed="!auth" @click="useAllowlist">
                <ShieldCheck />免密 / IP 白名单
              </button>
            </div>
            <template v-if="auth">
              <div class="login-pair">
                <label
                  >代理用户名<input
                    v-model="username"
                    maxlength="255"
                    required
                    autocomplete="off"
                    spellcheck="false"
                    placeholder="服务商提供的账号"
                /></label>
                <label
                  >代理密码<input
                    v-model="password"
                    maxlength="255"
                    type="password"
                    :required="!useSavedPassword"
                    autocomplete="new-password"
                    :placeholder="useSavedPassword ? '已保存，留空沿用' : '服务商提供的密码'"
                /></label>
              </div>
              <p class="hint">仅填写代理专用凭据。地址、端口或用户名变化后需重新输入密码。</p>
            </template>
            <p class="hint" v-else>如果服务商要求白名单，请添加云服务器的公网出口 IP。可向平台管理员确认。</p>
          </fieldset>
          <div class="notice" :class="{ alert: problem }" role="status" v-if="message || problem || testing">
            <Activity v-if="testing" /><AlertCircle v-else-if="problem" /><CheckCircle2 v-else />
            <div>
              {{ testing ? '正在从云服务器经代理检测出口，最长约 12 秒…' : problem || message }}
              <div v-if="result" class="test-result">
                本次出口 {{ result.ExitIP }}　·　{{ result.LatencyMS }} ms
              </div>
            </div>
          </div>
          <div class="row button-line">
            <button type="button" :disabled="!!loading || expired || !loaded" @click="run('test')">
              <Wifi />测试连接
            </button>
            <span class="grow"></span>
            <button
              type="button"
              :disabled="!!loading || expired || !loaded || (!changed && hasConfig)"
              @click="run('save')"
            >
              <Save />仅保存
            </button>
            <button class="primary" :disabled="!!loading || expired || !loaded"><Power />验证并启用</button>
          </div>
          <p class="hint">检测会通过所填代理请求 ipify 查询公网出口。仅保存不会联网，也不会启用代理。</p>
        </div>
      </form>
    </section>
    <div class="stack">
      <section class="card">
        <div class="bar">
          <Server />
          <h2>当前线路</h2>
          <div class="grow"></div>
          <span
            class="tag"
            :class="{ live: saved.Enabled && !!saved.ExitIP, danger: saved.Enabled && !saved.ExitIP }"
            >{{ status }}</span
          >
        </div>
        <div class="pad route">
          <div class="path">
            <span>云服务器</span><ArrowRight /><b>SOCKS5</b><ArrowRight /><span>出口检测</span>
          </div>
          <dl>
            <dt>已保存地址</dt>
            <dd>{{ hasConfig ? saved.Host + ' / ' + saved.Port : '—' }}</dd>
            <dt>认证方式</dt>
            <dd>{{ !hasConfig ? '—' : saved.HasPassword ? '账号密码' : '免密 / 白名单' }}</dd>
            <dt>上次出口 IP</dt>
            <dd>{{ saved.ExitIP || '—' }}</dd>
            <dt>检测耗时</dt>
            <dd>{{ saved.ExitIP ? saved.LatencyMS + ' ms' : '—' }}</dd>
            <dt>检测时间</dt>
            <dd>{{ stamp(saved.CheckedAt || '') }}</dd>
          </dl>
          <div class="row control-line" v-if="hasConfig">
            <button
              class="link"
              v-if="saved.Enabled"
              :disabled="!!loading || expired || changed"
              @click="run('refresh')"
            >
              <RefreshCw />重新检测
            </button>
            <span class="grow"></span>
            <button v-if="saved.Enabled" :disabled="!!loading" @click="run('disable')">停用</button>
            <button class="link remove" :disabled="!!loading" @click="run('clear')"><Trash2 />清除配置</button>
          </div>
        </div>
      </section>
      <section class="card pad scope">
        <h2>代理使用范围</h2>
        <p>
          当前版本可通过代理检测云端出口。任务中控以手动计划为主，尚未连接游戏。网页登录、SSH
          和数据库连接保持原样。
        </p>
        <p>代理参数在服务器加密保存。SOCKS5 密码认证本身不加密，请选用可信服务商，避免复用平台密码。</p>
      </section>
    </div>
  </div>
</template>
<style scoped>
.network-layout {
  display: grid;
  grid-template-columns: minmax(0, 1.45fr) minmax(344px, 1fr);
  align-items: start;
  gap: 20px;
}
.network-layout > * {
  min-width: 0;
}
fieldset {
  border: 0;
  padding: 0;
  margin: 0;
  min-width: 0;
}
.address-fields,
.login-pair,
.methods {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  gap: 14px;
  margin-top: 20px;
}
.address-fields {
  grid-template-columns: minmax(0, 2.6fr) minmax(106px, 1fr);
}
.method-label {
  margin-top: 22px;
  color: #4c605a;
  font-size: 13px;
}
.methods {
  margin-top: 8px;
  gap: 9px;
}
.methods button {
  min-height: 42px;
  white-space: normal;
  padding: 6px;
  font-size: 13px;
}
.methods button[aria-pressed='true'] {
  background: #eaf5ef;
  color: #145d4b;
  border-color: #488875;
  font-weight: 600;
}
.hint {
  margin-top: 12px;
  font-size: 12px;
}
.button-line {
  margin-top: 25px;
  padding-top: 20px;
  border-top: 1px solid var(--line);
  flex-wrap: wrap;
}
.notice {
  display: flex;
  gap: 10px;
  padding: 14px;
  margin-top: 20px;
  font-size: 13px;
  border-radius: 8px;
  background: #e9f6ee;
  color: #155740;
  line-height: 1.65;
}
.notice svg {
  width: 17px;
  height: 21px;
  flex-shrink: 0;
}
.notice.alert {
  background: #fff3eb;
  color: #984a29;
}
.test-result {
  font-weight: 600;
  margin-top: 4px;
  overflow-wrap: anywhere;
}
.path {
  display: flex;
  gap: 10px;
  align-items: center;
  justify-content: space-evenly;
  color: #266453;
  border-radius: 7px;
  background: #edf5ee;
  padding: 15px 8px;
  font-size: 13px;
}
.path svg {
  width: 15px;
  height: 18px;
  color: #759e8b;
}
dl {
  display: grid;
  grid-template-columns: max-content minmax(0, 1fr);
  gap: 17px;
  margin: 22px 0 4px;
  font-size: 13px;
}
dt {
  color: var(--muted);
}
dd {
  margin: 0;
  text-align: right;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
.control-line {
  border-top: 1px solid var(--line);
  padding-top: 14px;
  margin-top: 22px;
  flex-wrap: wrap;
}
.control-line .remove {
  color: #99442c;
}
.scope {
  background: linear-gradient(105deg, #fcf6e9, #fffdf7);
  border-color: #e7dfcf;
}
.scope h2 {
  color: #654a2a;
}
.scope p {
  color: #695d47;
  margin-top: 10px;
}
@media (max-width: 1120px) {
  .network-layout {
    grid-template-columns: minmax(0, 1fr);
    gap: 16px;
  }
}
@media (max-width: 600px) {
  .login-pair {
    grid-template-columns: 1fr;
  }
  .network-layout .bar h2 {
    font-size: 15px;
  }
  .button-line button {
    padding: 0 9px;
    flex: 1;
  }
  .button-line .grow {
    display: none;
  }
  .button-line {
    gap: 7px;
  }
  .path {
    font-size: 12px;
    gap: 5px;
  }
  .address-fields {
    gap: 10px;
    grid-template-columns: minmax(0, 1fr) 86px;
  }
  .address-fields input {
    font-size: 13px;
  }
}
</style>
