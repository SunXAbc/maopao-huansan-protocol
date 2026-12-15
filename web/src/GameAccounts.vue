<script setup>
import { computed, ref, onUnmounted } from 'vue'
import {
  ContactRound,
  Upload,
  Plus,
  Pencil,
  Trash2,
  UserRoundPlus,
  Search,
  X,
  PanelsTopLeft,
  ChevronRight,
  FileText,
  Link2,
  FileUp,
  Eye,
  EyeOff,
} from 'lucide-vue-next'
import { api } from './cloud'
import { parseAccounts } from './account-import'
import { canUse, useDesk, openPlayer } from './desk'
import { parseLog } from './legacy'
import ZonePicker from './ZonePicker.vue'
import './desk.css'
const emit = defineEmits(['plan'])
const modal = ref(''),
  search = ref(''),
  filter = ref('全部'),
  text = ref(''),
  account = ref({}),
  role = ref({}),
  expanded = ref(false)
const showPassword = ref(false),
  readingPassword = ref(false)
const { s, state, people, accounts, busy, error, load, update } = useDesk(null, false, () => !modal.value)
const canImport = computed(() => canUse(s.me, 8))
const full = computed(() => people.value.length >= s.me.Seats)
const group = computed(() => {
  const list = accounts.value.map((a) => ({ ...a, roles: people.value.filter((p) => p.AccountID === a.ID) }))
  const loose = people.value.filter((p) => !p.AccountID)
  if (loose.length) list.push({ ID: '', Login: '未关联账号的角色', Note: '可在编辑角色时绑定', roles: loose })
  return list
})
const filtered = computed(() =>
  group.value.filter((a) => {
    const q = search.value.trim().toLowerCase()
    if (filter.value === '待添加角色' && a.roles.length) return false
    if (filter.value === '有计划' && !a.roles.some((p) => p.Run && p.Run.State !== '已完成')) return false
    return [a.Login, a.Note, ...a.roles.flatMap((p) => [p.Name, p.Zone])].join(' ').toLowerCase().includes(q)
  }),
)
const importRows = computed(() => parseAccounts(text.value, accounts.value))
const usable = computed(() => importRows.value.filter((r) => !r.reason))
const issues = computed(() => importRows.value.filter((r) => r.reason))
function open(type, a, p) {
  error.value = ''
  text.value = ''
  expanded.value = false
  showPassword.value = false
  account.value = a
    ? { ID: a.ID, Login: a.Login, Note: a.Note, HasPassword: a.HasPassword, Password: '' }
    : { Login: '', Note: '', Password: '' }
  role.value = {
    ID: '',
    AccountID: a?.ID || '',
    Name: '',
    Zone: '',
    Position: 1,
    Level: 1,
    Job: '',
    Map: 0,
    Stamina: 0,
    Wallet: 0,
    Bank: 0,
    Uses: 0,
  }
  if (p) for (const k of Object.keys(role.value)) role.value[k] = p[k] ?? role.value[k]
  else if (a?.roles?.length) {
    const last = a.roles.at(-1)
    role.value.Zone = last.Zone
    suggestPosition(last.Zone)
  }
  modal.value = type
}
function suggestPosition(zone) {
  if (role.value.ID || !zone) return
  const taken = people.value
    .filter((p) => p.AccountID === role.value.AccountID && p.Zone === zone)
    .map((p) => p.Position)
  if (!taken.includes(role.value.Position)) return
  role.value.Position = Array.from({ length: 10 }, (_, i) => i + 1).find((i) => !taken.includes(i)) || 1
}
function close() {
  if (!busy.value && !readingPassword.value) {
    modal.value = ''
    error.value = ''
    text.value = ''
    role.value = {}
    account.value = {}
    showPassword.value = false
  }
}
async function file(e, log = false) {
  const file = e.target.files?.[0]
  e.target.value = ''
  if (!file) return
  try {
    if (!log && file.size > 65536) throw Error('文件最多 64 KB，请分批导入')
    const data = await file.slice(Math.max(0, file.size - 524288)).text()
    if (log) {
      const row = parseLog(data)
      if (role.value.ID && (role.value.Name !== row.Name || role.value.Zone !== row.Zone))
        throw Error('日志与当前角色不符，请核对区服和角色。')
      Object.assign(role.value, row)
      expanded.value = true
    } else text.value = data
    error.value = ''
  } catch (e) {
    error.value = e.message
  }
}
async function commit() {
  if (busy.value) return
  let ok = false
  if (modal.value === 'account')
    ok = await update(
      'gameAccount',
      {
        GameAccount: {
          ID: account.value.ID,
          Login: account.value.Login,
          Note: account.value.Note,
          Password: account.value.Password,
        },
      },
      '账号和密码已保存',
    )
  if (modal.value === 'role') ok = await update('profile', { Profile: role.value }, '角色已保存，可设置任务')
  if (modal.value === 'import') {
    if (
      !usable.value.length ||
      usable.value.length > 200 ||
      importRows.value.some((r) => r.reason.startsWith('格式'))
    )
      return
    ok = await update(
      'importAccounts',
      { Accounts: usable.value.map(({ Login, Password }) => ({ Login, Password })) },
      '已导入 ' + usable.value.length + ' 个游戏账号',
    )
  }
  if (ok) {
    search.value = ''
    filter.value = '全部'
    close()
  }
}
async function togglePassword() {
  if (readingPassword.value) return
  if (showPassword.value) {
    showPassword.value = false
    return
  }
  if (!account.value.Password && account.value.HasPassword) {
    readingPassword.value = true
    error.value = ''
    try {
      const result = await api('game-password', { ID: account.value.ID })
      account.value.Password = result.Password
    } catch (e) {
      error.value = e.message
      return
    } finally {
      readingPassword.value = false
    }
  }
  showPassword.value = true
}
onUnmounted(() => {
  text.value = ''
  account.value = {}
})
async function remove(a) {
  if (confirm('移除冒泡账号「' + a.Login + '」？只移除工作区记录。'))
    await update('removeAccount', { GameAccount: { ID: a.ID } }, '账号已移除')
}
async function removeRole(p) {
  if (confirm('确定移除角色「' + p.Name + '」和对应的计划设置？如只想解绑，请选“编辑”。'))
    await update('remove', { IDs: [p.ID] }, '角色已移除')
}
const locked = computed(() => !!account.value.ID && people.value.some((p) => p.AccountID === account.value.ID))
const headings = { account: '添加账号', import: '导入冒泡账号', role: '添加角色' }
defineExpose({ refresh: load })
</script>
<template>
  <div class="desk stack">
    <section class="card">
      <div class="desk-head">
        <div>
          <h2>
            冒泡账号 <span class="count">{{ accounts.length }}</span>
          </h2>
          <p>角色档案 {{ people.length }} / {{ s.me.Seats }}　·　一个账号可以关联多个区服和角色</p>
        </div>
        <div class="row">
          <button v-if="canImport" :disabled="busy || s.expired" @click="open('import')">
            <Upload />导入账号
          </button>
          <button class="primary" :disabled="busy || s.expired" @click="open('account')">
            <Plus />添加账号
          </button>
        </div>
      </div>
      <div class="desk-empty" v-if="state && !group.length">
        <div class="desk-crest"><ContactRound /></div>
        <h2>从第一个冒泡账号开始</h2>
        <p>添加或导入账号 → 关联区服和角色 → 设置任务</p>
        <button @click="open(canImport ? 'import' : 'account')" :disabled="s.expired" class="primary">
          <FileUp />{{ canImport ? '导入账号列表' : '填写游戏账号' }}
        </button>
      </div>
      <template v-else-if="state">
        <div class="desk-tools">
          <label class="find"
            ><Search /><input placeholder="搜索账号、备注、区服或角色" v-model="search"
          /></label>
          <select aria-label="账号筛选" v-model="filter">
            <option>全部</option>
            <option>待添加角色</option>
            <option>有计划</option>
          </select>
        </div>
        <div class="account-block" v-for="a in filtered" :key="a.ID">
          <div class="account-line">
            <span class="seal-avatar">{{ a.ID ? a.Login[0]?.toUpperCase() : '角' }}</span>
            <div class="grow">
              <b>{{ a.Login }}</b>
              <span v-if="a.ID" class="tag">{{ a.HasPassword ? '密码已保存' : '待补密码' }}</span>
              <p>
                {{
                  a.Note || (a.roles.length ? a.roles.length + ' 个关联角色' : '还没有角色，添加后即可安排任务')
                }}
              </p>
            </div>
            <template v-if="a.ID">
              <button v-if="!a.roles.length" @click="openPlayer('account-' + a.ID)">
                <PanelsTopLeft />小窗
              </button>
              <button
                @click="open('role', a)"
                :disabled="s.expired || full || busy"
                :title="full ? '角色档案已满' : '添加角色'"
              >
                <UserRoundPlus />添加角色
              </button>
              <button
                class="icon"
                :disabled="busy || s.expired"
                :title="'编辑账号 ' + a.Login"
                @click="open('account', a)"
              >
                <Pencil />
              </button>
              <button
                class="icon"
                :disabled="busy || !!a.roles.length || s.expired"
                :title="a.roles.length ? '请先解绑角色' : '移除账号 ' + a.Login"
                @click="remove(a)"
              >
                <Trash2 />
              </button>
            </template>
          </div>
          <div v-for="p in a.roles" :key="p.ID" class="role-line">
            <div class="grow">
              <b>{{ p.Name }}</b> <span class="tag">{{ p.Level }} 级</span>
              <p>{{ p.Zone || '未填区服' }} · 角色位 {{ p.Position }} {{ p.Job }}</p>
            </div>
            <span :class="['tag', { live: p.Run?.State === '进行中' }]">{{ p.Run?.State || '未开始' }}</span>
            <button class="link" @click="open('role', a, p)" :disabled="busy || s.expired">
              <component :is="a.ID ? Pencil : Link2" />{{ a.ID ? '编辑' : '关联账号' }}
            </button>
            <button @click="openPlayer(p.ID)"><PanelsTopLeft />小窗</button>
            <button class="primary" @click="emit('plan', p.ID)">
              {{ p.Run && p.Run.State !== '已完成' ? '查看计划' : '设置任务' }}<ChevronRight />
            </button>
            <button
              class="icon"
              :disabled="busy || !!(p.Run && p.Run.State !== '已完成')"
              :title="'移除角色 ' + p.Name"
              @click="removeRole(p)"
            >
              <Trash2 />
            </button>
          </div>
        </div>
        <p class="pad" v-if="!filtered.length">没有符合条件的账号或角色。</p>
      </template>
      <p v-else-if="!error" class="pad">正在读取账号…</p>
      <p class="pad problem" v-if="error && !modal">{{ error }} <button @click="load">刷新</button></p>
    </section>
    <p class="desk-note" v-if="full">角色档案额度已用完，仍可关联已有角色。</p>
    <p class="desk-note">
      未添加角色时，小窗先打开许昌离线演示。点左上角「离线演示」返回档案。已有角色可点「快捷键 →
      许昌实机版演示」。
    </p>

    <div class="overlay" v-if="modal" @keydown.esc="close">
      <form class="card dialog" role="dialog" aria-modal="true" @submit.prevent="commit">
        <div class="bar">
          <h2>
            {{
              modal === 'account' && account.ID
                ? '编辑账号'
                : modal === 'role' && role.ID
                  ? '编辑角色'
                  : headings[modal]
            }}
          </h2>
          <div class="grow" />
          <button type="button" class="icon" @click="close" aria-label="关闭"><X /></button>
        </div>
        <div class="pad fields" v-if="modal === 'account'">
          <label class="wide"
            >冒泡账号<input
              v-model.trim="account.Login"
              required
              maxlength="64"
              placeholder="输入冒泡社区账号名"
              :disabled="locked"
              autocomplete="off"
          /></label>
          <div class="wide password-field">
            <div class="password-caption"><label for="game-account-password">游戏密码</label></div>
            <div class="secret">
              <input
                id="game-account-password"
                v-model="account.Password"
                :type="showPassword ? 'text' : 'password'"
                :required="!account.HasPassword"
                maxlength="127"
                :placeholder="account.HasPassword ? '已保存，留空保留原密码' : '输入该冒泡账号的密码'"
                autocomplete="new-password"
                autocapitalize="off"
                spellcheck="false"
                :disabled="readingPassword"
              />
              <button
                type="button"
                class="icon"
                :aria-pressed="showPassword"
                :aria-label="showPassword ? '隐藏游戏密码' : '显示游戏密码'"
                :disabled="readingPassword"
                @mousedown.prevent
                @click="togglePassword"
              >
                <EyeOff v-if="showPassword" /><Eye v-else />
              </button>
            </div>
          </div>
          <label class="wide"
            >备注（选填）<input v-model.trim="account.Note" maxlength="80" placeholder="例如：主号、一区小号"
          /></label>
          <p class="wide">
            {{
              locked
                ? '解除角色关联后才能修改账号名。密码和备注可直接修改。'
                : '填写游戏原密码即可，无需另外设置密码规则。'
            }}
          </p>
        </div>
        <div class="pad" v-if="modal === 'import'">
          <label class="file-link"
            ><FileText />选择 TXT / CSV 文件<input type="file" accept=".txt,.csv" hidden @change="file($event)"
          /></label>
          <p>每行一个，格式为 账号---密码。每次最多 200 个，重复账号自动跳过。</p>
          <textarea
            v-model="text"
            aria-label="冒泡账号列表"
            required
            rows="6"
            placeholder="账号一---密码一&#10;账号二---密码二"
            maxlength="65536"
            spellcheck="false"
          />
          <p>可导入 {{ usable.length }} 个　·　重复或格式异常 {{ issues.length }} 个</p>
          <p class="problem" v-for="i in issues.slice(0, 4)" :key="i.line">
            第 {{ i.line }} 行 · {{ i.reason }}
          </p>
          <p class="problem" v-if="usable.length > 200">超过单次上限，请分批导入。</p>
        </div>
        <div class="pad fields" v-if="modal === 'role'">
          <label class="wide"
            >冒泡账号<select v-model="role.AccountID" @change="suggestPosition(role.Zone)">
              <option value="">暂不关联</option>
              <option v-for="a in accounts" :key="a.ID" :value="a.ID">{{ a.Login }}</option>
            </select></label
          >
          <label
            >区服<ZonePicker v-model="role.Zone" :people="people" required @choose="suggestPosition"
          /></label>
          <label
            >角色名称<input v-model.trim="role.Name" maxlength="48" required placeholder="游戏内角色名"
          /></label>
          <label
            >当前等级<input type="number" min="1" max="65535" v-model.number="role.Level" required
          /></label>
          <label
            >角色位<select v-model="role.Position">
              <option v-for="n in 10" :key="n" :value="n">第 {{ n }} 位</option>
            </select></label
          >
          <div class="wide row flexrow">
            <button type="button" class="link" @click="expanded = !expanded">
              {{ expanded ? '收起' : '填写' }}更多资料</button
            ><label class="file-link"
              ><FileText />从电脑版日志读取<input
                type="file"
                accept=".txt,.log"
                hidden
                @change="file($event, true)"
            /></label>
          </div>
          <template v-if="expanded">
            <label>职业<input v-model.trim="role.Job" maxlength="24" /></label>
            <label
              >地图编号<input type="number" min="0" max="65535" required v-model.number="role.Map"
            /></label>
            <label>体力<input type="number" min="0" required v-model.number="role.Stamina" /></label>
            <label>剩余铲子次数<input type="number" min="0" required v-model.number="role.Uses" /></label>
            <label>随身银两<input type="number" min="0" required v-model.number="role.Wallet" /></label>
            <label>钱庄余额<input type="number" min="0" required v-model.number="role.Bank" /></label>
          </template>
        </div>
        <p class="pad problem" v-if="error">{{ error }}</p>
        <div class="actions">
          <button type="button" @click="close">取消</button
          ><button
            class="primary"
            :disabled="
              busy ||
              readingPassword ||
              s.expired ||
              (modal === 'import' &&
                (!usable.length || usable.length > 200 || issues.some((x) => x.reason.startsWith('格式'))))
            "
          >
            {{ modal === 'role' ? '保存角色' : modal === 'import' ? '确认导入' : '保存账号' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>
