<!--
  Oopsdex example: A Vue page prints a variable as HTML without escaping it (XSS)

  Open this file in VS Code with the Oopsdex extension. The line with v-html in the
  template below is underlined. Move the mouse over it to read why.
-->

<script setup>
import { onMounted, ref } from 'vue'

const props = defineProps({ postId: Number })
const post = ref(null)

onMounted(async () => {
  const answer = await fetch(`/api/posts/${props.postId}`)
  post.value = await answer.json()
})
</script>

<template>
  <article v-if="post">
    <h1>{{ post.title }}</h1>
    <div v-html="post.body"></div>
  </article>
</template>
