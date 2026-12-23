<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import Guestbook from './Guestbook.vue'
import Projects from './Projects.vue'

const pages = {
  about: {
    title: '关于我',
    bio: '我是 Cinta，一名专注于前端开发与交互设计的创造者。热衷于将极简美学与流畅动效结合，打造令人印象深刻的数字体验。同时对 AI 技术充满热情，探索人机协作的无限可能。',
    facts: { 位置: '中国', 方向: '前端 / AI', 状态: '开放合作', 兴趣: '设计 · 音乐 · 写作' },
    tags: ['JavaScript', 'React', 'CSS Animation', 'AI / LLM', 'UI Design', 'Creative Coding'],
    nav: ['skills', 'projects', 'contact'],
  },
  skills: {
    title: '技能栈',
    bio: '多年前端开发经验，擅长构建高性能、高交互性的 Web 应用。对动效设计和用户体验有深入理解，同时积极拥抱 AI 工具提升开发效率。',
    facts: {
      前端框架: 'React / Vue / Svelte',
      动效工具: 'GSAP / CSS / Lottie',
      'AI 工具': 'Claude / GPT / Cursor',
      设计工具: 'Figma / Framer',
    },
    tags: ['HTML5 / CSS3', 'JavaScript / TypeScript', 'React / Vue', 'Node.js', 'Tailwind CSS', 'GSAP / Framer Motion', 'Figma', 'Prompt Engineering', 'Python'],
    nav: ['about', 'projects', 'contact'],
  },
  projects: {
    title: '项目经历',
    bio: '以下是我参与或主导的部分项目，涵盖前端开发、交互设计与 AI 应用探索。',
    tags: ['独立开发', '团队协作', '开源贡献', 'AI 驱动'],
    nav: ['about', 'skills', 'contact'],
  },
  contact: {
    title: '联系我',
    bio: '欢迎通过以下方式与我取得联系。无论是项目合作、技术交流还是随便聊聊，我都很乐意。',
    facts: {
      邮箱: 'hello@cinta.dev',
      GitHub: 'github.com/cinta',
      'Twitter / X': '@cinta_dev',
      微信: 'cinta_hello',
    },
    nav: ['about', 'skills', 'projects', 'guestbook'],
  },
  guestbook: { title: '留言', nav: ['contact'] },
}

const open = ref(false)
const flipped = ref(false)
const closing = ref(false)
const page = ref('about')
const panel = computed(() => pages[page.value])
const aboutButton = ref(null)
const frontButton = ref(null)
const closeButton = ref(null)
const scrollPanel = ref(null)
let closeTimer

async function openCard() {
  page.value = 'about'
  open.value = true
  await nextTick()
  frontButton.value?.focus({ preventScroll: true })
}

async function flipCard() {
  flipped.value = true
  await nextTick()
  closeButton.value?.focus({ preventScroll: true })
}

function closeCard() {
  if (!open.value || closing.value) return
  const wasFlipped = flipped.value
  flipped.value = false
  closing.value = true
  closeTimer = window.setTimeout(async () => {
    open.value = false
    closing.value = false
    await nextTick()
    aboutButton.value?.focus({ preventScroll: true })
  }, wasFlipped ? 500 : 0)
}

async function switchPage(nextPage) {
  page.value = nextPage
  await nextTick()
  if (scrollPanel.value) scrollPanel.value.scrollTop = 0
  closeButton.value?.focus({ preventScroll: true })
}

function navLabel(target) {
  if (target === 'about') return page.value === 'contact' ? '← 返回首页' : '← 返回'
  if (page.value === 'guestbook' && target === 'contact') return '← 联系我'
  return pages[target].title
}

function handleEscape(event) {
  if (event.key === 'Escape') closeCard()
}

onMounted(() => document.addEventListener('keydown', handleEscape))
onBeforeUnmount(() => {
  clearTimeout(closeTimer)
  document.removeEventListener('keydown', handleEscape)
})
</script>

<template>
  <button ref="aboutButton" class="about-btn" type="button" :inert="open" @click="openCard">
    关于我 / About Me
  </button>

  <div
    class="overlay"
    :class="{ active: open }"
    :inert="!open"
    @click.self="closeCard"
  >
    <div class="flip-card" :class="{ flipped }" role="dialog" aria-modal="true" :aria-label="flipped ? panel.title : '关于我'">
      <div class="flip-card-inner">
        <button
          ref="frontButton"
          class="flip-card-front"
          type="button"
          :inert="flipped || closing"
          @click="flipCard"
        >
          <span class="front-avatar">C</span>
          <span class="front-title">你好，我是 Cinta</span>
          <span class="front-subtitle">一个热爱前端开发与 AI 的创造者<br>用代码构建有温度的数字体验</span>
          <span class="front-hint">点击翻转了解更多</span>
        </button>

        <div class="flip-card-back" :inert="!flipped">
          <div ref="scrollPanel" class="card-page active">
            <div class="back-header">
              <h2 class="back-title">{{ panel.title }}</h2>
              <button ref="closeButton" type="button" class="back-close" aria-label="关闭" @click="closeCard">✕</button>
            </div>
            <p v-if="panel.bio" class="back-bio">{{ panel.bio }}</p>

            <div v-if="panel.facts && page !== 'skills'" class="back-info">
              <div v-for="(value, label) in panel.facts" :key="label" class="back-info-item">
                <span class="back-info-label">{{ label }}</span>
                <span class="back-info-value">{{ value }}</span>
              </div>
            </div>
            <Projects v-if="page === 'projects'" />
            <Guestbook v-if="page === 'guestbook'" />
            <div v-if="panel.tags" class="back-tags">
              <span v-for="tag in panel.tags" :key="tag" class="back-tag">{{ tag }}</span>
            </div>
            <div v-if="page === 'skills'" class="back-info">
              <div v-for="(value, label) in panel.facts" :key="label" class="back-info-item">
                <span class="back-info-label">{{ label }}</span>
                <span class="back-info-value">{{ value }}</span>
              </div>
            </div>
            <p v-if="page === 'contact'" class="back-bio">期待与你的连接 ✦</p>

            <nav class="back-nav" aria-label="简历导航">
              <button
                v-for="target in panel.nav"
                :key="target"
                type="button"
                class="back-nav-btn"
                :class="{ primary: target === 'guestbook' }"
                @click="switchPage(target)"
              >{{ navLabel(target) }}</button>
            </nav>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
