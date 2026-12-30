<!--
  Oopsdex example: A Vue page prints a variable as HTML without escaping it (XSS) (Nuxt)

  Open this file in VS Code with the Oopsdex extension. The v-html line
  below is underlined. Move the mouse over it to read why:
  a comment with HTML in it can run a script in every visitor's browser.
-->

<script setup>
const route = useRoute()
const { data: comment } = await useFetch(`/api/comments/${route.params.id}`)
</script>

<template>
  <main>
    <h1>{{ comment.author }}</h1>
    <div v-html="comment.text"></div>
  </main>
</template>
