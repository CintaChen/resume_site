<script setup>
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { requestJSON } from '../api.js'

const backgroundRows = [
  '你好 HELLO HOLA BONJOUR CIAO こんにちは 안녕하세요 HALLO OLÁ Привет مرحبا',
  'HALLO OLÁ Привет 你好 HELLO HOLA BONJOUR CIAO こんにちは 안녕하세요 مرحبا',
  'BONJOUR 你好 CIAO HELLO HOLA こんにちは Привет HALLO 안녕하세요 OLÁ مرحبا',
  'HOLA こんにちは 你好 HELLO BONJOUR CIAO 안녕하세요 Привет OLÁ HALLO مرحبا',
  'CIAO HELLO 你好 HOLA BONJOUR こんにちは HALLO 안녕하세요 Привет OLÁ مرحبا',
]
const visits = ref(null)
const circle = ref(null)
const englishLayer = ref(null)
const easing = 0.08
let targetX
let targetY
let currentX
let currentY
let radius
let frame

function centerCircle() {
  targetX = window.innerWidth / 2
  targetY = window.innerHeight / 2
  radius = circle.value.offsetWidth / 2
}

function followPointer(event) {
  targetX = event.clientX
  targetY = event.clientY
}

function followTouch(event) {
  const touch = event.touches[0]
  if (touch) followPointer(touch)
}

function animate() {
  currentX += (targetX - currentX) * easing
  currentY += (targetY - currentY) * easing
  circle.value.style.left = `${currentX}px`
  circle.value.style.top = `${currentY}px`
  englishLayer.value.style.clipPath = `circle(${radius}px at ${currentX}px ${currentY}px)`
  frame = requestAnimationFrame(animate)
}

onMounted(() => {
  centerCircle()
  currentX = targetX
  currentY = targetY
  animate()
  document.addEventListener('mousemove', followPointer)
  document.addEventListener('touchmove', followTouch, { passive: true })
  window.addEventListener('resize', centerCircle)

  requestJSON('/api/stats')
    .then((stats) => {
      if (Number.isSafeInteger(stats?.visits) && stats.visits > 0) visits.value = stats.visits
    })
    .catch(() => {})
})

onBeforeUnmount(() => {
  cancelAnimationFrame(frame)
  document.removeEventListener('mousemove', followPointer)
  document.removeEventListener('touchmove', followTouch)
  window.removeEventListener('resize', centerCircle)
})
</script>

<template>
  <div class="bg-text" aria-hidden="true">
    <div v-for="row in backgroundRows" :key="row" class="bg-text-row">
      <span>{{ row }}&nbsp;&nbsp;&nbsp;</span><span>{{ row }}&nbsp;&nbsp;&nbsp;</span>
    </div>
  </div>
  <div class="text-layer text-chinese">
    <h1>你好，我是 CINTA</h1>
  </div>
  <div id="visual-circle" ref="circle" aria-hidden="true"></div>
  <div ref="englishLayer" class="text-layer text-english" aria-hidden="true">
    <h1>HELLO, I AM CINTA</h1>
  </div>
  <div class="subtitle">
    FRONTEND DEVELOPER · AI ENTHUSIAST · CREATOR
    <div v-if="visits !== null" class="visitor-count">您是第 {{ visits }} 位访客</div>
  </div>
</template>
