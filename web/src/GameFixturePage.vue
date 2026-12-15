<script setup>
import { ref } from 'vue'
defineProps({ page: String })
// Offline rows from GameSurfaceVerify.inc, separate from account data.
const note = ref('')
const medicines = Array.from({ length: 24 }, (_, i) => (i % 2 ? '回春汤(绑)' : '金创药(绑)'))
const generals = [
  ['赵云', '16级武士', '收回'],
  ['关羽', '16级武士', '出战'],
]
function explain(label) {
  note.value = '「' + label + '」仅供预览，未发送操作。'
}
</script>
<template>
  <div class="fixture-rows" :class="{ inventory: page === '物品' }">
    <button class="hint" v-if="note" @click="note = ''" aria-live="polite">{{ note }} ×</button>
    <template v-if="page === '物品'">
      <div><button @click="explain('我的装备')">我的装备</button><span>负重72/280</span></div>
      <div>
        <span>药品</span
        ><button v-for="v in ['装备', '矿石', '杂物']" :key="v" @click="explain(v)">{{ v }}</button>
      </div>
      <div class="divider"><button @click="explain('快速恢复')">快速恢复</button></div>
      <div v-for="(v, i) in medicines" :key="i">
        <button @click="explain(v)">{{ v }}</button><span>(20)</span
        ><button class="op" @click="explain('使用')">使用</button>
      </div>
    </template>
    <template v-else-if="page === '副将'">
      <div v-for="[name, job, op] in generals" :key="name">
        <button @click="explain(name)">{{ name }}</button><span>{{ job }}</span
        ><button class="op" @click="explain(op)">{{ op }}</button><button @click="explain('查看')">查看</button>
      </div>
    </template>
    <template v-else-if="page === '好友'">
      <div v-for="field in ['昵称', 'ID']" :key="field">
        <label
          >{{ field
          }}<input
            :aria-label="'好友' + field"
            maxlength="20"
            autocomplete="off"
            @keydown.enter.prevent="explain('搜索')"
        /></label>
        <button class="op" @click="explain('搜索')">搜索</button>
      </div>
    </template>
  </div>
</template>
<style scoped>
.fixture-rows {
  font:
    5cqw/1.6 SimHei,
    sans-serif;
  color: #e7df00;
}
.fixture-rows div {
  display: flex;
  gap: 1.6cqw;
  align-items: center;
  justify-content: space-between;
  padding: 1.6cqw 1.8cqw;
  min-height: 10cqw;
}
.fixture-rows div:nth-of-type(odd) {
  background: #634163;
}
.inventory div:nth-of-type(odd) {
  background: #182052;
}
.fixture-rows .divider {
  border-bottom: 1px solid #b5b5b5;
}
.fixture-rows button {
  font: inherit;
  min-height: 0;
  margin: 0;
  padding: 0.8cqw;
  border: 0;
  border-radius: 0;
  background: none;
  color: white;
}
.fixture-rows button:hover {
  color: #fff000;
}
.fixture-rows .op {
  color: #fff;
  border: 1px outset #ed89ee;
  background: #b520bd;
  padding: 0.2cqw 2cqw;
}
.fixture-rows label {
  display: flex;
  gap: 2cqw;
  color: #fff;
  align-items: center;
  font: inherit;
}
.fixture-rows input {
  font: inherit;
  border-radius: 0;
  min-width: 0;
  width: 39cqw;
  color: #111;
  padding: 0.5cqw;
  background: white;
}
.fixture-rows .hint {
  display: block;
  position: sticky;
  top: 0;
  background: #262336;
  padding: 2cqw;
  text-align: left;
  white-space: normal;
  width: 100%;
  font-size: 4.2cqw;
  color: #ffdf76;
}
</style>
