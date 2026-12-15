<script setup>
import { computed, ref, onUnmounted, watch } from 'vue'
import { api } from './cloud'
import { canUse, copy, taskNames, useDesk, openPlayer } from './desk'
import {
  ChevronUp,
  ChevronDown,
  Play,
  Check,
  Save,
  X,
  Plus,
  SlidersHorizontal,
  UserRound,
  PanelsTopLeft,
  ArrowRight,
  Route,
  RotateCcw,
} from 'lucide-vue-next'
import PlanProgress from './PlanProgress.vue'
import './desk.css'
const props = defineProps({ roleId: String })
const emit = defineEmits(['advanced', 'selected', 'accounts'])
const selected = ref(''),
  cfg = ref(null),
  baseline = ref(''),
  suggested = ref(false),
  info = ref(null),
  loading = ref(false),
  expanded = ref(false),
  editing = ref(''),
  routeQuery = ref(''),
  mapQuery = ref('')
const dirty = computed(() => !!cfg.value && JSON.stringify(cfg.value) !== baseline.value)
const { s, state, people, busy, error, load, update, book, loginFor } = useDesk(
  () => bind(people.value.find((p) => p.ID === (selected.value || props.roleId)) || people.value[0]),
  true,
  () => !dirty.value,
)
const person = computed(() => people.value.find((p) => p.ID === selected.value))
const running = computed(() => people.value.filter((p) => p.Run?.State === '进行中').length)
const active = computed(() => !!person.value?.Run && person.value.Run.State !== '已完成')
const full = computed(() => running.value >= s.me.Slots)
const allowed = (k) => canUse(s.me, taskNames.indexOf(k))
const targets = computed(() => [3, 10, 15, 24].filter((n) => n > person.value?.Level))
const mapName = (id) => book.value?.Maps.find((m) => m.ID === id)?.Name || (id ? '地图 #' + id : '未选择')
const maps = computed(
  () =>
    book.value?.Maps.filter(
      (m) =>
        !mapQuery.value ||
        String(m.ID).includes(mapQuery.value.trim()) ||
        m.Name.includes(mapQuery.value.trim()),
    ).slice(0, 60) || [],
)
const presets = computed(() => {
  const level = person.value?.Level || 1
  const result = []
  if (allowed('自动升级') && level < 24) {
    const goal = level < 10 ? 10 : level < 15 ? 15 : 24
    result.push({
      name: '阶段升级',
      detail: level + ' 级 → ' + goal + ' 级 · 自动匹配起点',
      tasks: ['自动升级'],
      values: { Target: goal, Start: 0, Master: 0 },
    })
  }
  if (allowed('跑环'))
    result.push({
      name: '日常跑环',
      detail: '第一阶段 · 完成 10 环',
      tasks: ['跑环'],
      values: { Tier: 1, Rings: 10, RingHint: '' },
    })
  if (level >= 15 && allowed('刷怪'))
    result.push({
      name: '练级刷怪',
      detail: '按当前等级选路线 · 20 场',
      tasks: ['刷怪'],
      values: { GrindTarget: 0, GrindMap: 0, GrindCount: 20, Reserve: 3 },
    })
  if (allowed('跑环') && allowed('挖宝'))
    result.push({
      name: '日常组合',
      detail: '跑环 10 次 → 挖宝 5 次',
      tasks: ['跑环', '挖宝'],
      values: { Tier: 1, Rings: 10, RingHint: '', DigCount: 5 },
    })
  return result
})
const descriptions = {
  挤区: '不填目标区服时，使用角色档案中的区服。',
  自动升级: '默认从当前等级段的第一步开始。已做过部分任务时，可指定从哪一步接着做。',
  跑环: '按实际完成环数分次确认。没有指定委托时可留空。',
  挖宝: '挖宝时段为北京时间 09:00–13:00。请核对地图和铲子数量。',
  刷怪: '15 级起可用等级推荐。场次填 0 时按剩余体力结束。',
  移动地图: '搜索并选择目的地，再把本项移动到需要到达的任务之前。',
  邮寄: '记录收件信息，确认后请在游戏内自行发送。',
}
function summary(k) {
  const c = cfg.value
  return {
    挤区: c.Zones || person.value.Zone || '需填写区服',
    自动升级: '目标 ' + c.Target + ' 级' + (c.Start ? ' · 从第 ' + c.Start + ' 步开始' : ''),
    跑环: '第 ' + c.Tier + ' 阶段 · ' + c.Rings + ' 环',
    挖宝: mapName(c.DigMap) + ' · ' + c.DigCount + ' 次',
    刷怪: (c.GrindCount ? c.GrindCount + ' 场' : '按体力') + ' · 保留 ' + c.Reserve + ' 体力',
    移动地图: mapName(c.Map),
    邮寄: c.Item && c.Recipient ? c.Item + ' × ' + c.Quantity : '需填写收件人和物品',
  }[k]
}
function bind(p) {
  error.value = ''
  expanded.value = false
  routeQuery.value = ''
  mapQuery.value = ''
  selected.value = p?.ID || ''
  if (!p) {
    cfg.value = null
    return
  }
  emit('selected', p.ID)
  const c = copy(p.Settings)
  c.Tasks = c.Ordered ? c.Tasks || [] : taskNames.filter((k) => c.Tasks?.includes(k))
  c.Ordered = true
  suggested.value = c.Tasks.includes('自动升级') && c.Target <= p.Level
  if (suggested.value) {
    c.Start = 0
    if (targets.value.length) c.Target = targets.value[0]
    else c.Tasks = c.Tasks.filter((k) => k !== '自动升级')
  }
  cfg.value = c
  baseline.value = JSON.stringify(c)
  editing.value = c.Tasks[0] || ''
}
function mayLeave() {
  return !busy.value && (!dirty.value || confirm('新任务设置还没保存，确定放弃本次改动吗？'))
}
function change(e) {
  if (!mayLeave()) {
    e.target.value = selected.value
    return
  }
  bind(people.value.find((p) => p.ID === e.target.value))
}
function refresh() {
  if (mayLeave()) load()
}
function before(e) {
  if (dirty.value) {
    e.preventDefault()
    e.returnValue = ''
  }
}
window.addEventListener('beforeunload', before)
defineExpose({ mayLeave, refresh })
let timer,
  sequence = 0
watch(
  [cfg, person],
  () => {
    clearTimeout(timer)
    const version = ++sequence
    info.value = null
    if (!cfg.value || !person.value || active.value || !cfg.value.Tasks.length) {
      loading.value = false
      return
    }
    loading.value = true
    timer = setTimeout(async () => {
      const { Level, Zone, Position, Wallet, Bank, Uses } = person.value
      try {
        const out = await api('preview', {
          Profile: { Level, Zone, Position, Wallet, Bank, Uses },
          Config: cfg.value,
        })
        if (version === sequence) info.value = out
      } catch (e) {
        if (version === sequence) info.value = { Problems: [e.message], Steps: [] }
      } finally {
        if (version === sequence) loading.value = false
      }
    }, 180)
  },
  { deep: true, flush: 'sync' },
)
onUnmounted(() => {
  sequence++
  clearTimeout(timer)
  window.removeEventListener('beforeunload', before)
})
function preset(option) {
  if (dirty.value && !confirm('使用这个组合会替换当前未保存的任务选择，继续吗？')) return
  const base = JSON.parse(baseline.value)
  routeQuery.value = ''
  cfg.value = { ...base, ...option.values, Tasks: [...option.tasks] }
  editing.value = option.tasks[0] || ''
  expanded.value = false
}
const fields = {
  挤区: ['Zones'],
  自动升级: ['Target', 'Start', 'Master'],
  跑环: ['Tier', 'Rings', 'RingHint'],
  挖宝: ['DigMap', 'DigCount'],
  刷怪: ['GrindMap', 'GrindTarget', 'Reserve', 'GrindCount'],
  移动地图: ['Map'],
  邮寄: ['Recipient', 'Item', 'Quantity'],
}
function toggle(k) {
  if (k === '自动升级') routeQuery.value = ''
  if (cfg.value.Tasks.includes(k)) {
    cfg.value.Tasks = cfg.value.Tasks.filter((x) => x !== k)
    const saved = JSON.parse(baseline.value)
    for (const field of fields[k]) cfg.value[field] = saved[field]
    if (editing.value === k) editing.value = cfg.value.Tasks[0] || ''
  } else {
    cfg.value.Tasks.push(k)
    editing.value = k
    if (k === '自动升级' && cfg.value.Target <= person.value.Level && targets.value.length) {
      cfg.value.Target = targets.value[0]
      cfg.value.Start = 0
    }
  }
  expanded.value = false
}
function reorder(i, d) {
  const list = [...cfg.value.Tasks]
  list.splice(i + d, 0, ...list.splice(i, 1))
  cfg.value.Tasks = list
}
function selectGrind(e) {
  const g = book.value.Grind[Number(e.target.value)]
  cfg.value.GrindMap = g?.Map || 0
  cfg.value.GrindTarget = g?.Target || 0
}
const missing = computed(() => cfg.value?.Tasks.filter((k) => !allowed(k)) || [])
const problems = computed(() => {
  if (!cfg.value?.Tasks.length) return ['请选择一个组合，或添加下方的任务。']
  if (missing.value.length) return ['请移除当前套餐未授权的任务：' + missing.value.join('、')]
  if (cfg.value.Tasks.includes('自动升级') && cfg.value.Target <= person.value.Level)
    return ['角色已达到目标等级，请调整目标或移除自动升级。']
  return info.value?.Problems || []
})
const steps = computed(() => info.value?.Steps || [])
const startMatches = computed(() => {
  const q = routeQuery.value.trim()
  if (!q || !person.value || !info.value?.UpgradeEnd) return []
  const matching = []
  const types = {
    Talk: '对话',
    Fight: '战斗',
    Move: '移动',
    Equip: '装备',
    Gate: '等级',
    Restore: '恢复',
    Stamina: '体力',
  }
  for (const [i, step] of book.value.Steps.slice(0, info.value.UpgradeEnd).entries()) {
    if (step.Max && person.value.Level >= step.Max) continue
    const title = [types[step.Kind], step.Name, step.Map ? mapName(step.Map) : ''].filter(Boolean).join(' · ')
    if (/^\d+$/.test(q) ? i + 1 === Number(q) : title.includes(q)) matching.push({ no: i + 1, title })
  }
  return matching
})
function startAt(n) {
  cfg.value.Start = n
  routeQuery.value = ''
}
async function commit(start) {
  if (
    loading.value ||
    problems.value.length ||
    !steps.value.length ||
    busy.value ||
    active.value ||
    s.expired ||
    (start && full.value)
  )
    return
  const id = person.value.ID
  if (
    await update(
      start ? 'schedule' : 'save',
      { IDs: [id], Config: cfg.value },
      start ? '已生成计划，请按步骤确认进度' : '已保存本角色的任务设置',
    )
  )
    bind(people.value.find((p) => p.ID === id))
}
async function progress(action, data) {
  if (dirty.value && !mayLeave()) return
  if (await update(action, data, '已更新计划进度')) bind(person.value)
}
</script>
<template>
  <div class="desk stack">
    <div v-if="error" class="desk-note problem">{{ error }} <button @click="refresh">刷新数据</button></div>
    <section v-if="state && !person" class="card desk-empty">
      <div class="desk-crest"><Route /></div>
      <h2>先选一个角色，才能安排任务</h2>
      <p>
        在账号管理中{{
          state.GameAccounts?.length ? '为冒泡账号添加角色' : '添加冒泡账号和角色'
        }}，然后点击角色旁的「设置任务」。
      </p>
      <div class="row flexrow">
        <button class="primary" @click="emit('accounts')">前往账号管理<ArrowRight /></button
        ><button @click="emit('advanced', '')">批量导入角色</button>
      </div>
    </section>
    <p class="pad" v-else-if="!state && !error">正在加载任务和角色…</p>
    <template v-if="person && cfg">
      <section class="card role-picker">
        <div class="role-choice">
          <label for="desk-role"><span class="ordinal">1</span> 选择角色</label>
          <select id="desk-role" :value="selected" :disabled="busy" @change="change">
            <option v-for="p in people" :value="p.ID" :key="p.ID">
              {{ p.Name }} · {{ p.Level }} 级 · {{ p.Zone || '未填区服' }} · {{ loginFor(p.AccountID) }}
            </option>
          </select>
        </div>
        <div class="row flexrow">
          <button class="link" @click="emit('accounts')"><UserRound />账号管理</button
          ><button @click="openPlayer(person.ID)"><PanelsTopLeft />小窗</button
          ><button @click="emit('advanced', person.ID)"><SlidersHorizontal />高级设置</button>
        </div>
      </section>
      <PlanProgress
        v-if="person.Run"
        :person="person"
        :busy="busy"
        :slots-full="full"
        :expired="s.expired"
        @progress="progress"
      />
      <div v-if="active" class="desk-note">
        当前计划使用生成时的设置。结束或完成它后，即可为这个角色重新搭配任务。
      </div>
      <div v-else class="guide-columns">
        <section class="card guide-builder">
          <div class="desk-head">
            <h2><span class="ordinal">2</span> 搭配任务</h2>
            <button class="link" :disabled="!dirty || busy" @click="bind(person)"><RotateCcw />还原设置</button>
          </div>
          <fieldset class="guide-body" :disabled="busy">
            <h3 v-if="presets.length">按目标选择组合</h3>
            <div class="plan-presets">
              <button v-for="o in presets" :key="o.name" @click="preset(o)">
                <b>{{ o.name }}</b
                ><small>{{ o.detail }}</small>
              </button>
            </div>
            <h3>自选任务 <small>点一次加入，再点移除</small></h3>
            <div class="task-options">
              <button
                v-for="k in taskNames.filter((k) => allowed(k) || cfg.Tasks.includes(k))"
                :key="k"
                @click="toggle(k)"
                :disabled="k === '自动升级' && !targets.length && !cfg.Tasks.includes(k)"
                :aria-pressed="cfg.Tasks.includes(k)"
                :class="{ picked: cfg.Tasks.includes(k) }"
              >
                <Check v-if="cfg.Tasks.includes(k)" /><Plus v-else />{{ k }}
              </button>
            </div>
            <p v-if="!targets.length && allowed('自动升级')">升级路线已到 24 级，可选择跑环或刷怪。</p>
            <h3>任务顺序 <small>用上下箭头调整，点任务名设置参数</small></h3>
            <p v-if="!cfg.Tasks.length" class="desk-note">还没选择任务。先点上面的组合或任务名称。</p>
            <div v-for="(k, i) in cfg.Tasks" :key="k" :class="['ordered-task', { editing: editing === k }]">
              <div class="task-row">
                <button class="task-name" @click="editing = editing === k ? '' : k">
                  <b>{{ i + 1 }}　{{ k }}</b
                  ><small>{{ summary(k) }}</small>
                </button>
                <button class="icon" :disabled="i === 0" :aria-label="'上移' + k" @click="reorder(i, -1)">
                  <ChevronUp />
                </button>
                <button
                  class="icon"
                  :disabled="i + 1 === cfg.Tasks.length"
                  :aria-label="'下移' + k"
                  @click="reorder(i, 1)"
                >
                  <ChevronDown />
                </button>
                <button class="icon" :aria-label="'移除' + k" @click="toggle(k)"><X /></button>
              </div>
              <div class="task-fields" v-if="editing === k">
                <p class="wide">{{ descriptions[k] }}</p>
                <label v-if="k === '挤区'" class="wide"
                  >目标区服<input v-model.trim="cfg.Zones" :placeholder="person.Zone || '输入区服名'"
                /></label>
                <template v-else-if="k === '自动升级'"
                  ><label
                    >目标等级<select v-model="cfg.Target" @change="startAt(0)">
                      <option v-for="n in targets" :key="n" :value="n">{{ n }} 级</option>
                    </select></label
                  >
                  <button v-if="cfg.Start" @click="startAt(0)">恢复自动起点</button>
                  <template v-if="cfg.Target > 3">
                    <label class="wide"
                      >指定起点（选填）
                      <input
                        v-model.trim="routeQuery"
                        type="search"
                        placeholder="输入人物、任务名称或原路线步骤号"
                        maxlength="64"
                      />
                    </label>
                    <div class="wide start-results" v-if="routeQuery && !loading">
                      <p v-if="startMatches.length">找到 {{ startMatches.length }} 步，点击要继续的那一步。</p>
                      <p v-else>没有匹配的可用步骤。请核对目标等级、步骤号或名称。</p>
                      <button v-for="item in startMatches" :key="item.no" @click="startAt(item.no)">
                        第 {{ item.no }} 步 · {{ item.title }}
                      </button>
                    </div>
                    <p v-else-if="!loading && info?.UpgradeEnd" class="wide">
                      {{ cfg.Start ? '指定' : '自动' }}起点 · 第 {{ cfg.Start || info.Window[0] }} 步 ·
                      {{ book.Steps[(cfg.Start || info.Window[0]) - 1]?.Name }}
                    </p>
                  </template></template
                >
                <template v-else-if="k === '跑环'">
                  <label
                    >阶段<select v-model="cfg.Tier">
                      <option v-for="n in 3" :key="n" :value="n">第 {{ n }} 阶段</option>
                    </select></label
                  >
                  <label>环数<input type="number" v-model.number="cfg.Rings" min="1" max="10000" /></label>
                  <label class="wide"
                    >委托关键词（选填）<input
                      v-model.trim="cfg.RingHint"
                      maxlength="240"
                      placeholder="填写任务中的人物或地点"
                  /></label>
                </template>
                <template v-else-if="k === '挖宝'"
                  ><label
                    >挖宝次数<input type="number" min="1" max="200" v-model.number="cfg.DigCount"
                  /></label>
                  <label>挖宝地图编号<input type="number" min="1" v-model.number="cfg.DigMap" /></label>
                  <p class="wide">{{ mapName(cfg.DigMap) }} · {{ info?.Period }} · 目标银两 {{ cfg.Silver }}</p>
                </template>
                <template v-else-if="k === '刷怪'">
                  <label class="wide"
                    >刷怪地点<select
                      :value="
                        book.Grind.findIndex((g) => g.Map === cfg.GrindMap && g.Target === cfg.GrindTarget)
                      "
                      @change="selectGrind"
                    >
                      <option value="-1">
                        {{ info?.Recommendation ? '等级推荐 · ' + info.Recommendation.Name : '请选择路线' }}
                      </option>
                      <option v-for="(g, j) in book.Grind" :value="j" :key="j">
                        {{ g.Level }} 级 · {{ g.Place }} · {{ g.Name }}
                      </option>
                    </select></label
                  >
                  <label
                    >目标场次<input type="number" min="0" max="10000" v-model.number="cfg.GrindCount"
                  /></label>
                  <label>保留体力<input type="number" min="0" v-model.number="cfg.Reserve" /></label>
                </template>
                <template v-else-if="k === '移动地图'"
                  ><label class="wide"
                    >搜索地图<input v-model.trim="mapQuery" placeholder="地图名称或编号"
                  /></label>
                  <label class="wide"
                    >目的地<select v-model="cfg.Map">
                      <option :value="0">选择地图</option>
                      <option v-if="cfg.Map && !maps.some((x) => x.ID === cfg.Map)" :value="cfg.Map">
                        {{ mapName(cfg.Map) }}
                      </option>
                      <option v-for="m in maps" :key="m.ID" :value="m.ID">{{ m.Name }} #{{ m.ID }}</option>
                    </select></label
                  >
                </template>
                <template v-else-if="k === '邮寄'"
                  ><label>收件角色 ID<input type="number" min="1" v-model.number="cfg.Recipient" /></label
                  ><label>物品全名<input v-model.trim="cfg.Item" maxlength="63" /></label
                  ><label>数量<input type="number" min="1" max="99" v-model.number="cfg.Quantity" /></label
                ></template>
              </div>
            </div>
            <p class="desk-note">需要设置跑环限价、战斗策略或批量操作时，请使用高级设置。</p>
          </fieldset>
        </section>
        <section class="card guide-review">
          <div class="desk-head">
            <h2><span class="ordinal">3</span> 确认计划</h2>
            <span class="tag">{{
              dirty ? '未保存' : suggested ? '按等级建议' : cfg.Tasks.length ? '已保存' : '待选择'
            }}</span>
          </div>
          <div class="pad">
            <h3>{{ person.Name }} · {{ person.Level }} 级</h3>
            <p>进行中的计划 {{ running }} / {{ s.me.Slots }}</p>
            <div class="desk-note" v-if="loading">正在计算步骤…</div>
            <p class="issues" v-else-if="problems.length">{{ problems.join('。') }}</p>
            <template v-else-if="steps.length">
              <div class="plan-total">
                {{ cfg.Tasks.join(' → ') }}<b>{{ steps.length }} 步</b>
              </div>
              <ol class="step-list">
                <li v-for="(a, i) in steps.slice(0, expanded ? steps.length : 4)" :key="i">
                  {{ a.Title }} {{ a.Count > 1 ? '× ' + a.Count : '' }}<small>{{ a.Detail }}</small>
                </li>
              </ol>
              <button class="link" v-if="steps.length > 4" @click="expanded = !expanded">
                {{ expanded ? '收起清单' : '查看全部 ' + steps.length + ' 步' }}
              </button>
            </template>
            <p v-if="full" class="problem">计划额度已满，可以先保存设置，暂停其他角色的计划后再生成。</p>
            <p v-if="error" class="problem">{{ error }}</p>
            <div class="confirm-buttons">
              <button
                :disabled="
                  busy || s.expired || loading || !!problems.length || !steps.length || (!dirty && !suggested)
                "
                @click="commit(false)"
              >
                <Save />只保存设置
              </button>
              <button
                class="primary"
                :disabled="busy || s.expired || full || loading || !!problems.length || !steps.length"
                @click="commit(true)"
              >
                <Play />保存并生成计划
              </button>
            </div>
            <p>生成后按顺序手动确认进度，不会代替你在游戏里执行操作。</p>
          </div>
        </section>
      </div>
    </template>
  </div>
</template>
