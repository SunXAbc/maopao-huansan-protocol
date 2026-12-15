<script setup>
import { computed, ref, nextTick, onMounted, onBeforeUnmount, useId } from 'vue'
import { ChevronDown, Check } from 'lucide-vue-next'
import { zoneList, filterZones } from './zones.js'
const value = defineModel({ type: String, default: '' })
const props = defineProps({ people: Array, required: Boolean })
const emit = defineEmits(['choose'])
const input = ref(null),
  menu = ref(null),
  open = ref(false),
  search = ref(''),
  active = ref(-1),
  style = ref({})
const id = useId()
const all = computed(() => zoneList(props.people))
const options = computed(() => filterZones(all.value, search.value))
function place(e) {
  if (!open.value || !input.value || menu.value?.contains(e?.target)) return
  const r = input.value.getBoundingClientRect()
  const up = innerHeight - r.bottom < 245 && r.top > innerHeight - r.bottom
  const width = Math.min(innerWidth - 16, Math.max(236, r.width))
  style.value = {
    left: Math.max(8, Math.min(innerWidth - width - 8, r.left)) + 'px',
    width: width + 'px',
    maxHeight: Math.min(312, (up ? r.top : innerHeight - r.bottom) - 12) + 'px',
    [up ? 'bottom' : 'top']: (up ? innerHeight - r.top + 5 : r.bottom + 5) + 'px',
  }
}
function show() {
  if (open.value) return
  search.value = ''
  open.value = true
  active.value = all.value.findIndex((o) => o.name === value.value)
  input.value.select()
  place()
  reveal()
}
function type(e) {
  open.value = true
  value.value = e.target.value
  search.value = value.value
  active.value = -1
  place()
  if (menu.value) menu.value.scrollTop = 0
}
function choose(name) {
  open.value = false
  value.value = name
  emit('choose', name)
}
function commit() {
  if (!open.value) return
  const q = value.value.trim()
  const exact = all.value.find((o) => o.id && String(o.id) === q)
  choose(search.value && exact ? exact.name : q)
}
function reveal() {
  nextTick(() => menu.value?.querySelector('[data-active]')?.scrollIntoView({ block: 'nearest' }))
}
function keys(e) {
  if (e.isComposing || e.keyCode === 229) return
  if (e.key === 'Escape' && open.value) {
    e.preventDefault()
    e.stopPropagation()
    open.value = false
    return
  }
  if (e.key === 'Enter' && open.value) {
    e.preventDefault()
    const option = options.value[active.value] || (options.value.length === 1 ? options.value[0] : null)
    if (option) choose(option.name)
    else commit()
    return
  }
  if (!['ArrowDown', 'ArrowUp'].includes(e.key)) return
  e.preventDefault()
  show()
  const n = options.value.length
  if (!n) return
  active.value =
    active.value < 0
      ? e.key === 'ArrowDown'
        ? 0
        : n - 1
      : (active.value + (e.key === 'ArrowDown' ? 1 : -1) + n) % n
  reveal()
}
onMounted(() => {
  window.addEventListener('resize', place)
  window.addEventListener('scroll', place, true)
})
onBeforeUnmount(() => {
  window.removeEventListener('resize', place)
  window.removeEventListener('scroll', place, true)
})
</script>
<template>
  <span class="zone-control">
    <input
      ref="input"
      :value="value"
      :required="required"
      maxlength="95"
      placeholder="选择区服，或输入名称 / 编号"
      autocomplete="off"
      role="combobox"
      aria-label="区服"
      aria-autocomplete="list"
      :aria-expanded="open"
      :aria-controls="id"
      :aria-activedescendant="open && active >= 0 ? id + '-' + active : undefined"
      @input="type"
      @focus="show"
      @click="show"
      @blur="commit"
      @keydown="keys"
    />
    <ChevronDown :size="17" aria-hidden="true" />
  </span>
  <Teleport to="body">
    <div
      v-if="open"
      :id="id"
      ref="menu"
      :style="style"
      class="zone-dropdown"
      role="listbox"
      aria-label="区服列表"
      @mousedown.prevent
    >
      <template v-for="(o, i) in options" :key="o.name">
        <div class="zone-heading" v-if="!i || options[i - 1].group !== o.group">{{ o.group }}</div>
        <div
          :id="id + '-' + i"
          role="option"
          :aria-selected="value === o.name"
          :data-active="active === i ? '' : undefined"
          @click="choose(o.name)"
        >
          {{ o.name }} <small v-if="o.id">{{ o.id }}</small
          ><Check v-if="value === o.name" :size="15" />
        </div>
      </template>
      <div v-if="!options.length" class="zone-heading">没有匹配的区服，可直接填写新区名称</div>
    </div>
  </Teleport>
</template>
<style scoped>
.zone-control {
  position: relative;
  display: block;
  width: 100%;
  min-width: 0;
}
.zone-control input {
  width: 100%;
  padding-right: 32px;
}
.zone-control svg {
  position: absolute;
  right: 11px;
  top: 50%;
  transform: translateY(-50%);
  pointer-events: none;
}
.zone-dropdown {
  position: fixed;
  z-index: 3000;
  background: #fff;
  padding: 5px;
  border: 1px solid #d6e3df;
  border-radius: 9px;
  overflow: auto;
  overscroll-behavior: contain;
  box-shadow: 0 10px 24px #102d2724;
  font: 14px/1.5 system-ui;
  color: #173930;
}
.zone-heading {
  color: #617972;
  font-size: 12px;
  padding: 7px 10px;
}
.zone-dropdown [role='option'] {
  padding: 7px 10px;
  cursor: pointer;
  display: flex;
  gap: 8px;
  align-items: center;
  border-radius: 5px;
}
.zone-dropdown small {
  color: #718b81;
}
.zone-dropdown svg {
  margin-left: auto;
}
.zone-dropdown [aria-selected='true'] {
  color: #136c55;
  font-weight: bold;
}
.zone-dropdown [role='option']:hover,
.zone-dropdown [data-active] {
  background: #e5f4ed;
}
</style>
