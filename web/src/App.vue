<script setup lang="ts">
import { ref, computed, onMounted, watch, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import {
  LayoutDashboard,
  Users,
  ContactRound,
  Network,
  Globe,
  Layers,
  Ticket,
  History,
  Settings,
  LogOut,
  UserCircle,
  ShieldCheck,
  ArrowRight,
  LockKeyhole,
  RefreshCw,
  Plus,
  Search,
  Download,
  ScrollText,
  ChevronRight,
  Cloud,
  KeyRound,
  BriefcaseBusiness,
  Database,
  Activity,
  X,
  WalletCards,
} from 'lucide-vue-next'
import { useCloud, roles, day, stamp, api, flagNames, warn, httpsAccess, adminPortal } from './cloud'
import Workspace from './Workspace.vue'
import GameAccounts from './GameAccounts.vue'
import TaskGuide from './TaskGuide.vue'
import { defineAsyncComponent } from 'vue'
import NetworkProxy from './NetworkProxy.vue'
import PasswordField from './PasswordField.vue'
const s = useCloud()
const PlayWindow = defineAsyncComponent(() => import('./PlayWindow.vue'))
const selectedRole = ref('')
const windowRole = location.hash.match(/^#play\/([A-Za-z0-9_-]{1,80})$/)?.[1]
const currentPanel = ref<any>(null)
function goToPage(page: string, id = '') {
  if (currentPanel.value?.mayLeave?.() === false) return
  if (id) selectedRole.value = id
  s.page = page
}
function refreshPanel() {
  if (currentPanel.value?.refresh) return currentPanel.value.refresh()
  return act(s.refresh)
}
const host = location.host,
  cardMode = ref(0)
const pages: any = {
  overview: ['管理概览', LayoutDashboard],
  members: ['用户管理', Users],
  agents: ['代理管理', Network],
  plans: ['套餐管理', Layers],
  cards: ['卡密管理', Ticket],
  profile: ['个人中心', UserCircle],
  accounts: ['账号管理', ContactRound],
  tasks: ['任务中控', BriefcaseBusiness],
  proxy: ['网络代理', Globe],
  logs: ['平台日志', History],
  system: ['系统管理', Settings],
}
const menu = computed(() =>
  s.admin
    ? [
        'overview',
        'members',
        'agents',
        'plans',
        'cards',
        'logs',
        'system',
        'accounts',
        'tasks',
        'proxy',
        'profile',
      ]
    : s.manage
      ? ['overview', 'members', 'logs', 'accounts', 'tasks', 'proxy', 'profile']
      : ['profile', 'accounts', 'tasks', 'proxy', 'logs'],
)
const login = ref({ Name: '', Password: '', Previous: '', Code: '', confirm: '' }),
  modal = ref(''),
  form = ref<any>({}),
  query = ref(''),
  filter = ref('全部'),
  part = ref(0),
  voucher = ref(''),
  issued = ref(''),
  backup = ref(''),
  pwd = ref({ Previous: '', Password: '', confirm: '' })
const busy = ref(false),
  err = ref(''),
  ready = ref(false)
const members = computed(() => s.data.Users.filter((x) => x.Role !== 'admin'))
const agents = computed(() => members.value.filter((x) => x.Role === 'agent'))
const agentName = (id: string) => agents.value.find((a) => a.ID === id)?.Name || '平台直属'
const off = (a: any) => a.Role !== 'admin' && new Date(a.Expires).getTime() <= Date.now()
const soon = (a: any) =>
  a.Role !== 'admin' && !off(a) && new Date(a.Expires).getTime() - Date.now() < 7 * 86400000
const state = (a: any) =>
  !a.Enabled ? '已禁用' : off(a) ? '已过期' : a.MustChange ? '待改密' : a.Online ? '在线' : '正常'
const title = computed(() => pages[s.page]?.[0] || '用户中心')
const current = computed(() => s.me as any)
const counts = computed(
  () =>
    [
      ['平台用户', members.value.length, Users, 'members', '不含超级管理员'],
      ['当前在线', members.value.filter((x) => x.Online).length, Activity, 'members', '近 90 秒有活动'],
      [
        '角色档案',
        s.data.Users.reduce((n, x) => n + x.Profiles, 0),
        ScrollText,
        'members',
        '共 ' + s.data.Users.reduce((n, x) => n + x.Running, 0) + ' 个计划进行中',
      ],
      ['临近到期', members.value.filter(soon).length, WalletCards, 'members', '未来 7 天内到期'],
    ] as any[],
)
const graph = computed(() =>
  Array.from({ length: 7 }, (_, i) => {
    const d = day(new Date(Date.now() - (6 - i) * 86400000).toISOString())
    return { day: d.slice(5), n: members.value.filter((x) => day(x.Created) === d).length }
  }),
)
const maxN = computed(() => Math.max(1, ...graph.value.map((x) => x.n)))
const rows = computed(() => {
  let r: any[] = []
  if (s.page === 'members' || s.page === 'agents')
    r = members.value.filter(
      (x) =>
        x.Role === (s.page === 'agents' ? 'agent' : 'user') &&
        (filter.value === '全部' || state(x) === filter.value || (filter.value === '即将到期' && soon(x))),
    )
  if (s.page === 'cards')
    r = s.data.Cards.filter((x) => filter.value === '全部' || cardState(x) === filter.value)
  if (s.page === 'logs') r = s.data.Events
  return r.filter((x) =>
    [x.Name, x.PlanName, x.Note, x.Suffix, x.Title, x.Batch, x.Action, x.Detail, x.Who, x.Actor]
      .join(' ')
      .toLowerCase()
      .includes(query.value.trim().toLowerCase()),
  )
})
const visible = computed(() => rows.value.slice(part.value * 12, part.value * 12 + 12))
const nav = (p: string) => {
  if (s.page !== p) goToPage(p)
}
watch(
  () => s.page,
  () => {
    query.value = ''
    filter.value = '全部'
    part.value = 0
    err.value = ''
    modal.value = ''
    window.scrollTo(0, 0)
    if (s.me && !s.me.MustChange && s.page !== 'workspace') s.refresh().catch(warn)
  },
)
watch([query, filter], () => (part.value = 0))
watch(
  () => s.me?.ID,
  (id) => {
    if (!id) {
      selectedRole.value = ''
      issued.value = ''
      modal.value = ''
      form.value = {}
      login.value = { Name: '', Password: '', Previous: '', Code: '', confirm: '' }
      pwd.value = { Previous: '', Password: '', confirm: '' }
      backup.value = ''
      voucher.value = ''
    }
  },
)
async function act(f: () => Promise<any>) {
  if (busy.value) return
  busy.value = true
  err.value = ''
  try {
    await f()
  } catch (e: any) {
    err.value = e.message || '连接失败'
    warn(e)
  } finally {
    busy.value = false
  }
}
function checkPassword(password: string, confirmation: string) {
  if (password.trim() !== password) throw Error('密码首尾不能有空格')
  if (Array.from(password).length < 8 || !/[A-Za-z]/.test(password) || !/[0-9]/.test(password))
    throw Error('密码至少 8 位，需包含英文字母和数字')
  if (password !== confirmation) throw Error('两次密码不一致')
}
function sign() {
  act(async () => {
    const v = login.value
    if (s.setup) checkPassword(v.Password, v.confirm)
    const a = await api(s.setup ? 'setup' : 'login', { Name: v.Name, Password: v.Password, Code: v.Code })
    login.value = { Name: '', Password: '', Previous: '', Code: '', confirm: '' }
    await s.accept(a)
  })
}
function change() {
  act(async () => {
    const x = pwd.value
    checkPassword(x.Password, x.confirm)
    await api('password', { Previous: x.Previous, Password: x.Password })
    s.end()
    ElMessage.success('密码已更新，请重新登录')
  })
}
function cardState(c: any) {
  return c.Revoked ? '已作废' : c.Used ? '已兑换' : '未使用'
}
function open(kind: string, a: any = {}) {
  cardMode.value = 0
  pwd.value = { Previous: '', Password: '', confirm: '' }
  err.value = ''
  issued.value = ''
  const p =
    s.data.Offers.find((x) => x.Enabled && x.ID === (kind === 'agent' ? 'pro' : 'basic')) ||
    s.data.Offers.find((x) => x.Enabled)
  if (kind === 'create' || kind === 'agent') {
    form.value = {
      Action: 'create',
      Name: '',
      Role: kind === 'agent' ? 'agent' : 'user',
      Parent: '',
      Plan: p?.ID || '',
      Note: '',
      Days: kind === 'agent' ? 365 : p?.Days,
      Seats: p?.Seats,
      Slots: p?.Slots,
      Features: p?.Features,
    }
  } else if (kind === 'edit') {
    form.value = {
      Action: kind,
      ID: a.ID,
      Name: a.Name,
      Parent: a.Parent,
      Role: a.Role,
      Plan: a.Plan,
      Note: a.Note,
      Seats: a.Seats,
      Slots: a.Slots,
      Features: a.Features,
      Until: day(a.Expires),
    }
  } else if (kind === 'plan') {
    form.value = { ...{ ID: '', Title: '', Days: 30, Seats: 5, Slots: 3, Features: 511, Enabled: true }, ...a }
  } else if (kind === 'issue') {
    form.value = { Action: 'issue', Plan: p?.ID || '', Days: p?.Days || 30, Bonus: 0, Count: 1 }
  } else if (kind === 'renew') {
    form.value = { Action: 'renew', ID: a.ID, Name: a.Name, Days: 30 }
  } else form.value = {}
  if (kind === 'more') form.value = a
  modal.value = kind
}
function fill() {
  const p = s.data.Offers.find((x) => x.ID === form.value.Plan)
  if (!p) return
  if (modal.value !== 'issue')
    Object.assign(form.value, { Seats: p.Seats, Slots: p.Slots, Features: p.Features })
  if (modal.value !== 'edit') form.value.Days = p.Days
}
function send(data: any, ask = '') {
  if (ask && !confirm(ask)) return
  act(async () => {
    const res = await api('manage', data)
    if (res.Issued || res.Codes) {
      issued.value = res.Issued
        ? res.Issued.map((x: any) => x.Name + '\t' + x.Initial).join('\n')
        : res.Codes.join('\n')
      modal.value = res.Issued ? 'issued' : 'codes'
    } else {
      modal.value = ''
      ElMessage.success('已更新')
    }
    await s.refresh()
  })
}
function submit() {
  const x = { ...form.value }
  if (x.Action === 'create') {
    x.Names = x.Name.split(/[\n,，]+/)
      .map((v: string) => v.trim())
      .filter(Boolean)
    x.Name = ''
  }
  send(modal.value === 'plan' ? { Action: 'plan', Offer: x } : x)
}
function close() {
  if (issued.value && !confirm('完整内容只展示这一次。确认已经保存并关闭？')) return
  modal.value = ''
  issued.value = ''
  form.value = {}
  err.value = ''
}
function saveText() {
  const u = URL.createObjectURL(new Blob(['\ufeff', issued.value], { type: 'text/plain;charset=utf-8' }))
  const a = document.createElement('a')
  a.href = u
  a.download = modal.value === 'codes' ? '新卡密.txt' : '新用户临时密码.txt'
  a.click()
  setTimeout(() => URL.revokeObjectURL(u), 3000)
}
function redeem() {
  if (!voucher.value.trim()) return
  act(async () => {
    await api('redeem', { Code: voucher.value })
    voucher.value = ''
    await s.refresh()
    ElMessage.success('兑换成功，已更新授权')
  })
}
function doBackup() {
  act(async () => {
    backup.value = (await api('backup', {})).File
    ElMessage.success('已在服务器上创建加密备份')
    await s.refresh()
  })
}
const logoutEvent = () => s.end()
onMounted(async () => {
  window.addEventListener('signed-out', logoutEvent)
  await s.init()
  ready.value = true
})
onUnmounted(() => window.removeEventListener('signed-out', logoutEvent))
const captions: any = {
  create: '开通普通用户',
  agent: '开通代理商',
  edit: '编辑授权',
  renew: '调整有效期',
  plan: '套餐设置',
  issue: '生成卡密',
  issued: '新用户与临时密码',
  codes: '本批卡密',
  change: '修改登录密码',
}
const indicators = computed(() => [
  ['CPU 使用率', s.stats.CPU],
  ['内存使用率', s.stats.Memory],
  ['磁盘使用率', s.stats.Disk ? (1 - s.stats.Free / s.stats.Disk) * 100 : 0],
])
captions.more = '管理账号'
</script>
<template>
  <div class="center" v-if="!ready">正在连接云端…</div>
  <div v-else-if="!s.me || s.me.MustChange" class="access" :class="{ 'admin-access': adminPortal }">
    <section class="cover">
      <div class="brand">
        <span class="seal">幻</span>
        <div>幻三助手<small>HUANSAN CLOUD</small></div>
      </div>
      <picture class="story-art" aria-hidden="true">
        <source media="(max-width: 790px)" srcset="/jiangling.webp" />
        <img src="/chibi.webp" alt="" fetchpriority="high" />
      </picture>
      <div class="covertext">
        <span class="kicker">{{ adminPortal ? '平台管理' : '个人工作区' }}</span>
        <h1>幻三云端工作台<span class="chapter-seal" aria-hidden="true">赤壁</span></h1>
        <p>滚滚长江东逝水，浪花淘尽英雄。</p>
      </div>
    </section>
    <section class="accessform">
      <div class="signin">
        <div class="mark">
          <ShieldCheck />
          {{ s.setup ? '初始化工作区' : s.me ? '账号安全' : adminPortal ? '管理后台' : '用户登录' }}
        </div>
        <h1>
          {{ s.setup ? '开通超级管理员' : s.me ? '设置你的新密码' : adminPortal ? '管理员登录' : '欢迎回来' }}
        </h1>
        <p>
          {{
            s.setup
              ? '只需开通一次。使用本机单独保存的开通码创建管理员。'
              : s.me
                ? '首次登录或密码重置后，需先替换临时密码。'
                : adminPortal
                  ? '仅限超级管理员使用。'
                  : '使用管理员为你开通的平台账号登录。'
          }}
        </p>
        <form v-if="!s.me" @submit.prevent="sign" class="loginfields">
          <label v-if="s.setup"
            >一次性开通码<input
              type="password"
              v-model.trim="login.Code"
              autocomplete="off"
              placeholder="查看本机的首次开通文件"
              required
          /></label>
          <label
            >{{ adminPortal ? '管理员用户名' : '用户名'
            }}<input
              v-model.trim="login.Name"
              autocomplete="username"
              placeholder="3–32 位英文、数字或 . _ -"
              required
              minlength="3"
              maxlength="32"
          /></label>
          <PasswordField
            v-model="login.Password"
            label="登录密码"
            :new-password="s.setup"
            :placeholder="s.setup ? '请设置登录密码' : adminPortal ? '请输入管理员密码' : '请输入平台密码'"
          />
          <PasswordField
            v-if="s.setup"
            v-model="login.confirm"
            label="确认密码"
            confirm
            placeholder="再次输入登录密码"
          />
          <p v-if="err" class="problem">{{ err }}</p>
          <button class="primary submit" :disabled="busy">
            {{ busy ? '请稍候…' : s.setup ? '创建管理员并进入' : adminPortal ? '进入管理后台' : '登录工作台'
            }}<ArrowRight />
          </button>
        </form>
        <form v-else @submit.prevent="change" class="loginfields">
          <PasswordField v-model="pwd.Previous" label="临时密码" placeholder="请输入临时密码" />
          <PasswordField v-model="pwd.Password" label="新密码" new-password placeholder="请输入新密码" />
          <PasswordField v-model="pwd.confirm" label="确认新密码" confirm placeholder="再次输入新密码" />
          <p v-if="err" class="problem">{{ err }}</p>
          <button class="primary submit" :disabled="busy">保存并重新登录</button
          ><button type="button" @click="s.logout()">退出</button>
        </form>
        <div class="private"><LockKeyhole />仅用于平台登录，请勿输入游戏密码</div>
      </div>
    </section>
  </div>
  <PlayWindow v-else-if="windowRole" :key="current.ID" :role-id="windowRole" />
  <Workspace
    v-else-if="s.page === 'workspace'"
    :member="current"
    :role-id="selectedRole"
    @home="(id: string) => goToPage('tasks', id)"
    @accounts="nav('accounts')"
    @proxy="nav('proxy')"
    @exit="s.end()"
  />
  <div v-else class="shell platform">
    <aside>
      <div class="brand">
        <span class="seal">幻</span>
        <div>幻三助手<small>HUANSAN CLOUD</small></div>
      </div>
      <nav>
        <button v-for="k in menu" :class="{ on: s.page === k }" @click="nav(k)" :key="k">
          <component :is="pages[k][1]" /><span>{{ pages[k][0] }}</span>
        </button>
      </nav>
      <div class="asidefoot">
        <div class="server">
          <Cloud />
          <div>
            <b>Windows 云端</b
            ><small><i :class="{ bad: !s.connected }"></i>{{ s.connected ? '实时连接' : '正在连接' }}</small>
          </div>
        </div>
        <div class="ver">Go · Vue 3 <span>v0.4.4</span></div>
      </div>
    </aside>
    <main>
      <header>
        <h1>{{ title }}</h1>
        <div class="grow"></div>
        <button v-if="s.page !== 'proxy'" class="icon" title="刷新" @click="refreshPanel">
          <RefreshCw /></button
        ><button class="link" @click="nav('profile')">
          <span class="avatar">{{ current.Name[0].toUpperCase() }}</span
          >{{ current.Name }}</button
        ><span class="tag">{{ roles[current.Role] }}</span
        ><button class="icon" @click="s.logout()" title="退出登录"><LogOut /></button>
      </header>
      <div class="wrap stack">
        <div class="noticebar" v-if="s.expired">授权已到期。仍可查看档案和记录，续期后可继续计划。</div>
        <div class="noticebar" v-if="current.Role === 'agent' && !s.data.Agents">
          代理管理已关闭，个人工作区仍可使用。
        </div>
        <NetworkProxy v-if="s.page === 'proxy'" :key="current.ID" :expired="s.expired" />
        <GameAccounts
          v-if="s.page === 'accounts'"
          ref="currentPanel"
          :key="current.ID"
          @plan="(id) => goToPage('tasks', id)"
        />
        <TaskGuide
          v-if="s.page === 'tasks'"
          ref="currentPanel"
          :key="current.ID"
          :role-id="selectedRole"
          @selected="(id) => (selectedRole = id)"
          @accounts="nav('accounts')"
          @advanced="(id) => goToPage('workspace', id)"
        />
        <template v-if="s.page === 'overview'">
          <div class="overviewTitle landscape-head">
            <div>
              <h2>{{ s.admin ? '平台概况' : '直属用户概况' }}</h2>
              <p>今日新增 {{ graph[6].n }} 人　·　北京时间 {{ stamp(s.data.Now) }}</p>
            </div>
            <button class="primary" @click="open('create')"><Plus />开通用户</button>
          </div>
          <div class="numbers">
            <div class="card measure" v-for="[k, v, I, z, tip] in counts">
              <div class="row">
                <span>{{ k }}</span>
                <div class="grow"></div>
                <component :is="I" />
              </div>
              <strong>{{ v }}</strong>
              <p>{{ tip }}</p>
            </div>
          </div>
          <div class="dashboard">
            <section class="card">
              <div class="bar"><h2>近 7 天新增用户</h2></div>
              <div class="bars">
                <div v-for="b in graph">
                  <b>{{ b.n }}</b
                  ><span :style="{ height: (b.n * 118) / maxN + 3 + 'px' }"></span><small>{{ b.day }}</small>
                </div>
              </div>
            </section>
            <section v-if="s.admin" class="card">
              <div class="bar">
                <h2>服务器状态</h2>
                <div class="grow"></div>
                <span class="tag live">已运行 {{ Math.floor((s.stats.Uptime || 0) / 60) }} 分钟</span>
              </div>
              <div class="pad gauges">
                <div v-for="[name, val] in indicators">
                  <div class="row">
                    <span>{{ name }}</span>
                    <div class="grow"></div>
                    <b>{{ Math.round(val || 0) }}%</b>
                  </div>
                  <div class="track"><div :style="{ width: (val || 0) + '%' }"></div></div>
                </div>
              </div>
            </section>
            <section class="card" v-else>
              <div class="bar"><h2>代理授权上限</h2></div>
              <div class="pad guide">
                <p>
                  每个直属用户最多 {{ current.Seats }} 个角色、{{ current.Slots }} 个进行中计划。授权期限截至
                  {{ day(current.Expires) }}。
                </p>
              </div>
            </section>
          </div>
          <div class="dashboard">
            <section class="card">
              <div class="bar">
                <h2>最近登录</h2>
                <div class="grow"></div>
                <button class="link" @click="nav('logs')">查看日志 <ChevronRight /></button>
              </div>
              <div
                v-for="v in s.data.Users.filter((x) => x.Login)
                  .sort((a, b) => b.Login.localeCompare(a.Login))
                  .slice(0, 6)"
                class="listrow"
              >
                <span class="avatar">{{ v.Name[0].toUpperCase() }}</span
                ><b>{{ v.Name }}</b
                ><span class="grow"></span><span class="muted">{{ stamp(v.Login) }}</span>
              </div>
            </section>
            <section class="card">
              <div class="bar"><h2>七天内到期</h2></div>
              <div v-for="v in members.filter(soon).slice(0, 6)" class="listrow">
                <b>{{ v.Name }}</b
                ><span class="grow"></span>{{ day(v.Expires)
                }}<button class="link" @click="open('renew', v)">续期</button>
              </div>
              <p class="center" v-if="!members.some(soon)">暂无即将到期的账号</p>
            </section>
          </div>
        </template>

        <template v-if="['members', 'agents', 'cards', 'logs'].includes(s.page)">
          <section v-if="s.page === 'agents'" class="card pad row flexrow">
            <Network />
            <div class="grow">
              <h2>代理管理 {{ s.data.Agents ? '已开启' : '已关闭' }}</h2>
              <p>代理只能管理直属普通用户。关闭后保留个人工作区和下属用户的数据。</p>
            </div>
            <button
              @click="
                send(
                  { Action: 'toggleAgents', Enabled: !s.data.Agents },
                  s.data.Agents ? '确定暂停全部代理的管理权限？' : '确定开放代理管理？',
                )
              "
            >
              {{ s.data.Agents ? '关闭代理功能' : '开启代理功能' }}
            </button>
          </section>
          <section class="card">
            <div class="bar tools">
              <div class="searchField">
                <Search /><input
                  v-model="query"
                  :placeholder="
                    s.page === 'logs'
                      ? '搜索账号、操作或说明'
                      : s.page === 'cards'
                        ? '搜索卡尾、批次或使用人'
                        : '搜索用户名、备注或套餐'
                  "
                />
              </div>
              <select v-if="s.page !== 'logs'" v-model="filter" aria-label="状态筛选">
                <option
                  v-for="o in s.page === 'cards'
                    ? ['全部', '未使用', '已兑换', '已作废']
                    : ['全部', '在线', '正常', '待改密', '即将到期', '已过期', '已禁用']"
                  :value="o"
                >
                  {{ o === '全部' ? '全部状态' : o }}
                </option>
              </select>
              <span class="grow"></span>
              <button v-if="s.page === 'members'" class="primary" @click="open('create')">
                <Plus />开通用户
              </button>
              <button
                v-if="s.page === 'agents'"
                class="primary"
                :disabled="!s.data.Agents"
                @click="open('agent')"
              >
                <Plus />新增代理
              </button>
              <button v-if="s.page === 'cards'" class="primary" @click="open('issue')"><Plus />生成卡密</button>
              <p v-if="s.page === 'logs'">最近 300 条记录 · 北京时间</p>
            </div>
            <div class="tablebox">
              <table v-if="['members', 'agents'].includes(s.page)">
                <thead>
                  <tr>
                    <th>用户名</th>
                    <th>状态</th>
                    <th>套餐 / 有效期至</th>
                    <th>角色 / 计划用量</th>
                    <th v-if="s.admin && s.page === 'members'">所属代理</th>
                    <th>最近登录</th>
                    <th>操作</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="a in visible" :key="a.ID">
                    <td>
                      <b>{{ a.Name }}</b
                      ><small class="sub" :title="a.Note">{{ a.Note || roles[a.Role] }}</small>
                    </td>
                    <td>
                      <span class="tag" :class="{ live: a.Enabled && !off(a), danger: !a.Enabled || off(a) }">{{
                        state(a)
                      }}</span>
                    </td>
                    <td>
                      {{ a.PlanName
                      }}<small class="sub" :class="{ problem: off(a) || soon(a) }">{{
                        stamp(a.Expires)
                      }}</small>
                    </td>
                    <td>
                      {{ a.Profiles }} / {{ a.Seats }} 角色<small class="sub"
                        >{{ a.Running }} / {{ a.Slots }} 计划</small
                      >
                    </td>
                    <td v-if="s.admin && s.page === 'members'">{{ agentName(a.Parent) }}</td>
                    <td>{{ stamp(a.Login) }}</td>
                    <td>
                      <div class="row ops">
                        <button class="link" @click="open('edit', a)">编辑</button
                        ><button class="link" @click="open('renew', a)">续期</button
                        ><button class="link" @click="open('more', a)">更多</button>
                      </div>
                    </td>
                  </tr>
                </tbody>
              </table>
              <table v-else-if="s.page === 'cards'">
                <thead>
                  <tr>
                    <th>卡密尾号 / 批次</th>
                    <th>内容</th>
                    <th>状态</th>
                    <th>生成时间</th>
                    <th>兑换人</th>
                    <th>兑换时间</th>
                    <th>操作</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="a in visible" :key="a.ID">
                    <td>
                      <b>•••• {{ a.Suffix }}</b
                      ><small class="sub">{{ a.Batch }}</small>
                    </td>
                    <td>{{ a.Title }} · {{ a.Bonus ? '增加 ' + a.Bonus + ' 个角色' : a.Days + ' 天' }}</td>
                    <td>
                      <span class="tag" :class="{ live: !a.Used && !a.Revoked }">{{ cardState(a) }}</span>
                    </td>
                    <td>{{ stamp(a.Issued) }}</td>
                    <td>{{ a.Who || '—' }}</td>
                    <td>{{ stamp(a.Used) }}</td>
                    <td>
                      <button
                        class="link"
                        :disabled="!!a.Used || a.Revoked"
                        @click="
                          send(
                            { Action: 'void', ID: a.ID },
                            '作废尾号 ' + a.Suffix + ' 的卡密？作废后无法兑换。',
                          )
                        "
                      >
                        作废
                      </button>
                    </td>
                  </tr>
                </tbody>
              </table>
              <table v-else>
                <thead>
                  <tr>
                    <th>时间</th>
                    <th>操作人</th>
                    <th>涉及用户</th>
                    <th>操作</th>
                    <th>说明</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="a in visible">
                    <td>{{ stamp(a.At) }}</td>
                    <td>{{ a.Actor }}</td>
                    <td>{{ a.Who || '—' }}</td>
                    <td>{{ a.Action }}</td>
                    <td class="detail">{{ a.Detail || '—' }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
            <div class="center" v-if="!visible.length">
              {{
                query || filter !== '全部'
                  ? '没有符合条件的记录'
                  : s.page === 'members'
                    ? '尚未开户，点击右上角开通用户'
                    : s.page === 'cards'
                      ? '尚未生成卡密'
                      : '暂无记录'
              }}
            </div>
            <div class="actions">
              <small>{{ s.page === 'cards' ? '最近 2000 张中，' : '' }}共 {{ rows.length }} 条</small
              ><span class="grow"></span><button :disabled="!part" @click="part--">上一页</button
              >{{ part + 1 }} / {{ Math.max(1, Math.ceil(rows.length / 12))
              }}<button :disabled="(part + 1) * 12 >= rows.length" @click="part++">下一页</button>
            </div>
          </section>
        </template>
        <template v-if="s.page === 'plans'">
          <div class="overviewTitle">
            <p>套餐作为开户模板使用。修改额度或功能后，已开户的用户保留原授权，已发行的卡仍按原内容兑换。</p>
            <button class="primary" @click="open('plan')"><Plus />新增套餐</button>
          </div>
          <div class="offers">
            <section v-for="a in s.data.Offers" class="card">
              <div class="bar">
                <h2>{{ a.Title }}</h2>
                <span class="grow"></span
                ><span class="tag" :class="{ live: a.Enabled }">{{ a.Enabled ? '启用中' : '停用' }}</span>
              </div>
              <div class="pad">
                <div class="row offerstat">
                  <b>{{ a.Days }} 天</b><span>{{ a.Seats }} 角色</span><span>{{ a.Slots }} 计划</span>
                </div>
                <div class="chips">
                  <span class="tag" v-for="f in flagNames.filter((_, i) => a.Features & (1 << i))">{{
                    f
                  }}</span>
                </div>
              </div>
              <div class="actions">
                <button class="link" @click="open('plan', a)">编辑套餐 <ChevronRight /></button>
              </div>
            </section>
          </div>
        </template>
        <template v-if="s.page === 'profile'">
          <section class="card">
            <div class="bar">
              <span class="avatar">{{ current.Name[0].toUpperCase() }}</span>
              <h2>{{ current.Name }}</h2>
              <span class="tag">{{ roles[current.Role] }}</span>
              <div class="grow"></div>
              <button class="link" @click="open('change')"><KeyRound />修改密码</button>
            </div>
            <div class="pad">
              <div class="profilegrid">
                <div>
                  <small>授权套餐</small><b>{{ s.admin ? '管理员权限' : current.PlanName }}</b>
                </div>
                <div>
                  <small>授权截止</small><b>{{ s.admin ? '长期有效' : stamp(current.Expires) }}</b>
                </div>
                <div>
                  <small>角色档案</small><b>{{ current.Profiles }} / {{ current.Seats }}</b>
                </div>
                <div>
                  <small>进行中计划</small><b>{{ current.Running }} / {{ current.Slots }}</b>
                </div>
              </div>
              <div class="chips">
                <span class="tag live" v-for="f in flagNames.filter((_, i) => current.Features & (1 << i))">{{
                  f
                }}</span>
              </div>
              <div class="row flexrow">
                <p class="grow">
                  {{
                    current.Profiles
                      ? '选择角色，搭配任务并确认进度。'
                      : '先导入冒泡账号并添加角色，再到任务中控选择任务。'
                  }}
                </p>
                <button :class="{ primary: !current.Profiles }" @click="nav('accounts')">
                  <ContactRound />账号管理
                </button>
                <button :class="{ primary: current.Profiles }" @click="nav('tasks')">
                  任务中控 <ArrowRight />
                </button>
              </div>
            </div>
          </section>
          <section class="card" v-if="current.Role === 'user'">
            <div class="bar">
              <Ticket />
              <h2>兑换卡密</h2>
            </div>
            <div class="pad">
              <form class="row redeem" @submit.prevent="redeem">
                <input
                  v-model.trim="voucher"
                  type="password"
                  autocomplete="off"
                  placeholder="输入 HS- 开头的卡密"
                  required
                /><button class="primary" :disabled="busy">立即兑换</button>
              </form>
              <p>有效期内只能续同一套餐，到期后可用新套餐重新开通。角色增额卡仅增加角色额度。</p>
            </div>
            <div class="listrow" v-for="c in s.data.Cards">
              <b>{{ c.Title }}</b
              ><span>尾号 {{ c.Suffix }}</span
              ><span class="grow"></span><small>{{ stamp(c.Used) }}</small>
            </div>
          </section>
        </template>
        <template v-if="s.page === 'system'">
          <section class="card">
            <div class="bar">
              <ShieldCheck />
              <h2>平台设置</h2>
            </div>
            <div class="listrow">
              <div class="grow">
                <b>代理管理</b>
                <p>启用后可创建代理商并分配直属用户。</p>
              </div>
              <span class="tag" :class="{ live: s.data.Agents }">{{ s.data.Agents ? '已启用' : '已关闭' }}</span
              ><button @click="nav('agents')">管理</button>
            </div>
            <div class="listrow">
              <div class="grow">
                <b>账号开通方式</b>
                <p>由管理员或获得授权的代理商开户，首次登录必须修改临时密码。</p>
              </div>
              <span class="tag">不开放注册</span>
            </div>
            <div class="listrow">
              <div class="grow">
                <b>访问方式</b>
                <p>当前浏览器连接到 {{ host }}。</p>
              </div>
              <span class="tag live">{{ httpsAccess ? 'HTTPS 加密' : '本机回环' }}</span>
            </div>
          </section>
          <section class="card">
            <div class="bar">
              <Database />
              <h2>数据库备份</h2>
            </div>
            <div class="pad">
              <div class="row flexrow">
                <div class="grow">
                  <b>PostgreSQL · 加密快照</b>
                  <p>
                    保存到服务器 private\backups。包含用户、授权、卡密记录、角色和计划，恢复时需单独保管的
                    backup.key。
                  </p>
                </div>
                <button class="primary" @click="doBackup" :disabled="busy">立即备份</button>
              </div>
              <p class="saved" v-if="backup">本次文件　{{ backup }}</p>
            </div>
          </section>
        </template>
      </div>
    </main>
    <div v-if="modal" class="overlay">
      <section role="dialog" aria-modal="true" class="card dialog" :aria-label="captions[modal]">
        <div class="bar">
          <h2>{{ captions[modal] }}</h2>
          <b v-if="['edit', 'renew', 'more'].includes(modal)">{{ form.Name }}</b>
          <div class="grow"></div>
          <button type="button" class="icon" :disabled="busy" @click="close" aria-label="关闭"><X /></button>
        </div>
        <template v-if="['issued', 'codes'].includes(modal)">
          <div class="pad">
            <p>
              {{
                modal === 'codes'
                  ? '每行一张卡密。完整卡密仅在此显示一次，请安全保管。'
                  : '每行依次为用户名、临时密码。请单独交给对应用户，首次登录需更改密码。'
              }}
            </p>
            <textarea
              rows="6"
              readonly
              spellcheck="false"
              :value="issued"
              @focus="($event.target as HTMLTextAreaElement).select()"
            ></textarea>
          </div>
          <div class="actions">
            <button @click="saveText"><Download />保存为文本</button
            ><button class="primary" @click="close">已保存</button>
          </div>
        </template>
        <div v-else-if="modal === 'more'" class="pad stack">
          <button @click="send({ Action: 'reset', ID: form.ID }, '要重置密码并将此用户下线吗？')">
            重置密码
          </button>
          <button @click="send({ Action: 'kick', ID: form.ID }, '要结束此用户的所有登录吗？')">强制下线</button>
          <button
            @click="
              send(
                { Action: 'enable', ID: form.ID, Enabled: !form.Enabled },
                form.Enabled ? '要禁用并下线此用户吗？' : '要重新启用此用户吗？',
              )
            "
          >
            {{ form.Enabled ? '禁用账号' : '启用账号' }}
          </button>
          <button
            v-if="s.admin"
            class="problem"
            @click="
              send(
                { Action: 'archive', ID: form.ID },
                '归档后用户将无法登录，仍保留档案且用户名不能再用。确认归档？',
              )
            "
          >
            归档用户
          </button>
        </div>
        <form v-else @submit.prevent="modal === 'change' ? change() : submit()">
          <div class="pad fields">
            <template v-if="modal === 'change'">
              <PasswordField
                class="wide"
                v-model="pwd.Previous"
                label="当前密码"
                placeholder="请输入当前密码"
              />
              <PasswordField
                class="wide"
                v-model="pwd.Password"
                label="新密码"
                new-password
                placeholder="请输入新密码"
              />
              <PasswordField
                class="wide"
                v-model="pwd.confirm"
                label="确认新密码"
                confirm
                placeholder="再次输入新密码"
              />
            </template>
            <template v-if="modal === 'issue'">
              <label
                >类型<select v-model.number="cardMode" @change="form.Bonus = cardMode === 1 ? 1 : 0">
                  <option :value="0">套餐续期卡</option>
                  <option :value="1">角色增额卡</option>
                </select></label
              >
              <label
                >生成张数<input type="number" v-model.number="form.Count" min="1" max="100" required
              /></label>
              <label v-if="cardMode" class="wide"
                >每张增加角色数量<input type="number" v-model.number="form.Bonus" min="1" max="200" required
              /></label>
            </template>
            <label v-if="['create', 'agent'].includes(modal)" class="wide"
              >用户名（每行一人，最多 30 人）<textarea
                v-model="form.Name"
                required
                rows="2"
                placeholder="3–32 位英文、数字或 . _ -"
              ></textarea>
            </label>
            <label v-if="modal === 'plan'"
              >套餐名称<input v-model.trim="form.Title" maxlength="32" required
            /></label>
            <label v-if="['create', 'agent', 'edit'].includes(modal) || (modal === 'issue' && !cardMode)"
              >套餐<select v-model="form.Plan" required @change="fill">
                <option disabled value="">选择启用中的套餐</option>
                <option v-for="p in s.data.Offers.filter((x) => x.Enabled)" :value="p.ID">{{ p.Title }}</option>
              </select></label
            >
            <label v-if="modal === 'edit'"
              >到期日（改期后生效至当天结束）<input v-model="form.Until" type="date" required
            /></label>
            <label
              v-else-if="modal !== 'change' && !(modal === 'issue' && cardMode)"
              :class="{ wide: modal === 'renew' }"
              >{{ modal === 'renew' ? '调整天数，正数增加，负数扣减' : '有效天数'
              }}<input
                v-model.number="form.Days"
                type="number"
                :min="modal === 'renew' ? -3650 : 1"
                max="3650"
                required
            /></label>
            <template v-if="['create', 'agent', 'edit', 'plan'].includes(modal)">
              <label
                >角色档案上限<input type="number" v-model.number="form.Seats" min="1" max="200" required
              /></label>
              <label
                >同时进行的计划上限<input
                  type="number"
                  v-model.number="form.Slots"
                  min="1"
                  :max="form.Seats"
                  required
              /></label>
              <div class="wide checks">
                <label v-for="(v, i) in flagNames"
                  ><input
                    type="checkbox"
                    :checked="!!(form.Features & (1 << i))"
                    :disabled="!s.admin && !(current.Features & (1 << i))"
                    @change="form.Features ^= 1 << i"
                  />{{ v }}</label
                >
              </div>
              <label v-if="s.admin && form.Role === 'user' && (s.data.Agents || form.Parent)"
                >所属代理<select v-model="form.Parent">
                  <option value="">平台直属</option>
                  <option v-for="a in agents" :value="a.ID" :disabled="!a.Enabled || off(a)">
                    {{ a.Name }}
                  </option>
                </select></label
              >
              <label
                v-if="modal !== 'plan'"
                :class="{ wide: form.Role !== 'user' || !s.admin || !s.data.Agents }"
                >备注<input maxlength="160" v-model="form.Note"
              /></label>
              <div v-else class="wide checks">
                <label><input type="checkbox" v-model="form.Enabled" />启用套餐</label>
              </div>
            </template>
            <p class="wide problem" v-if="err">{{ err }}</p>
          </div>
          <div class="actions">
            <button type="button" @click="close" :disabled="busy">取消</button
            ><button class="primary" :disabled="busy">
              {{
                busy
                  ? '提交中…'
                  : ['create', 'agent'].includes(modal)
                    ? '确认开户'
                    : modal === 'issue'
                      ? '确认生成'
                      : '保存'
              }}
            </button>
          </div>
        </form>
      </section>
    </div>
  </div>
</template>
