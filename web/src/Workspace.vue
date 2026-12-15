<script setup>
const props = defineProps({ member: Object, roleId: String })
const emit = defineEmits(['home', 'exit', 'proxy', 'accounts'])
function toAccounts() {
  if (confirmDiscard()) {
    old.value = JSON.stringify(cfg.value)
    emit('accounts')
  }
}
function toProxy() {
  if (confirmDiscard()) {
    old.value = JSON.stringify(cfg.value)
    emit('proxy')
  }
}
function granted(i) {
  return !!(props.member.Features & (1 << i))
}
function back() {
  if (confirmDiscard()) {
    old.value = JSON.stringify(cfg.value)
    emit('home', active.value)
  }
}
import Strategy from './Strategy.vue'
import ZonePicker from './ZonePicker.vue'
import { notifyWorkspace } from './desk'
import { api as cloudRequest } from './cloud'
import { parseLog } from './legacy.js'
async function importLog(e) {
  const file = e.target.files?.[0]
  if (!file) return
  try {
    const record = parseLog(await file.slice(Math.max(0, file.size - 524288)).text())
    if (form.value.ID && (record.Name !== form.value.Name || record.Zone !== form.value.Zone))
      throw Error('日志角色与当前档案不一致，请检查。')
    Object.assign(form.value, record)
    error.value = ''
    toast('已读取最后一条有效记录，请核对后保存')
  } catch (ex) {
    fail(ex)
  } finally {
    e.target.value = ''
  }
}
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import {
  PanelsTopLeft,
  Compass,
  Swords,
  History,
  BookOpen,
  ShieldCheck,
  RefreshCw,
  Plus,
  Upload,
  UserRound,
  Users,
  Pencil,
  Trash2,
  MapPin,
  Pickaxe,
  Footprints,
  Mail,
  Waypoints,
  TrendingUp,
  ChevronRight,
  ChevronLeft,
  X,
  Check,
  Play,
  Pause,
  Square,
  Download,
  RotateCcw,
  Search,
  CircleHelp,
  ClipboardList,
  Layers,
  ChevronDown,
  Cloud,
  Globe,
  Save,
  ListChecks,
  CheckCircle2,
  ScrollText,
  ArrowRight,
  Flag,
  Landmark,
} from 'lucide-vue-next'
const nav = [
  ['高级设置', PanelsTopLeft],
  ['路线图鉴', Compass],
  ['战斗策略', Swords],
  ['操作记录', History],
  ['使用说明', BookOpen],
]
const kinds = ['挤区', '自动升级', '跑环', '挖宝', '刷怪', '移动地图', '邮寄']
const icons = [Waypoints, TrendingUp, Footprints, Pickaxe, Swords, MapPin, Mail]
const labels = {
  Talk: '对话',
  Move: '移动',
  Fight: '战斗',
  Gate: '等级',
  Equip: '装备',
  Stamina: '体力',
  Restore: '恢复',
}
const tabs = ['升级路线', '地图目录', '刷怪路线', '跑环关键词', '答题资料']
const slots = ['主将', '副将一', '副将二', '副将三']
const clone = (v) => JSON.parse(JSON.stringify(v))
const initial = () => ({
  AccountID: '',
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
})
const ws = ref(null),
  book = ref({ Maps: [], Steps: [], Grind: [], Rings: [], Quiz: [] }),
  page = ref(0),
  task = ref(1),
  status = ref(false),
  busy = ref(false),
  error = ref(''),
  notice = ref(''),
  modal = ref(''),
  form = ref(initial()),
  lines = ref(''),
  picked = ref([]),
  active = ref(''),
  cfg = ref(null),
  old = ref(''),
  info = ref(null),
  search = ref(''),
  filter = ref(''),
  tab = ref(0),
  chunk = ref(0),
  selection = ref(0),
  q = ref(''),
  num = ref(1),
  actual = ref(1),
  pos = ref(0),
  scroll = ref(null)
const dirty = computed(() => JSON.stringify(cfg.value) !== old.value)
const people = computed(() => ws.value?.Profiles || [])
const person = computed(() => people.value.find((x) => x.ID === active.value))
const run = computed(() => person.value?.Run)
const step = computed(() => run.value?.Steps[run.value.Index])
const focus = computed(() => cfg.value?.Tasks.includes(kinds[task.value]))
const names = computed(() => Object.fromEntries(book.value.Maps.map((m) => [m.ID, m.Name])))
const mapText = (id) => (id ? (names.value[id] || '地图') + ' #' + id : '—')
const textFilter = (s, o) => !s || String(o).toLowerCase().includes(s.trim().toLowerCase())
const results = computed(() =>
  people.value.filter((x) => textFilter(filter.value, x.Name + ' ' + x.Zone + ' ' + x.Job)),
)
const running = computed(() => people.value.filter((x) => x.Run?.State === '进行中').length)
const newIDs = computed(() => (picked.value.length ? picked.value : active.value ? [active.value] : []))
const mapList = computed(() => book.value.Maps.filter((m) => textFilter(q.value, m.ID + ' ' + m.Name)))
const events = computed(() =>
  (ws.value?.Events || []).filter((e) =>
    textFilter(search.value, [e.Profile, e.Action, e.Text, e.Time].join(' ')),
  ),
)
const rows = computed(() => {
  let [steps, maps, grind, rings, quiz] = [
    book.value.Steps,
    book.value.Maps,
    book.value.Grind,
    book.value.Rings,
    book.value.Quiz,
  ]
  let src = [steps, maps, grind, rings, quiz][tab.value]
  return src
    .map((a, i) => ({ ...a, index: i + 1 }))
    .filter((a) =>
      textFilter(
        search.value,
        [
          a.Name,
          a.ID,
          a.Map,
          names.value[a.Map],
          a.Place,
          a.Question,
          a.Answer,
          labels[a.Kind],
          a.Flow,
          a.Target,
        ].join(' '),
      ),
    )
})
const view = computed(() => rows.value.slice(chunk.value * 12, chunk.value * 12 + 12))
const progress = computed(() => {
  let r = run.value
  if (!r) return 0
  return Math.floor((100 * (r.Index + r.Done / (step.value?.Count || 1))) / r.Steps.length)
})
const targetPair = computed({
  get: () => cfg.value.GrindMap + '-' + cfg.value.GrindTarget,
  set: (v) => {
    ;[cfg.value.GrindMap, cfg.value.GrindTarget] = v.split('-').map(Number)
  },
})
let timer,
  clock,
  watchdog,
  seq = 0
function toast(s) {
  notice.value = s
  clearTimeout(timer)
  timer = setTimeout(() => (notice.value = ''), 3000)
}
function fail(e) {
  error.value = e.message || String(e)
}
async function api(name, body) {
  return cloudRequest(name, body)
}
function bind(id) {
  if (!granted(task.value))
    task.value = Math.max(
      0,
      kinds.findIndex((_, i) => granted(i)),
    )
  active.value = id || ''
  cfg.value = clone(person.value?.Settings || ws.value.Template)
  old.value = JSON.stringify(cfg.value)
  actual.value = person.value?.Level || 1
  num.value = 1
  q.value = ''
}
function confirmDiscard() {
  return !dirty.value || confirm('当前配置尚未保存，确定放弃修改吗？')
}
function choose(id) {
  if (active.value !== id && confirmDiscard()) bind(id)
}
async function load(force = false) {
  if (force && cfg.value && !confirmDiscard()) return
  busy.value = true
  error.value = ''
  try {
    const [a, b] = await Promise.all([api('workspace'), api('catalog')])
    ws.value = a
    book.value = b
    status.value = true
    bind(person.value?.ID || people.value.find((p) => p.ID === props.roleId)?.ID || people.value[0]?.ID)
    picked.value = picked.value.filter((x) => people.value.some((a) => a.ID === x))
    if (force) toast('工作区已刷新')
  } catch (e) {
    status.value = false
    fail(e)
  } finally {
    busy.value = false
  }
}
async function preview() {
  const id = ++seq
  if (!cfg.value) return
  const { Level, Zone, Position, Wallet, Bank, Uses } = person.value || initial()
  try {
    let v = await api('preview', { Profile: { Level, Zone, Position, Wallet, Bank, Uses }, Config: cfg.value })
    if (id === seq) info.value = v
  } catch (e) {
    if (id === seq) info.value = { Steps: [], Problems: [e.message], Skills: [] }
  }
}
watch(
  [cfg, person],
  () => {
    clearTimeout(clock)
    clock = setTimeout(preview, 160)
  },
  { deep: true },
)
watch([search, tab], () => (chunk.value = 0))
watch(page, () => {
  window.scrollTo(0, 0)
  search.value = ''
  scroll.value?.scrollTo(0, 0)
})
watch(task, () => {
  q.value = ''
})
onMounted(() => {
  load()
  watchdog = setInterval(async () => {
    try {
      await api('status')
      status.value = true
    } catch {
      status.value = false
    }
  }, 20000)
})
onUnmounted(() => {
  clearInterval(watchdog)
  clearTimeout(timer)
  clearTimeout(clock)
})
function warn(e) {
  if (cfg.value && dirty.value) {
    e.preventDefault()
    e.returnValue = ''
  }
}
window.addEventListener('beforeunload', warn)
onUnmounted(() => window.removeEventListener('beforeunload', warn))
async function update(action, data = {}, msg = '已保存') {
  if (busy.value) return false
  busy.value = true
  error.value = ''
  try {
    const was = people.value.length
    const id = active.value
    ws.value = await api('update', { Action: action, Revision: ws.value.Revision, ...data })
    notifyWorkspace(props.member.ID, ws.value.Revision)
    status.value = true
    if (action === 'profile' || action === 'import') bind(people.value.length > was ? people.value[was].ID : id)
    else if (action === 'remove') {
      picked.value = []
      bind(people.value[0]?.ID)
    } else if (action === 'template' || (action === 'save' && data.IDs.includes(id))) bind(id)
    else {
      actual.value = person.value?.Level || 1
      num.value = 1
    }
    modal.value = ''
    toast(msg)
    return true
  } catch (e) {
    fail(e)
    return false
  } finally {
    busy.value = false
  }
}
function save(many = false) {
  let ids = many ? picked.value : active.value ? [active.value] : []
  if (many && !confirm('将当前任务和战斗设置应用到勾选的 ' + ids.length + ' 个角色？')) return
  return update(
    ids.length ? 'save' : 'template',
    { IDs: ids, Config: cfg.value },
    ids.length ? '角色配置已保存' : '新角色模板已保存',
  )
}
function openProfile(a) {
  if (!confirmDiscard()) return
  form.value = initial()
  if (a) for (let k of [...Object.keys(form.value), 'ID']) form.value[k] = a[k]
  error.value = ''
  modal.value = 'profile'
}
function openImport() {
  if (confirmDiscard()) {
    lines.value = ''
    modal.value = 'import'
  }
}
function importRows() {
  try {
    let data = lines.value
      .trim()
      .split(/\r?\n/)
      .filter((s) => s.trim())
      .map((s, i) => {
        let [Name, Zone, Level, Position, ...more] = s.split(/[,，\t]/).map((t) => t.trim())
        if (!Name || !Zone || !/^\d+$/.test(Level || '') || more.length)
          throw Error('第 ' + (i + 1) + ' 行格式有误，请按示例填写')
        return { ...initial(), Name, Zone, Level: +Level, Position: +(Position || 1) }
      })
    update('import', { Rows: data }, '已导入 ' + data.length + ' 个角色')
  } catch (e) {
    fail(e)
  }
}
function toggleTask(i) {
  let t = kinds[i]
  cfg.value.Tasks = focus.value ? cfg.value.Tasks.filter((x) => x !== t) : [...cfg.value.Tasks, t]
}
function selectAll(e) {
  picked.value = e.target.checked ? results.value.map((x) => x.ID) : []
}
async function start(batch = false) {
  if (!person.value) {
    openProfile()
    return
  }
  if (dirty.value) {
    if (!confirm('配置有修改。先保存到当前角色，再生成计划？') || !(await save())) return
  }
  const ids = batch ? newIDs.value : [active.value]
  if (batch && !confirm('按各自已保存的设置为 ' + ids.length + ' 个角色生成计划？')) return
  await update('start', { IDs: ids }, '已生成待确认的步骤')
}
function op(action) {
  if (action === 'stop' && !confirm('结束当前计划并清空本次进度？已保存的配置会保留。')) return
  update(action, { IDs: [active.value], Number: num.value, Level: actual.value }, '进度已更新')
}
function remove(p) {
  if (confirmDiscard() && confirm('移除角色档案「' + p.Name + '」？'))
    update('remove', { IDs: [p.ID] }, '已移除档案')
}
function useRow(r) {
  if (!granted([1, 5, 4, 2][tab.value])) return toast('当前套餐未授权，请联系管理员')
  if (tab.value === 0) {
    cfg.value.Start = r.index
    cfg.value.Target = r.index <= 69 ? 10 : r.index <= 238 ? 15 : 24
    task.value = 1
  }
  if (tab.value === 1) {
    cfg.value.Map = r.ID
    task.value = 5
  }
  if (tab.value === 2) {
    targetPair.value = r.Map + '-' + r.Target
    task.value = 4
  }
  if (tab.value === 3) {
    cfg.value.RingHint = r.Name
    task.value = 2
  }
  if (!focus.value) toggleTask(task.value)
  page.value = 0
  toast('已填入当前配置，请核对后保存')
}
function download(name, text, type = 'text/plain') {
  const u = URL.createObjectURL(new Blob(['\ufeff', text], { type: type + ';charset=utf-8' }))
  const a = document.createElement('a')
  a.href = u
  a.download = name
  a.click()
  setTimeout(() => URL.revokeObjectURL(u), 3000)
}
function exportPlan() {
  const steps = run.value && modal.value === 'run' ? run.value.Steps : info.value.Steps
  download(
    '幻三助手-路线清单.txt',
    [
      '角色  ' + (person.value?.Name || '模板'),
      '本表为计划，请在游戏内核对进度。',
      '',
      ...steps.map((s, i) => [i + 1, s.Task, s.Title, s.Count + '次', mapText(s.Map), s.Detail].join('  ')),
    ].join('\r\n'),
  )
}
function openTable(i) {
  tab.value = i
  search.value = ''
  page.value = 1
}
</script>

<template>
  <div class="shell">
    <aside>
      <div class="brand">
        <span class="seal">幻</span>
        <div>幻三助手<small>HUANSAN</small></div>
      </div>
      <nav>
        <button @click="back"><ChevronLeft /><span>返回任务中控</span></button>
        <button @click="toAccounts"><Users /><span>账号管理</span></button
        ><button
          v-for="([n, I], i) in nav"
          v-show="i !== 2 || granted(7)"
          :key="n"
          @click="page = i"
          :class="{ on: page === i }"
        >
          <component :is="I" /><span>{{ n }}</span>
        </button>
        <button @click="toProxy"><Globe /><span>网络代理</span></button>
      </nav>
      <div class="asidefoot">
        <div class="server">
          <Cloud />
          <div>
            <b>Windows 云端</b
            ><small><i :class="{ bad: !status }"></i>{{ status ? '服务已连接' : '等待连接' }}</small>
          </div>
        </div>
        <div class="ver">Go · Vue 3 <span>v0.4.0</span></div>
      </div>
    </aside>
    <main ref="scroll">
      <header>
        <h1>{{ nav[page][0] }}</h1>
        <div class="grow"></div>
        <button class="link" @click="back">{{ member.Name }} · 返回任务中控</button
        ><button class="icon" title="刷新工作区" @click="load(true)" :disabled="busy"><RefreshCw /></button
        ><button class="icon" title="使用说明" @click="page = 4"><CircleHelp /></button>
      </header>
      <div class="wrap" v-if="ws && cfg">
        <div v-if="page === 0" class="stack">
          <section class="card profiles">
            <div class="bar">
              <h2>角色档案</h2>
              <span class="count">{{ people.length }}</span
              ><span v-if="people.length" class="muted">{{ running }} 个计划进行中</span>
              <div class="grow"></div>
              <label v-if="people.length" class="find small"
                ><Search /><input placeholder="搜索角色或区服" v-model="filter"
              /></label>
              <button v-if="people.length && granted(8)" @click="openImport"><Upload />批量导入</button
              ><button v-if="people.length" class="primary" @click="openProfile()"><Plus />添加角色</button>
            </div>
            <div class="welcome" v-if="!people.length">
              <div class="intro">
                <h3>从第一个角色开始</h3>
                <p>填写区服和等级即可生成任务清单，无需游戏密码。</p>
                <div class="row">
                  <button class="primary" @click="openProfile()"><Plus />添加角色</button
                  ><button v-if="granted(8)" @click="openImport"><Upload />批量导入</button>
                </div>
              </div>
              <img class="hills" src="/jiangling.webp" alt="" aria-hidden="true" />
            </div>
            <template v-else
              ><div class="tablebox roles">
                <table>
                  <thead>
                    <tr>
                      <th>
                        <input
                          v-if="granted(8)"
                          aria-label="全选"
                          type="checkbox"
                          :checked="results.length > 0 && results.every((x) => picked.includes(x.ID))"
                          @change="selectAll"
                        />
                      </th>
                      <th>角色</th>
                      <th>区服 / 角色位</th>
                      <th>等级</th>
                      <th>职业</th>
                      <th>体力</th>
                      <th>所在地图</th>
                      <th>计划状态</th>
                      <th>操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr
                      v-for="p in results"
                      :key="p.ID"
                      @click="choose(p.ID)"
                      :class="{ selected: p.ID === active }"
                    >
                      <td @click.stop>
                        <input
                          v-if="granted(8)"
                          type="checkbox"
                          :value="p.ID"
                          v-model="picked"
                          :aria-label="p.Name"
                        />
                      </td>
                      <td>
                        <b>{{ p.Name }}</b>
                      </td>
                      <td>{{ p.Zone || '待填写' }} · {{ p.Position }}</td>
                      <td>{{ p.Level }} 级</td>
                      <td>{{ p.Job || '—' }}</td>
                      <td>{{ p.Stamina }}</td>
                      <td>{{ mapText(p.Map) }}</td>
                      <td>
                        <span class="tag" :class="{ live: p.Run?.State === '进行中' }">{{
                          p.Run?.State || '未开始'
                        }}</span>
                      </td>
                      <td @click.stop>
                        <button class="icon" title="编辑角色" @click="openProfile(p)"><Pencil /></button
                        ><button class="icon" title="移除角色" @click="remove(p)"><Trash2 /></button>
                      </td>
                    </tr>
                  </tbody>
                </table>
                <p class="center" v-if="!results.length">没有匹配角色</p>
              </div>
              <div class="batch" v-if="picked.length">
                <span>已勾选 {{ picked.length }} 个角色</span><button @click="save(true)">批量应用配置</button
                ><button @click="start(true)">批量生成计划</button
                ><button class="link" @click="picked = []">取消勾选</button>
              </div>
            </template>
          </section>
          <section class="card progress" v-if="run">
            <div class="bar">
              <h2>{{ person.Name }} · 计划进度</h2>
              <span class="tag live">{{ run.State }}</span>
              <div class="grow"></div>
              <span>{{ run.Index }} / {{ run.Steps.length }} 步</span
              ><button @click="modal = 'run'"><ListChecks />全部步骤</button>
            </div>
            <div class="track"><div :style="{ width: progress + '%' }"></div></div>
            <div class="runline">
              <div class="grow" v-if="step">
                <b
                  >{{ step.Task }} · {{ step.Title }}
                  <span v-if="step.Count > 1">（{{ run.Done }} / {{ step.Count }}）</span></b
                >
                <p>{{ mapText(step.Map) }}　{{ step.Detail }}</p>
              </div>
              <b v-else class="grow">本次计划已全部确认</b>
              <button
                class="icon"
                v-if="(run.Index || run.Done) && run.State !== '已暂停'"
                title="回退上一步"
                @click="op('undo')"
              >
                <RotateCcw />
              </button>
              <template v-if="run.State === '进行中'"
                ><label v-if="step.Require > person.Level"
                  >实际等级<input type="number" class="tiny" v-model.number="actual"
                /></label>
                <label v-if="step.Count > 1"
                  >本次完成<input
                    class="tiny"
                    type="number"
                    min="1"
                    :max="step.Count - run.Done"
                    v-model.number="num"
                /></label>
                <button class="primary" @click="op('next')"><Check />确认完成</button
                ><button @click="op('pause')"><Pause />暂停</button></template
              >
              <button v-if="run.State === '已暂停'" class="primary" @click="op('resume')"><Play />继续</button
              ><button @click="op('stop')"><Square />结束</button>
            </div>
          </section>
          <section class="workgrid">
            <div class="card tasks">
              <div class="bar">
                <h2>任务编排</h2>
                <span class="count">{{ cfg.Tasks.length }} / 7</span>
                <div class="grow"></div>
                <span class="muted">{{ person?.Name || '新角色模板' }}{{ dirty ? ' · 未保存' : '' }}</span>
              </div>
              <div class="editor">
                <div class="menu">
                  <button
                    v-for="(k, i) in kinds"
                    v-show="granted(i) || cfg.Tasks.includes(k)"
                    :key="k"
                    :class="{ current: task === i }"
                    @click="task = i"
                  >
                    <component :is="icons[i]" />{{ k }}
                    <div class="grow"></div>
                    <CheckCircle2 v-if="cfg.Tasks.includes(k)" class="ticked" /><ChevronRight v-else />
                  </button>
                </div>
                <div class="settings">
                  <div class="row">
                    <h3>{{ kinds[task] }}</h3>
                    <div class="grow"></div>
                    <button
                      class="link switch"
                      :disabled="!granted(task) && !focus"
                      @click="toggleTask(task)"
                      :aria-pressed="!!focus"
                    >
                      {{ focus ? '已加入计划' : '加入计划' }}<span :class="{ enabled: focus }"></span>
                    </button>
                  </div>
                  <div class="fields">
                    <template v-if="task === 0">
                      <label class="wide"
                        >目标区服<input v-model="cfg.Zones" placeholder="用逗号分隔，留空沿用档案区服"
                      /></label>
                      <label class="wide"
                        >请求间隔（毫秒）<input
                          type="number"
                          min="200"
                          max="60000"
                          v-model.number="cfg.Interval"
                      /></label>
                      <label>最短重试（秒）<input type="number" v-model.number="cfg.RetryMin" /></label
                      ><label>最长重试（秒）<input type="number" v-model.number="cfg.RetryMax" /></label>
                    </template>
                    <template v-if="task === 1">
                      <label
                        >停止等级<select v-model="cfg.Target">
                          <option v-for="n in [3, 10, 15, 24]" :value="n">{{ n }} 级</option>
                        </select></label
                      >
                      <label>师父 ID<input type="number" min="0" v-model.number="cfg.Master" /></label>
                      <label class="wide"
                        >路线起点<select v-model="cfg.Start">
                          <option :value="0">
                            按角色等级匹配{{ info?.Window?.[1] ? '  ·  第 ' + info.Window[0] + ' 步开始' : '' }}
                          </option>
                          <option v-for="(s, i) in book.Steps" :value="i + 1" :key="i">
                            {{ i + 1 }}　{{ labels[s.Kind] }} · {{ s.Name }}
                          </option>
                        </select></label
                      >
                      <div class="note wide">
                        <Flag />
                        <div>
                          师父 ID 填 0 时跳过拜师。起点按档案等级选择，可在图鉴中指定具体步骤。<br /><button
                            class="link"
                            @click="openTable(0)"
                          >
                            查看升级路线 <ArrowRight />
                          </button>
                        </div>
                      </div>
                    </template>
                    <template v-if="task === 2">
                      <label
                        >阶段<select v-model="cfg.Tier">
                          <option v-for="i in 3" :value="i">第 {{ i }} 阶段</option>
                        </select></label
                      ><label>环数<input type="number" v-model.number="cfg.Rings" min="1" max="10000" /></label>
                      <label class="wide"
                        >委托文字<input v-model="cfg.RingHint" placeholder="粘贴任务内容匹配关键词"
                      /></label>
                      <div class="note wide" v-if="cfg.RingHint">
                        {{
                          info?.Route
                            ? info.Route.Name + ' · ' + mapText(info.Route.Map) + ' · 流程 ' + info.Route.Flow
                            : '未匹配到路线，请在图鉴中查找'
                        }}
                      </div>
                      <label v-for="(x, i) in ['宝箱', '体力丹', '钥匙', '高级宝箱']"
                        >{{ x }}限价<input type="number" v-model.number="cfg.Prices[i]" min="0"
                      /></label>
                    </template>
                    <template v-if="task === 3">
                      <label>挖宝地图 ID<input type="number" v-model.number="cfg.DigMap" /></label
                      ><label
                        >挖宝次数<input type="number" min="1" max="200" v-model.number="cfg.DigCount"
                      /></label>
                      <label class="wide"
                        >目标银两<input type="number" min="0" v-model.number="cfg.Silver"
                      /></label>
                      <div class="note wide">
                        北京时间 09:00–13:00 · {{ info?.Period }}<br />{{ mapText(cfg.DigMap) }}<br />{{
                          person
                            ? '按档案金额可取 ' + info?.Withdrawal + ' 两，当前可存 ' + info?.Deposit + ' 两。'
                            : '填写角色银两和钱庄余额后计算取存差额。'
                        }}
                      </div>
                    </template>
                    <template v-if="task === 4">
                      <label class="wide"
                        >刷怪路线<select v-model="targetPair">
                          <option value="0-0">按等级推荐</option>
                          <option v-for="g in book.Grind" :value="g.Map + '-' + g.Target">
                            {{ g.Level }} 级 · {{ g.Place }} · {{ g.Name }}
                          </option>
                        </select></label
                      >
                      <label>保留体力<input type="number" min="0" v-model.number="cfg.Reserve" /></label
                      ><label>目标场次<input type="number" min="0" v-model.number="cfg.GrindCount" /></label>
                      <div class="note wide">
                        场次为 0 时按剩余体力判断。<br />{{
                          info?.Recommendation
                            ? '等级推荐 ' + info.Recommendation.Place + ' · ' + info.Recommendation.Name
                            : '15 级以下需手动选择路线。'
                        }}
                      </div>
                    </template>
                    <template v-if="task === 5">
                      <label class="wide">查找地图<input v-model="q" placeholder="名称或地图编号" /></label>
                      <div class="maplist wide">
                        <button
                          v-for="m in mapList.slice(0, 100)"
                          :class="{ current: cfg.Map === m.ID }"
                          @click="cfg.Map = m.ID"
                        >
                          {{ m.Name }}<small>#{{ m.ID }}</small>
                        </button>
                        <p v-if="!mapList.length">没有匹配地图</p>
                      </div>
                      <p class="wide">
                        已选　{{ mapText(cfg.Map) }} · 共 {{ mapList.length }} 项，最多显示前 100 项
                      </p>
                    </template>
                    <template v-if="task === 6">
                      <label class="wide"
                        >收件角色 ID<input type="number" min="0" v-model.number="cfg.Recipient"
                      /></label>
                      <label>物品全名<input v-model="cfg.Item" maxlength="63" /></label
                      ><label>数量<input type="number" min="1" max="99" v-model.number="cfg.Quantity" /></label>
                      <label class="wide">附加信息<input v-model="cfg.Message" maxlength="127" /></label>
                      <div class="note wide">一次仅记录一种物品。请自行核对收件信息，网页不会发件。</div>
                    </template>
                  </div>
                  <div class="settingsfoot">
                    <button class="link" @click="cfg = JSON.parse(old)" :disabled="!dirty">
                      <RotateCcw />还原</button
                    ><span class="grow"></span
                    ><button @click="save()" class="outline" :disabled="busy">
                      <Save />{{ person ? '保存配置' : '保存模板' }}
                    </button>
                  </div>
                </div>
              </div>
            </div>
            <div class="card preview">
              <div class="bar">
                <h2>计划预览</h2>
                <div class="grow"></div>
                <button class="icon" @click="exportPlan" :disabled="!info?.Steps.length" title="导出路线清单">
                  <Download />
                </button>
              </div>
              <template v-if="info"
                ><div class="summary">
                  <div>
                    <strong>{{ info.Steps.length }}</strong> 步
                  </div>
                  <div>
                    {{ person ? person.Level + ' 级' : '1 级起步'
                    }}<span v-if="cfg.Tasks.includes('自动升级')">　→　{{ cfg.Target }} 级</span>
                  </div>
                </div>
                <div v-if="info.Problems?.length" class="issues">{{ info.Problems.join('。') }}</div>
                <div class="route">
                  <div v-for="(s, i) in info.Steps.slice(0, 4)" class="point">
                    <span>{{ i + 1 }}</span>
                    <div>
                      <b>{{ s.Title }}</b
                      ><small
                        >{{ s.Map ? mapText(s.Map) : s.Task }}
                        {{ s.Count > 1 ? ' · ' + s.Count + ' 次' : '' }}</small
                      >
                    </div>
                  </div>
                  <button class="link" v-if="info.Steps.length" @click="modal = 'preview'">
                    查看全部步骤 <ChevronRight />
                  </button>
                </div>
                <div class="launch">
                  <button
                    class="primary"
                    :disabled="busy || !!info.Problems.length || (run && run.State !== '已完成')"
                    @click="start()"
                  >
                    <ListChecks />{{
                      !person
                        ? '添加角色以生成计划'
                        : run && run.State !== '已完成'
                          ? '已有进行中的计划'
                          : '生成计划'
                    }}</button
                  ><small>手动记录进度，不会登录游戏或执行操作</small>
                </div>
              </template>
            </div>
          </section>
        </div>

        <section v-if="page === 1" class="card library">
          <div class="bar flexwrap">
            <div class="tabs">
              <button
                v-for="(t, i) in tabs"
                :class="{ active: tab === i }"
                @click="
                  () => {
                    tab = i
                    search = ''
                  }
                "
              >
                {{ t }}
                <small>{{ [book.Steps, book.Maps, book.Grind, book.Rings, book.Quiz][i].length }}</small>
              </button>
            </div>
            <div class="grow"></div>
            <label class="find"
              ><Search /><input placeholder="输入名称、编号或关键词" v-model="search"
            /></label>
          </div>
          <div class="tablebox">
            <table>
              <thead>
                <tr>
                  <th
                    v-for="h in [
                      ['步骤', '类型', '名称', '地图', '次数', '等级门槛'],
                      ['地图编号', '地图名称'],
                      ['等级', '目标', '地点', '目标编号', '等级推荐'],
                      ['关键词', '流程', '地图', '阶段', '战斗上限'],
                      ['题干关键词', '参考答案'],
                    ][tab]"
                  >
                    {{ h }}
                  </th>
                  <th v-if="tab !== 4">操作</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="r in view" :key="r.index">
                  <template v-if="tab === 0"
                    ><td>{{ r.index }}</td>
                    <td>
                      <span class="tag">{{ labels[r.Kind] }}</span>
                    </td>
                    <td>
                      <b>{{ r.Name }}</b>
                    </td>
                    <td>{{ mapText(r.Map) }}</td>
                    <td>{{ r.Count }}</td>
                    <td>{{ r.Required || '—' }}</td></template
                  >
                  <template v-else-if="tab === 1"
                    ><td>#{{ r.ID }}</td>
                    <td>
                      <b>{{ r.Name }}</b>
                    </td></template
                  >
                  <template v-else-if="tab === 2"
                    ><td>{{ r.Level }}</td>
                    <td>
                      <b>{{ r.Name }}</b>
                    </td>
                    <td>{{ r.Place }}</td>
                    <td>{{ r.Target }}</td>
                    <td>{{ r.Match ? '参与匹配' : '手动指定' }}</td></template
                  >
                  <template v-else-if="tab === 3"
                    ><td>
                      <b>{{ r.Name }}</b>
                    </td>
                    <td>{{ r.Flow }}</td>
                    <td>{{ mapText(r.Map) }}</td>
                    <td>{{ r.Tier || '—' }}</td>
                    <td>{{ r.Limit || '—' }}</td></template
                  >
                  <template v-else
                    ><td>{{ r.Question }}</td>
                    <td>
                      <b>{{ r.Answer }}</b>
                    </td></template
                  >
                  <td v-if="tab !== 4">
                    <button class="link" @click="useRow(r)">
                      填入{{ ['起点', '地图', '路线', '委托'][tab] }} <ArrowRight />
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <div class="bar">
            <span class="muted">共 {{ rows.length }} 项</span>
            <div class="grow"></div>
            <button @click="chunk--" :disabled="!chunk"><ChevronLeft /></button>{{ chunk + 1 }} /
            {{ Math.max(1, Math.ceil(rows.length / 12))
            }}<button @click="chunk++" :disabled="(chunk + 1) * 12 >= rows.length"><ChevronRight /></button>
          </div>
        </section>
        <section v-if="page === 2" class="card tactics">
          <div class="bar">
            <h2>回血与出招</h2>
            <span class="tag">{{ person?.Name || '新角色模板' }}</span>
            <div class="grow"></div>
            <button @click="save()" class="primary"><Save />保存设置</button>
          </div>
          <div class="pad">
            <div class="tabs">
              <button v-for="(n, i) in slots" :class="{ active: selection === i }" @click="selection = i">
                {{ n }}
              </button>
            </div>
            <div class="fields">
              <label
                >回血阈值（%）<input
                  type="number"
                  min="0"
                  max="100"
                  v-model.number="cfg.Members[selection].HP" /></label
              ><label
                >回蓝阈值（%）<input type="number" min="0" max="100" v-model.number="cfg.Members[selection].MP"
              /></label>
              <label
                >任务间隔（毫秒）<input type="number" min="500" max="5000" v-model.number="cfg.Delay"
              /></label>
            </div>
            <h3>出招顺序</h3>
            <p>四个角色独立配置。次数为 0 的步骤自动跳过，完成后使用普攻。</p>
            <div class="moves">
              <div v-for="i in 5">
                <b>第 {{ i }} 步</b
                ><label
                  >动作<select v-model="cfg.Members[selection].Skill[i - 1]">
                    <option :value="0">普攻</option>
                    <option v-for="n in 5" :value="n">技能 {{ n }}</option>
                  </select></label
                >
                <label
                  >次数<input
                    type="number"
                    v-model.number="cfg.Members[selection].Times[i - 1]"
                    min="0"
                    max="999"
                /></label>
              </div>
            </div>
            <h3>前 10 次出招预览</h3>
            <div class="row flexwrap">
              <span class="tag" v-for="(s, i) in info?.Skills?.[selection]" :class="{ live: s }"
                >{{ i + 1 }}　{{ s ? '技能 ' + s : '普攻' }}</span
              >
            </div>
            <Strategy :member="cfg.Members[selection]" :level="person?.Level || 1" />
          </div>
        </section>
        <section v-if="page === 3" class="card">
          <div class="bar">
            <h2>操作记录</h2>
            <span class="muted">保留最近 500 条</span>
            <div class="grow"></div>
            <label class="find"><Search /><input v-model="search" placeholder="搜索记录" /></label
            ><button
              :disabled="!events.length"
              @click="
                download(
                  '操作记录.txt',
                  events.map((e) => [e.Time, e.Profile, e.Action, e.Text].join('  ')).join('\r\n'),
                )
              "
            >
              <Download />导出
            </button>
          </div>
          <div class="tablebox">
            <table>
              <thead>
                <tr>
                  <th>北京时间</th>
                  <th>角色</th>
                  <th>操作</th>
                  <th>详情</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="e in events">
                  <td>{{ e.Time }}</td>
                  <td>{{ e.Profile }}</td>
                  <td>
                    <span class="tag">{{ e.Action }}</span>
                  </td>
                  <td>{{ e.Text }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          <p v-if="!events.length" class="center">暂无匹配的记录。创建档案和确认步骤后，操作会记在这里。</p>
        </section>
        <section v-if="page === 4" class="card guide">
          <div class="bar"><h2>幻三助手 · 使用说明</h2></div>
          <div class="pad">
            <h3>当前版本能做什么？</h3>
            <p>
              Go
              服务管理档案、校验参数、生成计划和记录进度。游戏账号和密码在「账号管理」维护。网络登录和在线操作仍在迁移中，当前区服、角色和资源数值由你填写，任务进度需要手动确认。
            </p>
            <h3>创建档案和计划</h3>
            <p>
              在账号管理中为冒泡账号关联角色。返回任务中控选择组合，点击上下箭头调整顺序。高级设置可以修改任务参数、路线起点和战斗策略，保存后返回中控确认计划。
            </p>
            <p>
              点击角色行只切换当前角色。行首复选框用于批量应用配置和生成计划。批量操作遇到任一错误时全部取消。运行中的进度使用原配置，再保存的参数仅用于下次生成。
            </p>
            <h3>确认和恢复进度</h3>
            <p>
              请按游戏里的实际结果手动确认。计划会在等级门槛处等待核对。填写角色实际等级后才能继续。回退只改变计划进度，不回滚角色等级和地图。刷新页面可从云端重新加载已保存数据。
            </p>
            <h3>查询路线和战斗设置</h3>
            <p>
              路线图鉴可按名称、地图编号和关键词检索。自动升级的 1–9
              级段从头列出参考步骤，请按实际任务指定起点。3
              级目标仅记录等级核对。战斗策略页可分别预览主将和三名副将的出招序列。
            </p>
            <h3>连接和保存</h3>
            <p>
              通过 HTTPS 访问时无需保持 SSH 连接。使用本机转发入口时，请保持 SSH
              连接。角色、计划和日志保存在服务器的 PostgreSQL
              数据库中，按用户分开存储。请勿在档案中输入密码或密钥。
            </p>
            <button class="primary" @click="back">回到任务中控 <ArrowRight /></button>
          </div>
        </section>
      </div>
      <div class="center" v-else>{{ error ? '暂时无法读取工作区，请检查网络连接。' : '正在读取工作区…' }}</div>
    </main>
    <div class="overlay" v-if="modal" @click.self="modal = ''">
      <section
        class="dialog card"
        :class="{ large: ['preview', 'run'].includes(modal) }"
        role="dialog"
        aria-modal="true"
      >
        <div class="bar">
          <h2>
            {{
              modal === 'profile'
                ? form.ID
                  ? '编辑角色'
                  : '添加角色'
                : modal === 'import'
                  ? '批量导入角色'
                  : modal === 'run'
                    ? '当前计划'
                    : '计划预览'
            }}
          </h2>
          <div class="grow"></div>
          <button class="icon" aria-label="关闭" @click="modal = ''"><X /></button>
        </div>
        <form v-if="modal === 'profile'" @submit.prevent="update('profile', { Profile: form })">
          <div class="pad">
            <label class="logpick"
              ><Upload />从桌面版日志填入资料<input type="file" accept=".log,.txt" @change="importLog"
            /></label>
            <p>仅在浏览器读取最后一条角色记录。保存前请核对字段，原日志不会上传。</p>
            <label
              >关联冒泡账号<select v-model="form.AccountID">
                <option value="">暂不关联</option>
                <option v-for="a in ws.GameAccounts" :key="a.ID" :value="a.ID">{{ a.Login }}</option>
              </select></label
            >
            <div class="fields">
              <label
                >角色名称<input
                  v-model="form.Name"
                  required
                  maxlength="48"
                  placeholder="输入昵称，勿填密码" /></label
              ><label>区服<ZonePicker v-model="form.Zone" :people="people" /></label>
              <label
                >当前等级<input type="number" v-model.number="form.Level" required min="1" max="65535" /></label
              ><label
                >角色位<input type="number" min="1" max="10" required v-model.number="form.Position"
              /></label>
              <label>职业<input v-model="form.Job" maxlength="24" placeholder="选填" /></label
              ><label>所在地图 ID<input type="number" v-model.number="form.Map" min="0" max="65535" /></label>
              <label>体力<input type="number" min="0" v-model.number="form.Stamina" /></label
              ><label>剩余铲子次数<input type="number" min="0" v-model.number="form.Uses" /></label>
              <label>随身银两<input type="number" min="0" v-model.number="form.Wallet" /></label
              ><label>钱庄余额<input type="number" min="0" v-model.number="form.Bank" /></label>
            </div>
            <p>仅保存角色资料和计划。请勿填写游戏账号密码。</p>
          </div>
          <div class="actions">
            <button type="button" @click="modal = ''">取消</button
            ><button type="submit" class="primary" :disabled="busy">保存角色</button>
          </div>
        </form>
        <template v-else-if="modal === 'import'"
          ><div class="pad">
            <p>每行一名角色，依次填写角色名称、区服、等级和角色位。支持逗号或制表符。请勿粘贴账号密码。</p>
            <textarea v-model="lines" rows="8" placeholder="角色名称，区服，等级，角色位"></textarea>
          </div>
          <div class="actions">
            <button @click="modal = ''">取消</button
            ><button class="primary" @click="importRows" :disabled="!lines.trim() || busy">确认导入</button>
          </div></template
        >
        <template v-else
          ><div class="tablebox">
            <table>
              <thead>
                <tr>
                  <th>序号</th>
                  <th>任务</th>
                  <th>步骤及要求</th>
                  <th>次数</th>
                  <th>地图</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="(s, i) in modal === 'run' ? run.Steps : info.Steps"
                  :class="{ selected: modal === 'run' && i === run.Index }"
                >
                  <td>{{ i + 1 }}</td>
                  <td>{{ s.Task }}</td>
                  <td>
                    <b>{{ s.Title }}</b
                    ><small>{{ s.Detail }}</small>
                  </td>
                  <td>{{ s.Count }}</td>
                  <td>{{ mapText(s.Map) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          <div class="actions">
            <button @click="exportPlan"><Download />导出清单</button
            ><button class="primary" @click="modal = ''">返回</button>
          </div></template
        >
      </section>
    </div>
    <div v-if="error" class="toast err" role="alert">
      {{ error }}<button class="icon" @click="error = ''"><X /></button>
    </div>
    <div v-else-if="notice" class="toast" role="status"><Check />{{ notice }}</div>
  </div>
</template>
