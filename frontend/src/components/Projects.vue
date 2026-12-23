<script setup>
import { onMounted, ref } from 'vue'
import { requestJSON } from '../api.js'

const projects = ref([
  { name: '个人作品集网站' },
  { name: 'AI 对话助手 UI' },
  { name: '创意动效实验室' },
  { name: '开源组件库贡献' },
])

function publicLink(link) {
  if (typeof link !== 'string' || !link) return null
  try {
    const url = new URL(link, window.location.href)
    return ['https:', 'http:'].includes(url.protocol) ? url.href : null
  } catch {
    return null
  }
}

onMounted(async () => {
  try {
    const items = await requestJSON('/api/projects')
    if (Array.isArray(items) && items.every((item) => typeof item?.name === 'string')) {
      projects.value = items.map((item) => ({ ...item, link: publicLink(item.link) }))
    }
  } catch {
    return
  }
})
</script>

<template>
  <div class="back-info">
    <div v-for="(project, index) in projects" :key="project.name" class="back-info-item">
      <span class="back-info-label">项目 {{ String(index + 1).padStart(2, '0') }}</span>
      <span class="back-info-value">{{ project.name }}</span>
      <p v-if="project.desc" class="message-status">{{ project.desc }}</p>
      <a v-if="project.link" class="project-link" :href="project.link" target="_blank" rel="noopener noreferrer">查看项目</a>
    </div>
  </div>
</template>
