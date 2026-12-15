<script setup>
import { ref, watch, onUnmounted } from 'vue'
import { api } from './cloud'
const props = defineProps({ member: Object, level: Number })
const form = ref({ Points: 0, HP: 0, HPMax: 100, MP: 0, MPMax: 100, Actions: 0 })
const red = ref(''),
  blue = ref(''),
  advice = ref(null),
  err = ref('')
const fields = {
  HP: '当前气血',
  HPMax: '气血上限',
  MP: '当前精力',
  MPMax: '精力上限',
  Points: '剩余属性点',
  Actions: '已出招次数',
}
const list = (v) =>
  v
    .split(/[,，、\s]+/)
    .filter(Boolean)
    .map(Number)
let last = 0,
  timer
function calculate() {
  const current = ++last
  clearTimeout(timer)
  timer = setTimeout(async () => {
    try {
      const json = await api('advice', {
        ...form.value,
        Member: props.member,
        Level: props.level,
        Red: list(red.value),
        Blue: list(blue.value),
      })
      if (current === last) {
        advice.value = json
        err.value = ''
      }
    } catch (e) {
      if (current === last) err.value = e.message
    }
  }, 140)
}
watch([form, red, blue, () => props.member, () => props.level], calculate, { immediate: true, deep: true })
onUnmounted(() => clearTimeout(timer))
</script>
<template>
  <div class="advice">
    <h3>战斗试算</h3>
    <p>按所选出战位计算下一次出招和药品选择。输入背包内药品的恢复量，多个值用逗号分隔。试算值不会存入档案。</p>
    <div class="fields">
      <label v-for="(n, k) in fields" :key="k"
        >{{ n }}<input type="number" min="0" v-model.number="form[k]"
      /></label>
      <label>红药恢复量<input v-model="red" placeholder="例如 50,100,200" /></label
      ><label>蓝药恢复量<input v-model="blue" placeholder="例如 20,50,100" /></label>
    </div>
    <div v-if="err" class="issues">{{ err }}</div>
    <div v-else-if="advice" class="note flexwrap">
      <b>下一招　{{ advice.Position ? '技能 ' + advice.Position : '普攻' }}</b>
      <span
        >气血　{{
          advice.NeedHP ? (advice.Red ? '+' + advice.Red : '需恢复，未找到可用红药') : '无需恢复'
        }}</span
      >
      <span
        >精力　{{
          advice.NeedMP ? (advice.Blue ? '+' + advice.Blue : '需恢复，未找到可用蓝药') : '无需恢复'
        }}</span
      >
      <span>主将 {{ level }} 级加点　体质 +{{ advice.Constitution }}　力量 +{{ advice.Strength }}</span>
    </div>
  </div>
</template>
