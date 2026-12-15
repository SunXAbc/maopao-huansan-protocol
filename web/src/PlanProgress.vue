<script setup>
import { computed, ref, watch } from 'vue'
import { Check, Pause, Play, Square, RotateCcw, ListChecks } from 'lucide-vue-next'
const props = defineProps({ person: Object, busy: Boolean, expired: Boolean, slotsFull: Boolean })
const emit = defineEmits(['progress'])
const run = computed(() => props.person?.Run),
  current = computed(() => run.value?.Steps[run.value.Index])
const number = ref(1),
  level = ref(1),
  all = ref(false)
watch(
  () => props.person,
  () => {
    number.value = 1
    level.value = props.person?.Level || 1
  },
  { immediate: true },
)
const progress = computed(() =>
  Math.floor(
    ((run.value.Index + (current.value ? run.value.Done / current.value.Count : 0)) * 100) /
      run.value.Steps.length,
  ),
)
function op(action) {
  if (action === 'stop' && !confirm('结束本次计划？进度将清空，已保存的任务设置会保留。')) return
  emit('progress', action, {
    IDs: [props.person.ID],
    Number: action === 'next' ? number.value : 1,
    Level: action === 'next' && current.value.Require > props.person.Level ? level.value : 0,
  })
}
</script>
<template>
  <section class="card flow-progress" v-if="run">
    <div class="desk-head">
      <h2>{{ person.Name }} · {{ run.State }}</h2>
      <button class="link" @click="all = !all">
        <ListChecks />{{ all ? '收起清单' : '全部步骤' }} {{ run.Index }} / {{ run.Steps.length }}
      </button>
    </div>
    <div class="pad">
      <div class="track"><div :style="{ width: progress + '%' }"></div></div>
      <div v-if="current">
        <h3>第 {{ run.Index + 1 }} 步　{{ current.Title }}</h3>
        <p>{{ current.Detail }} {{ current.Map ? ' · 地图 #' + current.Map : '' }}</p>
        <p v-if="current.Count > 1">已确认 {{ run.Done }} / {{ current.Count }}</p>
      </div>
      <h3 v-else>本次步骤已全部确认</h3>
      <form class="progress-actions" @submit.prevent="op('next')">
        <template v-if="run.State === '进行中'">
          <label v-if="current.Require > person.Level"
            >实际等级（至少 {{ current.Require }}）<input
              type="number"
              v-model.number="level"
              :min="current.Require"
              max="65535"
              required
          /></label>
          <label v-if="current.Count > 1"
            >本次完成<input
              type="number"
              min="1"
              required
              :max="current.Count - run.Done"
              v-model.number="number"
          /></label>
          <button class="primary" :disabled="busy || expired"><Check />确认完成</button>
          <button type="button" :disabled="busy" @click="op('pause')"><Pause />暂停</button>
        </template>
        <button
          v-if="run.State === '已暂停'"
          type="button"
          class="primary"
          :disabled="busy || expired || slotsFull"
          @click="op('resume')"
        >
          <Play />继续
        </button>
        <button
          v-if="(run.Index || run.Done) && run.State !== '已暂停'"
          type="button"
          :disabled="busy || expired || (run.State === '已完成' && slotsFull)"
          @click="op('undo')"
        >
          <RotateCcw />回退
        </button>
        <button type="button" v-if="current" :disabled="busy" @click="op('stop')"><Square />结束计划</button>
      </form>
      <p v-if="run.State === '已暂停' && slotsFull">进行中的计划已达上限，请先暂停其他角色的计划。</p>
      <p v-if="current">请在游戏中实际完成后再确认，网页仅记录进度。</p>
      <ol v-if="all" class="step-list">
        <li v-for="(a, i) in run.Steps" :key="i" :class="{ passed: i < run.Index, now: i === run.Index }">
          {{ a.Title }} {{ a.Count > 1 ? '× ' + a.Count : '' }}<small>{{ a.Detail }}</small>
        </li>
      </ol>
    </div>
  </section>
</template>
