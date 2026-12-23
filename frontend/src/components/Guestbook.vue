<script setup>
import { onMounted, ref } from 'vue'
import { requestJSON } from '../api.js'

const name = ref('')
const content = ref('')
const messages = ref([])
const sending = ref(false)
const status = ref('')
let latestLoad = 0

async function refreshMessages() {
  const load = ++latestLoad
  try {
    const items = await requestJSON('/api/messages')
    if (load === latestLoad && Array.isArray(items)) {
      messages.value = items.filter((item) => typeof item?.name === 'string' && typeof item.content === 'string')
    }
  } catch {
    return
  }
}

async function submitMessage() {
  if (sending.value) return
  const input = { name: name.value.trim(), content: content.value.trim() }
  if (!input.name || !input.content) {
    status.value = '请填写名字和留言内容'
    return
  }
  if ([...input.name].length > 30 || [...input.content].length > 500) {
    status.value = '名字最多 30 字，留言最多 500 字'
    return
  }
  sending.value = true
  status.value = ''
  try {
    const result = await requestJSON('/api/messages', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(input),
    })
    if (result?.ok !== true) throw new Error('提交失败')
    name.value = ''
    content.value = ''
    status.value = '留言已发布'
    await refreshMessages()
  } catch {
    status.value = '暂时无法提交，请稍后再试'
  } finally {
    sending.value = false
  }
}

onMounted(refreshMessages)
</script>

<template>
  <form class="message-form" @submit.prevent="submitMessage">
    <label>
      名字
      <input v-model="name" name="name" autocomplete="name" maxlength="60" :readonly="sending" required>
    </label>
    <label>
      留言内容
      <textarea v-model="content" name="content" rows="3" maxlength="1000" :readonly="sending" required></textarea>
    </label>
    <button class="back-nav-btn primary" type="submit" :disabled="sending">
      {{ sending ? '提交中' : '发布留言' }}
    </button>
    <p class="message-status" role="status">{{ status }}</p>
  </form>
  <ul v-if="messages.length" class="message-list" aria-label="公开留言">
    <li v-for="(message, index) in messages" :key="`${message.createdAt}-${index}`">
      <strong>{{ message.name }}</strong>
      <p>{{ message.content }}</p>
    </li>
  </ul>
</template>
