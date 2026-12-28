<!--
  Oopsdex example: A Svelte page prints a variable as HTML without escaping it (XSS)

  Open this file in VS Code with the Oopsdex extension. The line with the html tag
  in the article below is underlined. Move the mouse over it to read why.
-->

<script>
  export let post;
</script>

<article>
  <h1>{post.title}</h1>
  <p class="author">Written by {post.author}</p>
  <div>{@html post.body}</div>
</article>

<style>
  .author {
    color: gray;
  }
</style>
