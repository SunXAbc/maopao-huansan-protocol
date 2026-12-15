<script setup lang="ts">
import { ref, useId } from 'vue'
import { Eye, EyeOff } from 'lucide-vue-next'

defineProps<{
  label: string
  placeholder?: string
  newPassword?: boolean
  confirm?: boolean
}>()
const value = defineModel<string>({ required: true })
const visible = ref(false)
const id = useId()
</script>

<template>
  <div class="password-field">
    <div class="password-caption">
      <label :for="id">{{ label }}</label>
      <span v-if="newPassword" :id="id + '-hint'">至少 8 位，含英文字母和数字</span>
    </div>
    <div class="secret">
      <input
        :id="id"
        v-model="value"
        :type="visible ? 'text' : 'password'"
        :autocomplete="newPassword || confirm ? 'new-password' : 'current-password'"
        :minlength="newPassword ? 8 : undefined"
        :aria-describedby="newPassword ? id + '-hint' : undefined"
        :placeholder="placeholder"
        autocapitalize="off"
        spellcheck="false"
        required
      />
      <button
        type="button"
        class="icon"
        :aria-label="(visible ? '隐藏' : '显示') + label"
        :title="(visible ? '隐藏' : '显示') + label"
        :aria-controls="id"
        :aria-pressed="visible"
        @mousedown.prevent
        @click="visible = !visible"
      >
        <EyeOff v-if="visible" aria-hidden="true" />
        <Eye v-else aria-hidden="true" />
      </button>
    </div>
  </div>
</template>
