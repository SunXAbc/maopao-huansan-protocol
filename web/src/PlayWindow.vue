<script setup>
import { ref, computed, watch, onMounted, onBeforeUnmount, shallowRef, watchEffect } from 'vue'
import { FileUp, ScrollText } from 'lucide-vue-next'
import { zoneList, zoneName } from './zones'
import { drawGame, loadSkin } from './game-renderer'
import {
  drawPhone,
  phoneState,
  phoneAction,
  shortcutAction,
  mapQuery,
  width as phoneWidth,
  height as phoneHeight,
} from './phone-view'
import { searchField } from './phone-pages'
import { api } from './cloud'
import { useDesk } from './desk'
import PlanProgress from './PlanProgress.vue'
import GameFixturePage from './GameFixturePage.vue'
import { parseLog } from './legacy'
import example from './scene-example.json'
import './desk.css'
const props = defineProps({ roleId: String })
const phone = ref(props.roleId.startsWith('account-'))
const screen = ref(phoneState())
const phonePage = computed(() => screen.value.stack.at(-1) || '')
const field = computed(() => phone.value && !screen.value.quick && searchField(phonePage.value))
const fieldStyle = computed(() => {
  if (!field.value) return {}
  const { x, y, w, h } = field.value
  return { left: x / 2.4 + '%', top: y / 3.2 + '%', width: w / 2.4 + '%', height: h / 3.2 + '%' }
})
const searchText = computed({
  get: () => screen.value.queries[phonePage.value] || '',
  set: (v) => {
    screen.value.queries[phonePage.value] = v
    screen.value.offsets[phonePage.value] = 0
  },
})
let tipTimer
watch(
  () => screen.value.tip,
  (tip) => {
    clearTimeout(tipTimer)
    if (tip)
      tipTimer = setTimeout(() => {
        screen.value.tip = ''
      }, 1900)
  },
)
const resumePhone = ref(false)
const phoneTitle = computed(
  () =>
    '许昌 · 离线演示 · ' +
    (screen.value.quick
      ? '快捷键列表'
      : screen.value.stack.at(-1) || ['人物', '设施', '移动', '功能'][screen.value.tab]),
)
const tab = ref(props.roleId.startsWith('account-') ? 3 : 0),
  query = ref(''),
  snapshot = ref(null),
  origin = ref(''),
  role = ref(props.roleId)
const { s, people, accounts, state, error, busy, load, update, book } = useDesk(() => {
  if (role.value.startsWith('account-')) {
    const p = people.value.find((p) => p.AccountID === role.value.slice(8))
    if (p) role.value = p.ID
  }
}, true)
const person = computed(() => people.value.find((p) => p.ID === role.value))
const account = computed(() =>
  accounts.value.find((a) => a.ID === (person.value?.AccountID || role.value.slice(8))),
)
const siblings = computed(() =>
  people.value.filter((p) => (account.value ? p.AccountID === account.value.ID : p.ID === person.value?.ID)),
)
const full = computed(() => people.value.filter((p) => p.Run?.State === '进行中').length >= s.me.Slots)
const mapName = computed(() => book.value?.Maps.find((m) => m.ID === person.value?.Map)?.Name)
const maps = computed(
  () =>
    book.value?.Maps.filter(
      (m) => !query.value || m.Name.includes(query.value) || String(m.ID).includes(query.value),
    ).slice(0, 40) || [],
)
const quiz = ref(null),
  choice = ref(''),
  points = ref(0),
  round = ref(0)
function question() {
  const list = book.value?.Quiz
  if (!list?.length) return
  const item = list[Math.floor(Math.random() * list.length)]
  const wrong = [...new Set(list.map((x) => x.Answer).filter((x) => x && x !== item.Answer))]
  const variants = [item.Answer]
  for (let j = 0; j < 3 && wrong.length; j++)
    variants.splice(
      Math.floor(Math.random() * (variants.length + 1)),
      0,
      wrong.splice(Math.floor(Math.random() * wrong.length), 1)[0],
    )
  quiz.value = { ...item, variants }
  choice.value = ''
}
function answer(v) {
  if (choice.value) return
  choice.value = v
  round.value++
  if (v === quiz.value.Answer) points.value++
}
const demo = ref(false),
  fixture = ref(false)
async function previewExample() {
  try {
    error.value = ''
    snapshot.value = await api('scene', example)
    origin.value = '演示数据 · 仅供预览'
    fixture.value = false
    demo.value = true
    home()
    tab.value = 0
  } catch (e) {
    error.value = e.message
  }
}
async function readFile(e) {
  const f = e.target.files?.[0]
  e.target.value = ''
  if (!f) return
  error.value = ''
  try {
    let next
    if (f.name.toLowerCase().endsWith('.json')) {
      if (f.size > 12000) throw Error('展示数据文件过大')
      const packet = JSON.parse(await f.text())
      if (
        !packet ||
        typeof packet !== 'object' ||
        Object.keys(packet).some((k) => !['Player', 'Scene'].includes(k))
      )
        throw Error('只支持人物和场景展示数据。')
      next = await api('scene', packet)
      origin.value = '协议展示数据'
    } else {
      next = parseLog(await f.slice(Math.max(0, f.size - 524288)).text())
      if (person.value && (next.Name !== person.value.Name || next.Zone !== person.value.Zone))
        throw Error('日志与当前角色不匹配')
      origin.value = '电脑版角色日志'
    }
    fixture.value = false
    snapshot.value = next
    home()
    demo.value = false
    tab.value = 0
  } catch (ex) {
    error.value = ex instanceof SyntaxError ? '文件格式无效' : ex.message
  }
}
function clear() {
  fixture.value = false
  home()
  demo.value = false
  snapshot.value = null
  origin.value = ''
  error.value = ''
}
watch(role, () => {
  phone.value = false
  resumePhone.value = false
  clear()
  tab.value = 0
})
watch(
  person,
  (p) => {
    document.title = (p?.Name || '幻三') + ' · 角色小窗'
  },
  { immediate: true },
)
const data = computed(() => snapshot.value || person.value)
const mapLabel = computed(
  () =>
    snapshot.value?.Place ||
    book.value?.Maps.find((m) => m.ID === data.value?.Map)?.Name ||
    (!snapshot.value ? mapName.value : null) ||
    '未记录地点',
)
const progress = (action, body) => update(action, body, '进度已更新')

const canvas = ref(),
  content = ref(),
  skin = shallowRef(),
  hits = shallowRef([]),
  skinError = ref(false)
const page = ref(''),
  history = ref([]),
  zone = ref(''),
  chosen = ref(''),
  index = ref(0),
  zoneIndex = ref(0)
const offset = ref(0),
  channel = ref(0),
  message = ref(''),
  exitInfo = ref()
const target = ref(0),
  command = ref(0),
  battleTab = ref(0),
  battleText = ref('演示场景，点选目标和指令可查看界面。')
const zones = computed(() => zoneList(siblings.value))
const localRoles = computed(() =>
  siblings.value.filter((p) => zoneName(p.Zone) === zone.value).sort((a, b) => a.Position - b.Position),
)
const selection = computed(() => page.value === 'zones' || page.value === 'roles')
const count = computed(() =>
  Math.max(1, Math.ceil(page.value === 'zones' ? zones.value.length / 5 : localRoles.value.length / 3)),
)
const rows = computed(() =>
  page.value === 'zones'
    ? zones.value.slice(index.value * 5, index.value * 5 + 5)
    : localRoles.value.slice(index.value * 3, index.value * 3 + 3),
)
const name = computed(() =>
  fixture.value
    ? '小将'
    : demo.value
      ? '演示角色'
      : data.value?.Name || (!snapshot.value ? person.value?.Name : '场景预览'),
)
const heading = computed(
  () =>
    ({
      status: '人物资料',
      file: '读取角色和场景',
      tasks: '任务进度',
      menu: '快捷键',
      maps: '地图索引',
      quiz: '三国答题练习',
      output: '完整输出',
      exit: '场景出口',
      zones: '选择分区',
      roles: '选择角色',
      battle: '战斗预览',
      物品: fixture.value ? '药品' : '物品',
      好友: fixture.value ? '好友(0/0)' : '好友',
    })[page.value] || page.value,
)
const menuItems = [
  ['选择分区', 'zones'],
  ['切换角色', 'switch'],
  ['人物资料', 'status'],
  ['任务进度', 'tasks'],
  ['地图索引', 'maps'],
  ['三国答题练习', 'quiz'],
  ['读取角色和场景', 'file'],
  ['许昌实机版演示', 'phone'],
  ['洛阳电脑版演示', 'fixture'],
  ['战斗预览', 'battle'],
]
const view = computed(() => ({
  data: data.value,
  name: name.value,
  fixture: fixture.value,
  preview: !!snapshot.value,
  title: data.value ? mapLabel.value : '幻三 · 尚未进入角色',
  status: snapshot.value
    ? origin.value + ' · 点击返回档案'
    : person.value
      ? (person.value.Zone || '未填区服') + ' · 离线档案 · 点击切换分区'
      : '未连接游戏 · 点击选择分区',
  heading: heading.value,
  tab: tab.value,
  page: page.value,
  offset: offset.value,
  channel: channel.value,
  message: message.value,
  zone: zone.value,
  chosen: chosen.value,
  index: index.value,
  count: count.value,
  rows: rows.value,
  note:
    page.value === 'zones'
      ? (zones.value.find((z) => z.name === zone.value)?.group || '选择分区') + ' · 离线档案'
      : zone.value + (localRoles.value.length ? ' · 仅打开离线档案' : ' · 请先在账号管理添加角色'),
  target: target.value,
  command: command.value,
  battleTab: battleTab.value,
  battleText: battleText.value,
}))
watchEffect(
  () => {
    if (canvas.value && skin.value)
      hits.value = phone.value
        ? drawPhone(canvas.value, skin.value, screen.value, book.value)
        : drawGame(canvas.value, skin.value, view.value)
  },
  { flush: 'post' },
)
function reload() {
  location.reload()
}
function flip(label) {
  const b = hits.value.find((b) => b.label === label)
  if (!b) return false
  deviceAction(b.action)
  return true
}
let lastWheel = 0
function wheel(e) {
  if (!phone.value || !e.deltaY || e.ctrlKey || e.target.tagName === 'INPUT') return
  const now = performance.now()
  if (now - lastWheel < 220) return
  if (flip(e.deltaY > 0 ? '↓' : '↑')) lastWheel = now
}
function key(e) {
  if (phone.value) {
    if (e.isComposing || e.altKey || e.ctrlKey || e.metaKey || e.repeat) return
    if (e.target.tagName === 'INPUT') {
      if (e.key === 'Escape' || e.key === 'Enter') {
        e.preventDefault()
        e.target.blur()
      }
      return
    }
    if (e.key === 'Escape') {
      e.preventDefault()
      deviceAction('返回')
      return
    }
    if (['ArrowDown', 'PageDown', 'ArrowUp', 'PageUp'].includes(e.key)) {
      if (flip(e.key.endsWith('Down') ? '↓' : '↑')) e.preventDefault()
      return
    }
    if (!phonePage.value || screen.value.quick) {
      const action = shortcutAction(e.key)
      if (action) {
        e.preventDefault()
        deviceAction(action)
      } else if (!screen.value.quick && ['ArrowLeft', 'ArrowRight'].includes(e.key)) {
        e.preventDefault()
        deviceAction('页签:' + ((screen.value.tab + (e.key === 'ArrowRight' ? 1 : 3)) % 4))
      }
    }
    return
  }
  if (e.key === 'Escape' && page.value) {
    e.preventDefault()
    back()
  }
}
onMounted(async () => {
  window.addEventListener('keydown', key)
  try {
    skin.value = await loadSkin()
  } catch {
    skinError.value = true
  }
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', key)
  clearTimeout(tipTimer)
})
function home() {
  resumePhone.value = false
  history.value = []
  page.value = ''
  message.value = ''
  offset.value = 0
}
function go(next) {
  if (page.value === next) return
  if (page.value) history.value.push(page.value)
  page.value = next
}
function back() {
  if (resumePhone.value && !history.value.length) {
    page.value = ''
    resumePhone.value = false
    phone.value = true
    return
  }
  if (page.value === 'roles' && history.value.at(-1) === 'zones') index.value = zoneIndex.value
  page.value = history.value.pop() || ''
}
function showFixture() {
  clear()
  fixture.value = true
  // GameSurfaceVerify.inc, separate from the signed-in account and its progress.
  snapshot.value = {
    Name: '小将',
    Level: 23,
    Job: '武士',
    HP: 380,
    HPMax: 700,
    MP: 90,
    MPMax: 160,
    Wallet: 0,
    Gold: 0,
    Experience: 9182,
    Place: '洛阳',
    Facilities: ['医馆', '钱庄', '馆驿', '市场', '广场', '官府', '战场'],
    Exits: [{ Name: '洛阳郊外' }],
  }
  origin.value = '电脑版演示'
  tab.value = 0
}
function openZones() {
  zone.value = zoneName(person.value?.Zone) || zones.value[0].name
  index.value = Math.floor(
    Math.max(
      0,
      zones.value.findIndex((z) => z.name === zone.value),
    ) / 5,
  )
  go('zones')
}
function roles() {
  zoneIndex.value = index.value
  const pos = Math.max(
    0,
    localRoles.value.findIndex((p) => p.ID === role.value),
  )
  index.value = Math.floor(pos / 3)
  chosen.value = localRoles.value[pos]?.ID || ''
  go('roles')
}
function deviceAction(action) {
  const destination = phoneAction(screen.value, action)
  if (!destination) return
  if (destination === 'maps') query.value = mapQuery(phonePage.value)
  clear()
  phone.value = false
  if (destination !== 'desk') {
    resumePhone.value = true
    go(destination)
  }
}
function act(action) {
  if (phone.value) {
    deviceAction(action)
    return
  }
  if (action === 'phone') {
    clear()
    screen.value = phoneState()
    phone.value = true
    return
  }
  const [key, arg] = action.split(':')
  switch (key) {
    case 'refresh':
      load().then((ok) => {
        if (ok) message.value = '已刷新本账号的离线档案。'
      })
      break
    case 'clear':
      clear()
      break
    case 'back':
      back()
      break
    case 'up':
    case 'down':
      content.value?.scrollBy({
        top: content.value.clientHeight * (key === 'up' ? -0.8 : 0.8),
        behavior: 'smooth',
      })
      break
    case 'tab':
      tab.value = Number(arg)
      offset.value = 0
      message.value = ''
      break
    case 'more':
      offset.value = (offset.value + 1) % Math.ceil((data.value?.Exits?.length || 1) / 6)
      break
    case 'chat':
      channel.value = Number(arg)
      message.value = '频道未连接，暂无在线消息。'
      break
    case 'fixture':
      showFixture()
      break
    case 'exit':
      exitInfo.value = data.value.Exits[Number(arg)]
      go('exit')
      break
    case 'nav':
      if (arg === '登出') {
        if (snapshot.value) clear()
        else openZones()
        break
      }
      go({ 状态: 'status', 任务: 'tasks', 攻略: 'maps', 战场: 'battle' }[arg] || arg)
      break
    case 'zones':
      openZones()
      break
    case 'switch':
      if (!person.value?.Zone) openZones()
      else {
        zone.value = zoneName(person.value.Zone)
        roles()
      }
      break
    case 'zone':
      zone.value = rows.value[Number(arg)].name
      break
    case 'role':
      chosen.value = rows.value[Number(arg)].ID
      break
    case 'next':
    case 'prev':
      index.value = Math.max(0, Math.min(count.value - 1, index.value + (key === 'next' ? 1 : -1)))
      if (page.value === 'zones') zone.value = rows.value[0]?.name
      else chosen.value = rows.value[0]?.ID
      break
    case 'enter':
      if (page.value === 'zones') roles()
      else if (localRoles.value.some((p) => p.ID === chosen.value)) {
        clear()
        role.value = chosen.value
        tab.value = 0
      }
      break
    case 'cmd':
      command.value = Number(arg)
      battleTab.value = 0
      battleText.value =
        '已选「' +
        ['攻击', '技能', '招降', '物品', '招将', '逃跑', '防御'][command.value] +
        '」· 演示不发送指令。'
      break
    case 'target':
      target.value = Number(arg)
      battleTab.value = 0
      battleText.value =
        target.value === 3
          ? '小将 · 气血 1461/1721 · 精力 1124/1124'
          : '流民 ' + (target.value + 1) + ' · 气血 509/509 · 精力 50/50'
      break
    case 'battleChat':
      battleTab.value = Number(arg)
      break
    case 'output':
      if (page.value === 'output') back()
      else go('output')
      break
    default:
      go(key)
  }
}
</script>
<template>
  <main class="game-stage">
    <div v-if="skinError || !state || !skin || (!person && !account)" class="loading">
      <p>
        {{
          skinError
            ? '小窗素材加载失败。'
            : error || (!state || !skin ? '正在加载游戏界面…' : '找不到角色，请从账号管理重新打开。')
        }}
      </p>
      <button v-if="skinError || error" @click="reload">重新加载</button>
    </div>
    <div
      v-else
      class="surface"
      :class="{ phone }"
      :aria-label="phone ? phoneTitle : heading || '游戏场景'"
      @wheel.passive="wheel"
    >
      <canvas
        ref="canvas"
        :width="phone ? phoneWidth : 720"
        :height="phone ? phoneHeight : 1280"
        :aria-label="phone ? phoneTitle : view.title + ' · ' + view.status"
      ></canvas>
      <button
        v-for="(b, i) in hits"
        :key="page + '-' + b.action + '-' + b.label + i"
        type="button"
        class="game-hit"
        :style="b.style"
        :aria-label="b.label"
        :aria-pressed="b.pressed"
        :disabled="b.disabled"
        @click="act(b.action)"
      ></button>
      <input
        v-if="field"
        :key="phonePage"
        class="game-query"
        :style="fieldStyle"
        :aria-label="field.label"
        :placeholder="field.w > 100 ? field.label : ''"
        v-model="searchText"
        maxlength="20"
        type="search"
        autocomplete="off"
      />
      <div aria-live="polite" class="sr-status">
        <template v-if="phone">{{ phoneTitle }} {{ screen.tip }}</template>
        <template v-else
          >{{ view.title }} {{ view.status }} {{ heading }} {{ message }}
          {{ selection ? view.note : '' }}</template
        >
      </div>
      <section
        ref="content"
        :key="page"
        v-if="!phone && page && !selection && page !== 'battle'"
        class="game-page"
        :aria-label="heading"
      >
        <template v-if="page === 'menu'">
          <button v-for="[label, action] in menuItems" :key="action" class="game-row" @click="act(action)">
            {{ label }}
          </button>
          <button v-if="snapshot" class="game-row" @click="clear">返回档案</button>
        </template>
        <GameFixturePage v-else-if="fixture && ['物品', '副将', '好友'].includes(page)" :page="page" />
        <template v-else-if="page === 'status' || page === 'output'">
          <div class="game-row">
            {{ name || '未进角色' }}　{{ data?.Zone || (!snapshot && person?.Zone) || '' }}
          </div>
          <div class="game-row">{{ mapLabel }}　{{ data?.Job }}</div>
          <div v-if="data">
            <div
              class="game-row"
              v-for="[key, value] in [
                ['等级', data.Level || '—'],
                ['体力', data.Stamina ?? '—'],
                ['随身银两', data.Wallet ?? '—'],
                ['钱庄余额', data.Bank ?? '—'],
                ['气血', data.HPMax ? data.HP + ' / ' + data.HPMax : '—'],
                ['精力', data.MPMax ? data.MP + ' / ' + data.MPMax : '—'],
              ]"
              :key="key"
            >
              {{ key }}　{{ value }}
            </div>
          </div>
          <p>
            {{
              snapshot
                ? origin + '，不会改写档案。'
                : person
                  ? '当前显示保存的角色档案。'
                  : '请先在账号管理中添加角色。'
            }}未连接游戏服务器。
          </p>
          <template v-if="page === 'output'">
            <p>场景设施　{{ data?.Facilities?.join('、') || '未读取' }}</p>
            <p>场景出口　{{ data?.Exits?.map((e) => e.Name).join('、') || '未读取' }}</p>
          </template>
          <button class="game-row" @click="openZones">选择分区</button>
          <button class="game-row" @click="go('file')">读取资料</button>
          <button v-if="snapshot" class="game-row" @click="clear">返回档案</button>
        </template>
        <template v-else-if="page === 'tasks'">
          <PlanProgress
            v-if="person?.Run && !snapshot"
            :person="person"
            :expired="s.expired"
            :busy="busy"
            :slots-full="full"
            @progress="progress"
          />
          <p class="desk-note" v-else-if="person && !snapshot">暂无计划。请在主窗口设置任务并生成计划。</p>

          <p v-if="snapshot || !person">返回自己的角色档案后可查看任务进度。</p>
        </template>
        <template v-else-if="page === 'exit'">
          <div class="game-row">{{ exitInfo?.Name }} {{ exitInfo?.Map ? '#' + exitInfo.Map : '' }}</div>
          <p>当前为场景预览，无法移动角色。</p>
          <button class="game-row" @click="go('maps')">地图索引</button>
        </template>
        <template v-else-if="page === 'maps'">
          <input v-model.trim="query" placeholder="地图名称或编号" aria-label="查找地图" />
          <div class="game-row" v-for="m in maps" :key="m.ID">{{ m.Name }}　#{{ m.ID }}</div>
          <p v-if="!maps.length">没有匹配的地图</p>
        </template>
        <template v-else-if="page === 'quiz'">
          <section class="activity" v-if="book?.Quiz?.length">
            <div class="row">
              <h2 class="grow">三国答题练习</h2>
              <span class="tag">答对 {{ points }} / {{ round }}</span>
            </div>
            <template v-if="quiz"
              ><h3>{{ quiz.Question }}</h3>
              <div class="quiz-buttons">
                <button
                  v-for="v in quiz.variants"
                  :disabled="!!choice"
                  :key="v"
                  :class="{ picked: choice && v === quiz.Answer }"
                  @click="answer(v)"
                >
                  {{ v }}
                </button>
              </div>
              <p v-if="choice">
                {{ choice === quiz.Answer ? '答对了' : '正确答案是 ' + quiz.Answer }}
              </p></template
            >
            <button v-if="!quiz || choice" class="primary" @click="question">
              <ScrollText />{{ quiz ? '下一题' : '开始答题' }}
            </button>
            <p>使用原项目的题库练习，成绩只在本窗口显示。</p>
          </section>
          <p v-else>暂无题库。</p>
        </template>
        <template v-else-if="page === 'file'">
          <button @click="act('phone')" class="game-row">许昌实机版演示</button>
          <button @click="showFixture" class="game-row">洛阳电脑版演示</button>
          <button @click="previewExample" class="game-row">查看演示数据</button>
          <label class="game-row file-input"
            ><FileUp :size="17" /> 选择资料文件<input type="file" @change="readFile" accept=".log,.txt,.json"
          /></label>
          <p>支持电脑版角色日志和只含人物、场景的 JSON 文件。日志在浏览器解析，展示数据由云端只读解析。</p>
          <p>请勿上传账号、密码或完整通信记录。</p>
        </template>
        <template v-else>
          <p>当前为离线界面。「{{ page }}」需要游戏实时数据，尚未接入。</p>
          <button class="game-row" @click="go('menu')">快捷键</button>
        </template>
      </section>
      <button v-if="error" class="game-error" @click="error = ''">{{ error }}　×</button>
    </div>
  </main>
</template>
<style scoped>
.game-stage {
  position: fixed;
  inset: 0;
  display: grid;
  place-items: center;
  overflow: hidden;
  background: #0d1217;
  color: white;
}
.surface {
  width: min(100vw, 56.25dvh);
  aspect-ratio: 9/16;
  position: relative;
  background: #00002f;
  container-type: inline-size;
}
.surface.phone {
  width: min(100vw, 58.934426dvh);
  aspect-ratio: 719/1220;
}
.surface input.game-query {
  position: absolute;
  display: block;
  padding: 0 0.7cqw;
  min-height: 0;
  min-width: 0;
  border: 1px inset #a59abb;
  border-radius: 0;
  background: white;
  color: #160b27;
  font:
    4.3cqw/1.1 SimHei,
    sans-serif;
  margin: 0;
}
.surface input.game-query:focus {
  outline: 2px solid #ffed72;
}
canvas {
  display: block;
  width: 100%;
  height: 100%;
  image-rendering: pixelated;
}
.surface .game-hit {
  position: absolute;
  display: block;
  min-width: 0;
  min-height: 0;
  padding: 0;
  margin: 0;
  border: 0;
  border-radius: 0;
  box-shadow: none;
  background: transparent;
  transition: none;
  cursor: pointer;
  touch-action: manipulation;
}
.surface .game-hit:hover:not(:disabled) {
  background: #ffdc5714;
}
.surface .game-hit:active:not(:disabled) {
  background: #ffdc5730;
}
.surface .game-hit:focus-visible {
  outline: 2px solid #ffdf76;
  outline-offset: -2px;
}
.surface .game-hit:disabled {
  cursor: default;
}
.sr-status,
.file-input input {
  position: absolute;
  width: 1px;
  height: 1px;
  clip-path: inset(50%);
  overflow: hidden;
}
.game-page {
  position: absolute;
  left: 9.58333%;
  top: 19.6875%;
  width: 80.83333%;
  height: 70.9375%;
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
  scrollbar-color: #c38eb7 #310031;
  font:
    5.25cqw/1.45 SimHei,
    'Microsoft YaHei',
    sans-serif;
  color: #fff;
  overflow-wrap: anywhere;
}
.game-page .game-row {
  display: block;
  color: #fff;
  width: 100%;
  border: 0;
  box-shadow: none;
  min-height: 0;
  border-radius: 0;
  text-align: left;
  font: inherit;
  line-height: 1.3;
  background: transparent;
  margin: 0;
  padding: 2.4cqw 3cqw;
}
.game-page .game-row:nth-child(odd) {
  background: #634163;
}
.game-page button.game-row,
.game-page label.game-row {
  cursor: pointer;
  color: #ffeb79;
}
.game-page button.game-row:hover,
.game-page label.game-row:hover,
.file-input:focus-within {
  background: #805581;
}
.game-page p,
.game-page h3 {
  margin: 0;
  padding: 2.6cqw;
  color: #f1e1ff;
  font: inherit;
}
.game-page input:not([type='file']) {
  border-radius: 0;
  width: 100%;
  margin: 0 0 1cqw;
  font-size: 4.2cqw;
  color: #192027;
  background: #fff;
}
.game-page .activity h2 {
  color: white;
  font-size: 5cqw;
  margin: 1cqw 0;
}
.game-page .activity button {
  color: #310031;
  font-size: 4cqw;
  padding: 1.5cqw;
  background: #ffe8ae;
  border-radius: 2px;
}
.game-page .activity button.picked {
  background: #aaff89;
  opacity: 1;
}
.game-page :deep(.flow-progress) {
  font: 14px/1.5 system-ui;
  color: #153b32;
  overflow-wrap: anywhere;
  border-radius: 0;
  padding: 8px;
}
.game-page :deep(.flow-progress p) {
  font: inherit;
  color: inherit;
}
.game-page :deep(.flow-progress .row) {
  flex-wrap: wrap;
}
.game-error {
  position: absolute;
  left: 2%;
  bottom: 1%;
  width: 96%;
  height: auto;
  white-space: normal;
  background: #7f2020;
  color: white;
  z-index: 2;
}
.loading {
  padding: 20px;
}
</style>
