<template>
  <section>
    <h1>Estado del sistema</h1>
    <p data-test="status">Estado: <strong>{{ health.status }}</strong></p>
    <p v-if="health.error" class="error">{{ health.error }}</p>
    <ul>
      <li v-for="(value, name) in health.checks" :key="name">{{ name }}: {{ value }}</li>
    </ul>
    <button @click="health.load()">Reintentar</button>
  </section>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { useHealthStore } from '../../stores/health'

const health = useHealthStore()
onMounted(() => health.load())
</script>
